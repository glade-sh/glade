package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Each probe ends with assertEquals('SENTINEL', observed). The assertion
// carries the Process Builder delete counts and the paused flow state.
func TestProcessBuilderWaitNativeConformance(t *testing.T) {
	t.Run("recapture", func(t *testing.T) { probeWait.check(t, "istest", "anonymous") })
	const fixture = "testdata/conformance/process_builder_wait"
	const marker = "Expected: SENTINEL, Actual: "
	rows, err := os.ReadFile(filepath.Join(fixture, "rolling-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		key := strings.Join(fields[:3], "/")
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate native row for %s", key)
		}
		native[key] = fields[3]
	}
	apis := nativeAPIs50Through68()
	namedAPIs := apis[1:]
	if len(native) != 3*len(apis) {
		t.Fatalf("incomplete native matrix: %d rows", len(native))
	}

	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	stageProbe := func(t *testing.T, api, class string) {
		t.Helper()
		replacer := strings.NewReplacer("CedarPb62", class, "62.0", api)
		for _, suffix := range []string{".cls", ".cls-meta.xml", "Test.cls", "Test.cls-meta.xml"} {
			source, err := os.ReadFile(filepath.Join(classes, "CedarPb62"+suffix))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(classes, class+suffix), replacer.Replace(string(source)))
		}
	}
	testAPIs := make(map[string]string, len(namedAPIs))
	selected := make([]string, 0, len(namedAPIs))
	for _, api := range namedAPIs {
		class := "CedarPb" + strings.TrimSuffix(api, ".0")
		testAPIs[class+"Test"] = api
		selected = append(selected, class+"Test")
		if api != "62.0" && api != "67.0" {
			stageProbe(t, api, class)
		}
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
	seen := map[string]bool{}
	check := func(t *testing.T, key, message string) {
		t.Helper()
		want, ok := native[key]
		if !ok {
			t.Fatalf("no native row for %s", key)
		}
		_, got, found := strings.Cut(message, marker)
		if !found {
			t.Fatalf("%s: want the sentinel assertion, got %q", key, message)
		}
		got = strings.TrimRight(got, " \n")
		if got != want {
			t.Fatalf("%s:\n got  %s\n want %s", key, got, want)
		}
	}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			key := testAPIs[c.ClassName] + "/istest/" + c.MethodName
			if seen[key] {
				t.Fatalf("duplicate probe result: %s", key)
			}
			seen[key] = true
			t.Run(key, func(t *testing.T) {
				if c.Problem == nil {
					t.Fatal("missing sentinel assertion")
				}
				check(t, key, c.Problem.Message)
			})
		}
	}
	if len(seen) != 2*len(namedAPIs) {
		t.Fatalf("ran %d named probe cases, want %d: %+v", len(seen), 2*len(namedAPIs), run.Summary())
	}

	source, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range apis {
		key := api + "/anonymous/anonymous"
		t.Run(key, func(t *testing.T) {
			org := orgFromIndex(index)
			org.APIVersion = api
			if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			_, err = runner.execute(program)
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) {
				t.Fatalf("want the sentinel assertion, got %v", err)
			}
			check(t, key, runtimeErr.ExceptionMessage())
		})
	}

	t.Run("50.0/deploy", func(t *testing.T) {
		stageProbe(t, "50.0", "CedarPb50")
		result := sema.Analyze(loadTestIndex(t, root))
		messages := map[string]bool{}
		for _, d := range result.Diagnostics {
			messages[d.Message] = true
			lines := strings.Split(d.NativeMessage, "\n")
			messages[lines[len(lines)-1]] = true
		}
		for _, name := range []string{"selectInterviewStatus", "readInterviewStatus"} {
			key := "50.0/deploy/" + name
			want, ok := native[key]
			if !ok {
				t.Fatalf("no native row for %s", key)
			}
			if !messages[want] {
				t.Errorf("native diagnostic %q; Glade diagnostics: %v", want, result.Diagnostics)
			}
		}
	})
}

var probeWait = processBuilderProbe{
	layers: []string{"wait"},
	class:  "CedarPb",
	named:  []string{"process", "waits"},
}
