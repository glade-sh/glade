package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// standard_webstore_preserve_null/org.tsv records the unset, false and null
// insert/update probes and compile rejections at APIs 50.0 through 68.0.
func TestWebStorePreserveNullNativeRoutes(t *testing.T) {
	const body = `
 Map<String,Boolean> inserted = new Map<String,Boolean>{%s};
 Map<String,Boolean> updated = new Map<String,Boolean>{%s};
 for (String mode : new List<String>{'unset','false','null'}) {
   WebStore s = new WebStore(Name='Null route '+mode);
   if (mode == 'false') s.put('OptionsPreserveGuestCartEnabled', false);
   if (mode == 'null') s.put('OptionsPreserveGuestCartEnabled', null);
   insert s;
   WebStore stored = [SELECT OptionsPreserveGuestCartEnabled FROM WebStore WHERE Id=:s.Id];
   System.assertEquals(inserted.get(mode), stored.OptionsPreserveGuestCartEnabled, mode+' insert');
   s.put('OptionsPreserveGuestCartEnabled', false);
   update s;
   stored = [SELECT OptionsPreserveGuestCartEnabled FROM WebStore WHERE Id=:s.Id];
   System.assertEquals(updated.get(mode), stored.OptionsPreserveGuestCartEnabled, mode+' update');
 }`
	definition, err := os.ReadFile("testdata/conformance/standard_webstore_options/definition.json")
	if err != nil {
		t.Fatal(err)
	}
	table, err := os.ReadFile("testdata/conformance/standard_webstore_preserve_null/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(table)), "\n")
	if lines[0] != "api\troute\tcase\toutcome\tobservation" {
		t.Fatal("invalid native WebStore matrix")
	}
	if len(lines) != 1+3*(68-50+1) {
		t.Fatalf("got %d native rows", len(lines)-1)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			var inserted, updated []string
			seen := map[string]bool{}
			var compileProblems []string
			for _, line := range lines[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 5 {
					t.Fatalf("invalid native row: %s", line)
				}
				if row[0] != api {
					continue
				}
				mode := row[2]
				if row[1] != "anonymous" || seen[mode] || (mode != "unset" && mode != "false" && mode != "null") {
					t.Fatalf("invalid native row: %s", line)
				}
				seen[mode] = true
				if row[3] == "rejected" {
					compileProblems = append(compileProblems, row[4])
					continue
				}
				ins, rest, ok := strings.Cut(row[4], ",")
				ins = strings.TrimPrefix(ins, "insert=")
				upd := strings.TrimPrefix(rest, "update=")
				if row[3] != "observed" || !ok || (ins != "true" && ins != "false") || (upd != "true" && upd != "false") {
					t.Fatalf("invalid native row: %s", line)
				}
				inserted = append(inserted, "'"+mode+"'=>"+ins)
				updated = append(updated, "'"+mode+"'=>"+upd)
			}
			if len(seen) != 3 {
				t.Fatal("incomplete native WebStore matrix")
			}
			if len(compileProblems) != 0 {
				if len(compileProblems) != len(seen) {
					t.Fatal("anonymous compilation must cover the same three cases")
				}
				probe, err := os.ReadFile("testdata/conformance/standard_webstore_preserve_null/probe.apex")
				if err != nil {
					t.Fatal(err)
				}
				source := "Savepoint captureStart = Database.setSavepoint();\n" + string(probe) + "\nDatabase.rollback(captureStart);"
				analysis := sema.AnalyzeAnonymous(loadTestIndex(t, root), source, api)
				for _, problem := range compileProblems {
					if !webStoreCompileMatches(analysis.Diagnostics, "", "rejected", problem) {
						t.Errorf("native anonymous=%q, Glade diagnostics: %v", problem, analysis.Diagnostics)
					}
				}
				return
			}
			runStandardFieldEvidenceRoutes(t, root, api, fmt.Sprintf(body, strings.Join(inserted, ","), strings.Join(updated, ",")))
		})
	}
}
