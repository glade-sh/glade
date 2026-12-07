package compile_test

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/gladehome"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

// Native rows for the LWC bundle render-time boundary legs
// (bundle_render_boundaries/org.tsv, rendered-page capture 2026-11-23; see
// native-run.md). The eight exposed lightning__UrlAddressable probes pair
// the bundle_compile_boundaries gates by their .js-meta.xml apiVersion only:
// rtGcb61/rtGcb62 (G-61-62-04 class binding) and rtHs61/rtHs62
// (G-61-62-05 this.hostElement/this.style) are the captured render-time
// boundaries: at 61 an array class expression renders comma-joined and an
// object class expression renders its raw coercion, and this.hostElement
// and this.style are undefined; at 62 arrays render space-joined, objects
// keep their truthy keys, and hostElement is the host element with
// this.style its style object. The rtCss58/rtCss59 rows record that the
// styled paragraph renders its static class list at both versions — the
// scope token is not observable in the rendered class attribute. The
// rtSp59/rtSp60 rows record the identical computed spread value at both
// versions.
//
// The replay opens each probe through the product LWC shell page — the same
// engine shim, renderer and compiled modules the shell serves — with
// GLADE_HOME selecting this checkout, so the version-gated LightningElement
// surface under test is the one the shell ships.
type bundleRenderRow struct {
	variant      string
	scopeSample  string
	classString  string
	classArray   string
	classObject  string
	hostObserved string
	spreadResult string
}

func loadBundleRenderRows(t *testing.T, path string, expected int) []bundleRenderRow {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid native render table: rows=%d err=%v", len(rows), err)
	}
	if strings.Join(rows[0], ",") != "variant,scope_sample,class_string,class_array,class_object,host_observed,spread_result" {
		t.Fatalf("unexpected native render header: %v", rows[0])
	}
	parsed := make([]bundleRenderRow, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if strings.TrimSpace(row[0]) == "" {
			t.Fatalf("invalid native render row: %v", row)
		}
		// Rows carry only the columns their probe observed; the rest pad empty.
		for len(row) < 7 {
			row = append(row, "")
		}
		if len(row) != 7 {
			t.Fatalf("invalid native render row: %v", row)
		}
		parsed = append(parsed, bundleRenderRow{
			variant:      row[0],
			scopeSample:  row[1],
			classString:  row[2],
			classArray:   row[3],
			classObject:  row[4],
			hostObserved: row[5],
			spreadResult: row[6],
		})
	}
	if len(parsed) != expected {
		t.Fatalf("incomplete native render matrix: %d variants", len(parsed))
	}
	return parsed
}

func TestBundleRenderBoundariesNativeConformance(t *testing.T) {
	runBundleRenderNativeConformance(t, filepath.Join("testdata", "bundle_render_boundaries"), 8)
}

func TestBundleRenderFloorNativeConformance(t *testing.T) {
	runBundleRenderNativeConformance(t, filepath.Join("testdata", "conformance", "bundle_render_floor"), 4)
}

func runBundleRenderNativeConformance(t *testing.T, dir string, expected int) {
	repoRoot := requireBundleRenderBrowser(t)
	rows := loadBundleRenderRows(t, filepath.Join(dir, "org.tsv"), expected)
	root := t.TempDir()
	for _, row := range rows {
		stageBundleRenderProbe(t, root, filepath.Join(dir, "bundles"), row.variant, row.variant, "")
	}
	replayBundleRenderRows(t, repoRoot, root, rows)
}

func TestLWCGateWindowSweepRender(t *testing.T) {
	repoRoot := requireBundleRenderBrowser(t)
	dir := filepath.Join("testdata", "bundle_render_boundaries")
	native := loadBundleRenderRows(t, filepath.Join(dir, "org.tsv"), 8)
	root := t.TempDir()
	var rows []bundleRenderRow
	for _, probe := range []string{"rtGcb", "rtHs"} {
		// Both render gates first change at API 62. The captured 61 and 62
		// rows supply the expected values on each side of that boundary.
		before := findBundleRenderRow(t, native, probe+"61")
		after := findBundleRenderRow(t, native, probe+"62")
		for version := 50; version <= 68; version++ {
			row := before
			if version >= 62 {
				row = after
			}
			row.variant = fmt.Sprintf("%sSweep%d", probe, version)
			stageBundleRenderProbe(t, root, filepath.Join(dir, "bundles"), before.variant, row.variant, fmt.Sprintf("%d.0", version))
			rows = append(rows, row)
		}
	}
	replayBundleRenderRows(t, repoRoot, root, rows)
}

func findBundleRenderRow(t *testing.T, rows []bundleRenderRow, variant string) bundleRenderRow {
	t.Helper()
	for _, row := range rows {
		if row.variant == variant {
			return row
		}
	}
	t.Fatalf("missing native render row %s", variant)
	return bundleRenderRow{}
}

func requireBundleRenderBrowser(t *testing.T) string {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// The shell's runtime assets (the engine shim under test) and the
	// compiler both come from this checkout.
	t.Setenv("GLADE_HOME", repoRoot)
	if _, err := os.Stat(filepath.Join(repoRoot, "third_party", "lwc", "node_modules", "@lwc", "compiler")); err != nil {
		t.Skipf("LWC compiler missing from %s: %v", repoRoot, err)
	}
	if _, err := gladehome.Root(); err != nil {
		t.Skipf("LWC toolchain root unavailable: %v", err)
	}
	if os.Getenv("GLADE_LWC_BROWSER") == "" {
		t.Skip("set GLADE_LWC_BROWSER=1 to run the bundle render boundary browser replay")
	}
	return repoRoot
}

