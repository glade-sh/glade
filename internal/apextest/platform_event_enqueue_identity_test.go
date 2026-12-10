package apextest

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Independent native runs at the same source API return fresh enqueue UUIDs.
// The assertion also carries the outcome of insertImmediate and direct DML.
func TestPlatformEventEnqueueIdentityAcrossRuns(t *testing.T) {
	const dir = "testdata/conformance/share_mdt_event_runas"
	rows := readNativeTSV(t, filepath.Join(dir, "enqueue-results.tsv"))
	if len(rows) != 21 {
		t.Fatalf("expected 19 API versions and two independent repeats, got %d rows", len(rows))
	}
	uuid := regexp.MustCompile(`(OPERATION_ENQUEUED:)([0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12});`)
	observations := make(map[string][]string)
	for _, row := range rows {
		api := row["api"]
		observations[api] = append(observations[api], row["observation"])
	}
	for _, api := range slices.Sorted(maps.Keys(observations)) {
		t.Run(api, func(t *testing.T) {
			wants := observations[api]
			// A single successful capture can check the acknowledgment shape of both runs.
			if len(wants) == 1 && strings.Contains(wants[0], "OPERATION_ENQUEUED:") {
				wants = append(wants, wants[0])
			}
			seen := make(map[string]bool)
			for _, want := range wants {
				project := loadShareMdtProject(t, dir, api)
				run := Run(project.index, Options{SelectedClasses: []string{"EvtProbeTest"}, SelectedMethod: "evt", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatal("missing evt assertion")
				}
				p := run.Suites[0].Cases[0].Problem
				got := p.Type + ": " + p.Message
				gotIDs, wantIDs := uuid.FindAllStringSubmatch(got, -1), uuid.FindAllStringSubmatch(want, -1)
				if len(gotIDs) != len(wantIDs) || len(wantIDs) != strings.Count(want, "OPERATION_ENQUEUED:") {
					t.Fatalf("enqueue UUID count %d, native %d", len(gotIDs), len(wantIDs))
				}
				for i, match := range gotIDs {
					id := match[2]
					if seen[id] {
						t.Fatalf("reused enqueue UUID for publication %d", i+1)
					}
					seen[id] = true
					got = strings.Replace(got, match[0], "OPERATION_ENQUEUED:"+wantIDs[i][2]+";", 1)
				}
				if got != want {
					t.Fatalf("evt returned %q, native %q", got, want)
				}
			}
		})
	}
}
