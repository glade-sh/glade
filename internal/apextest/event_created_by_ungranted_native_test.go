package apextest

import (
	"bufio"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// An @IsTest static query of ordinary custom fields that the running
// administrator holds no profile or permission set grant for. The project is
// the event_created_by fixture with its QAll permission set deployed but not
// assigned. Native rows (event_created_by_ungranted/org.tsv, one per API):
//
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:2 istest 50.0 (pass, 1 row)
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:16 istest 64.0 (pass, 1 row)
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:17 istest 65.0 (pass, 1 row)
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:18 istest 66.0 (pass, 1 row)
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:19 istest 67.0 (System.QueryException No such column)
//	NATIVE query-ungranted-custom-field event_created_by_ungranted/org.tsv:20 istest 68.0 (System.QueryException No such column)
//
// The field exists and carries the __c suffix. Through API 66 the query
// returns the row; from API 67 it fails with "No such column". The rule is the
// existing admin_field_grant_sources secure-default rule; this test pins it on
// a Lookup(User) field reached through a platform event subscriber trigger.
func TestEventCreatedByUngrantedQueryNative(t *testing.T) {
	const fixture = "testdata/conformance/event_created_by_ungranted"
	rows := readUngrantedQueryRows(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 19 {
		t.Fatalf("native rows=%d, want 19 (APIs 50.0 through 68.0)", len(rows))
	}
	for _, row := range rows {
		row := row
		t.Run(row.api, func(t *testing.T) {
			root := t.TempDir()
			copyUngrantedQueryProject(t, "testdata/conformance/event_created_by/project", root, row.api)
			index := loadTestIndex(t, root)
			report := RunContext(context.Background(), index, Options{NoDiskCache: true, Parallelism: 1})
			got := findUngrantedQueryCase(t, report, row.class, row.method)
			switch row.outcome {
			case "pass":
				if got.Status != testreport.StatusPass {
					t.Fatalf("api %s: native pass, glade %s %+v", row.api, got.Status, got.Problem)
				}
			case "fail":
				if got.Status != testreport.StatusFail || got.Problem == nil {
					t.Fatalf("api %s: native %s, glade %s %+v", row.api, row.exceptionType, got.Status, got.Problem)
				}
				message := got.Problem.ResultMessage()
				if got.Problem.Type != row.exceptionType || message != row.message {
					t.Fatalf("api %s: glade %s %q, want %s %q", row.api, got.Problem.Type, message, row.exceptionType, row.message)
				}
			default:
				t.Fatalf("unknown native outcome %q", row.outcome)
			}
		})
	}
}

type ungrantedQueryRow struct {
	api, class, method, outcome, exceptionType, message string
}

func readUngrantedQueryRows(t *testing.T, path string) []ungrantedQueryRow {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var rows []ungrantedQueryRow
	scanner := bufio.NewScanner(file)
	header := true
	for scanner.Scan() {
		if header {
			header = false
			continue
		}
		cols := strings.Split(scanner.Text(), "\t")
		if len(cols) != 7 {
			t.Fatalf("%s: %d columns in %q", path, len(cols), scanner.Text())
		}
		if cols[1] != "istest" {
			t.Fatalf("%s: route %q", path, cols[1])
		}
		className, method, ok := strings.Cut(cols[2], ".")
		if !ok {
			t.Fatalf("%s: case %q", path, cols[2])
		}
		rows = append(rows, ungrantedQueryRow{api: cols[0], class: className, method: method, outcome: cols[3], exceptionType: cols[4], message: cols[5]})
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// copyUngrantedQueryProject copies the fixture project with every metadata
// API version set to api, as the native grid deployed it. It writes no
// glade.yml, so the deployed QAll permission set stays unassigned.
func copyUngrantedQueryProject(t *testing.T, src, root, api string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		if strings.HasSuffix(rel, "-meta.xml") || rel == "sfdx-project.json" {
			text = strings.ReplaceAll(text, "62.0", api)
		}
		writeFile(t, filepath.Join(root, rel), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func findUngrantedQueryCase(t *testing.T, report testreport.Run, className, method string) testreport.Case {
	t.Helper()
	var ran []string
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if strings.EqualFold(c.ClassName, className) && strings.EqualFold(c.MethodName, method) ||
				strings.EqualFold(suite.Name, className) && strings.EqualFold(c.Name, method) {
				return c
			}
			ran = append(ran, suite.Name+"/"+c.Name+"/"+c.ClassName+"."+c.MethodName)
		}
	}
	t.Fatalf("case %s.%s not run; ran %v", className, method, ran)
	return testreport.Case{}
}
