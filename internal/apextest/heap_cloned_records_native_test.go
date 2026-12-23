package apextest

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A cloned record holds its own copy of each text, so a text counts again in
// every clone, deepClone copy and queried or inserted record. Two records that
// took one String variable share its text. A bare list clone copies no record.
//
// Each method of the captured class reports one Limits.getHeapSize() reading.
// Where a transaction starts depends on the org, so the growth over a0, which
// allocates nothing, is compared.
//
// NATIVE heap_cloned_records testdata/conformance/heap_cloned_records/org.tsv:2-4 isTest 50.0,62.0,68.0
func TestHeapOfClonedRecordsNativeConformance(t *testing.T) {
	const dir, class = "testdata/conformance/heap_cloned_records", "RvHeapClone"
	source := readFixtureFile(t, filepath.Join(dir, class+".cls"))
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 3 {
		t.Fatalf("org.tsv has %d rows, want 3", len(rows))
	}
	for _, row := range rows {
		t.Run(row["api"], func(t *testing.T) {
			native := map[string]string{}
			for _, outcome := range strings.Split(row["outcome"], "; ") {
				method, message, _ := strings.Cut(outcome, "=Fail ")
				native[method] = message
			}
			if len(native) != 18 {
				t.Fatalf("captured %d methods, want 18", len(native))
			}
			index := flowRefsIndex(t, row["api"], map[string]string{class: source}, nil)
			got := map[string]string{}
			for _, s := range Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range s.Cases {
					if c.Problem != nil {
						got[c.MethodName] = c.Problem.Message
					}
				}
			}
			reading := func(source, message string) int {
				m := heapReading.FindStringSubmatch(message)
				if m == nil {
					t.Fatalf("no %s reading in %q", source, message)
				}
				n, err := strconv.Atoi(m[1])
				if err != nil {
					t.Fatal(err)
				}
				return n
			}
			nativeStart, gotStart := reading("native", native["a0"]), reading("Glade", got["a0"])
			for method, message := range native {
				want := reading("native", message) - nativeStart
				if grown := reading("Glade", got[method]) - gotStart; grown != want {
					t.Errorf("%s holds %d bytes over a0, native %d", method, grown, want)
				}
			}
		})
	}
}
