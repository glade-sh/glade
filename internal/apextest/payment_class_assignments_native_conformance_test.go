package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestPaymentClassAssignmentsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_payment_class_assignments"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 191 {
		t.Fatalf("expected 190 named class observations, got %d: %v", len(rows)-1, err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			classes := map[string]string{}
			citations := map[string]string{}
			native := map[string][]string{}
			var accepted []string
			for i, row := range rows[1:] {
				if row[1] != api {
					continue
				}
				id := row[0]
				name := fmt.Sprintf("G2PayCls%s%d", id, major)
				if row[2] != "istest" || native[name] != nil {
					t.Fatalf("invalid route or duplicate row: %v", row)
				}
				classes[name] = strings.ReplaceAll(read(id+".cls"), "CLASS", name)
				citations[name] = fmt.Sprintf("NATIVE %s-%s %s/org.tsv:%d %s %s", id, row[4], dir, i+2, row[2], api)
				native[name] = row
				if row[3] == "true" {
					accepted = append(accepted, name)
				}
			}
			if len(classes) != 10 {
				t.Fatalf("expected ten cases at source API %s, got %d", api, len(classes))
			}
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{
				scratchDefinition: `{"edition":"Developer","features":["OrderManagement","PaymentPlatform"]}`,
			})
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			messages := map[string][]string{}
			for _, d := range sema.Analyze(index).Diagnostics {
				if d.Severity == diagnostic.Error {
					class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
					message := d.NativeMessage
					if message == "" {
						message = d.Message
					}
					messages[class] = append(messages[class], message)
				}
			}
			results := map[string]testreport.Case{}
			if len(accepted) != 0 {
				run := Run(index, Options{SelectedClasses: accepted, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				for _, suite := range run.Suites {
					for _, result := range suite.Cases {
						if result.MethodName == "probe" {
							results[suite.Name] = result
						}
					}
				}
			}
			for name, row := range native {
				t.Run(row[0], func(t *testing.T) {
					t.Log(citations[name])
					switch row[4] {
					case "CompileError":
						if row[3] != "false" || row[5] == "" {
							t.Fatalf("invalid native compile error: %v", row)
						}
						want := strings.Split(row[5], " | ")
						slices.Sort(want)
						got := messages[name]
						slices.Sort(got)
						if !slices.Equal(got, want) {
							t.Errorf("Glade %q, native %q", got, want)
						}
					case "Pass":
						got := results[name]
						if row[3] != "true" || row[5] != "" || len(messages[name]) != 0 || got.Status != testreport.StatusPass {
							t.Errorf("native %v, Glade diagnostics %q, result %s %+v", row, messages[name], got.Status, got.Problem)
						}
					default:
						t.Fatalf("unexpected native outcome: %v", row)
					}
				})
			}
		})
	}
}
