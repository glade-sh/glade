package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const groupedOrderFixture = "testdata/conformance/aggregate_default_order"

// NATIVE industry internal/apextest/testdata/conformance/aggregate_default_order/org.tsv:2 istest 62.0
// NATIVE industry internal/apextest/testdata/conformance/aggregate_default_order/org.tsv:242 istest 67.0
func TestAggregateDefaultOrder(t *testing.T) {
	cases, err := readTSV(filepath.Join(groupedOrderFixture, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readTSV(filepath.Join(groupedOrderFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 532 || len(rows) != len(cases)+1 || !slices.Equal(rows[0], []string{"id", "api", "route", "observation"}) {
		t.Fatalf("incomplete capture: %d cases and %d native lines", len(cases), len(rows))
	}
	rows = rows[1:]
	native := make(map[string]string, len(rows))
	for i, row := range rows {
		c := cases[i]
		if len(row) != 4 || len(c) != 4 || c[0] != row[0] || c[3] != row[1] || c[1] != row[2] || row[2] != "istest" {
			t.Fatalf("case %d does not match org.tsv:%d", i+1, i+2)
		}
		parts := strings.Split(row[0], "_")
		if len(parts) < 4 || len(parts) > 5 || parts[3]+".0" != row[1] || (row[1] != "62.0" && row[1] != "67.0") {
			t.Fatalf("invalid case ID or API at org.tsv:%d", i+2)
		}
		source := "GroupedOrderTest.cls"
		if parts[0] == "negativeLimit" {
			source = "GroupedLimitTest.cls"
		}
		if c[2] != "project/force-app/main/default/classes/"+source {
			t.Fatalf("wrong source for %s: %q", c[0], c[2])
		}
		if _, duplicate := native[row[0]]; duplicate {
			t.Fatalf("duplicate case %q", row[0])
		}
		native[row[0]] = row[3]
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			got := replayGroupedOrder(t, api, true)
			var beforeGrant map[string]string
			if api == "62.0" {
				beforeGrant = replayGroupedOrder(t, api, false)
			}
			for i, row := range rows {
				if row[1] != api {
					continue
				}
				id, want := row[0], row[3]
				shape, suffix, _ := strings.Cut(id, "_")
				replay := got
				if strings.HasSuffix(id, "_partial") || strings.HasSuffix(id, "_pilot") {
					replay = beforeGrant
				}
				key := strings.Join(strings.Split(id, "_")[:4], "_")
				observed, ok := replay[key]
				cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", shape, groupedOrderFixture, i+2, row[2], api)
				if !ok {
					t.Fatalf("%s: missing replay of %s", cite, id)
				}
				if observed != want {
					t.Logf("%s (%s): Glade %q, Salesforce %q", cite, id, observed, want)
				}
				switch shape {
				case "industry", "date", "owner", "number", "year", "pairs", "having", "where", "rollup", "cube", "parent", "child":
					// Order is unresolved. Keep every group key, aggregate and grouping bit.
					assertGroupedOrderMembers(t, cite, observed, want)
				case "groupedDistinct":
					if api == "62.0" {
						if observed != want {
							t.Errorf("%s: got %q, want %q", cite, observed, want)
						}
					} else {
						assertGroupedOrderMembers(t, cite, observed, want)
					}
				case "limited":
					// Both engines return their own unbounded prefix, including counts.
					// The native prefix changes between source versions.
					assertGroupedOrderPrefix(t, cite, want, native["industry_"+suffix])
					fullKey := "industry_" + strings.TrimPrefix(key, "limited_")
					assertGroupedOrderPrefix(t, cite, observed, replay[fullKey])
				case "rejected":
					if api == "67.0" {
						// Each isolated test request failed before Salesforce returned an Apex
						// exception type. The Glade method must reach the same query and fail.
						if want != "HTTP 500: An internal server error has occurred" || observed == "" {
							t.Errorf("%s: got %q, native response %q", cite, observed, want)
						}
						break
					}
					fallthrough
				default:
					if observed != want {
						t.Errorf("%s: got %q, want %q", cite, observed, want)
					}
				}
			}
		})
	}
}

func assertGroupedOrderPrefix(t *testing.T, cite, limited, full string) {
	t.Helper()
	groups := strings.Split(full, ",")
	if len(groups) < 3 || limited != strings.Join(groups[:3], ",") {
		t.Errorf("%s: got %q for LIMIT 3 over %q", cite, limited, full)
	}
}

func assertGroupedOrderMembers(t *testing.T, cite, got, want string) {
	t.Helper()
	a, b := strings.Split(got, ","), strings.Split(want, ",")
	slices.Sort(a)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		t.Errorf("%s: got %v, want %v", cite, a, b)
	}
}

func replayGroupedOrder(t *testing.T, api string, grant bool) map[string]string {
	t.Helper()
	project := copyNativeBehaviorProject(t, filepath.Join(groupedOrderFixture, "project"), api)
	if grant {
		writeCapturedAssignments(t, project, "GroupOrderAccess")
	}
	got := map[string]string{}
	record := func(shape, method, repeat, value string) {
		id := strings.Join([]string{shape, method, repeat, strings.TrimSuffix(api, ".0")}, "_")
		if _, duplicate := got[id]; duplicate {
			t.Fatalf("duplicate replay %s", id)
		}
		got[id] = value
	}
	run := Run(loadTestIndex(t, project), Options{
		SelectedClasses: []string{"GroupedOrderTest", "GroupedLimitTest"}, Parallelism: 1, NoDiskCache: true,
		debugSink: func(_, method string, lines []string) {
			for _, line := range lines {
				_, payload, ok := strings.Cut(line, "GROUP|")
				if !ok {
					continue
				}
				cells := strings.SplitN(payload, "|", 3)
				if len(cells) != 3 {
					t.Fatalf("malformed observation %q", payload)
				}
				record(cells[0], method, cells[1], cells[2])
			}
		},
	})
	for _, suite := range run.Suites {
		for _, tc := range suite.Cases {
			if tc.Problem == nil {
				continue
			}
			p := tc.Problem
			if !strings.HasPrefix(tc.MethodName, "reject") || len(p.Stack) == 0 || p.Stack[0].Symbol != "GroupedOrderTest.queryUngroupableDescription" {
				t.Errorf("%s: failure did not originate at Database.query: %v", tc.MethodName, p)
				continue
			}
			direction := strings.TrimPrefix(tc.MethodName, "reject")
			repeat := direction[len(direction)-1:]
			method := strings.ToLower(strings.TrimSuffix(direction, repeat)) + "Order"
			record("rejected", method, repeat, p.Type+": "+p.Message)
		}
	}
	if len(got) != 126 {
		t.Fatalf("got %d replay observations, want 126", len(got))
	}
	return got
}
