package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMessagingLookupDMLNativeConformance(t *testing.T) {
	fixture := "testdata/conformance/nulls_order_standard_lookups_followup"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{"MessagingEndUser": "AccountId", "MessagingSession": "TargetUserId"}
	observed := make(map[string]string)
	for _, row := range rows[1:] {
		if cases[row[1]] != row[2] {
			continue
		}
		var observation struct{ Skip string }
		if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
			t.Fatal(err)
		}
		observed[row[0]+"/"+row[1]] = observation.Skip
	}

	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`.0"}`)
			const classes = "force-app/main/default/classes"
			core := "NullCore" + api
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				body, err := os.ReadFile(filepath.Join(fixture, "project", classes, core+suffix))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, classes, core+suffix), string(body))
			}
			const probe = "MessagingLookupProbe"
			var source strings.Builder
			source.WriteString("@IsTest private class " + probe + " {\n")
			for _, object := range []string{"MessagingEndUser", "MessagingSession"} {
				source.WriteString("@IsTest static void " + object + "() { System.assert(false, 'CAPTURE|'+" + core + ".probeObject('" + object + "', new List<String>{'" + cases[object] + "'})); }\n")
			}
			source.WriteString("}\n")
			writeFile(t, filepath.Join(root, classes, probe+".cls"), source.String())
			writeFile(t, filepath.Join(root, classes, probe+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`.0</apiVersion><status>Active</status></ApexClass>`)
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{probe}, NoDiskCache: true, Parallelism: 1})
			checked := 0
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil {
						t.Errorf("%s: expected capture marker", result.MethodName)
						continue
					}
					_, payload, ok := strings.Cut(result.Problem.Message, "CAPTURE|")
					var report map[string]struct{ Skip string }
					if !ok || json.Unmarshal([]byte(payload), &report) != nil {
						t.Errorf("%s: could not read observation: %s", result.MethodName, result.Problem.Message)
						continue
					}
					got := report[cases[result.MethodName]].Skip
					want := observed[api+".0/"+result.MethodName]
					if want == "" || got != want {
						t.Errorf("%s: got %q, want %q", result.MethodName, got, want)
					}
					checked++
				}
			}
			if checked != len(cases) {
				t.Fatalf("checked %d cases, want %d", checked, len(cases))
			}
		})
	}
}
