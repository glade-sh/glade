package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const standardDescribeAvailabilityFixture = "testdata/conformance/standard_describe_profiles/field-availability"

func TestStandardDescribeAvailabilityNativeConformance(t *testing.T) {
	type fieldProjection struct {
		Accessible, Createable, Updateable, Nillable, Permissionable bool
		Length, Precision, Scale                                     int
		Type                                                         string
	}
	raw, err := os.ReadFile(filepath.Join(standardDescribeAvailabilityFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	const firstAPI, lastAPI = 50, 68
	if len(rows) != lastAPI-firstAPI+2 || rows[0] != "id\tapi\troute\tchannel\tentry\tobservation_json" {
		t.Fatalf("expected one native projection for each API %d.0 through %d.0", firstAPI, lastAPI)
	}
	seen := make(map[string]bool)
	for _, line := range rows[1:] {
		row := strings.SplitN(line, "\t", 6)
		if len(row) != 6 || row[2] != "istest" || row[3] != "debug" {
			t.Fatalf("unexpected native row %q", line)
		}
		api, ok := strings.CutSuffix(row[1], ".0")
		major, err := strconv.Atoi(api)
		if !ok || err != nil || major < firstAPI || major > lastAPI || seen[row[1]] {
			t.Fatalf("unexpected native API %q", row[1])
		}
		seen[row[1]] = true
		class, method, _ := strings.Cut(row[4], ".")
		t.Run(row[1]+"/"+method, func(t *testing.T) {
			var want struct {
				FieldCounts map[string]int `json:"field_counts"`
				Fields      map[string]map[string]*fieldProjection
				Status      string
			}
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			if want.Status != "pass" {
				t.Fatalf("unexpected native status %q", want.Status)
			}
			result, debug := runStandardDescribeAvailabilityTest(t, row[1], class, method)
			if result.Status != testreport.StatusPass {
				t.Fatalf("native passed, Glade = %+v", result)
			}
			var got map[string]json.RawMessage
			for _, line := range debug {
				if payload, found := strings.CutPrefix(line, "CASE251_JSON:"); found {
					if err := json.Unmarshal([]byte(payload), &got); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
			if got == nil {
				t.Fatal("missing inventory debug observation")
			}
			for object, count := range want.FieldCounts {
				var fields map[string]*fieldProjection
				if err := json.Unmarshal(got[object], &fields); err != nil {
					t.Fatalf("%s inventory: %v", object, err)
				}
				if len(fields) != count {
					t.Errorf("%s inventory count = %d, native %d", object, len(fields), count)
				}
				for field, expected := range want.Fields[object] {
					actual := fields[field]
					if !reflect.DeepEqual(actual, expected) {
						t.Errorf("%s.%s = %+v, native %+v", object, field, actual, expected)
					}
				}
			}
		})
	}
}

func TestStandardDescribeAvailabilityBoundariesNativeConformance(t *testing.T) {
	file, err := os.Open(filepath.Join(standardDescribeAvailabilityFixture, "boundaries.tsv"))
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
	if len(rows) != 7 {
		t.Fatalf("native boundary projections = %d, want 6", len(rows)-1)
	}
	for _, row := range rows[1:] {
		var want []struct {
			Method, Message string
			ExceptionType   string `json:"exception_type"`
		}
		if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
			t.Fatal(err)
		}
		if len(want) != 1 || row[2] != "istest" {
			t.Fatalf("unexpected native boundary row %v", row)
		}
		class := "OracleDescribeIsolation"
		if row[0] == "account-tier-isolation" {
			class = "OracleAccountTierIsolation"
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			result, _ := runStandardDescribeAvailabilityTest(t, row[1], class, want[0].Method)
			if result.Problem == nil || result.Problem.Type != want[0].ExceptionType || result.Problem.Message != want[0].Message {
				t.Fatalf("Glade = %+v, native = %+v", result.Problem, want[0])
			}
		})
	}
}

func runStandardDescribeAvailabilityTest(t *testing.T, api, class, method string) (testreport.Case, []string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"Version Oracle","edition":"Developer"}`)
	source, err := os.ReadFile(filepath.Join(standardDescribeAvailabilityFixture, class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, string(source))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")

	var debug []string
	run := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one selected case, got %+v", run.Summary())
	}
	return run.Suites[0].Cases[0], debug
}