func stageBundleRenderProbe(t *testing.T, root, bundles, source, name, version string) {
	t.Helper()
	target := filepath.Join(root, "force-app", "main", "default", "lwc", name)
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := filepath.WalkDir(filepath.Join(bundles, source), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		targetName := entry.Name()
		if strings.HasPrefix(targetName, source+".") {
			targetName = name + strings.TrimPrefix(targetName, source)
		}
		if version != "" && strings.HasSuffix(targetName, ".js-meta.xml") {
			declared := source[len(source)-2:]
			old := "<apiVersion>" + declared + ".0</apiVersion>"
			replacement := "<apiVersion>" + version + "</apiVersion>"
			if !bytes.Contains(body, []byte(old)) {
				return fmt.Errorf("%s does not declare API %s.0", path, declared)
			}
			body = bytes.Replace(body, []byte(old), []byte(replacement), 1)
		}
		return os.WriteFile(filepath.Join(target, targetName), body, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
}

func replayBundleRenderRows(t *testing.T, repoRoot, root string, rows []bundleRenderRow) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	handler := server.NewWithSource(&org, server.SourceMetadata{Project: p})
	serverInstance := httptest.NewServer(handler)
	defer serverInstance.Close()
	defer handler.Close()

	probeRows := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		probeRows = append(probeRows, map[string]string{
			"id":  row.variant,
			"url": serverInstance.URL + "/lwc/preview/cmp/c/" + row.variant + "?c__state=1",
		})
	}
	playwright := os.Getenv("GLADE_LWC_PLAYWRIGHT_MODULE")
	if playwright == "" {
		playwright = filepath.Join(repoRoot, "lwcruntime", "node_modules", "playwright")
	}
	config, err := json.Marshal(map[string]any{"rows": probeRows, "playwrightModule": playwright, "executablePath": os.Getenv("GLADE_LWC_BROWSER_EXECUTABLE")})
	if err != nil {
		t.Fatal(err)
	}
	observer, err := filepath.Abs("testdata/bundle_render_boundaries_browser.mjs")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", observer)
	cmd.Stdin = bytes.NewReader(config)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("bundle render boundary browser environment: %v: %s", err, stderr.String())
	}
	var observation struct {
		Values map[string]json.RawMessage `json:"values"`
		Errors map[string]string          `json:"errors"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &observation); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row.variant, func(t *testing.T) {
			if message, ok := observation.Errors[row.variant]; ok {
				t.Fatalf("browser replay error: %s", message)
			}
			raw, ok := observation.Values[row.variant]
			if !ok {
				t.Fatalf("browser replay returned no facts for %s (values=%v errors=%v)", row.variant, observation.Values, observation.Errors)
			}
			var facts map[string]string
			if err := json.Unmarshal(raw, &facts); err != nil {
				t.Fatal(err)
			}
			t.Logf("replay facts %s: %v", row.variant, facts)
			fact := func(key string) string {
				value, ok := facts[key]
				if !ok {
					t.Fatalf("browser replay fact %q missing for %s: %v", key, row.variant, facts)
				}
				return value
			}
			switch {
			case strings.HasPrefix(row.variant, "rtCss"):
				// NATIVE rendered class list org.tsv:<row>: the styled
				// paragraph renders its static class at both versions; the
				// scope token is not observable in the rendered class
				// attribute natively.
				if !strings.Contains(fact("classSample"), row.scopeSample) {
					t.Fatalf("%s: rendered styled paragraph %q does not carry the native class list %q", row.variant, fact("classSample"), row.scopeSample)
				}
			case strings.HasPrefix(row.variant, "rtGcb"):
				// NATIVE rendered class attributes org.tsv:<row> for the
				// string, array and object expressions: comma-joined raw
				// coercion at 61, space-joined at 62.
				for name, native := range map[string]string{"classString": row.classString, "classArray": row.classArray, "classObject": row.classObject} {
					if native == "" {
						t.Fatalf("native row %s has no %s value", row.variant, name)
					}
					if got := fact(name); got != native {
						t.Fatalf("%s: rendered %s %q; native %q", row.variant, name, got, native)
					}
				}
			case strings.HasPrefix(row.variant, "rtHs"):
				// NATIVE runtime hostElement/style observation org.tsv:<row>:
				// undefined at 61, the host element and its style object
				// at 62.
				if row.hostObserved == "" {
					t.Fatalf("native row %s has no host observation", row.variant)
				}
				if got := fact("observed"); got != row.hostObserved {
					t.Fatalf("%s: hostElement observation %q; native %q", row.variant, got, row.hostObserved)
				}
			case strings.HasPrefix(row.variant, "rtSp"):
				// NATIVE computed spread value org.tsv:<row>: identical at
				// both versions of the boundary.
				if got := fact("result"); got != row.spreadResult {
					t.Fatalf("%s: spread value %q; native %q", row.variant, got, row.spreadResult)
				}
			}
		})
	}
}
