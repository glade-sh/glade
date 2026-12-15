package sema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func capturedScopeSource(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/enclosing_and_scope/" + name + ".apex")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Original captures cover every case at 62 and 67. The private override
// and classic for-loop probes also retain their historical observations.
func TestCapturedEnclosingAndScopeNativeRows(t *testing.T) {
	const dir = "testdata/enclosing_and_scope"
	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	if strings.Join(rows[0], ",") != "case,api,route,outcome" {
		t.Fatal("invalid scope capture header")
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*.apex"))
	if err != nil || len(paths) != 20 {
		t.Fatalf("missing scope cases: %v", err)
	}
	expected := map[[3]string]bool{}
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".apex")
		route := "metadata-deploy"
		if name == "anonymous" {
			name, route = "outerruntime", "anonymous"
		}
		apis := []string{"51.0", "52.0", "53.0", "54.0", "56.0", "57.0", "58.0", "62.0", "67.0", "68.0"}
		if name == "privateoverride" || name == "forredeclare" || name == "forredeclare_corrected" {
			apis = append(testutil.ApexCaptureAPIs(), "45.0")
		}
		for _, api := range apis {
			expected[[3]string{name, api, route}] = true
		}
	}
	for _, row := range rows[1:] {
		key := [3]string{row[0], row[1], row[2]}
		if !expected[key] || row[3] == "" {
			t.Fatalf("unexpected native scope observation: %v", row)
		}
		delete(expected, key)
		if row[2] == "anonymous" {
			if row[3] != "passed" {
				t.Fatalf("unexpected native anonymous observation: %v", row)
			}
			continue
		}
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, capturedScopeSource(t, row[0]))
			idx, artifacts := typesys.BuildWithArtifacts(project.Project{Root: root, SourceAPIVersion: row[1], ApexFiles: []string{path}}, schema.Schema{})
			analysis := AnalyzeWithOptions(idx, AnalyzeOptions{Diagnostics: true, BuildArtifacts: &artifacts})
			if (idx.HasErrors() || analysis.HasErrors()) != (row[3] != "accepted") {
				t.Fatalf("native %q; Glade index=%v diagnostics=%v", row[3], idx.Diagnostics, analysis.Diagnostics)
			}
		})
	}
	if len(expected) != 0 {
		t.Fatalf("missing native scope observations: %v", expected)
	}
}

func TestCapturedSiblingScope(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "siblingscope")}, api)
			if result.HasErrors() {
				t.Fatalf("captured source rejected: %#v", result.Diagnostics)
			}
			bad := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "nestedreject")}, api)
			if !bad.HasErrors() {
				t.Fatal("captured type mismatch accepted")
			}
		})
	}
}

func TestCapturedClassicForScope(t *testing.T) {
	for _, api := range []string{"45.0", "50.0", "55.0", "59.0", "60.0", "61.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "forredeclare_corrected")}, api)
			for _, d := range result.Diagnostics {
				if strings.Contains(d.Message, "redeclares local") {
					t.Errorf("captured declaration rejected: %v", d.Message)
				}
			}
			bad := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "forredeclare")}, api)
			found := false
			for _, d := range bad.Diagnostics {
				if api == "45.0" {
					if d.Code == "GLADESEMA014" && d.Message == "Duplicate variable: i" {
						found = true
					}
				} else if strings.Contains(d.Message, "redeclares local") {
					found = true
				}
			}
			if !found {
				t.Errorf("duplicate local accepted: %#v", bad.Diagnostics)
			}
		})
	}
}

func TestCapturedSiblingPrivateOverride(t *testing.T) {
	for _, api := range []string{"45.0", "62.0", "64.0", "65.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "privateoverride")}, api)
			rejected := hasDiagnosticCode(result.Diagnostics, "GLADESEMA016") || hasDiagnosticCode(result.Diagnostics, "GLADESEMA032")
			if api == "45.0" || api == "62.0" || api == "64.0" {
				if result.HasErrors() {
					t.Errorf("captured accepted override rejected: %#v", result.Diagnostics)
				}
			} else if !rejected {
				t.Errorf("captured rejection missing: %#v", result.Diagnostics)
			}
		})
	}
}

