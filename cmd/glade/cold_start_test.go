package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/lsp"
)

const coldStartChildArg = "--cold-start-child"

// Re-exec this binary so startup includes package initialization and the
// actual CLI entry point without building a second executable during testing.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == coldStartChildArg {
		os.Args = append(os.Args[:1], os.Args[2:]...)
		main()
	}
	os.Exit(m.Run())
}

type coldStartCase struct {
	name string
	args []string
	want string
}

func coldStartFixture(t testing.TB) (string, string, []coldStartCase) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	project := filepath.Join(root, "project")
	classes := filepath.Join(project, "force-app", "main", "default", "classes")
	if err := os.MkdirAll(classes, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`
	if err := os.WriteFile(filepath.Join(project, "sfdx-project.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	class := "public class StartupProbe { public static Integer answer() { return 42; } }"
	if err := os.WriteFile(filepath.Join(classes, "StartupProbe.cls"), []byte(class), 0o644); err != nil {
		t.Fatal(err)
	}
	return executable, root, []coldStartCase{
		{name: "version", args: []string{"--version"}, want: "glade "},
		{name: "inspect", args: []string{"inspect", "symbols", "--project", project}, want: "StartupProbe"},
		{name: "exec", args: []string{"exec", "System.assertEquals(42, 6 * 7); System.debug('cold-start-ok');"}, want: "cold-start-ok"},
		{name: "lsp", args: []string{"lsp", "--project", project}},
	}
}

func (c coldStartCase) run(t testing.TB, executable, root string, initTrace *bytes.Buffer) time.Duration {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, append([]string{coldStartChildArg}, c.args...)...)
	cmd.Dir = root
	if c.name == "exec" {
		// The default exec command writes a log on its first run in a directory.
		cmd.Dir = t.TempDir()
	}
	godebug := ""
	if initTrace != nil {
		godebug = "inittrace=1"
		cmd.Stderr = initTrace
	}
	cmd.Env = append(cmd.Environ(), "GOMAXPROCS=1", "GOGC=", "GOMEMLIMIT=", "GODEBUG="+godebug,
		"GORACE="+os.Getenv("GORACE")+" atexit_sleep_ms=0",
		"HOME="+root, "USERPROFILE="+root, "XDG_CACHE_HOME="+root, "XDG_CONFIG_HOME="+root, "GLADE_HOME="+root)
	if c.name == "lsp" {
		var framed bytes.Buffer
		request := json.RawMessage(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
		if err := lsp.WriteMessage(&framed, request); err != nil {
			t.Fatal(err)
		}
		cmd.Stdin = &framed
	}
	start := time.Now()
	out, err := cmd.Output()
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("cold start %s failed: %v (context: %v)", c.name, err, ctx.Err())
	}
	if c.name == "lsp" {
		checkColdStartInitialize(t, out)
	} else if !strings.Contains(string(out), c.want) {
		t.Fatalf("cold start %s output = %q, want %q", c.name, out, c.want)
	}
	return elapsed
}

func checkColdStartInitialize(t testing.TB, out []byte) {
	t.Helper()
	message, err := lsp.NewProtocolReader(bytes.NewReader(out)).Read()
	if err != nil {
		t.Fatalf("reading initialize response: %v", err)
	}
	var response struct {
		JSONRPC string
		ID      int
		Result  lsp.InitializeResult
		Error   *lsp.ResponseError
	}
	if err := json.Unmarshal(message, &response); err != nil {
		t.Fatalf("decoding initialize response: %v", err)
	}
	if response.JSONRPC != "2.0" || response.ID != 1 || response.Error != nil ||
		!response.Result.Capabilities.DocumentSymbolProvider {
		t.Fatalf("unexpected initialize response: %s", message)
	}
}

func BenchmarkCLIColdStart(b *testing.B) {
	executable, root, cases := coldStartFixture(b)
	for _, c := range cases {
		b.Run(c.name, func(b *testing.B) {
			var elapsed time.Duration
			for b.Loop() {
				elapsed += c.run(b, executable, root, nil)
			}
			b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N), "startup-ns/op")
		})
	}
}

func TestCLIColdStartBudget(t *testing.T) {
	lwcBrowserInitTrace := regexp.MustCompile(`(?m)^init github\.com/glade-sh/glade/internal/lwcbrowser @[^\n]+ clock, ([0-9]+) bytes, [0-9]+ allocs$`)
	executable, root, cases := coldStartFixture(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// The eager Lightning base component registry adds about 54 kB at
			// package init. Check the init allocations separately from timing.
			const lwcInitCeiling = 16 * 1024
			var trace bytes.Buffer
			c.run(t, executable, root, &trace)
			match := lwcBrowserInitTrace.FindSubmatch(trace.Bytes())
			if match == nil {
				t.Fatal("missing lwcbrowser allocation data in Go init trace")
			}
			allocated, err := strconv.Atoi(string(match[1]))
			if err != nil {
				t.Fatal(err)
			}
			if allocated > lwcInitCeiling {
				t.Errorf("lwcbrowser package init allocated %d bytes, exceeding %d bytes (base component registry should initialize on first use)", allocated, lwcInitCeiling)
			}

			// Use a median and generous headroom for shared CI and race builds.
			const ceiling = 750 * time.Millisecond
			var samples [5]time.Duration
			for i := range samples {
				samples[i] = c.run(t, executable, root, nil)
			}
			slices.Sort(samples[:])
			if median := samples[len(samples)/2]; median > ceiling {
				t.Errorf("median cold start %s exceeds %s (samples %v)", median, ceiling, samples)
			}
		})
	}
}
