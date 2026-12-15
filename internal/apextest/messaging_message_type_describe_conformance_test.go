package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMessagingMessageTypeApexNativeConformance(t *testing.T) {
	file, err := os.Open("../storage/testdata/messaging_message_type/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*6 {
		t.Fatalf("MessageType native rows: %d, %v", len(rows), err)
	}
	for _, row := range rows[1:] {
		api, route, object := row[0], row[1], row[2]
		if route == "rest-describe" {
			continue
		}
		t.Run(api+"/"+route+"/"+object, func(t *testing.T) {
			var want []string
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want) != 25 {
				t.Fatalf("MessageType native values: %d, %v", len(want), err)
			}
			source := fmt.Sprintf(`
List<String> values = new List<String>();
for (Schema.PicklistEntry entry : %s.MessageType.getDescribe().getPicklistValues()) {
    values.add(entry.getValue());
}
System.assertEquals('%s', String.join(values, ','));
`, object, strings.Join(want, ","))
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			switch route {
			case "anonymous":
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
				index := loadTestIndex(t, root)
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
				if _, err := runAnonymousObservation(t, runner, index, source, api); err != nil {
					t.Fatal(err)
				}
			case "istest":
				path := filepath.Join(root, "force-app/main/default/classes/MessageTypeProbe.cls")
				writeFile(t, path, "@IsTest private class MessageTypeProbe { @IsTest static void probe() {"+source+"} }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MessageTypeProbe"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("saved MessageType probe: %+v, suites: %+v", summary, run.Suites)
				}
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}
