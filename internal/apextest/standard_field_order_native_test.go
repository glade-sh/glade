package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestStandardFieldOrderNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/schema_collection_boundaries/standard-field-order"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 307 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	// These historical membership captures have no corresponding order row.
	presence, err := os.Open(filepath.Join(dir, "field-presence.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer presence.Close()
	reader = csv.NewReader(presence)
	reader.Comma = '\t'
	membership, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range membership[1:] {
		api, object, field := row[1], row[3], row[4]
		if (api == "55.0" && object == "ObjectPermissions" && field == "PermissionsViewAllFields") ||
			(api == "61.0" && object == "DynamicDataCapture" && field == "PausedFlowInterviewId") {
			if row[5] != "false" {
				t.Fatalf("unexpected native membership: %v", row)
			}
			rows = append(rows, []string{api, object, field, "absent", "absent"})
		}
	}
	if len(rows) != 309 {
		t.Fatalf("missing historical membership rows: %d", len(rows))
	}
	// API 61.0 field positions from g3fix_058_field_names/discovery/org.tsv.
	rows = append(rows,
		[]string{"61.0", "WorkOrder", "PostWorkSummary", "70:preworkbriefprompttemplate:-", "70:preworkbriefprompttemplate:-"},
		[]string{"61.0", "AssetAttribute", "AttributeName", "2:externalid:attributevalue", "2:externalid:attributevalue"},
	)
	source, err := os.ReadFile(filepath.Join(dir, "probe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	byVersion := map[string][][]string{}
	for _, row := range rows[1:] {
		byVersion[row[0]] = append(byVersion[row[0]], row)
	}
	for _, api := range slices.Sorted(maps.Keys(byVersion)) {
		t.Run(api, func(t *testing.T) {
			var cases strings.Builder
			if api == "61.0" {
				cases.WriteString("System.assertEquals('BundleMemberFieldName', Schema.getGlobalDescribe().get('ApptBundleAggrPolicy').getDescribe().fields.getMap().get('bundlememberfieldname').getDescribe().getName());\n")
			}
			for _, row := range byVersion[api] {
				fmt.Fprintf(&cases, "observations.put('%s.%s', observe('%s', '%s'));\n", row[1], row[2], row[1], row[2])
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			// Use the captured org shape even when the test temp directory
			// is under a checkout whose glade.yml enables extra features.
			writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: []\n")
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
			cls := filepath.Join(root, "force-app/main/default/classes/StandardFieldOrderProbe.cls")
			writeFile(t, cls, strings.Replace(string(source), "// Observations are inserted from the case table.", cases.String(), 1))
			writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			if !slices.Contains(index.OrgShapeFeatures, project.PlainDeveloperObjectShape) {
				t.Fatalf("expected plain Developer org shape, got %v", index.OrgShapeFeatures)
			}
			run := Run(index, Options{SelectedClasses: []string{"StandardFieldOrderProbe"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing field-order observation: %+v", run)
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, payload, captured := strings.Cut(message, "FIELD-ORDER|")
			var actual map[string]string
			if !captured || json.Unmarshal([]byte(payload), &actual) != nil {
				t.Fatalf("invalid field-order observation: %q", message)
			}
			for _, row := range byVersion[api] {
				name := row[1] + "." + row[2]
				if got, want := actual[name], row[3]+"/"+row[4]; got != want {
					t.Errorf("%s: Glade %q, native %q", name, got, want)
				}
			}
		})
	}
}
