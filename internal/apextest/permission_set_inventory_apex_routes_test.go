package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Fresh org queries replay the earlier Apex inventory and the later saved-test inventory.
func TestPermissionSetInventoryNativeSOQLRoutes(t *testing.T) {
	f, err := os.Open("testdata/conformance/permission_set_inventory/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma, r.LazyQuotes = '\t', true
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	earlierProfiles := map[string][]string{}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "\\'") + "'" }
	body.WriteString(`Map<String,PermissionSet> sets=new Map<String,PermissionSet>();
for(PermissionSet p:[SELECT Name,Label,Type,NamespacePrefix,IsCustom,IsOwnedByProfile,LicenseId,PermissionsApiUserOnly,PermissionsModifyAllData,PermissionsViewAllData FROM PermissionSet WHERE IsOwnedByProfile=false]) sets.put(p.Name,p);`)
	count := 0
	for _, row := range rows[1:] {
		if row[5] != "queryRow" {
			continue
		}
		var native struct {
			Query  string `json:"queryId"`
			Record struct {
				Name, Label, Type string
				Namespace         *string `json:"NamespacePrefix"`
				Owned             bool    `json:"IsOwnedByProfile"`
				Custom            bool    `json:"IsCustom"`
				API               bool    `json:"PermissionsApiUserOnly"`
				Modify            bool    `json:"PermissionsModifyAllData"`
				View              bool    `json:"PermissionsViewAllData"`
			} `json:"record"`
		}
		if err := json.Unmarshal([]byte(row[8]), &native); err != nil {
			t.Fatal(err)
		}
		v := native.Record
		if native.Query != "all" {
			continue
		}
		if v.Owned {
			if v.Name != "X"+v.Label {
				route := row[2] + "/" + row[3]
				earlierProfiles[route] = append(earlierProfiles[route],
					fmt.Sprintf("System.assertEquals(%s,profiles.get(%s).Label);", quote(v.Label), quote(v.Name)))
			}
			continue
		}
		if row[2] != "62.0" || row[3] != "anonymous" {
			continue
		}
		count++
		ref := "sets.get(" + quote(v.Name) + ")"
		label := laterNativeSetLabel(t, "62.0", v.Name, v.Label)
		if label != laterNativeSetLabel(t, "67.0", v.Name, v.Label) {
			t.Fatalf("%s: label differs by API in the later capture", v.Name)
		}
		fmt.Fprintf(&body, "System.assertEquals(%s,%s.Label);System.assertEquals(%s,%s.Type);System.assertEquals(%t,%s.IsCustom);System.assertEquals(%t,%s.PermissionsApiUserOnly);System.assertEquals(%t,%s.PermissionsModifyAllData);System.assertEquals(%t,%s.PermissionsViewAllData);System.assertNotEquals(null,%s.LicenseId);", quote(label), ref, quote(v.Type), ref, v.Custom, ref, v.API, ref, v.Modify, ref, v.View, ref, ref)
		namespace := "null"
		if v.Namespace != nil {
			namespace = quote(*v.Namespace)
		}
		fmt.Fprintf(&body, "System.assertEquals(%s,%s.NamespacePrefix);", namespace, ref)
	}
	if count != 50 {
		t.Fatalf("native non-profile rows=%d", count)
	}
	const profileQuery = `Map<String,PermissionSet> profiles=new Map<String,PermissionSet>();
for(PermissionSet p:[SELECT Name,Label FROM PermissionSet WHERE IsOwnedByProfile=true]) profiles.put(p.Name,p);`
	later := readNativeTSV(t, "testdata/conformance/permission_set_inventory/inventory-test/org.tsv")
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			// The later capture lists the sets Salesforce added since.
			_, other := laterNativeSetCounts(t, api)
			setQueries := body.String() + fmt.Sprintf("System.assertEquals(%d,sets.size());", other)
			saved := earlierProfiles[api+"/test"]
			anonymous := earlierProfiles[api+"/anonymous"]
			if len(saved) != 31 || len(anonymous) != 31 {
				t.Fatalf("earlier stock label rows: saved %d, anonymous %d; want 31 each", len(saved), len(anonymous))
			}
			t.Run("earlier", func(t *testing.T) {
				testPermissionSetInventoryQueries(t, api, "", setQueries+profileQuery+strings.Join(saved, ""),
					setQueries+profileQuery+strings.Join(anonymous, ""))
			})
			t.Run("later", func(t *testing.T) {
				observations := 0
				for _, row := range later {
					if row["api"] == api {
						observations++
						if row["profile_sets"] != "38" || row["name_equals_x_plus_label"] != "38" {
							t.Fatal("later capture must show 38 profile labels matching their names")
						}
					}
				}
				if observations != 2 {
					t.Fatalf("later saved captures = %d, want 2", observations)
				}
				testPermissionSetInventoryQueries(t, api, "org:\n  profilePermissionSetLabels: name-suffix\n",
					profileQuery+`System.assertEquals(38,profiles.size());
for(PermissionSet p:profiles.values()) System.assert(p.Name.equals('X'+p.Label));`, "")
			})
		})
	}
}

func testPermissionSetInventoryQueries(t *testing.T, api, config, saved, anonymous string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if config != "" {
		writeFile(t, filepath.Join(root, "glade.yml"), config)
	}
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "InventoryNativeTest.cls"), "@IsTest private class InventoryNativeTest { @IsTest static void queryRows(){"+saved+"} }")
	writeFile(t, filepath.Join(classes, "InventoryNativeTest.cls-meta.xml"), "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	index := loadTestIndex(t, root)
	if anonymous != "" {
		org := orgFromIndex(index)
		org.APIVersion = api
		program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		if _, err := runner.execute(program, func(machine *vm.VM) {
			machine.SetToolingExecuteAnonymous(true)
		}); err != nil {
			t.Errorf("anonymous: %v", err)
		}
	}
	for _, phase := range []string{"cold", "warm"} {
		run := Run(index, Options{SelectedClasses: []string{"InventoryNativeTest"}, Parallelism: 1, NoDiskCache: true})
		if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
			t.Errorf("%s test route: %+v suites=%+v", phase, summary, run.Suites)
		}
	}
}
