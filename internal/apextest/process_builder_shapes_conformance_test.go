package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

// TestProcessBuilderShapesNativeConformance replays the process_builder_shapes
// capture through the named-test route at each captured Apex API. Each case
// logs trigger and action events and reads back the rows; see docs/native-evidence/process_builder_shapes/native-run.md for
// the shapes. The sentinel assertion carries the observed text org.tsv records.
// The test route cuts a long assertion message; such a row pins its prefix and
// the anonymous replay below pins the full text.
func TestProcessBuilderShapesNativeConformance(t *testing.T) {
	inBothTiers(t, checkProcessBuilderShapesNativeConformance)
}

func checkProcessBuilderShapesNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_shapes"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		key := fields[0] + "/" + fields[1] + "/" + fields[2]
		if _, exists := native[key]; exists {
			t.Fatalf("duplicate capture %s", key)
		}
		native[key] = fields[3]
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	apis := stageCapturedVersionedClasses(t, root, "FernCases", rows)
	classes := make([]string, 0, len(apis))
	for _, api := range apis {
		classes = append(classes, "FernCases"+strings.TrimSuffix(api, ".0")+"Test")
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
	const marker = "Expected: SENTINEL, Actual: "
	seen := 0
	replayed := map[string]bool{}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			api := strings.TrimSuffix(strings.TrimPrefix(c.ClassName, "FernCases"), "Test") + ".0"
			key := api + "/istest/" + c.MethodName
			want, ok := native[key]
			if !ok {
				t.Fatalf("no native row for %s", key)
			}
			if replayed[key] {
				t.Fatalf("duplicate replay %s", key)
			}
			replayed[key] = true
			seen++
			if c.Problem == nil || !strings.Contains(c.Problem.Message, marker) {
				t.Errorf("%s: want the sentinel assertion, got %+v", key, c.Problem)
				continue
			}
			if c.MethodName == "asg" {
				t.Run(api+"/asg_warm", func(t *testing.T) {
					replayCapturedAfterSaveWarm(t, index, c.ClassName, c.MethodName, want)
				})
			}
			got := strings.TrimRight(c.Problem.Message[strings.Index(c.Problem.Message, marker)+len(marker):], " \n")
			checkProcessRetryTurns(t, c.MethodName, got)
			full := native[api+"/anonymous/"+c.MethodName]
			if cut := strings.HasPrefix(full, want) && full != want; cut && strings.HasPrefix(got, want) {
				continue
			}
			if got != want {
				t.Errorf("%s:\n got  %s\n want %s", key, got, want)
			}
		}
	}
	if want := len(native) / 2; seen != want || seen == 0 {
		t.Fatalf("ran %d probe cases, want %d: %+v", seen, want, run.Summary())
	}
}

// TestProcessBuilderShapesAnonymousNativeConformance replays the anonymous rows.
func TestProcessBuilderShapesAnonymousNativeConformance(t *testing.T) {
	inBothTiers(t, checkProcessBuilderShapesAnonymousNativeConformance)
}

func checkProcessBuilderShapesAnonymousNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_shapes"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	stageCapturedVersionedClasses(t, root, "FernCases", rows)
	index := loadTestIndex(t, root)
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	if err := applyConfiguredTestPermissions(&org, loaded); err != nil {
		t.Fatal(err)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, triggerErrors := compileProjectTriggers(index)
	if len(triggerErrors) > 0 {
		t.Fatal(triggerErrors)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	errorID := regexp.MustCompile(`Error ID: [0-9]+`)
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("malformed row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "anonymous" {
			continue
		}
		seen++
		replay := func(t *testing.T) {
			class := "FernCases" + strings.TrimSuffix(api, ".0")
			program, err := vm.CompileAnonymousWithOptions("System.debug('FERNROW' + "+class+"."+name+"());", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			for _, debug := range result.Debug {
				if observed, found := strings.CutPrefix(debug, "FERNROW"); found {
					got = observed
				}
			}
			checkProcessRetryTurns(t, name, got)
			if got = errorID.ReplaceAllString(got, "Error ID: X"); got != want {
				t.Errorf("\n got  %s\n want %s", got, want)
			}
		}
		t.Run(api+"/"+name, func(t *testing.T) {
			// NATIVE process_builder_shapes/org.tsv:66,69. The flow's
			// update must not run the process a second time.
			if name == "asu" || name == "asubulk" {
				inBothTiers(t, replay)
				return
			}
			replay(t)
		})
	}
	if seen == 0 {
		t.Fatal("no anonymous rows")
	}
}

// The target retry finishes inside the first atomic source save. Later
// partial source retries have their own turns and are checked in full above.
// NATIVE process_builder_shapes/org.tsv:15-16,18,21,60,62,68,71.
func checkProcessRetryTurns(t *testing.T, name, log string) {
	t.Helper()
	if name != "fan" && name != "fanmulti" {
		return
	}
	_, steps, ok := strings.Cut(log, " | aon: ")
	first, _, _ := strings.Cut(steps, " | ")
	turns := regexp.MustCompile(`[BA]U[0-9]+`).FindAllString(first, -1)
	if !ok || strings.Join(turns, " ") != "BU3 AU2 BU2 AU2" {
		t.Errorf("%s first process update turns: %v", name, turns)
	}
}
