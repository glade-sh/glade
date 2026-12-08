package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDeveloperPicklistDescribeEntriesNative(t *testing.T) {
	const fixture = "testdata/conformance/developer_picklist_describe"
	source, err := os.ReadFile(filepath.Join(fixture, "DeveloperPicklistTest.cls"))
	if err != nil {
		t.Fatal(err)
	}
	native, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{"DeveloperPicklistTest": string(source)}, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			run := Run(index, Options{SelectedClasses: []string{"DeveloperPicklistTest"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing picklist observation: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, payload, ok := strings.Cut(message, "OBS|")
			if !ok {
				t.Fatal(message)
			}
			var observed map[string][][]any
			if err := json.Unmarshal([]byte(payload), &observed); err != nil {
				t.Fatal(err)
			}
			checked := 0
			for _, line := range strings.Split(strings.TrimSpace(string(native)), "\n")[1:] {
				fields := strings.SplitN(line, "\t", 4)
				if len(fields) != 4 {
					t.Fatalf("invalid native row %q", line)
				}
				if api < fields[0] || api > fields[1] {
					continue
				}
				var want [][]any
				if err := json.Unmarshal([]byte(fields[3]), &want); err != nil {
					t.Fatal(err)
				}
				if got := observed[fields[2]]; !reflect.DeepEqual(got, want) {
					t.Errorf("%s entries\ngot %v\nwant %s", fields[2], got, fields[3])
				}
				checked++
			}
			if checked != 14 || len(observed) != checked {
				t.Fatalf("compared %d fields, observed %d", checked, len(observed))
			}
		})
	}
}
