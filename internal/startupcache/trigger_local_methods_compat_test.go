package startupcache_test

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestLegacyTriggerLocalMethodsCacheRebuild(t *testing.T) {
	// At 579acf3ab6 the invoked fixture compiled to a trigger with just the
	// helper name. Write persisted that trigger with a project-relative File
	// and an empty org. Verify the historical payload before testing recovery.
	data, err := os.ReadFile(filepath.Join("testdata", "trigger-local-methods-579acf3ab6.gob"))
	if err != nil {
		t.Fatal(err)
	}
	var old struct {
		Runtime struct {
			Triggers []struct {
				Name         string
				LocalMethods []string
			}
		}
	}
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&old); err != nil {
		t.Fatal(err)
	}
	triggers := old.Runtime.Triggers
	if len(triggers) != 1 || triggers[0].Name != "HelperBoundary" || len(triggers[0].LocalMethods) != 1 || triggers[0].LocalMethods[0] != "decorate" {
		t.Fatalf("unexpected historical trigger: %+v", triggers)
	}

	root := t.TempDir()
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	fixtures := filepath.Join("..", "apextest", "testdata", "conformance", "trigger_helper_declarations")
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixtures, "invoked"))); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, s)
	// The API 62.0 invoked row in org.tsv reports this DML outcome via an Apex assertion.
	want := map[string]any{"description": "helper", "hasId": true, "exceptionType": nil, "exceptionMessage": nil}
	for _, phase := range []string{"cold", "legacy", "rebuilt"} {
		if phase == "legacy" {
			startupcache.InstallTestCachePayload(t, root, data)
			if entry, err := startupcache.Read(root, startupcache.SubdirTest); err != nil || entry != nil {
				t.Fatalf("historical payload: entry present=%t, error=%v; want cache miss", entry != nil, err)
			}
		}
		apextest.InvalidateRuntimeCaches()
		run := apextest.Run(index, apextest.Options{SelectedClasses: []string{"TriggerHelperObservationTest"}, SelectedMethod: "observe", Parallelism: 1, PerfCounters: true})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("%s: expected one observation, got %+v", phase, run.Summary())
		}
		problem := run.Suites[0].Cases[0].Problem
		if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
			t.Fatalf("%s: missing observation: %+v", phase, problem)
		}
		_, payload, found := strings.Cut(problem.Message, "OBSERVED|invoked|")
		var got map[string]any
		if !found || json.Unmarshal([]byte(payload), &got) != nil || !maps.Equal(got, want) {
			t.Fatalf("%s: unexpected trigger result: %s", phase, problem.Message)
		}
		counters := apextest.SnapshotPerfCounters().Phases
		if phase == "legacy" && (counters.CacheDecodeNS == 0 || counters.CacheMisses != 1 || counters.DiskCacheHits != 0) {
			t.Fatalf("expected a decode attempt and rebuild: %+v", counters)
		}
		if phase == "rebuilt" && (counters.CacheMisses != 0 || counters.DiskCacheHits != 1) {
			t.Fatalf("expected the replacement cache to load: %+v", counters)
		}
	}
}
