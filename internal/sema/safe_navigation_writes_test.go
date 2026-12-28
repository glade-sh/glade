package sema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE testdata/safe_navigation_writes/org.tsv:2-233 saved and anonymous 50, 62, 67, 68
func TestSafeNavigationWritesNativeConformance(t *testing.T) {
	const dir = "testdata/safe_navigation_writes/"
	raw, err := os.ReadFile(dir + "cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string][2]string
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(table)), "\n")[1:]
	if len(rows) != 232 || len(cases) != 58 {
		t.Fatalf("%d rows for %d cases", len(rows), len(cases))
	}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			file, source := cases[row[0]][0], cases[row[0]][1]
			if source == "" {
				t.Fatal("missing source")
			}
			var result Result
			want := row[4]
			switch row[2] {
			case "saved":
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{file: source}, row[1])
				want = strings.TrimPrefix(want, strings.TrimSuffix(file, ".cls")+": ")
			case "anonymous":
				// Execute Anonymous indexes its local class separately.
				decl, body, ok := strings.Cut(source, "\n")
				if !ok || !strings.HasPrefix(decl, "class H ") {
					t.Fatal("missing local class")
				}
				root := t.TempDir()
				path := filepath.Join(root, "H.cls")
				writeSemaFile(t, path, decl)
				index := WithAnonymousDeclarationContext(typesys.Build(project.Project{Root: root, SourceAPIVersion: row[1], ApexFiles: []string{path}}, schema.Schema{}))
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				result = AnalyzeAnonymous(index, strings.Repeat(" ", len(decl))+"\n"+body, row[1])
			default:
				t.Fatal(row[2])
			}
			if row[3] == "true" {
				if result.HasErrors() {
					t.Errorf("control failed: %+v", result.Diagnostics)
				}
				return
			}
			if !result.HasErrors() || len(result.Diagnostics) != 1 || result.Diagnostics[0].Message != want {
				t.Errorf("want %q, got %+v", want, result.Diagnostics)
			}
		})
	}
}

func TestSafeNavigationReadInsideWrite(t *testing.T) {
	const body = `Integer n; List<Integer> a; Account x;
   a[x?.NumberOfEmployees] = 2;
   a[0] += x?.NumberOfEmployees;
   a[x?.NumberOfEmployees]++;
   String s = 'x?.Name += 2'; // x?.Name++
   if (x?.Name == s) n++;
   Map<String, Integer> m = new Map<String, Integer>{x?.Name => n};
 `
	for _, api := range []string{"51.0", "64.0", "68.0"} {
		for _, r := range []Result{
			AnalyzeAnonymous(typesys.Index{}, body, api),
			analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Reader.cls": "@IsTest private class Reader { @IsTest static void read() {" + body + "} }"}, api),
		} {
			if r.HasErrors() {
				t.Errorf("%s: %+v", api, r.Diagnostics)
			}
		}
	}
}
