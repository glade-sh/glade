package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const groupVisibleRowsFixture = "testdata/conformance/group_visible_rows"

// A fresh Developer scratch org holds one Group (Type Organization), and a
// SeeAllData=false test sees it. The historical lookup helper's fallback
// query, SELECT Id FROM Group ORDER BY Id LIMIT 2, therefore finds too few
// rows once the Group parent create fails at 67.0 and 68.0. That is the
// tooFewVisible trace in historical_lookup_debug/group-parent.tsv; the
// group-queue-target.tsv 67.0-68.0 band came from an org with more Groups.
//
// NATIVE fallback-query-too-few internal/apextest/testdata/conformance/group_visible_rows/org.tsv:2-4 istest 66,67,68
// NATIVE visible-group-count internal/apextest/testdata/conformance/group_visible_rows/org.tsv:5-7 istest 66,67,68
// NATIVE group-count-by-type internal/apextest/testdata/conformance/group_visible_rows/org.tsv:8 anonymous 68
func TestGroupVisibleRowsNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(groupVisibleRowsFixture, "org.tsv"))
	if len(rows) != 7 {
		t.Fatalf("native rows = %d, want 7", len(rows))
	}
	classes := readVersionOracleClasses(t, filepath.Join(groupVisibleRowsFixture, "classes"), "GqLimitTwo", "GqNone")
	anonymous, err := os.ReadFile(filepath.Join(groupVisibleRowsFixture, "GqAnonTypes.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, row["api"], classes, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: groupOwnerDefaultScratch})
			switch row["route"] {
			case "istest":
				if row["class_api"] != row["api"] {
					t.Fatalf("unsupported native row: %v", row)
				}
				run := Run(index, Options{SelectedClasses: []string{row["id"]}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one result: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				switch row["success"] {
				case "Passed":
					if problem != nil {
						t.Fatalf("native passed; Glade=%s: %s", problem.Type, problem.Message)
					}
				case "Failed":
					want := strings.TrimPrefix(row["outcome"], "probe=Fail ")
					if problem == nil {
						t.Fatalf("native=%s; Glade passed", want)
					}
					got := problem.Type + ": " + problem.Message
					if !strings.HasPrefix(got, "System.") {
						got = "System." + got
					}
					if got != want {
						t.Fatalf("Glade=%s\nnative=%s", got, want)
					}
				default:
					t.Fatalf("unsupported native istest row: %v", row)
				}
			case "anonymous":
				want := strings.ReplaceAll(row["outcome"], "&#124;", "|")
				got := strings.TrimPrefix(runAnonymousRouteProbe(t, index, row["api"], string(anonymous)), "Assertion Failed: ")
				if row["success"] != "True" || got != want {
					t.Fatalf("Glade=%q\nnative=%q", got, want)
				}
			default:
				t.Fatalf("unknown native route %q", row["route"])
			}
		})
	}
}
