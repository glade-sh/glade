package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG2PConfiguredLeadNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_configured_lead"
	const oracle = dir + "/org.tsv"
	rows := readReleaseGateTSV(t, oracle, "api,route,native")
	if len(rows) != 8 {
		t.Fatalf("expected eight Salesforce observations, got %d", len(rows))
	}
	read := func(name string) string {
		t.Helper()
		text, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			source := filepath.Join(root, "force-app/main/default")
			name := "G2PConfiguredLead" + strings.TrimSuffix(api, ".0")
			cls := filepath.Join(source, "classes", name+".cls")
			writeFile(t, cls, strings.ReplaceAll(read("probe.cls.in"), "CLASS_NAME", name))
			writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			fieldDir := filepath.Join(source, "objects/Lead/fields")
			addField := func(field string) {
				file := field + ".field-meta.xml"
				writeFile(t, filepath.Join(fieldDir, file), read(file))
			}
			addField("LastTransferDate")
			index := loadTestIndex(t, root)
			actual := make(map[string]string)
			metadataAccepted := func(field, help string) string {
				t.Helper()
				if index.HasErrors() {
					t.Fatalf("metadata diagnostics: %v", index.Diagnostics)
				}
				for _, obj := range index.Objects {
					if obj.Name != "Lead" {
						continue
					}
					for _, f := range obj.Fields {
						if f.Name == field && f.InlineHelpText == help {
							return "ok"
						}
					}
				}
				return "field metadata missing"
			}
			actual["metadata-deploy"] = metadataAccepted("LastTransferDate", "Gate field help")
			message := runIsTestRouteProbe(t, index, name, "observe")
			_, payload, start := strings.Cut(message, "G4TAIL:")
			payload, end := strings.CutSuffix(payload, ":END")
			results := strings.Split(payload, "|")
			if !start || !end || len(results) != 2 {
				t.Fatalf("incomplete saved-test payload: %q", message)
			}
			actual["istest-inline-Id"] = results[0]
			actual["istest-inline-LastTransferDate"] = results[1]
			addField("G2PMetadataControl__c")
			index = loadTestIndex(t, root)
			actual["metadata-deploy-control"] = metadataAccepted("G2PMetadataControl__c", "")
			for i, r := range rows {
				if r[0] != api {
					continue
				}
				got, ok := actual[r[1]]
				if !ok || got != r[2] {
					t.Errorf("NATIVE %s %s:%d %s %s: got %q", r[2], oracle, i+2, r[1], api, got)
				}
				delete(actual, r[1])
			}
			if len(actual) != 0 {
				t.Fatalf("missing native rows: %v", actual)
			}
		})
	}
}
