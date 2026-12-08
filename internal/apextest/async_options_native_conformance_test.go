package apextest

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestAsyncOptionsDuplicateSignatureChildNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/surf_async_options"
	classes := map[string]string{}
	for _, name := range []string{"AsSupport", "AsDedupTest"} {
		classes[name] = readTestFile(t, filepath.Join(fixture, "project", name+".cls"))
	}
	replays := make(map[string]int)
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		if row["case"] != "as03" || row["route"] != "istest" {
			continue
		}
		replays[row["api"]]++
		t.Run(row["api"], func(t *testing.T) {
			index := flowRefsIndex(t, row["api"], classes, nil)
			run := Run(index, Options{
				SelectedClasses: []string{"AsDedupTest"}, SelectedMethod: "observe",
				LimitMode: vm.LimitModeStrict, NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one as03 result: %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if result.Problem == nil {
				t.Fatal("expected the native observation from the assertion")
			}
			want, err := strconv.Unquote(row["outcome"])
			if err != nil {
				t.Fatal(err)
			}
			got := "Fail|" + result.Problem.Type + ": " + result.Problem.Message
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
	if len(replays) != 19 {
		t.Fatalf("expected 19 as03 native API versions, got %d", len(replays))
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		if replays[api] != 1 {
			t.Errorf("expected one as03 native row at API %s, got %d", api, replays[api])
		}
	}
}
