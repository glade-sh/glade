package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// A runAs block keeps the object and field describes it has made, whoever
// changes a grant and at whatever depth. A block that starts after the change
// reads the new grants, and the outer block gets its own describes back.
// gaps.tsv lists the rows that Glade does not follow yet.
//
// NATIVE runas_describe_frames internal/apextest/testdata/conformance/runas_describe_frames/org.tsv:2-92 istest 50.0,52.0,56.0,57.0,62.0,67.0,68.0
func TestRunAsDescribeFramesMatchNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "runas_describe_frames")
	rows := readRouteRows(t, dir)
	if len(rows) != 91 {
		t.Fatalf("%d native rows, want 91", len(rows))
	}
	gaps := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "gaps.tsv")) {
		for _, api := range strings.Fields(row["apis"]) {
			gaps[row["id"]+"/"+api] = row["glade"]
		}
	}
	for _, api := range []string{"50.0", "52.0", "56.0", "57.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api)
			observed := map[string]string{}
			for _, suite := range Run(f.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, result := range suite.Cases {
					if result.Problem != nil {
						observed[result.ClassName] = result.Problem.Message
					}
				}
			}
			for _, row := range rows {
				if row.fields["api"] != api {
					continue
				}
				id := row.fields["id"]
				_, want, _ := strings.Cut(row.fields["outcome"], "RD|")
				native := want
				if gap, ok := gaps[id+"/"+api]; ok {
					want = gap
				}
				message := observed["RdFr"+strings.ToUpper(id[:1])+id[1:]+"Test"]
				if _, got, _ := strings.Cut(message, "RD|"); want == "" || got != want {
					t.Errorf("%s %s\nGlade  %q\nwant   %q\nnative %q", row.cite("runas_describe_frames", dir), id, message, want, native)
				}
			}
		})
	}
}
