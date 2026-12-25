package compile_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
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

// Chromium draws only the front tab of a window. A driver that opens a second
// page in one context makes every click and frame in the other tabs wait about
// a second, so each page needs a context of its own.
func TestBrowserDriversGiveEachPageItsOwnWindow(t *testing.T) {
	mock := filepath.Join(t.TempDir(), "playwright.cjs")
	const source = `let contexts = 0, closed = 0, pages = 0;
exports.chromium = {launch: () => ({
  newContext() {
    contexts++;
    let own = 0;
    return {
      close: async () => { closed++; },
      newPage: async () => {
        if (++own > 1) { process.stderr.write("second page in one window\n"); }
        pages++;
        const page = {
          on() {}, close: async () => {},
          goto: async () => { await new Promise(resolve => setTimeout(resolve, 5)); throw Error("closed route"); },
          evaluate: async () => null,
          locator: () => { throw Error("closed route"); },
        };
        return page;
      },
    };
  },
  close: async () => { process.stderr.write("contexts " + contexts + " pages " + pages + " closed " + closed + "\n"); },
})};`
	if err := os.WriteFile(mock, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var ids, rows []string
	for index := range 40 {
		ids = append(ids, fmt.Sprintf("%q", fmt.Sprint("row", index)))
		rows = append(rows, fmt.Sprintf(`{"id":"row%d","adapter":"getRecord"}`, index))
	}
	config := fmt.Sprintf(`{"url":"http://localhost/","parallel":true,"ids":[%s],"rows":[%s],"specs":[%[2]s],"fixtures":[{"api":"67.0","url":"http://localhost/","specs":[%[2]s]}],"playwrightModule":%q,"navigationTimeoutMs":1000}`,
		strings.Join(ids, ","), strings.Join(rows, ","), mock)
	for _, driver := range []string{"l07", "l10", "l11", "l12", "l21"} {
		t.Run(driver, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), "node", "testdata/"+driver+"_browser.mjs")
			cmd.Env = append(os.Environ(), "GLADE_LWC_BROWSER_PAGES=", "GLADE_LWC_BROWSER_CONCURRENCY=", "GLADE_L11_API_VERSIONS=")
			cmd.Stdin = strings.NewReader(config)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if _, err := cmd.Output(); err != nil {
				t.Fatalf("driver: %v: %s", err, stderr.String())
			}
			var contexts, pages, closed int
			if _, err := fmt.Sscanf(stderr.String()[strings.LastIndex(stderr.String(), "contexts"):], "contexts %d pages %d closed %d", &contexts, &pages, &closed); err != nil {
				t.Fatalf("driver opened no page: %v: %s", err, stderr.String())
			}
			if strings.Contains(stderr.String(), "second page in one window") || contexts != pages || pages < 2 {
				t.Fatalf("%d pages in %d windows, want one window for each of several pages: %s", pages, contexts, stderr.String())
			}
			if closed != contexts {
				t.Fatalf("%d of %d windows closed: an open window keeps the memory files of its page loads", closed, contexts)
			}
			// L21 loads the page for 207 rows on each API. Only a window of its
			// own for each row keeps Chromium from filling the disk.
			if driver == "l21" && contexts != len(rows) {
				t.Fatalf("%d windows for %d rows", contexts, len(rows))
			}
		})
	}
}

// Eight pages that load the modules of a version for the first time take longer
// than a step inside a row. L21 waits for the start of a page as the other
// drivers do. A page that never starts, one that shows an error, and a step that
// does not end still fail their row.
func TestL21WaitsForAPageToStart(t *testing.T) {
	mock := filepath.Join(t.TempDir(), "playwright.cjs")
	const source = `// How long a row needs for a stage, in milliseconds. Nothing waits here.
const needs = {
  slow: {ready: 12000}, never: {ready: Infinity}, stuck: {assigned: 6000}, unfinished: {done: 6000},
};
exports.chromium = {launch: () => ({
  newContext: async () => ({
    close: async () => {},
    newPage: async () => {
      let id = "";
      const element = {
        click: async () => {}, evaluate: async () => ({}),
        textContent: async () => JSON.stringify({id, stage: "done"}),
      };
      return {
        goto: async url => { id = new URL(url).searchParams.get("c__case"); },
        waitForFunction: async (_, {stage}, {timeout}) => {
          if (((needs[id] || {})[stage] || 0) > timeout) throw Error("Timeout " + timeout + "ms exceeded.");
        },
        evaluate: async () => id === "broken" ? {name: "TypeError", message: "no module"} : null,
        locator: () => ({...element, locator: () => element}),
      };
    },
  }),
  close: async () => {},
})};`
	if err := os.WriteFile(mock, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "node", "testdata/l21_browser.mjs")
	cmd.Stdin = strings.NewReader(fmt.Sprintf(`{"url":"http://localhost/","playwrightModule":%q,"rows":[{"id":"quick"},{"id":"slow"},{"id":"never"},{"id":"broken"},{"id":"stuck"},{"id":"unfinished"}]}`, mock))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("driver: %v: %s", err, stderr.String())
	}
	var got struct {
		Values map[string]any
		Errors map[string]string
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(got.Values) != 2 || got.Values["quick"] == nil || got.Values["slow"] == nil {
		t.Errorf("rows with an answer: %v, want quick and slow", got.Values)
	}
	want := map[string]string{
		"never":      "ready: Timeout 30000ms exceeded.",
		"broken":     "ready: TypeError: no module",
		"stuck":      "assigned: Timeout 5000ms exceeded.",
		"unfinished": "done: Timeout 5000ms exceeded.",
	}
	if !maps.Equal(got.Errors, want) {
		t.Errorf("rows without an answer: %v, want %v", got.Errors, want)
	}
}
