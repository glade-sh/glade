package visualforce

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// The Visualforce every-version window sweep. The Visualforce census carries
// ZERO gate rows: every per-version release note in the 50.0-68.0 window is a
// release update (JsonAccess validation, remoting enforcement, expression
// access modifiers, CSP/COOP), classified not-gated org state per SCOPE.md
// area 7, so no per-version Visualforce behavior difference exists to sweep.
// What the area does carry at every version is its version-preservation
// surface: a page's and a component's sidecar apiVersion (the numeric
// sidecar the existing sidecar test pins at scattered versions 61.0, 62.0,
// 65.0 and 68.0). Each row of testdata/window_sweep/vf.tsv stages the
// fixture page and component with their sidecar apiVersion set to that
// row's version against a project at a DIFFERENT sourceApiVersion (68.0),
// and asserts both load at exactly their sidecar version — so no
// intermediate version of the window can silently clamp, round or fall
// through on load.
func TestVisualforceWindowSweep(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "window_sweep", "vf.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for lineNumber, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		cells := strings.Split(line, "\t")
		where := fmt.Sprintf("vf.tsv line %d", lineNumber+1)
		if lineNumber == 0 {
			if cells[0] != "window" || len(cells) != 3 {
				t.Fatalf("%s: expected the window row", where)
			}
			first, firstErr := strconv.Atoi(cells[1])
			last, lastErr := strconv.Atoi(cells[2])
			if firstErr != nil || lastErr != nil || first != 50 || last != 68 {
				t.Fatalf("%s: expected the campaign window 50..68", where)
			}
			continue
		}
		if len(cells) != 6 {
			t.Fatalf("%s: expected 6 columns, got %d", where, len(cells))
		}
		version, err := strconv.Atoi(cells[1])
		if err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if version != 50+lineNumber-1 {
			t.Fatalf("%s: expected the row for version %d", where, 50+lineNumber-1)
		}
		if cells[3] != "load" || cells[4] != "sidecar/" {
			t.Fatalf("%s: unknown probe %q %q", where, cells[3], cells[4])
		}
		expected := strings.Fields(cells[5])
		if len(expected) != 2 || !strings.HasPrefix(expected[0], "page=") || !strings.HasPrefix(expected[1], "component=") {
			t.Fatalf("%s: expected page=<v> component=<v>, got %q", where, cells[5])
		}
		t.Run(fmt.Sprintf("V%d", version), func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			sidecar := strconv.Itoa(version) + ".0"
			pageBody, err := os.ReadFile(filepath.Join("testdata", "window_sweep", "vf", "sidecar", "Probe.page"))
			if err != nil {
				t.Fatal(err)
			}
			componentBody, err := os.ReadFile(filepath.Join("testdata", "window_sweep", "vf", "sidecar", "ProbeComponent.component"))
			if err != nil {
				t.Fatal(err)
			}
			pagePath := filepath.Join(root, "force-app", "main", "default", "pages", "Probe.page")
			componentPath := filepath.Join(root, "force-app", "main", "default", "components", "ProbeComponent.component")
			writeFile(t, pagePath, string(pageBody))
			writeFile(t, pagePath+"-meta.xml", `<ApexPage><apiVersion>`+sidecar+`</apiVersion></ApexPage>`)
			writeFile(t, componentPath, string(componentBody))
			writeFile(t, componentPath+"-meta.xml", `<ApexComponent><apiVersion>`+sidecar+`</apiVersion></ApexComponent>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			idx, err := LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			page, ok := idx.Page("Probe")
			if !ok || page.APIVersion != strings.TrimPrefix(expected[0], "page=") {
				t.Fatalf("sidecar page = %#v, %v; want API %s", page, ok, strings.TrimPrefix(expected[0], "page="))
			}
			component, ok := idx.Component("ProbeComponent")
			if !ok || component.APIVersion != strings.TrimPrefix(expected[1], "component=") {
				t.Fatalf("sidecar component = %#v, %v; want API %s", component, ok, strings.TrimPrefix(expected[1], "component="))
			}
		})
	}
}
