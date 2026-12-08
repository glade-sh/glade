package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSavedLookupInputsNative(t *testing.T) {
	const fixture = "testdata/conformance/saved_lookup_inputs"
	rows, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	conversation, err := readTSV(filepath.Join(fixture, "conversation-lookup.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows = append(rows, conversation[1:]...)
	diagnostics, err := readTSV(filepath.Join(fixture, "conversation-parent-diagnostics.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(diagnostics) != 20 {
		t.Fatalf("found %d conversation parent diagnostics, want 19", len(diagnostics)-1)
	}
	helper := readFixtureFile(t, filepath.Join(fixture, "OracleNullOrder.cls"))
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			expected := make(map[string][]string)
			wrappers := make(map[string]string)
			for _, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				class, method, _ := strings.Cut(row[1], ".")
				obj, field, _ := strings.Cut(method, "_")
				if class == "NControl" {
					obj, field = "Account", "ParentId"
					if method == "reject" {
						field = "MissingParentControl__c"
					}
				}
				wrappers[class] += fmt.Sprintf("@IsTest static void %s(){OracleNullOrder.probe('%s','%s');}\n", method, obj, field)
				var want []string
				if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
					t.Fatal(err)
				}
				if row[2] != "Pass" {
					t.Fatalf("unexpected native status %s for %s", row[2], row[1])
				}
				expected[row[1]] = want
			}
			if len(expected) != 20 {
				t.Fatalf("found %d native methods, want 20", len(expected))
			}
			diagnostic := diagnostics[version-50+1]
			var details []string
			if err := json.Unmarshal([]byte(diagnostic[3]), &details); err != nil {
				t.Fatal(err)
			}
			if diagnostic[0] != api || diagnostic[2] != "Pass" || len(details) == 0 || !strings.HasPrefix(details[0], `CAUSE|["LiveChatVisitor",`) {
				t.Fatalf("missing native LiveChatVisitor diagnostic for %s", api)
			}
			expected["VisitorDetails.probe"] = details[:1]
			wrappers["VisitorDetails"] = `@IsTest static void probe() {
				SObject visitor = Schema.getGlobalDescribe().get('livechatvisitor').newSObject(null, true);
				try {
					insert visitor;
				} catch (DmlException e) {
					System.debug('CAUSE|' + JSON.serialize(new List<Object>{'LiveChatVisitor', e.getTypeName(),
						String.valueOf(e.getDmlType(0)), e.getDmlFieldNames(0), e.getDmlMessage(0)}));
				}
			}`
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			writeClass := func(name, source string) {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", gapClassMeta(api))
			}
			writeClass("OracleNullOrder", helper)
			for class, methods := range wrappers {
				writeClass(class, "@IsTest private class "+class+"{\n"+methods+"}")
			}
			got := map[string][]string{}
			result := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(c, m string, lines []string) { got[c+"."+m] = slices.Clone(lines) }})
			if result.Summary().Passed != len(expected) {
				t.Fatalf("saved test results: %+v", result.Summary())
			}
			for entry, want := range expected {
				if !slices.Equal(got[entry], want) {
					t.Errorf("%s\n got %q\nwant %q", entry, got[entry], want)
				}
			}
		})
	}
}

func TestLookupMapOrderAfterThrowNative(t *testing.T) {
	checkCapturedApexObservations(t, "testdata/conformance/saved_lookup_inputs/map-order")
}
