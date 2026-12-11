package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2DescribeInventories(t *testing.T) {
	const fixture = "testdata/conformance/g2p_describe"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"communitiesSettings":{"enableNetworksEnabled":true},"quoteSettings":{"enableQuote":true}}}`)
	metadata := filepath.Join(root, "force-app/main/default")
	for _, kind := range []struct{ name, visibility string }{
		{"G2Inventory__mdt", "Public"}, {"G2ProtectedInventory__mdt", "Protected"},
	} {
		writeFile(t, filepath.Join(metadata, "objects", kind.name, kind.name+".object-meta.xml"),
			fmt.Sprintf("<CustomObject><label>Inventory</label><pluralLabel>Inventories</pluralLabel><visibility>%s</visibility></CustomObject>", kind.visibility))
	}
	class, trigger, lower := read("inventory.cls.in"), read("inventory.trigger.in"), read("lower-bound.cls.in")
	for ver := 1; ver <= 68; ver++ {
		api := strconv.Itoa(ver)
		name, source := "G2Inventory"+api, class
		if ver < 12 {
			name, source = "G2Lower"+api, lower
		}
		classPath := filepath.Join(metadata, "classes", name+".cls")
		writeFile(t, classPath, strings.ReplaceAll(source, "VERSION", api))
		writeFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+api+".0</apiVersion><status>Active</status></ApexClass>")
		if ver >= 50 {
			triggerPath := filepath.Join(metadata, "triggers", "G2InventoryTrigger"+api+".trigger")
			writeFile(t, triggerPath, strings.ReplaceAll(trigger, "VERSION", api))
			writeFile(t, triggerPath+"-meta.xml", "<ApexTrigger><apiVersion>"+api+".0</apiVersion><status>Active</status></ApexTrigger>")
		}
	}

	index := loadTestIndex(t, root)
	runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	var standard storage.Record
	for _, profile := range org.Objects["Profile"].Records {
		if storage.ProfileName(profile) == "Standard User" {
			standard = storage.Record{ID: "005000000000991AAA", Object: "User", Fields: map[string]storage.Value{
				"ProfileId": storage.IDValue(profile.ID),
			}}
			break
		}
	}
	if standard.ID == "" {
		t.Fatal("missing Standard User profile")
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, RequestRuntime: &runtime})
	deployErrors := make(map[string][]string)
	for _, d := range sema.Analyze(index).Diagnostics {
		if d.Severity == diagnostic.Error {
			name := filepath.Base(d.File)
			deployErrors[name] = append(deployErrors[name], d.NativeMessage)
		}
	}
	seen := make(map[string]bool)
	for _, evidence := range []struct {
		name string
		rows int
	}{
		{"g2p-074.tsv", (50-42)*3 + (68-50+1)*11},
		{"historical.tsv", 11 + (42-12)*3},
		{"standard-user.tsv", (68 - 50 + 1) * 2},
	} {
		rows := readReleaseGateTSV(t, filepath.Join(fixture, evidence.name), "api,route,case,observation")
		if len(rows) != evidence.rows {
			t.Fatalf("%s: got %d rows, want %d", evidence.name, len(rows), evidence.rows)
		}
		for i, row := range rows {
			api, route, behavior, want := row[0], row[1], row[2], row[3]
			key := api + "/" + route + "/" + behavior
			if evidence.name == "standard-user.tsv" {
				key = "standard-user/" + key
			}
			if seen[key] {
				t.Fatalf("duplicate native observation %s at %s:%d", key, evidence.name, i+2)
			}
			seen[key] = true
			t.Run(key, func(t *testing.T) {
				citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/%s:%d %s %s", behavior, fixture, evidence.name, i+2, route, api)
				major := strings.TrimSuffix(api, ".0")
				className := "G2Inventory" + major
				var source string
				switch route {
				case "deploy":
					got := deployErrors["G2Lower"+major+".cls"]
					if len(got) != 1 || got[0] != want {
						t.Fatalf("%s: Glade %q, Salesforce %q", citation, got, want)
					}
					return
				case "inline":
					source = read("inline-" + behavior + ".apex")
				case "saved":
					source = "try { System.debug(" + className + "." + behavior + "Inventory()); } catch (Exception e) { System.debug(e.getTypeName() + ': ' + e.getMessage()); }"
				case "trigger":
					source = "insert new Account(Name='G2InventoryTrigger" + major + "'); System.debug(" + className + ".result);"
				case "cross-saved":
					switch {
					case strings.HasPrefix(behavior, "public-from-"):
						producer := strings.TrimPrefix(behavior, "public-from-")
						source = "System.debug(" + className + ".readPublic(G2Inventory" + producer + ".mapPublic()));"
					case strings.HasPrefix(behavior, "network-tokens-from-"):
						producer := strings.TrimPrefix(behavior, "network-tokens-from-")
						source = "System.debug(" + className + ".readTokens(G2Inventory" + producer + ".networkTokens()));"
					}
				}
				if source == "" {
					t.Fatalf("%s: unknown case", citation)
				}
				if major < "50" {
					api = "50.0"
				} // The historical source version is on the saved class.
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", citation, err)
				}
				result, err := runner.execute(program, func(machine *vm.VM) {
					if evidence.name == "standard-user.tsv" {
						machine.SetCurrentUser(standard)
						machine.SetToolingExecuteAnonymous(true)
					}
				})
				if err != nil || len(result.Debug) != 1 || result.Debug[0] != want {
					t.Fatalf("%s\nGlade: %v (error %v)\nSalesforce: %s", citation, result.Debug, err, want)
				}
			})
		}
	}
	for version := 1; version <= 68; version++ {
		required := []string{"saved/public", "saved/protected", "saved/network"}
		if version < 12 {
			required = []string{"deploy/lower-bound"}
		}
		if version >= 50 {
			for _, route := range []string{"inline", "saved"} {
				key := fmt.Sprintf("standard-user/%d.0/%s/network", version, route)
				if !seen[key] {
					t.Errorf("missing native observation %s", key)
				}
			}
			required = append(required,
				"inline/public", "inline/protected", "inline/network", "trigger/public+network",
				"cross-saved/public-from-55", "cross-saved/public-from-56",
				"cross-saved/network-tokens-from-67", "cross-saved/network-tokens-from-68",
			)
		}
		for _, observation := range required {
			key := fmt.Sprintf("%d.0/%s", version, observation)
			if !seen[key] {
				t.Errorf("missing native observation %s", key)
			}
		}
	}
}
