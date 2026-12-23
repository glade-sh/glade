package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

// A newSObject(null, true) record carries read-only constructor defaults
// (FinanceTransaction.CreationMode, Order.TotalAmount). Saved Apex at source
// API 67.0 and 68.0 rejects their default-mode insert as an inaccessible
// field; top-level anonymous Apex and API 66.0 reach required-field checks.
//
// NATIVE loaded-insert internal/apextest/testdata/conformance/finance_transaction_loaded_insert/org.tsv:2-4 istest 66,67,68
// NATIVE loaded-boundary internal/apextest/testdata/conformance/finance_transaction_loaded_insert/org.tsv:5 istest 68
// NATIVE anonymous-helper internal/apextest/testdata/conformance/finance_transaction_loaded_insert/org.tsv:6 anonymous 68
// NATIVE loaded-edge internal/apextest/testdata/conformance/finance_transaction_loaded_matrix/org.tsv:2-4 istest 66,67,68
// NATIVE anonymous-insert internal/apextest/testdata/conformance/finance_transaction_loaded_matrix/org.tsv:5-7 anonymous 66,67,68
//
// FinanceTransaction is never deletable, and LegalEntityId is name pointing
// from API 53.0.
//
// NATIVE describe internal/apextest/testdata/conformance/finance_transaction_loaded_matrix/org.tsv:8-13 anonymous 50,52,53,62,67,68
// NATIVE describe internal/apextest/testdata/conformance/finance_transaction_loaded_matrix/org.tsv:14-17 istest 50,52,53,68
func TestFinanceTransactionLoadedDefaultNative(t *testing.T) {
	for _, fixture := range []struct {
		dir  string
		rows int
	}{
		{"testdata/conformance/finance_transaction_loaded_insert", 5},
		{"testdata/conformance/finance_transaction_loaded_matrix", 16},
	} {
		rows := readNativeTSV(t, filepath.Join(fixture.dir, "org.tsv"))
		if len(rows) != fixture.rows {
			t.Fatalf("%s: native rows = %d, want %d", fixture.dir, len(rows), fixture.rows)
		}
		cases := loadedDefaultNativeCases(t, fixture.dir)
		for _, row := range rows {
			t.Run(filepath.Base(fixture.dir)+"/"+row["id"]+"/"+row["api"], func(t *testing.T) {
				file := cases[row["id"]]
				if file == "" || row["compiled"] != "true" && row["compiled"] != "True" {
					t.Fatalf("unsupported native row: %v", row)
				}
				index := loadedDefaultNativeIndex(t, fixture.dir, row["api"])
				switch row["route"] {
				case "istest":
					want := loadedDefaultMethodOutcomes(t, row["outcome"])
					for method, native := range want {
						run := Run(index, Options{SelectedClasses: []string{file}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
						if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
							t.Fatalf("%s: expected one result: %+v", method, run.Summary())
						}
						got := "Pass"
						if problem := run.Suites[0].Cases[0].Problem; problem != nil {
							got = problem.Type + ": " + problem.Message
							if !strings.HasPrefix(got, "System.") {
								got = "System." + got
							}
							got = "Fail " + got
						}
						if got != native {
							t.Errorf("%s:\nGlade=%s\nnative=%s", method, got, native)
						}
					}
				case "anonymous":
					source, err := os.ReadFile(filepath.Join(fixture.dir, file))
					if err != nil {
						t.Fatal(err)
					}
					want := nativeOutcome(row["outcome"])
					if want == "ok" {
						want = ""
					}
					got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, row["api"], string(source)), "Assertion Failed:"))
					if got != want {
						t.Fatalf("Glade=%s\nnative=%s", got, want)
					}
				default:
					t.Fatalf("unknown route %q", row["route"])
				}
			})
		}
	}
}

func loadedDefaultNativeCases(t *testing.T, dir string) map[string]string {
	t.Helper()
	cases := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "cases.tsv")) {
		cases[row["id"]] = row["file"]
	}
	return cases
}

// loadedDefaultNativeIndex deploys the fixture's classes and trigger at api,
// substituting the capture's __API__ token, in the captured org shape.
func loadedDefaultNativeIndex(t *testing.T, dir, api string) typesys.Index {
	t.Helper()
	classes := map[string]string{}
	triggers := map[string]string{}
	for folder, into := range map[string]map[string]string{"classes": classes, "triggers": triggers} {
		entries, err := os.ReadDir(filepath.Join(dir, folder))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			body, err := os.ReadFile(filepath.Join(dir, folder, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			name := strings.TrimSuffix(strings.TrimSuffix(entry.Name(), ".cls"), ".trigger")
			into[name] = strings.ReplaceAll(string(body), "__API__", api)
		}
	}
	return nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{
		triggers:          triggers,
		scratchDefinition: `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`,
	})
}

var loadedDefaultMethodStart = regexp.MustCompile(`(?:^|; )(\w+)=(Pass|Fail )`)

// loadedDefaultMethodOutcomes splits a capture outcome such as
// "a=Pass; b=Fail System.X: msg" into method -> "Pass" or "Fail System.X: msg".
func loadedDefaultMethodOutcomes(t *testing.T, outcome string) map[string]string {
	t.Helper()
	outcome = nativeOutcome(outcome)
	matches := loadedDefaultMethodStart.FindAllStringSubmatchIndex(outcome, -1)
	if len(matches) == 0 {
		t.Fatalf("no method outcomes in %q", outcome)
	}
	result := map[string]string{}
	for i, match := range matches {
		end := len(outcome)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		method := outcome[match[2]:match[3]]
		result[method] = strings.TrimSpace(outcome[match[4]:end])
	}
	return result
}
