package apextest

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestStoredFeedBatchNative(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			replayConnectAPIRead(t, "testdata/conformance/feed_element_batch", "feed.apex", 12)
		})
	}
}

func TestFeedFavoriteRegistrationNative(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			replayConnectAPIRead(t, "testdata/conformance/feed_favorite_registration", "favorite.apex", 8)
		})
	}
}
func replayConnectAPIRead(t *testing.T, dir, script string, expectedRows int) {
	raw, err := os.ReadFile(dir + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(dir + "/" + script)
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")[1:]
	if len(rows) != expectedRows {
		t.Fatalf("got %d rows", len(rows))
	}
	for _, row := range rows {
		f := strings.Split(row, "\t")
		if len(f) != 9 || !strings.EqualFold(f[3], "True") {
			t.Fatalf("invalid feed observation %q", row)
		}
		api := f[1]
		t.Run(api+"/"+f[0], func(t *testing.T) {
			p := newSalesforceSurfaceProject(t, fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			if f[2] == "anonymous" {
				index := loadTestIndex(t, p.root)
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				prog, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.execute(prog, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
				if err == nil || !strings.HasSuffix(err.Error(), strings.TrimPrefix(f[5], "System.AssertException: ")) {
					t.Fatalf("got %v, want %s", err, f[5])
				}
				return
			}
			p.writeClass("FeedRead", fmt.Sprintf("@IsTest(SeeAllData=%t) private class FeedRead { @IsTest static void observe(){\n%s\n} }", f[0] == "visible", body))
			run := p.run()
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing named observation: %v", firstRunProblem(run))
			}
			problem := run.Suites[0].Cases[0].Problem
			if got := "observe=Fail " + problem.Type + ": " + problem.Message; got != f[5] {
				t.Errorf("got %s, want %s", got, f[5])
			}
		})
	}
}
