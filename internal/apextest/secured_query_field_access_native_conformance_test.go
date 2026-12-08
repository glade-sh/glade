package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSecuredQueryFieldAccessNativeConformance(t *testing.T) {
	const base = "testdata/conformance"
	projects := map[string]string{
		"C11Q4R62C1":          "c11_q345/project/c11-q4-fresh-api62-restricted-admin-c1",
		"AdminProbe":          "admin_optional_field_api_matrix/project",
		"C11Q14R62C1":         "c11_q14_corrected/project/62.0",
		"DootSoqlQ4TestB1031": "soql_security_q4_c14/project",
	}
	// Only normalize the four environment-specific identity slots in these captures.
	id := regexp.MustCompile(`("(?:orgId":"00D|userId":"005|profileId":"00e|Id":"a[[:alnum:]]{2}))[[:alnum:]]{15}"`)
	rows := readNativeTSV(t, filepath.Join(base, "secured_query_field_access", "org.tsv"))
	if len(rows) != 147 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows {
		class, method, api := row["class"], row["method"], row["source_api"]
		name := class + "/" + method + "/" + api
		if seen[name] {
			t.Fatalf("duplicate native row %s", name)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(base, projects[class])
			err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				text := string(body)
				if rel == "sfdx-project.json" || strings.HasSuffix(rel, ".cls-meta.xml") {
					text = strings.NewReplacer("62.0", api, "67.0", api).Replace(text)
				}
				writeFile(t, filepath.Join(root, rel), text)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one selected test, got %+v", report.Summary())
			}
			got := report.Suites[0].Cases[0]
			if got.ClassName != class || got.MethodName != method || string(got.Status) != row["status"] || got.Problem == nil || got.Problem.Type != row["exception_type"] {
				t.Fatal("unexpected saved test outcome")
			}
			message := id.ReplaceAllStringFunc(got.Problem.Message, func(slot string) string {
				field, _, _ := strings.Cut(slot, ":")
				return field + `:"<id>"`
			})
			if message != row["message"] {
				t.Fatalf("assertion differs from native %s", row["source"])
			}
		})
	}
}
