package testdaemon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

// The default-cache benchmarks run the request shapes of
// request_benchmark_test.go with the semantic and startup caches enabled, as
// a daemon request without --no-cache does.

// writeDefaultCacheBenchmarkProject writes the benchmark project with valid
// Apex string literals and returns the service sources by path.
func writeDefaultCacheBenchmarkProject(b *testing.B) (root string, sources map[string][]byte) {
	b.Helper()
	root, _ = writeDaemonBenchmarkProject(b, 100)
	sources = make(map[string][]byte, 100)
	for i := range 100 {
		path := filepath.Join(root, "force-app/main/default/classes", fmt.Sprintf("BenchService%03d.cls", i))
		content, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		content = []byte(strings.ReplaceAll(string(content), `"`, `'`))
		if err := os.WriteFile(path, content, 0o644); err != nil {
			b.Fatal(err)
		}
		sources[path] = content
	}
	return root, sources
}

func runDefaultCacheBenchmarkRequest(b *testing.B, d *Daemon, request RunRequestV1) {
	b.Helper()
	run, _, _, err := d.RunRequestV1(context.Background(), request, nil, nil)
	if err != nil {
		b.Fatal(err)
	}
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
		b.Fatalf("unexpected run summary: %#v: %s", summary, runProblems(run))
	}
}

func BenchmarkDaemonDefaultCacheWarmRequestAfterSave(b *testing.B) {
	b.Cleanup(apextest.EnableDiskCacheForTesting())
	b.Cleanup(apextest.InvalidateRuntimeCaches)
	root, sources := writeDefaultCacheBenchmarkProject(b)
	d, err := New(root)
	if err != nil {
		b.Fatal(err)
	}
	request := NewRunRequestV1(apextest.Options{Parallelism: 1}, "", 0, 0, false)
	runDefaultCacheBenchmarkRequest(b, d, request)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		for path, content := range sources {
			if err := os.WriteFile(path, content, 0o644); err != nil {
				b.Fatal(err)
			}
		}
		b.StartTimer()
		runDefaultCacheBenchmarkRequest(b, d, request)
	}
	b.StopTimer()
	apextest.WaitForRuntimeCacheWork()
}

func BenchmarkDaemonDefaultCacheRequestAfterChangedSave(b *testing.B) {
	benchmarkDaemonDefaultCacheRequestAfterSave(b, true)
}

func BenchmarkDaemonDefaultCacheRequestAfterSameContentSave(b *testing.B) {
	benchmarkDaemonDefaultCacheRequestAfterSave(b, false)
}

func benchmarkDaemonDefaultCacheRequestAfterSave(b *testing.B, changed bool) {
	b.Cleanup(apextest.EnableDiskCacheForTesting())
	b.Cleanup(apextest.InvalidateRuntimeCaches)
	root, sources := writeDefaultCacheBenchmarkProject(b)
	path := filepath.Join(root, "force-app/main/default/classes", "BenchService099.cls")
	original := sources[path]
	d, err := New(root)
	if err != nil {
		b.Fatal(err)
	}
	request := NewRunRequestV1(apextest.Options{Parallelism: 1}, "", 0, 0, false)
	runDefaultCacheBenchmarkRequest(b, d, request)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		b.StopTimer()
		content := original
		if changed {
			content = append(append([]byte(nil), original...), []byte(fmt.Sprintf("\n// save %d\n", i))...)
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		runDefaultCacheBenchmarkRequest(b, d, request)
	}
	b.StopTimer()
	apextest.WaitForRuntimeCacheWork()
}
