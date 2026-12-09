package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestEmailRecipientInsertNativeConformance(t *testing.T) {
	apis := conformanceAPIs50Through68()
	// The API 68 capture retains only the named route.
	runSettingsJSONBoundaryRoutes(t, "email_recipient_insert_boundaries", "RuntimeMessageCases", "RuntimeMessageBoundaryProbe", apis, apis[:len(apis)-1])
}

func TestEmailRecipientMixedSourceNativeConformance(t *testing.T) {
	runSettingsJSONBoundaryNativeConformance(t, "email_recipient_mixed_boundaries", "RuntimeMessageCases", "RuntimeMessageBoundaryProbe")
}

func TestEmailRecipientInsertAPI68NativeConformance(t *testing.T) {
	// F5 bucket e91e5d87f5: the fresh API 68 named observation has the same
	// payload as the saved API 67 named row, including partial and mixed lists.
	const fixture = "testdata/conformance/email_recipient_insert_boundaries"
	root := t.TempDir()
	copyTree(t, filepath.Join(fixture, "project"), root, "68.0")
	for _, name := range []string{"RuntimeMessageCases", "RuntimeMessageBoundaryProbe"} {
		path := filepath.Join("force-app/main/default/classes", name+".cls-meta.xml")
		writeFile(t, filepath.Join(root, path), `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
	}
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
	var want map[string]any
	for _, row := range rows[1:] {
		if row[0] == "67.0" && row[1] == "isTest" {
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
		}
	}
	result := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"RuntimeMessageBoundaryProbe"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
	if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("missing runner observation: %+v", result.Summary())
	}
	message := result.Suites[0].Cases[0].Problem.Message
	_, payload, ok := strings.Cut(message, "OBS|")
	var got map[string]any
	if !ok || json.Unmarshal([]byte(payload), &got) != nil || len(want) == 0 {
		t.Fatalf("invalid observation: %s", message)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("API 68 EmailMessage outcome: native=%v; Glade=%v", want, got)
	}
}
