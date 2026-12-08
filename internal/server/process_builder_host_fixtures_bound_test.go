package server

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func writePBHostMinimalProject(t *testing.T, root string) {
	t.Helper()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/PBBound.cls"), "public class PBBound { public static String observe() { return 'ok'; } }")
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/PBBound.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
}

// Routes visit API versions in order. A finished version must not stay loaded
// while the next one runs, or every parallel scenario holds both.
func TestPBHostFixturesRetainOnlyTheCurrentKey(t *testing.T) {
	pbHostTempEnv(t)
	hosts := newPBHostFixtures(t)
	prepared := map[string]int{}
	for _, key := range []string{"62.0", "67.0"} {
		t.Run(key, func(t *testing.T) {
			srv := hosts.server(t, key, func(root string) {
				prepared[key]++
				writePBHostMinimalProject(t, root)
			}, nil)
			if srv == nil || srv.Org == nil {
				t.Fatal("fixture server has no org")
			}
			// A second route under the same key reuses the loaded fixture.
			if hosts.server(t, key, func(string) { prepared[key]++ }, nil) == nil {
				t.Fatal("fixture server is nil")
			}
		})
	}
	if prepared["62.0"] != 1 || prepared["67.0"] != 1 {
		t.Fatalf("each key must load once, got %v", prepared)
	}
	if len(hosts.byKey) != 1 || hosts.byKey["67.0"] == nil {
		keys := make([]string, 0, len(hosts.byKey))
		for key := range hosts.byKey {
			keys = append(keys, key)
		}
		t.Fatalf("fixtures retain keys %v; want only the current key 67.0", keys)
	}
}

// Parallel scenarios must not each hold a fixture set at once: the peak heap
// would then grow with the host's core count.
func TestPBHostFixturesBoundConcurrentScenarios(t *testing.T) {
	var live, peak atomic.Int32
	var mu sync.Mutex
	t.Run("group", func(t *testing.T) {
		for i := range pbHostFixtureSlots + 2 {
			t.Run("scenario"+string(rune('a'+i)), func(t *testing.T) {
				t.Parallel()
				newPBHostFixtures(t)
				n := live.Add(1)
				mu.Lock()
				peak.Store(max(peak.Load(), n))
				mu.Unlock()
				time.Sleep(50 * time.Millisecond)
				live.Add(-1)
			})
		}
	})
	if got := peak.Load(); got > pbHostFixtureSlots {
		t.Fatalf("%d fixture sets were live at once; want at most %d", got, pbHostFixtureSlots)
	}
}
