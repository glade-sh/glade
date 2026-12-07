package gladecli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/watch"
)

func TestSiteMetadataEditRerunsApexTests(t *testing.T) {
	for _, suffix := range []string{".site", ".site-meta.xml"} {
		t.Run(suffix, func(t *testing.T) {
			for _, route := range []string{"watch-poll", "watch-native", "changed-since"} {
				t.Run(route, func(t *testing.T) {
					root := t.TempDir()
					writeSite := writeSiteActivityProject(t, root, suffix)
					writeSite(false)
					writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/SiteActivityTest.cls"), `
@IsTest private class SiteActivityTest {
	@IsTest static void siteIsActive() {
		Site deployed = [SELECT IsActive FROM Site WHERE Name = 'SyntheticSite'];
		System.assertEquals(true, deployed.IsActive);
	}
}`)
					if route == "changed-since" {
						runGitCLI(t, root, "init", "--quiet")
						runGitCLI(t, root, "add", ".")
						runGitCLI(t, root, "-c", "user.name=Glade Test", "-c", "user.email=glade@example.test", "-c", "commit.gpgsign=false", "commit", "--quiet", "-m", "synthetic baseline")
						writeSite(true)
						code, out, stderr := runPerfCLI(t, context.Background(), "test", "--changed-since", "HEAD", "--project", root, "--json", "--no-progress", "--no-serve", "--no-cache", "--read-only")
						if code != 0 || !strings.Contains(string(out), `"passed": 1`) {
							t.Fatalf("changed-since exit=%d: %s %s", code, out, stderr)
						}
						return
					}

					ctx, cancel := context.WithCancel(context.Background())
					defer cancel()
					backend := watch.BackendPoll
					if route == "watch-native" {
						backend = watch.BackendNative
					}
					cfg := watch.Config{Root: root, Backend: backend, Debounce: 10 * time.Millisecond}
					before, err := prepareInitialLocalWatchReplacement(ctx, root, cfg, cfg.Backend, watch.CaptureScope)
					if err != nil {
						t.Fatal(err)
					}
					defer before.watcher.Close()
					writeSite(true)
					sitePath := filepath.Join(root, "force-app/main/default/sites/SyntheticSite"+suffix)
					changes := waitForWatchChanges(t, before.watcher, sitePath, watch.ChangeModified)
					update, err := tryUpdateWatchIndexState(root, before.cfg.Scope, before.index, before.graph, changes)
					if err != nil {
						t.Fatal(err)
					}
					if update.reusable {
						t.Fatal("a Site metadata change requires a full project reload")
					}
					after, err := prepareLocalWatchReplacement(ctx, root, before.cfg, cfg.Backend)
					if err != nil {
						t.Fatal(err)
					}
					defer after.watcher.Close()
					selection := watch.SelectAffectedTestsWithRefGraph(after.index, changes, after.graph)
					report := runSelectedTests(after.index, apextest.Options{NoDiskCache: true}, selection)
					if summary := report.Summary(); summary.Total != 1 || summary.Passed != 1 {
						t.Fatalf("watch-selected run = %+v, suites=%+v", summary, report.Suites)
					}
				})
			}
		})
	}
}