func TestCapturedEnclosingStaticLookup(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			for _, name := range []string{"outerstatic_corrected", "outeroverload_corrected"} {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, name)}, api)
				if result.HasErrors() {
					t.Errorf("%s rejected: %#v", name, result.Diagnostics)
				}
			}
			for _, name := range []string{"outerinstance_corrected", "outermissing_corrected"} {
				result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, name)}, api)
				if !result.HasErrors() {
					t.Errorf("%s accepted", name)
				}
			}
		})
	}
}

// NATIVE historical_semantic_gates/org.tsv:privateoverride at 44.0 and
// 45.0: this sibling private-virtual override compiles at both versions.
func TestPrivateOverrideAtCapturedHistoricalVersion(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "privateoverride")}, "44.0")
	if result.HasErrors() {
		t.Fatalf("captured private override rejected: %#v", result.Diagnostics)
	}
}

// The unprobed API 43 neighbor keeps the base's floor behavior.
func TestPrivateOverrideBeforeCapturedRangeKeepsExistingVisibility(t *testing.T) {
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": capturedScopeSource(t, "privateoverride")}, "43.0")
	if result.HasErrors() {
		t.Fatalf("base visibility behavior changed outside the captured range: %#v", result.Diagnostics)
	}
}

// An uncaptured return type retains the base's floor behavior.
func TestPrivateOverrideHistoricalUncapturedSignature(t *testing.T) {
	const source = `public class Probe { public virtual class Parent { private virtual String value() { return 'base'; } } public class Child extends Parent { private override String value() { return 'child'; } } }`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "44.0")
	if result.HasErrors() {
		t.Fatalf("uncaptured return type changed: %#v", result.Diagnostics)
	}
}

// An uncaptured transitive superclass retains the base's floor behavior.
func TestPrivateOverrideHistoricalUncapturedAncestor(t *testing.T) {
	const source = `public class Probe { public virtual class Parent { private virtual Integer value() { return 1; } } public virtual class Mid extends Parent {} public class Child extends Mid { private override Integer value() { return 2; } } }`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "44.0")
	if result.HasErrors() {
		t.Fatalf("uncaptured ancestor changed: %#v", result.Diagnostics)
	}
}

// Namespaced declarations and default-access methods outside the capture
// retain the base's visibility behavior.
func TestNamespacedOverrideVisibilityNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api string
		wantError bool
		files     map[string]string
	}{
		{name: "historical-sibling", api: "44.0", files: map[string]string{"Probe.cls": capturedScopeSource(t, "privateoverride")}},
		{name: "default-access", api: "62.0", wantError: true, files: map[string]string{
			"Parent.cls": `public virtual class Parent { virtual void run() {} }`,
			"Child.cls":  `public class Child extends Parent { override void run() {} }`,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			var paths []string
			for name, source := range tc.files {
				path := filepath.Join(root, name)
				writeSemaFile(t, path, source)
				paths = append(paths, path)
			}
			index := typesys.Build(project.Project{Root: root, Namespace: "garden", SourceAPIVersion: tc.api, ApexFiles: paths}, schema.Schema{})
			result := Analyze(index)
			if hasDiagnosticCode(result.Diagnostics, "GLADESEMA016") != tc.wantError {
				t.Fatalf("uncaptured namespaced visibility changed: %#v", result.Diagnostics)
			}
		})
	}
}

