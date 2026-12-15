package apextest

import (
	"strconv"
	"strings"
	"testing"
)

func TestHeapCheckpointNativeGrowth(t *testing.T) {
	entries := []string{
		"HeapLimitCheckpointTest.blobFuture", "HeapLimitCheckpointTest.blobQueueable", "HeapLimitCheckpointTest.blobSync",
		"HeapLimitCheckpointTest.listFuture", "HeapLimitCheckpointTest.listQueueable", "HeapLimitCheckpointTest.listSync",
		"HeapLimitCheckpointTest.mapFuture", "HeapLimitCheckpointTest.mapQueueable", "HeapLimitCheckpointTest.mapSync",
		"HeapLimitThrowTest.blobFuture", "HeapLimitThrowTest.blobQueueable", "HeapLimitThrowTest.blobSync",
	}
	growth := func(t *testing.T, message string) (int, string) {
		t.Helper()
		parts := strings.Split(message, "|")
		names := []string{"start", "heap10", "heap20", "heap30", "heap40", "heap50", "last"}
		if len(parts) != 15 || parts[0] != "Assertion Failed: P" || parts[1] != "HEAP5" {
			t.Fatal("invalid heap checkpoint observation", message)
		}
		var start int
		for i, name := range names {
			s, ok := strings.CutPrefix(parts[6+i], name+"=")
			n, err := strconv.Atoi(s)
			if !ok || err != nil || strconv.Itoa(n) != s || n <= 0 {
				t.Fatal("invalid heap reading", parts[6+i])
			}
			if i == 0 {
				start = n
			}
			parts[6+i] = name + "=" + strconv.Itoa(n-start)
		}
		return start, strings.Join(parts, "|")
	}
	routeStarts := make(map[string]int)
	checkRepeatedSavedAssertions(t, "U0007", "heap_throw_point/project/force-app/main/default/classes", 50, 68, entries, func(t *testing.T, got string, native []string) {
		start, actual := growth(t, got)
		routeStarts[t.Name()] = start
		var starts []int
		for _, row := range native {
			initial, want := growth(t, row)
			starts = append(starts, initial)
			if actual != want {
				t.Fatalf("checkpoint growth or payload differs\nGlade: %s\nnative: %s", actual, want)
			}
		}
		checkNativeConstant(t, "starting heap", start, starts)
	})
	for major := 51; major <= 68; major++ {
		want := 0
		if major == 67 {
			want = 10
		}
		for _, entry := range entries {
			prev, prevRan := routeStarts[t.Name()+"/"+strconv.Itoa(major-1)+".0/"+entry]
			curr, currRan := routeStarts[t.Name()+"/"+strconv.Itoa(major)+".0/"+entry]
			if prevRan && currRan && curr-prev != want {
				t.Errorf("%s at %d.0: starting heap changed by %d bytes, native = %d", entry, major, curr-prev, want)
			}
		}
	}
	for name, future := range routeStarts {
		family, ok := strings.CutSuffix(name, "Future")
		if !ok {
			continue
		}
		if sync, ran := routeStarts[family+"Sync"]; ran && future-sync != 119 {
			t.Errorf("%s future - sync = %d bytes, native = 119", family, future-sync)
		}
		if queueable, ran := routeStarts[family+"Queueable"]; ran && queueable-future != 38 {
			t.Errorf("%s queueable - future = %d bytes, native = 38", family, queueable-future)
		}
	}
}
