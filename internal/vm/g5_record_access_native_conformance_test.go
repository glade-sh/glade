package vm_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestG5RecordAccessNativeConformance(t *testing.T) {
	const conformance = "testdata/conformance"
	file, err := os.Open(filepath.Join(conformance, "g5_record_access", "org.tsv"))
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
	type probe struct{ capture, api, class string }
	type observation struct{ key, value string }
	probes := map[probe]map[string][]observation{}
	var order []probe
	for _, row := range rows[1:] {
		id := probe{row[0], row[1], row[2]}
		if probes[id] == nil {
			probes[id] = map[string][]observation{}
			order = append(order, id)
		}
		probes[id][row[3]] = append(probes[id][row[3]], observation{row[4], row[5]})
	}
	if len(order) == 0 {
		t.Fatal("no G5 native observations")
	}
	for _, id := range order {
		t.Run(id.api+"/"+id.class, func(t *testing.T) {
			t.Cleanup(apextest.InvalidateRuntimeCaches)
			root := filepath.Join("..", "apextest", conformance, id.capture, "project")
			projectSource, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			projectSchema, err := schema.LoadProject(projectSource)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(projectSource, projectSchema)
			run := apextest.Run(index, apextest.Options{SelectedClasses: []string{id.class}, NoDiskCache: true, Parallelism: 1})
			missing := probes[id]
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					want := missing[result.MethodName]
					if len(want) == 0 {
						continue
					}
					delete(missing, result.MethodName)
					t.Run(result.MethodName, func(t *testing.T) {
						if result.Problem == nil {
							t.Fatalf("missing probe assertion: %+v", result)
						}
						message := result.Problem.Message
						start := strings.IndexByte(message, '{')
						var got map[string]json.RawMessage
						if start < 0 || json.Unmarshal([]byte(message[start:]), &got) != nil {
							t.Fatalf("missing probe payload: %s", message)
						}
						for _, row := range want {
							value := string(got[row.key])
							if value != row.value {
								t.Errorf("%s: native %s, Glade %s", row.key, row.value, value)
							}
						}
					})
				}
			}
			for method := range missing {
				t.Errorf("missing result for %s", method)
			}
		})
	}
}
