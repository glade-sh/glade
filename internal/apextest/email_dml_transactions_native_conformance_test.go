package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// The direct and saved-class rows use the same DML body. Keep the versions on
// the deployed methods intact when exercising calls across source versions.
func TestEmailDMLTransactionsNativeConformance(t *testing.T) {
	const family = "testdata/conformance/email_dml_transactions"
	root := copyNativeBehaviorProject(t, filepath.Join(family, "project"), "68.0")
	probe := readTestFile(t, filepath.Join(family, "observe.apex"))
	template := readTestFile(t, filepath.Join(family, "EmailTxProbe.cls.in"))
	for major := 50; major < 68; major++ {
		version := strconv.Itoa(major)
		cross := ""
		if major >= 62 {
			cross = "public static String cross(EmailMessage m) { return EmailTxProbe68.save(m); }"
		}
		source := strings.NewReplacer("__VERSION__", version, "__PROBE_BODY__", probe, "__CROSS__", cross).Replace(template)
		class := filepath.Join(root, "force-app/main/default/classes", "EmailTxProbe"+version+".cls")
		writeFile(t, class, source)
		writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+version+".0</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	runtime := CompileProjectRuntimeForRequest(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	seen := map[string]bool{}
	rows := readNativeTSV(t, filepath.Join(family, "org.tsv"))
	if len(rows) != 54 {
		t.Fatalf("expected 54 scratch observations, got %d", len(rows))
	}
	for _, row := range rows {
		api, route := row["api"], row["route"]
		key := api + "/" + route
		if seen[key] {
			t.Fatal("repeated native observation", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			var body string
			switch route {
			case "direct":
				body = probe
			case "named":
				body = "Map<String,Object> obs = EmailTxProbe" + strings.TrimSuffix(api, ".0") + ".probe();"
			default:
				body = readTestFile(t, filepath.Join(family, route+".apex"))
			}
			source := body + "\nSystem.assert(false, 'OBS|' + JSON.serialize(obs));"
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program, func(machine *vm.VM) {
				machine.Org.APIVersion = api
				machine.SetToolingExecuteAnonymous(true)
			})
			compareMethodObservation(t, row["observation_json"], anonymousAssertionMessage(t, err))
		})
	}
	for major := 50; major <= 68; major++ {
		for _, route := range []string{"direct", "named"} {
			if !seen[fmt.Sprintf("%d.0/%s", major, route)] {
				t.Fatalf("missing API %d %s observation", major, route)
			}
		}
	}
}

func TestEmailDMLTypedRecipientsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/email_dml_transactions/typed"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 76 {
		t.Fatalf("expected 76 typed assignments, got %d", len(rows))
	}
	for _, row := range rows {
		class, api := row["class"], row["api"]
		t.Run(api+"/"+class, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, readTestFile(t, filepath.Join(fixture, class+".cls")))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if row["compilation"] != "OK" {
				for _, d := range analysis.Diagnostics {
					if d.Code == "GLADESEMA018" && (d.NativeMessage == row["compilation"] || d.Message == row["compilation"]) {
						return
					}
				}
				t.Fatalf("native compile diagnostic = %s, local = %v", row["compilation"], analysis.Diagnostics)
			}
			if analysis.HasErrors() || index.HasErrors() {
				t.Fatalf("native compiled; local diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err := runAnonymousObservation(t, runner, index, "System.assert(false, 'OBS|' + "+class+".run());", api)
			message := anonymousAssertionMessage(t, err)
			_, got, ok := strings.Cut(message, "OBS|")
			if !ok || got != row["insert"] {
				t.Fatalf("native insert = %s, local = %s", row["insert"], message)
			}
		})
	}
}
