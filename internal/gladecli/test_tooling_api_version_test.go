package gladecli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestToolingAPIRequestVersionRoutes(t *testing.T) {
	fixture := newDaemonEquivalenceFixture(t, daemonEquivalenceScenario{classes: map[string]string{
		"ToolingRequestTest": `@IsTest private class ToolingRequestTest {
            @IsTest static void context(){
                System.assertEquals('RUNTEST_SYNC', Request.getCurrent().getQuiddity().name());
                System.assert(JSON.serialize(new Account(Id='001000000000001')).contains('/services/data/v68.0/sobjects/Account/'));
            }
        }`,
	}})
	for _, mode := range []string{"--no-serve", "--daemon", "--connect"} {
		if mode == "--connect" {
			defer startDaemonEquivalenceServer(t, fixture.projectRoot)()
		}
		run := runNoCacheRoutingInvocation(t, fixture.projectRoot, 1, mode, "--filter", "ToolingRequestTest", "--tooling-api-version", "50.0", "--shard-count", "1", "--shard-index", "0", "--parallelism", "1")
		if run.ToolingAPIVersion != "50.0" || run.RuntimeRESTAPIVersion != "68.0" || run.Summary().Passed != 1 {
			t.Fatalf("%s: %+v", mode, run)
		}
		if mode == "--connect" {
			continue
		}
		var out, progress bytes.Buffer
		run, err := runTest(context.Background(), []string{"--project", fixture.projectRoot, mode, "--watch-once", "--tooling-api-version", "51.0", "--no-progress", "--parallelism", "1"}, &out, &progress)
		if err != nil || run.ToolingAPIVersion != "51.0" || run.RuntimeRESTAPIVersion != "68.0" || run.Summary().Passed != 1 {
			t.Fatalf("%s watch: %v, %+v", mode, err, run)
		}
	}
	for _, invalid := range []string{"49.0", "69.0", "50.1", "v"} {
		var out, errs bytes.Buffer
		rc := Run(context.Background(), []string{"test", "--project", fixture.projectRoot, "--tooling-api-version", invalid, "--json"}, &out, &errs)
		if rc == 0 || !strings.Contains(out.String(), "unsupported Tooling API version") {
			t.Fatalf("version %q: %d, %s", invalid, rc, &out)
		}
	}
}
