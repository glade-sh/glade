package apextest

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

type localDependencyObservation struct {
	Class    string `json:"class"`
	TestsRun int    `json:"testsRun"`
	Failures int    `json:"failures"`
	Outcome  string `json:"outcome"`
}

func TestLocalDependencyPathsOrgConformance(t *testing.T) {
	const fixture = "testdata/conformance/local_dependency_paths"
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	rows := make([][]string, 0, len(lines))
	for _, line := range lines {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			t.Fatalf("invalid native row %q", line)
		}
		rows = append(rows, fields)
	}
	apis := nativeAPIs50Through68()
	if len(rows) != 1+len(apis) || strings.Join(rows[0], ",") != "source_api,route,observation" {
		t.Fatalf("native rows = %v, want a header and one observation per API", rows)
	}

	consumerRoot := filepath.Join(fixture, "fixture", "consumer")
	p, err := project.Load(consumerRoot)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.DependencyDiagnostics) != 0 {
		t.Fatalf("dependency diagnostics = %#v", p.DependencyDiagnostics)
	}
	if len(p.ManagedPackageDependencies) != 1 {
		t.Fatalf("loaded dependencies = %#v, want one local source package", p.ManagedPackageDependencies)
	}
	dependency := p.ManagedPackageDependencies[0]
	if dependency.Status != "loaded" || dependency.Project == nil || filepath.Base(dependency.SourceRoot) != "support" {
		t.Fatalf("loaded dependency = %#v, want the configured support project", dependency)
	}

	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, schema)
	run := RunCasesContext(context.Background(), index, Options{
		NoDiskCache:    true,
		BuildArtifacts: &artifacts,
		SourceDigests:  artifacts.SourceDigests,
	}, nil)
	if summary := run.Summary(); !summary.OK() || summary.Total != 2 || summary.Passed != 2 {
		t.Fatalf("local package dependency run = %#v, want two passing tests", summary)
	}

	statuses := make(map[string]testreport.Status)
	for _, suite := range run.Suites {
		for _, testCase := range suite.Cases {
			statuses[testCase.ClassName] = testCase.Status
		}
	}
	seen := make(map[string]bool, len(apis))
	for _, row := range rows[1:] {
		api := row[0]
		if !slices.Contains(apis, api) || seen[api] || row[1] != "isTest" {
			t.Fatalf("invalid or duplicate native cell %s/%s", api, row[1])
		}
		seen[api] = true
		var native localDependencyObservation
		if err := json.Unmarshal([]byte(row[2]), &native); err != nil {
			t.Fatalf("decode native observation for API %s: %v", row[0], err)
		}
		if native.TestsRun != 1 || native.Failures != 0 || native.Outcome != "Passed" {
			t.Fatalf("API %s native observation = %#v, want one passing test", row[0], native)
		}
		major, _ := strings.CutSuffix(api, ".0")
		if want := "LocalBridgeDependency" + major + "Test"; native.Class != want {
			t.Fatalf("API %s native class = %q, want %q", api, native.Class, want)
		}
		if api != "62.0" && api != "67.0" {
			t.Run(api, func(t *testing.T) {
				checkVersionedLocalDependency(t, filepath.Join(fixture, "fixture"), api, native.Class)
			})
			continue
		}
		if got := statuses[native.Class]; got != testreport.StatusPass {
			t.Errorf("API %s %s status = %q, want pass", row[0], native.Class, got)
		}
	}
}

func checkVersionedLocalDependency(t *testing.T, fixture, api, class string) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	const classes = "force-app/main/default/classes"
	major, _ := strings.CutSuffix(api, ".0")
	support := "LocalBridgeSupport" + major
	names := strings.NewReplacer("LocalBridgeDependency62Test", class, "LocalBridgeSupport62", support, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
	for _, source := range []struct{ project, original, versioned string }{
		{"consumer", "LocalBridgeDependency62Test", class},
		{"dependencies/support", "LocalBridgeSupport62", support},
	} {
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			dir := filepath.Join(root, source.project, classes)
			body, err := os.ReadFile(filepath.Join(dir, source.original+suffix))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(dir, source.versioned+suffix), names.Replace(string(body)))
		}
	}
	index := loadTestIndex(t, filepath.Join(root, "consumer"))
	options := Options{NoDiskCache: true, SelectedClasses: []string{class}}
	cases := Discover(index, options)
	if len(cases) != 1 || cases[0].APIVersion != api {
		t.Fatalf("discovered tests = %#v, want one %s test at API %s", cases, class, api)
	}
	summary := RunCasesContext(t.Context(), index, options, cases).Summary()
	if !summary.OK() || summary.Total != 1 || summary.Passed != 1 {
		t.Fatalf("local package dependency run = %#v, want one passing test", summary)
	}
}