// private_virtual_dispatch/org.tsv records this cross-scope declaration as
// accepted at each listed API. api60_61_private/org.tsv records sibling
// nested classes rejecting the corresponding public redeclaration.
func TestPrivateSuperclassRedeclarationAcrossTopLevelScopes(t *testing.T) {
	for _, api := range []string{"52.0", "60.0", "61.0", "62.0", "64.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{
				"Parent.cls": `public virtual class Parent { private String tag() { return 'base'; } }`,
				"Probe.cls":  `@IsTest private class Probe { private class Child extends Parent { private String tag() { return 'leaf'; } } }`,
			}, api)
			if result.HasErrors() {
				t.Fatalf("captured cross-scope declaration rejected: %#v", result.Diagnostics)
			}
		})
	}
}

// api60_61_private/org.tsv and private_superclass_neighbors/org.tsv record
// sibling declarations rejected at the listed versions on both routes.
func TestPrivateSuperclassRedeclarationVersions(t *testing.T) {
	const source = `@IsTest private class Probe {
		public virtual class Parent { private String tag() { return 'base'; } }
		public class Child extends Parent { public String tag() { return 'leaf'; } }
	}`
	for _, api := range []string{"52.0", "59.0", "60.0", "61.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, api)
			if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA016") {
				t.Fatalf("version lost private-superclass rejection: %#v", result.Diagnostics)
			}
		})
	}
}

// Replay the exact saved-class neighbors captured in private_superclass_neighbors.
func TestPrivateSuperclassNeighborNativeRows(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "private_superclass_neighbors", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cols := strings.SplitN(line, "\t", 5)
		if len(cols) != 5 || (cols[3] != "true" && cols[3] != "false") {
			t.Fatalf("invalid native row %q", line)
		}
		if cols[2] == "anonymous" {
			continue
		}
		var files []string
		switch cols[0] {
		case "sibling":
			files = []string{"sibling.cls"}
		case "cross_scope":
			files = []string{"Parent.cls", "Probe.cls"}
		case "top_level_child":
			files = []string{"Parent.cls", "TopChild.cls"}
		default:
			t.Fatalf("unknown native shape %q", cols[0])
		}
		api, reject := cols[1], cols[3] == "false"

		t.Run(cols[0]+"/"+api, func(t *testing.T) {
			sources := make(map[string]string)
			for _, name := range files {
				data, err := os.ReadFile(filepath.Join("testdata", "private_superclass_neighbors", name))
				if err != nil {
					t.Fatal(err)
				}
				sources[name] = string(data)
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, sources, api)
			if hasDiagnosticCode(result.Diagnostics, "GLADESEMA016") != reject {
				t.Fatalf("native mismatch: %v", result.Diagnostics)
			}
		})
	}
}

// Replay the API 64 anonymous cross-scope capture against its saved parent.
func TestPrivateSuperclassCrossScopeAnonymousNativeConformance(t *testing.T) {
	root := t.TempDir()
	parent, err := os.ReadFile(filepath.Join("testdata", "private_superclass_neighbors", "Parent.cls"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "Parent.cls")
	writeSemaFile(t, path, string(parent))
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "64.0", ApexFiles: []string{path}}, schema.Schema{})
	result := analyzeCapturedAnonymousDeclarations(t, "64.0", index, map[string]string{
		"Child.cls": `class Child extends Parent { private String tag() { return 'leaf'; } }`,
	})
	if result.HasErrors() {
		t.Fatalf("native anonymous execution succeeded: %v", result.Diagnostics)
	}
}

func analyzeCapturedAnonymousDeclarations(t *testing.T, api string, base typesys.Index, files map[string]string) Result {
	t.Helper()
	root := t.TempDir()
	var paths []string
	for name, source := range files {
		path := filepath.Join(root, name)
		writeSemaFile(t, path, source)
		paths = append(paths, path)
	}
	transient := WithAnonymousDeclarationContext(typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: paths}, schema.Schema{}))
	base.Types = append(append([]typesys.TypeSymbol(nil), base.Types...), transient.Types...)
	return AnalyzeAnonymousDeclarationsInContext(base, transient)
}
