package apextest

import (
	"fmt"
	"html"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const standardCatalogAdditionsFixture = "testdata/conformance/standard_catalog_additions"

var (
	catalogMethodStart = regexp.MustCompile(`(?:^|; )(\w+)=Fail [\w.]+: Assertion Failed: `)
	catalogSetOrdinal  = regexp.MustCompile(`^\d+\|`)
)

// catalogAdditionLines splits one method's message into comparable lines. The
// position of a set follows the org's record IDs, so it is dropped.
func catalogAdditionLines(message string) []string {
	message = strings.TrimPrefix(message, "Assertion Failed: ")
	kind, rest, _ := strings.Cut(strings.ReplaceAll(message, "\n", `\n`), "|")
	lines := strings.Split(rest, `\n`)
	for i := range lines {
		if kind == "SETS" {
			lines[i] = catalogSetOrdinal.ReplaceAllString(lines[i], "")
		}
		lines[i] = kind + "|" + lines[i]
	}
	return lines
}

// NATIVE standard_catalog_additions/org.tsv: the standard permission sets an
// org lists today, the rows of the sets Salesforce added after the original
// inventory, and TimeSheetEntry with Category (API 61.0) and ReferenceRecordId
// (API 66.0). gaps.tsv lists the lines Glade does not give; a listed line that
// starts to match fails the test.
func TestStandardCatalogAdditionsMatchNative(t *testing.T) {
	compareCatalogAdditions(t, "org.tsv", "source/L2Drift.cls", `{"edition":"Developer"}`)
}

// sets.tsv holds the rows and true checkboxes of single sets.
func TestStandardCatalogAdditionSetsMatchNative(t *testing.T) {
	compareCatalogAdditions(t, "sets.tsv", "source/L2DriftSets.cls.txt", `{"edition":"Developer"}`)
}

// picklists.tsv holds every entry of the Category picklist.
func TestStandardCatalogAdditionPicklistsMatchNative(t *testing.T) {
	compareCatalogAdditions(t, "picklists.tsv", "source/L2DriftPicklists.cls.txt", `{"edition":"Developer"}`)
}

// queries.tsv holds queries through TimeSheetEntry.ReferenceRecordId: subqueries
// from its parents, fields of the polymorphic parent, and populated rows.
func TestStandardCatalogAdditionQueriesMatchNative(t *testing.T) {
	compareCatalogAdditions(t, "queries.tsv", "source/L2DriftQueries.cls.txt", `{"edition":"Developer"}`)
}

// capacity.tsv holds queries through WorkCapacityLimit.ServiceTerritoryId, which
// saved tests read from API 55.0 although it is documented from 59.0. The
// relationship is available wherever the lookup is.
func TestCapturedLookupKeepsItsRelationship(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		compareCatalogAdditions(t, "capacity.tsv", "source/L2DriftCapacity.cls.txt", outboundStockCaptureScratchDef)
	})
}

func compareCatalogAdditions(t *testing.T, rows, class, definition string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(standardCatalogAdditionsFixture, rows))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(standardCatalogAdditionsFixture, class))
	if err != nil {
		t.Fatal(err)
	}
	gaps := map[string]bool{}
	if listed, err := os.ReadFile(filepath.Join(standardCatalogAdditionsFixture, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			method, rest, _ := strings.Cut(line, "\t")
			apis, native, _ := strings.Cut(rest, "\t")
			for _, api := range strings.Fields(apis) {
				gaps[api+"\t"+method+"\t"+native] = true
			}
		}
	}
	native := map[string]map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		outcome := html.UnescapeString(cells[5])
		starts := catalogMethodStart.FindAllStringSubmatchIndex(outcome, -1)
		methods := map[string][]string{}
		for i, at := range starts {
			end := len(outcome)
			if i+1 < len(starts) {
				end = starts[i+1][0]
			}
			methods[outcome[at[2]:at[3]]] = catalogAdditionLines(outcome[at[1]:end])
		}
		native[cells[1]] = methods
	}
	if len(native) != 19 {
		t.Fatalf("native rows for %d APIs, want 50.0 through 68.0", len(native))
	}
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			class := filepath.Join(root, "force-app/main/default/classes/L2Drift.cls")
			writeFile(t, class, string(source))
			writeFile(t, class+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
			seen := 0
			// The listing methods window one query by position, which follows the
			// org's record IDs; the windows are compared as one listing.
			wantSets, gotSets := map[string]bool{}, map[string]bool{}
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					want, ok := native[api][result.MethodName]
					if !ok || result.Problem == nil {
						t.Errorf("%s %s: native row %t, problem %v", api, result.MethodName, ok, result.Problem)
						continue
					}
					seen++
					if strings.HasPrefix(want[0], "SETS|") {
						for _, line := range want[1:] {
							wantSets[line] = true
						}
						observed := catalogAdditionLines(result.Problem.Message)
						for _, line := range observed[1:] {
							gotSets[line] = true
						}
						if observed[0] != want[0] {
							t.Errorf("%s %s: %s, native %s", api, result.MethodName, observed[0], want[0])
						}
						continue
					}
					got := map[string]bool{}
					for _, line := range catalogAdditionLines(result.Problem.Message) {
						got[line] = true
					}
					wanted := map[string]bool{}
					for _, line := range want {
						wanted[line] = true
					}
					for line := range wanted {
						listed := gaps[api+"\t"+result.MethodName+"\t"+line]
						if got[line] == listed {
							t.Errorf("GAP\t%s\t%s\t%s\tglade has it %t, listed as a gap %t", result.MethodName, api, line, got[line], listed)
						}
						delete(got, line)
					}
					for line := range got {
						if !gaps[api+"\t"+result.MethodName+"\textra "+line] {
							t.Errorf("GAP\t%s\t%s\textra %s", result.MethodName, api, line)
						}
					}
				}
			}
			if !maps.Equal(gotSets, wantSets) {
				t.Errorf("%s: permission sets = %v, native %v", api, gotSets, wantSets)
			}
			if seen != len(native[api]) {
				t.Errorf("%s: compared %d methods, native has %d", api, seen, len(native[api]))
			}
		})
	}
}
