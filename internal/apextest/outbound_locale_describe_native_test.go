package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutboundLookupSystemModeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/nulls_order_existing_lookup"
	const object = "OutboundEngmtContentRsrc"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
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

	root := t.TempDir()
	fixture := filepath.Join(dir, "project")
	projectFile, err := os.ReadFile(filepath.Join(fixture, "sfdx-project.json"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), string(projectFile))
	const classes = "force-app/main/default/classes"
	for _, name := range []string{"NullExistingCore62", "NullProbe62_03", "NullExistingCore67", "NullProbe67_03"} {
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			path := filepath.Join(classes, name+suffix)
			content, err := os.ReadFile(filepath.Join(fixture, path))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, path), string(content))
		}
	}
	index := loadTestIndex(t, root)
	for _, major := range []string{"62", "67"} {
		api := major + ".0"
		t.Run(api, func(t *testing.T) {
			want := make(map[string]map[string]string)
			for _, row := range rows[1:] {
				if row[0] != api || row[1] != object {
					continue
				}
				var observation map[string]string
				if err := json.Unmarshal([]byte(row[3]), &observation); err != nil {
					t.Fatal(err)
				}
				want[row[2]] = observation
			}
			if len(want) != 2 {
				t.Fatalf("expected two native lookup rows, got %v", want)
			}
			run := Run(index, Options{SelectedClasses: []string{"NullProbe" + major + "_03"}, SelectedMethod: "m18", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing query observation: %+v", run)
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, capture, ok := strings.Cut(message, "CAPTURE|"+object+"|")
			if !ok {
				t.Fatalf("missing query result in %q", message)
			}
			var got map[string]map[string]string
			if err := json.Unmarshal([]byte(capture), &got); err != nil {
				t.Fatal(err)
			}
			if len(got) != len(want) {
				t.Fatalf("expected %v, got %v", want, got)
			}
			for field, observation := range want {
				if !maps.Equal(got[field], observation) {
					t.Errorf("%s: Glade %v, native %v", field, got[field], observation)
				}
			}
		})
	}
}

func TestOutboundLocaleDescribeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/nulls_order_outbound_resource/locale-describe"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 29 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "probe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(rows); i += 2 {
		api := rows[i][0]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			cls := filepath.Join(root, "force-app/main/default/classes/OutboundLocaleDescribeProbe.cls")
			writeFile(t, cls, string(source))
			writeFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"OutboundLocaleDescribeProbe"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing field observation: %+v", run)
			}
			want := "FIELD-MAP|" + rows[i][3] + "|" + rows[i+1][3]
			if message := run.Suites[0].Cases[0].Problem.Message; !strings.HasSuffix(message, want) {
				t.Fatalf("Glade %q, native %q", message, want)
			}
		})
	}
}
