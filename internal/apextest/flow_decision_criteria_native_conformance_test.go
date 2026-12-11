package apextest

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestFlowDecisionCriteriaNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/flow_decision_criteria_native"
	capture, err := os.ReadFile(filepath.Join(fixture, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(capture), "native_complete=true\n") {
		t.Fatal("incomplete native capture")
	}

	casesRaw, err := os.ReadFile(filepath.Join(fixture, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, row := range strings.Split(strings.TrimSpace(string(casesRaw)), "\n")[1:] {
		columns := strings.Split(row, "\t")
		if len(columns) != 6 || columns[0] == "" {
			t.Fatalf("invalid case row %q", row)
		}
		// Preserve the capture's original coverage labels. All rows are now exercised.
		mode := "compare"
		switch columns[0] {
		case "DeleteLookupTitleContains", "TitleWhitespaceFieldReadback":
			mode = "native-only"
		}
		if columns[5] != mode {
			t.Fatalf("case %s has capture mode %q, want %q", columns[0], columns[5], mode)
		}
		want[columns[0]] = columns[4]
	}

	nativeRaw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, row := range strings.Split(strings.TrimSpace(string(nativeRaw)), "\n")[1:] {
		columns := strings.SplitN(row, "\t", 4)
		if len(columns) != 4 || columns[1] != "istest" {
			t.Fatalf("invalid native row %q", row)
		}
		if want[columns[2]] != columns[3] {
			t.Fatalf("native row disagrees with case table: %q", row)
		}
		if native[columns[0]] == nil {
			native[columns[0]] = map[string]string{}
		}
		native[columns[0]][columns[2]] = columns[3]
	}
	if len(want) != 41 || len(native) != 19 {
		t.Fatalf("incomplete native matrix: %d cases, %d APIs", len(want), len(native))
	}
	for _, api := range conformanceAPIs50Through68() {
		if len(native[api]) != len(want) {
			t.Fatalf("expected %d native observations at API %s, got %d", len(want), api, len(native[api]))
		}
	}

	// All 19 cited native executions returned the same named-test outcome.
	rawOutcome, err := os.ReadFile(filepath.Join(fixture, "g3fix_native_outcome.json"))
	if err != nil {
		t.Fatal(err)
	}
	var oracle struct {
		Status        testreport.Status `json:"status"`
		Method        string            `json:"method"`
		ExceptionType string            `json:"exception_type"`
		Message       string            `json:"message"`
	}
	if err := json.Unmarshal(rawOutcome, &oracle); err != nil {
		t.Fatal(err)
	}
	versionRows, err := os.ReadFile(filepath.Join(fixture, "g3fix_native_versions.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(versionRows)), "\n")
	if len(rows) != 20 {
		t.Fatalf("expected one native assertion per API from 50.0 through 68.0, found %d", len(rows)-1)
	}
	for i, row := range rows[1:] {
		api := fmt.Sprintf("%d.0", 50+i)
		columns := strings.Split(row, "\t")
		if len(columns) != 4 || columns[0] != api || columns[1] == "" || columns[2] != want["DeleteLookupTitleContains"] {
			t.Fatalf("invalid native assertion row %q", row)
		}
		messageDigest := columns[3]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(fixture, "project")
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				text := string(body)
				if filepath.Ext(path) == ".xml" {
					text = strings.ReplaceAll(text, "<apiVersion>67.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
				} else if filepath.Base(path) == "sfdx-project.json" {
					text = strings.ReplaceAll(text, `"sourceApiVersion": "67.0"`, `"sourceApiVersion": "`+api+`"`)
				}
				name, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				// RUN-FACTS verifies materialized source at 62 and 67. Other
				// versions use the same checked-in API 67 source template.
				sourceAPI, source := api, text
				if api != "62.0" && api != "67.0" {
					sourceAPI, source = "67.0", string(body)
				}
				if !strings.Contains(string(capture), fmt.Sprintf("source_sha256:%s:%s=%x\n", sourceAPI, filepath.ToSlash(name), sha256.Sum256([]byte(source)))) {
					t.Fatalf("native source mismatch: %s", name)
				}
				writeFile(t, filepath.Join(root, name), text)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}

			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{"CedarDecisionCriteriaProbeTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected selection: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.MethodName != oracle.Method || result.Status != oracle.Status || result.Problem == nil || result.Problem.Type != oracle.ExceptionType {
				t.Fatalf("expected %s to %s with %s, got %+v (problem %+v)", oracle.Method, oracle.Status, oracle.ExceptionType, result, result.Problem)
			}
			if result.Problem.Message != oracle.Message {
				t.Errorf("Glade assertion %q differs from native %q", result.Problem.Message, oracle.Message)
			}
			_, payload, found := strings.Cut(result.Problem.Message, "OBSERVED|decisionCriteria|")
			var got map[string]string
			if !found || json.Unmarshal([]byte(payload), &got) != nil {
				t.Fatalf("invalid Glade observation: %s", result.Problem.Message)
			}
			if digest := fmt.Sprintf("%x", sha256.Sum256([]byte(result.Problem.Message))); digest != messageDigest {
				t.Errorf("assertion message SHA-256 = %s, native = %s", digest, messageDigest)
			}
			if len(got) != len(want) {
				t.Fatalf("observed %d fields, want %d", len(got), len(want))
			}
			for name, expected := range want {
				if got[name] != expected {
					t.Errorf("%s: native=%q; Glade=%q", name, expected, got[name])
				}
			}
		})
	}
}
