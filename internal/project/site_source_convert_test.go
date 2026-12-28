package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
)

// TestSiteFilesFollowSourceConverter replays testdata/site_source_convert/convert.tsv,
// the CustomSite members that `sf project convert source` wrote for each layout.
func TestSiteFilesFollowSourceConverter(t *testing.T) {
	data, err := os.ReadFile("testdata/site_source_convert/convert.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	if len(rows) != 110 {
		t.Fatalf("got %d converter rows, want 110", len(rows))
	}
	for i, row := range rows {
		cols := strings.Split(row, "\t")
		name, api, packageRoot, files, conversion, want, forceIgnore := cols[0], cols[1], cols[2], strings.Fields(cols[3]), cols[4], cols[5], cols[6]
		t.Run(name+"@"+api, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "project")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"`+packageRoot+`","default":true}],"sourceApiVersion":"`+api+`"}`)
			if forceIgnore != "-" {
				writeFile(t, filepath.Join(root, ".forceignore"), strings.ReplaceAll(forceIgnore, `\n`, "\n"))
			}
			for _, file := range files {
				writeFile(t, filepath.Join(root, file), "<CustomSite/>")
			}
			p, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			got := []string{}
			for _, file := range p.SiteFiles {
				base := filepath.Base(file)
				got = append(got, strings.TrimSuffix(strings.TrimSuffix(base, "-meta.xml"), ".site"))
			}
			slices.Sort(got)
			if sites := strings.Join(got, ","); sites != strings.TrimPrefix(want, "-") {
				t.Errorf("convert.tsv:%d: Sites = %q, want %q (%s)", i+2, sites, want, conversion)
			}
		})
	}
}

func TestSiteFilesUnderHiddenAncestor(t *testing.T) {
	for _, tc := range []struct {
		name, forceIgnore string
		wantSite          bool
	}{
		{name: "no forceignore", wantSite: true},
		{name: "default ignore", forceIgnore: "# local notes\n"},
		{name: "negated ignore", forceIgnore: "!**/.*\n", wantSite: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":".","default":true}],"sourceApiVersion":"67.0"}`)
			path := filepath.Join(root, "force-app/.old/main/default/sites/A.site-meta.xml")
			writeFile(t, path, "<CustomSite/>")
			if tc.forceIgnore != "" {
				writeFile(t, filepath.Join(root, ".forceignore"), tc.forceIgnore)
			}
			view := inputview.New()
			p, err := LoadWithInputs(root, view)
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			if tc.wantSite {
				want = []string{path}
			}
			if !slices.Equal(p.SiteFiles, want) {
				t.Errorf("SiteFiles = %v, want %v", p.SiteFiles, want)
			}
			writeFile(t, filepath.Join(root, ".glade/test/startup.meta.json"), "{}")
			if err := view.Recheck(); err != nil {
				t.Errorf("creating the startup cache changed the project inputs: %v", err)
			}
		})
	}
}

// TestHiddenSiteSearchSkipsToolState checks that tool state and dependency
// caches written below a package root do not make the project inputs stale.
func TestHiddenSiteSearchSkipsToolState(t *testing.T) {
	type stateCase struct{ name, pkg, existing, added string }
	var cases []stateCase
	for _, dir := range []string{".sf", ".sfdx", ".vscode", ".idea", ".claude"} {
		cases = append(cases, stateCase{dir, ".", dir + "/orgs/00D/config.json", dir + "/orgs/00D/localSourceTracking/objects/ab/cd"})
	}
	cases = append(cases,
		stateCase{".venv", ".", ".venv/pyvenv.cfg", ".venv/lib/python3/site-packages/x/y.py"},
		stateCase{".yarn", ".", ".yarn/install-state.gz", ".yarn/cache/new.zip"},
		stateCase{".cache", ".", ".cache/old", ".cache/a/b"},
		stateCase{".husky", ".", ".husky/pre-commit", ".husky/_/h"},
		stateCase{"package .cache", "force-app", "force-app/.cache/old", "force-app/.cache/a/b"},
	)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"`+tc.pkg+`","default":true}],"sourceApiVersion":"67.0"}`)
			site := filepath.Join(root, "force-app/main/default/sites/A.site-meta.xml")
			writeFile(t, site, "<CustomSite/>")
			writeFile(t, filepath.Join(root, tc.existing), "{}")
			view := inputview.New()
			p, err := LoadWithInputs(root, view)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(p.SiteFiles, []string{site}) {
				t.Fatalf("SiteFiles = %v, want %v", p.SiteFiles, []string{site})
			}
			writeFile(t, filepath.Join(root, tc.added), "x")
			if err := view.Recheck(); err != nil {
				t.Errorf("writing %s changed the project inputs: %v", tc.added, err)
			}
		})
	}
}

// sf project convert source includes both CustomSites without a .forceignore.
// Only Site discovery may descend into dot-prefixed ancestors.
func TestNestedHiddenSiteSource(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			hidden := filepath.Join(root, "force-app/.archive/rev/.older/main/default")
			old := filepath.Join(hidden, "sites/Old.site-meta.xml")
			current := filepath.Join(root, "force-app/main/default/sites/Current.site-meta.xml")
			writeFile(t, old, "<CustomSite/>")
			writeFile(t, current, "<CustomSite/>")
			writeFile(t, filepath.Join(hidden, "classes/Old.cls"), "public class Old {}")
			view := inputview.New()
			p, err := LoadWithInputs(root, view)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(p.SiteFiles, []string{old, current}) || len(p.ApexFiles) != 0 {
				t.Errorf("Sites = %v, Apex = %v, want both Sites only", p.SiteFiles, p.ApexFiles)
			}
			writeFile(t, filepath.Join(hidden, "sites/New.site-meta.xml"), "<CustomSite/>")
			if err := view.Recheck(); err == nil {
				t.Error("adding a Site did not invalidate the project inputs")
			}
		})
	}
}
