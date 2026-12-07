package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestIterableInstanceofOracleNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/iterable-instanceof-diagnostic"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 66 {
		t.Fatalf("rows=%d: %v", len(rows), err)
	}
	// Pin the native observations on both sides of the API 60 boundary.
	boundary := map[string]struct{ route, observation string }{
		"floor50-more-iterable-list/59.0": {"istest", `[{"exception_type":"System.AssertException","message":"Assertion Failed: ITER_OBS|instanceof=true","method":"probe","status":"fail"}]`},
		"floor50-more-iterable-list/60.0": {"test-deploy", `{"column":21,"line":10,"message":"Operation instanceof is always true since an instance of List<IterableList.SubClass> is always an instance of System.Iterable<IterableList.BaseClass>","success":false}`},
		"sweep-62c9d1d2931a4699/59.0":     {"metadata-deploy", `{"success":true}`},
		"sweep-62c9d1d2931a4699/60.0":     {"metadata-deploy", `{"errors":[{"message":"Operation instanceof is always true since an instance of List<SwpIterableList.SubClass> is always an instance of System.Iterable<SwpIterableList.BaseClass>"}],"success":false}`},
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("bad row: %q", row)
		}
		id, api, route := row[0], row[1], row[2]
		if route == "anonymous" {
			continue // Covered by the semantic anonymous-route conformance test.
		}
		key := id + "/" + api
		if seen[key] {
			t.Fatalf("duplicate %s", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			name := "SwpIterableList"
			if id == "floor50-more-iterable-list" {
				name = "IterableList"
			} else if strings.HasPrefix(id, "neighbor-") {
				name = "DiagProbe"
			} else if id != "sweep-62c9d1d2931a4699" {
				t.Fatal("unknown case")
			}
			sourcePath := filepath.Join(dir, name+".cls")
			if strings.HasPrefix(id, "neighbor-") {
				sourcePath = filepath.Join(dir, id, name+".cls")
			}
			src, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(classes, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api)), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(classes, name+".cls"), src, 0644); err != nil {
				t.Fatal(err)
			}
			raw := strings.ReplaceAll(row[3], `\"`, `"`)
			if want, ok := boundary[key]; ok && (route != want.route || raw != want.observation) {
				t.Fatalf("boundary %s: route=%q observation=%s, want route=%q observation=%s", key, route, raw, want.route, want.observation)
			}
			if route == "istest" {
				var expected []struct {
					ExceptionType           string `json:"exception_type"`
					Message, Method, Status string
				}
				if err := json.Unmarshal([]byte(raw), &expected); err != nil || len(expected) != 1 {
					t.Fatalf("native result: %v", err)
				}
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				s, err := schema.LoadProject(p)
				if err != nil {
					t.Fatal(err)
				}
				index := typesys.Build(p, s)
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				report := apextest.Run(index, apextest.Options{SelectedClasses: []string{name}, SelectedMethod: expected[0].Method, NoDiskCache: true, Parallelism: 1})
				var found bool
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil && c.Problem.Type == expected[0].ExceptionType && c.Problem.ResultMessage() == expected[0].Message && strings.EqualFold(string(c.Status), expected[0].Status) {
							found = true
						}
					}
				}
				if !found {
					t.Fatalf("native=%s run=%+v", raw, report)
				}
				return
			}
			if route != "test-deploy" && route != "metadata-deploy" {
				t.Fatalf("unknown route %q", route)
			}
			var expected struct {
				Success bool   `json:"success"`
				Line    int    `json:"line"`
				Column  int    `json:"column"`
				Message string `json:"message"`
				Errors  []struct {
					Message string `json:"message"`
					Line    int    `json:"line"`
					Column  int    `json:"column"`
				} `json:"errors"`
			}
			if err := json.Unmarshal([]byte(raw), &expected); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache"}, &stdout, &stderr)
			var report struct {
				Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatalf("check=%d error=%v stderr=%s stdout=%s", code, err, &stderr, &stdout)
			}
			if (code == 0) != expected.Success {
				t.Fatalf("native=%s exit=%d diagnostics=%+v", raw, code, report.Diagnostics)
			}
			if expected.Success {
				return
			}
			var actual []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					actual = append(actual, d)
				}
			}
			if len(expected.Errors) == 0 {
				if len(actual) != 1 || actual[0].Message != expected.Message || actual[0].Range == nil || actual[0].Range.Start.Line != expected.Line || actual[0].Range.Start.Column != expected.Column {
					t.Fatalf("native=%s diagnostics=%+v", raw, report.Diagnostics)
				}
			} else {
				if len(actual) != len(expected.Errors) {
					t.Fatalf("native=%s diagnostics=%+v", raw, report.Diagnostics)
				}
				for i, want := range expected.Errors {
					if actual[i].Message != want.Message || (route != "metadata-deploy" && (actual[i].Range == nil || actual[i].Range.Start.Line != want.Line || actual[i].Range.Start.Column != want.Column)) {
						t.Fatalf("native=%s diagnostics=%+v", raw, report.Diagnostics)
					}
				}
			}
		})
	}
	// Both native routes must retain the rows immediately around B=60.
	for _, id := range []string{"floor50-more-iterable-list", "sweep-62c9d1d2931a4699"} {
		for _, api := range []string{"59.0", "60.0"} {
			key := id + "/" + api
			if !seen[key] {
				t.Errorf("missing boundary row %s", key)
			}
		}
	}
}
