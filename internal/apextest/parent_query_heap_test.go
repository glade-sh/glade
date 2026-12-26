package apextest

import (
	"maps"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The two orgs differ by 816 bytes at every reading. Compare growth while
// keeping the query result, then the change when the helper returns.
// NATIVE parent_query_heap testdata/conformance/parent_query_heap/org.tsv:2-937 istest 50.0,62.0,67.0,68.0
func TestParentQueryHeapNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/parent_query_heap"
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 936 {
		t.Fatalf("got %d native rows, want 936", len(rows))
	}
	source := readFixtureFile(t, filepath.Join(dir, "KnMeasure.cls"))
	files := heapVisitObjects(`<fields><fullName>Detail__c</fullName><label>Detail</label><type>Text</type><length>100</length></fields>`)
	gaps := readHeapGaps(t, dir)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		class, program := "KnMeasure", source
		if api == "50.0" {
			class = "KnPlain"
			program = strings.NewReplacer("KnMeasure", class, "insert as system", "insert", ", AccessLevel.SYSTEM_MODE", "").Replace(source)
		}
		var want map[string]string
		for _, run := range []string{"one", "two"} {
			native := map[string]string{}
			for _, r := range rows {
				if r["api"] == api && r["run"] == run {
					native[r["id"]] = r["outcome"]
				}
			}
			changes := parentHeapChanges(t, class, native)
			if want != nil && !maps.Equal(want, changes) {
				t.Fatalf("%s: native heap changes differ between runs", api)
			}
			want = changes
		}
		for way, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+way, func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				actual := map[string]string{}
				read := func(name, body, group, filter string) {
					index := flowRefsIndex(t, api, map[string]string{name: body}, files)
					result := Run(index, Options{SelectedClasses: []string{name}, Filter: filter, NoDiskCache: true, Parallelism: 1})
					for _, suite := range result.Suites {
						for _, test := range suite.Cases {
							key := group + "." + test.MethodName
							if test.Problem != nil {
								actual[key] = test.Problem.Message
							} else if test.Status == "pass" {
								actual[key] = ""
							} else {
								t.Fatalf("%s: %s", key, test.Status)
							}
						}
					}
				}
				read(class, program, class, "")
				read("KnHeap", heapOtherTestsFirst, "together", "")
				for _, method := range []string{"eParents", "fLabels"} {
					read("KnHeap", heapOtherTestsFirst, method, "KnHeap."+method)
				}
				got := parentHeapChanges(t, class, actual)
				for key, expected := range want {
					if got[key] == "" {
						t.Fatalf("missing %s", key)
					}
					checkHeapReading(t, key, api, got[key], expected, gaps[key])
				}
			})
		}
		for key := range want {
			delete(gaps[key], api)
			if len(gaps[key]) == 0 {
				delete(gaps, key)
			}
		}
	}
	if len(gaps) != 0 {
		t.Fatalf("unused gaps: %v", gaps)
	}
}

var parentHeapMarker = regexp.MustCompile(`H\|([0-9]+)(?:\|([0-9]+)\|([0-9]+))?$`)

// Each run has 108 query probes, a control, the six original methods
// together and the two parent methods alone.
func parentHeapChanges(t *testing.T, class string, messages map[string]string) map[string]string {
	t.Helper()
	for _, id := range []string{class + ".control", "together.aAsksFirst"} {
		if message, ok := messages[id]; !ok || message != "" {
			t.Fatalf("%s: expected a passing control, got %q (present %t)", id, message, ok)
		}
	}
	if len(messages) != 117 {
		t.Fatalf("got %d methods, want 117", len(messages))
	}
	changes := map[string]string{}
	single := map[string]int{}
	for id, message := range messages {
		if id == class+".control" || id == "together.aAsksFirst" {
			continue
		}
		match := parentHeapMarker.FindStringSubmatch(message)
		if match == nil {
			t.Fatalf("%s: expected heap readings, got %q", id, message)
		}
		first, _ := strconv.Atoi(match[1])
		if !strings.HasPrefix(id, class+".") {
			single[id] = first
			continue
		}
		if match[2] == "" {
			t.Fatalf("%s: missing query readings", id)
		}
		after, _ := strconv.Atoi(match[2])
		back, _ := strconv.Atoi(match[3])
		changes["query/"+id] = strconv.Itoa(after - first)
		changes["return/"+id] = strconv.Itoa(back - after)
	}
	if len(changes) != 2*108 {
		t.Fatalf("got %d query changes, want 216", len(changes))
	}
	for _, method := range []string{"eParents", "fLabels"} {
		alone, ok := single[method+"."+method]
		together, found := single["together."+method]
		if !ok || !found || alone != together {
			t.Fatalf("%s differs alone and together: %v", method, single)
		}
	}
	changes["difference/KnHeap.eParents"] = strconv.Itoa(single["together.eParents"] - single["together.fLabels"])
	return changes
}
