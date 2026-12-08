package compile_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/testutil/browserapi"
)

// The replay owns its source checkout and may explicitly select its prepared
// compiler when the invocation has no toolchain root configured.
func selectBrowserConformanceToolchain(t *testing.T) {
	t.Helper()
	if os.Getenv("GLADE_HOME") != "" || os.Getenv("GLADE_ROOT") != "" {
		return
	}
	root, err := gladehome.SourceRoot()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_ROOT", root)
}

// The shared scheduler also serves browser conformance outside this package.
func browserAPIParallelism(passes int) int { return browserapi.Parallelism(passes) }

func runBrowserPasses[T any](t *testing.T, versions []string, parallel int, run func(*testing.T, int) T) []T {
	t.Helper()
	return browserapi.Run(t, versions, parallel, run)
}

func TestRunBrowserPassesKeepsPassOrder(t *testing.T) {
	for _, parallel := range []int{1, 2, 5} {
		got := runBrowserPasses(t, []string{"0", "1", "2", "3", "4"}, parallel, func(t *testing.T, pass int) int { return pass * pass })
		for pass, value := range got {
			if value != pass*pass {
				t.Fatalf("parallel %d pass %d = %d", parallel, pass, value)
			}
		}
	}
}

func TestBrowserAPIParallelism(t *testing.T) {
	t.Setenv("GLADE_LWC_BROWSER_API_PARALLEL", "")
	t.Setenv("GLADE_LWC_BROWSER_CONCURRENCY", "")
	if got := browserAPIParallelism(2); got != 1 {
		t.Fatalf("default for 2 passes = %d", got)
	}
	if got := browserAPIParallelism(5); got != 1 {
		t.Fatalf("default for 5 passes = %d", got)
	}
	t.Setenv("GLADE_LWC_BROWSER_CONCURRENCY", "3")
	if got := browserAPIParallelism(3); got != 1 {
		t.Fatalf("memory-tight host = %d", got)
	}
}

func TestBrowserDriversPassNavigationTimeout(t *testing.T) {
	mock := filepath.Join(t.TempDir(), "playwright.cjs")
	const source = `const page = {
  on() {},
  goto(url, {timeout}) { throw Error("navigation budget " + timeout); }
};
const context = {newPage: () => page, close: async () => {}};
exports.chromium = {launch: () => ({newContext: () => context, close() {}})};`
	if err := os.WriteFile(mock, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	config := fmt.Sprintf(`{"url":"http://localhost/","rows":[{"id":"row"}],"specs":[{"id":"row"}],"playwrightModule":%q,"navigationTimeoutMs":81234}`, mock)
	for _, driver := range []string{"l04", "l21"} {
		t.Run(driver, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "node", "testdata/"+driver+"_browser.mjs")
			cmd.Stdin = strings.NewReader(config)
			out, err := cmd.CombinedOutput()
			// L04 navigates at setup. L21 reports navigation failures per row.
			if (err != nil) != (driver == "l04") || !bytes.Contains(out, []byte("navigation budget 81234")) {
				t.Fatalf("navigation: %v: %s", err, out)
			}
		})
	}
}
