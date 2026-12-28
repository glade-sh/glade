package apextest

import (
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The probes report through a failed assertion. Their controls must pass.
// NATIVE collection_views/org.tsv:2-553 istest 50,62,67,68
func TestCollectionViewsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/collection_views"
	rows := readRouteRows(t, dir)
	if len(rows) != 552 {
		t.Fatalf("got %d rows, want 552", len(rows))
	}
	checkViewMethods(t, dir, "ViewRead", rows, 69, nil, nil)
}

// NATIVE collection_views_more/org.tsv:2-1409 istest 50,62,67,68
func TestCollectionViewsMoreNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/collection_views_more"
	rows := readRouteRows(t, dir)
	if len(rows) != 1408 {
		t.Fatalf("got %d rows, want 1408", len(rows))
	}
	checkViewClasses(t, dir, rows, 4, 172)
}

// NATIVE collection_views_last/org.tsv:2-609 istest 50,62,67,68
func TestCollectionViewsLastNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/collection_views_last"
	rows := readRouteRows(t, dir)
	if len(rows) != 608 {
		t.Fatalf("got %d rows, want 608", len(rows))
	}
	checkViewClasses(t, dir, rows, 30, 46)
}

func checkViewClasses(t *testing.T, dir string, rows []routeRow, refusals, methods int) {
	t.Helper()
	// A constructor rejection does not establish which other element
	// conversions are invalid. Pin the compiler's exact answer.
	gaps := make(map[string]string)
	for _, gap := range readNativeTSV(t, dir+"/gaps.tsv") {
		for _, api := range strings.Fields(gap["api"]) {
			gaps[gap["id"]+"/"+api] = gap["glade"]
		}
	}
	var saved []routeRow
	runtimeGaps := make(map[string]string)
	refused := make(map[string]bool)
	seen := make(map[string]bool)
	for _, row := range rows {
		r := row.fields
		if r["compiled"] == "true" {
			saved = append(saved, row)
			key := r["id"] + "/" + r["api"]
			if gap, ok := gaps[key]; ok {
				runtimeGaps[key] = gap
			}
			continue
		}
		id, api, run := r["id"], r["api"], r["run"]
		key := id + "/" + api + "/" + run
		if seen[key] || r["compiled"] != "false" || r["class_api"] != api || r["route"] != "istest" || r["success"] != "false" || (run != "one" && run != "two") {
			t.Fatalf("unexpected row %d for %s", row.line, key)
		}
		seen[key], refused[id] = true, true
		t.Run(key, func(t *testing.T) {
			classes := readVersionOracleClasses(t, dir+"/classes", "NumberFlags", id)
			root := writeApexProject(t, api, classes)
			f := routeRowsFixture{t: t, root: root, api: api, index: loadTestIndex(t, root)}
			got := "got compiled"
			if errs := f.projectErrors(); len(errs) > 0 {
				got = id + ": " + routeRowsDiagnosticText(errs[0])
			}
			want := r["outcome"]
			if gap, listed := gaps[id+"/"+api]; listed {
				if got == want {
					t.Fatalf("org.tsv:%d matches, remove %s from gaps.tsv", row.line, key)
				}
				want = gap
			}
			if got != want {
				t.Errorf("org.tsv:%d\ngot  %q\nwant %q", row.line, got, want)
			}
		})
	}
	for key := range gaps {
		if _, runtime := runtimeGaps[key]; runtime {
			continue
		}
		if !seen[key+"/one"] || !seen[key+"/two"] {
			t.Errorf("gaps.tsv names missing deployment %s", key)
		}
	}
	if len(refused) != refusals || len(seen) != 8*refusals {
		t.Fatalf("got %d refusals in %d rows, want %d in %d", len(refused), len(seen), refusals, 8*refusals)
	}
	checkViewMethods(t, dir, "NumberFlags", saved, methods, refused, runtimeGaps)
}

func checkViewMethods(t *testing.T, dir, helper string, rows []routeRow, methods int, refused map[string]bool, gaps map[string]string) {
	t.Helper()
	names := []string{helper}
	for _, c := range readNativeTSV(t, dir+"/cases.tsv") {
		if !refused[c["id"]] {
			names = append(names, c["file"])
		}
	}
	classes := readVersionOracleClasses(t, dir+"/classes", names...)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		root := writeApexProject(t, api, classes)
		index := loadTestIndex(t, root)
		for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				defer vm.SetTypeContextVerification(bound)()
				results := make(map[string]testreport.Case)
				report := Run(index, Options{Parallelism: 1, NoDiskCache: true})
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						id := c.ClassName + "." + c.MethodName
						if _, ok := results[id]; ok {
							t.Fatalf("duplicate result for %s", id)
						}
						results[id] = c
					}
				}
				if len(results) != methods {
					t.Fatalf("ran %d methods, want %d, exclusions %v", len(results), methods, report.ExcludedClasses)
				}
				seen := make(map[string]bool)
				for _, row := range rows {
					r := row.fields
					if r["api"] != api {
						continue
					}
					id, run := r["id"], r["run"]
					key := run + "/" + id
					c, ok := results[id]
					if !ok || seen[key] || (run != "one" && run != "two") || r["route"] != "istest" || r["compiled"] != "true" || r["class_api"] != api {
						t.Fatalf("unexpected row %d for %s", row.line, key)
					}
					seen[key] = true
					t.Run(key, func(t *testing.T) {
						outcome := ""
						if c.Problem != nil {
							outcome = c.Problem.Type + ": " + c.Problem.Message
						}
						// The numbers of an internal error change; org.tsv leaves them out.
						outcome = viewsInternalError.ReplaceAllString(outcome, "Internal Salesforce Error: <id> ")
						matches := strings.EqualFold(string(c.Status), r["success"]) && outcome == r["outcome"]
						if gap, ok := gaps[id+"/"+api]; ok {
							if matches {
								t.Fatalf("org.tsv:%d matches, remove %s from gaps.tsv", row.line, key)
							}
							if got := string(c.Status) + " " + outcome; got != gap {
								t.Errorf("org.tsv:%d\ngot  %q\nwant %q", row.line, got, gap)
							}
						} else if !matches {
							t.Errorf("org.tsv:%d\ngot  %s %q\nwant %s %q", row.line, c.Status, outcome, r["success"], r["outcome"])
						}
					})
				}
				if len(seen) != 2*len(results) {
					t.Fatalf("compared %d rows for %d methods", len(seen), len(results))
				}
			})
		}
	}
}

var viewsInternalError = regexp.MustCompile(`^: Internal Salesforce Error: [0-9]+-[0-9]+ `)
