package apextest

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// NATIVE a query compile error shows the query as written, with the column of the printed query
// internal/apextest/testdata/conformance/soql_excerpt_columns/org.tsv anonymous 50.0-68.0
func TestSOQLExcerptColumnsNativeConformance(t *testing.T) {
	runSOQLExcerptFixture(t, "testdata/conformance/soql_excerpt_columns")
}

// NATIVE a refused semi-join in a child query is reported where it is written: before the later child queries, after the earlier ones
// internal/apextest/testdata/conformance/soql_child_join_order/org.tsv anonymous 50.0-68.0
func TestSOQLChildJoinOrderNativeConformance(t *testing.T) {
	runSOQLExcerptFixture(t, "testdata/conformance/soql_child_join_order")
}

func runSOQLExcerptFixture(t *testing.T, fixture string) {
	t.Helper()
	rows := func(name string) (out [][]string) {
		for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(fixture, name))), "\n")[1:] {
			row := strings.Split(line, "\t")
			last := len(row) - 1
			if err := json.Unmarshal([]byte(row[last]), &row[last]); err != nil {
				t.Fatal(err)
			}
			out = append(out, row)
		}
		return out
	}
	source := map[string]string{}
	for _, row := range rows("cases.tsv") {
		source[row[0]] = row[1]
	}
	indexes := map[string]typesys.Index{}
	for _, row := range rows("org.tsv") {
		if _, loaded := indexes[row[1]]; !loaded {
			indexes[row[1]] = loadTestIndex(t, emptyProjectAtAPI(t, row[1]))
		}
		index := indexes[row[1]]
		runConformanceSubtestParallel(t, row[0]+"/"+row[1], func(t *testing.T) {
			code := source[row[0]]
			if code == "" {
				t.Fatal("no source")
			}
			switch row[0] {
			case "aTokRet", "kCls", "kPub":
				// Glade compiles a class declared in anonymous Apex before the
				// rest of the source.
				for _, prepare := range []func() (PreparedAnonymousSource, error){
					func() (PreparedAnonymousSource, error) { return PrepareAnonymousSource(code, index, row[1]) },
					func() (PreparedAnonymousSource, error) { return PrepareToolingAnonymousSource(code, index) },
				} {
					prepared, err := prepare()
					prepared.Close()
					var declared *AnonymousDeclarationCompileError
					if !errors.As(err, &declared) || declared.Problem != row[2] {
						t.Fatalf("native = %s\n glade = %v", row[2], err)
					}
				}
				return
			}
			native, got := strings.ReplaceAll(row[2], `\t`, "\t"), accessModeOutcome(t, index, code, row[1])
			if row[0] == "aGroup" || row[0] == "aOffset" {
				// Glade reports these two when the query runs. The prefix of
				// an uncaught error is not part of the excerpt.
				bare := strings.NewReplacer("System.UnexpectedException: ", "", "System.QueryException: ", "", "QueryException: ", "")
				native, got = bare.Replace(native), bare.Replace(got)
			}
			if got != native {
				t.Fatalf("native = %s\n glade = %s", native, got)
			}
		})
	}
}
