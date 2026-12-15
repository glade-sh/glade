package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Replays the share-replacement after-save cases with two separately seeded synthetic users.
func TestProcessBuilderReviewAfterReplaceAnonymousNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_afterreplace"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/conformance/process_builder_shapes/project")); err != nil {
		t.Fatal(err)
	}
	for _, overlay := range []string{filepath.Join("testdata/conformance/process_builder_review", "project"), filepath.Join("testdata/conformance/process_builder_review_aftercomplex", "project"), filepath.Join("testdata/conformance/process_builder_review_afteraccept", "project"), filepath.Join("testdata/conformance/process_builder_review_afteruser", "project"), filepath.Join("testdata/conformance/process_builder_review_afterprior", "project"), filepath.Join("testdata/conformance/process_builder_review_afterprior2", "project"), filepath.Join("testdata/conformance/process_builder_review_afterbranch", "project"), filepath.Join("testdata/conformance/process_builder_review_afterperson", "project"), filepath.Join(fixture, "project")} {
		err = filepath.WalkDir(overlay, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(overlay, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, rel), data, 0644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	writeProcessBuilderCaptureClassesForRows(t, root, "FernCases", rows)
	index := loadTestIndex(t, root)
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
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
		t.Run(api+"/"+name, func(t *testing.T) {
			index := processBuilderCaptureIndexForVersion(index, "FernCases", api)
			org := orgFromIndex(index)
			// Salesforce capture used a separately created synthetic user.
			users := org.Objects["User"]
			syntheticID := storage.ID("005000000000099AAA")
			users.Records[syntheticID] = storage.Record{ID: syntheticID, Object: "User", Fields: map[string]storage.Value{"Alias": storage.StringValue("pbfake"), "Username": storage.StringValue("synthetic.runner@example.invalid"), "IsActive": storage.BooleanValue(true)}}
			secondID := storage.ID("005000000000098AAA")
			users.Records[secondID] = storage.Record{ID: secondID, Object: "User", Fields: map[string]storage.Value{"Alias": storage.StringValue("pbthird"), "Username": storage.StringValue("synthetic.third@example.invalid"), "IsActive": storage.BooleanValue(true)}}
			org.Objects["User"] = users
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
			if got = errorID.ReplaceAllString(got, "Error ID: X"); got != want {
				t.Errorf("\n got  %s\n want %s", got, want)
			}
		})
	}
	if seen == 0 {
		t.Fatal("no anonymous rows")
	}
}

// Named tests replay the same source and rows through the project test runner.
func TestProcessBuilderReviewAfterReplaceNamedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/process_builder_review_afterreplace"
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/conformance/process_builder_shapes/project")); err != nil {
		t.Fatal(err)
	}
	for _, overlay := range []string{filepath.Join("testdata/conformance/process_builder_review", "project"), filepath.Join("testdata/conformance/process_builder_review_aftercomplex", "project"), filepath.Join("testdata/conformance/process_builder_review_afteraccept", "project"), filepath.Join("testdata/conformance/process_builder_review_afteruser", "project"), filepath.Join("testdata/conformance/process_builder_review_afterprior", "project"), filepath.Join("testdata/conformance/process_builder_review_afterprior2", "project"), filepath.Join("testdata/conformance/process_builder_review_afterbranch", "project"), filepath.Join("testdata/conformance/process_builder_review_afterperson", "project"), filepath.Join(fixture, "project")} {
		err = filepath.WalkDir(overlay, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(overlay, path)
			if err != nil {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(root, rel), data, 0644)
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	writeProcessBuilderCaptureClassesForRows(t, root, "FernCases", rows)
	index := loadTestIndex(t, root)
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("bad row %q", line)
		}
		api, route, name, want := fields[0], fields[1], fields[2], fields[3]
		if route != "istest" {
			continue
		}
		count++
		t.Run(api+"/"+name, func(t *testing.T) {
			index := processBuilderCaptureIndexForVersion(index, "FernCases", api)
			class := "FernCases" + strings.TrimSuffix(api, ".0") + "Test"
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1})
			n := 0
			const marker = "Expected: SENTINEL, Actual: "
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					n++
					if c.Problem == nil || !strings.Contains(c.Problem.Message, marker) {
						t.Errorf("missing sentinel: %+v", c.Problem)
						continue
					}
					got := strings.TrimSpace(strings.SplitN(c.Problem.Message, marker, 2)[1])
					if got != want {
						t.Errorf("got %s; want %s", got, want)
					}
				}
			}
			if n != 1 {
				t.Fatalf("ran %d cases", n)
			}
			if name == "replacement" || name == "sharepair" {
				replayCapturedAfterSaveWarm(t, index, class, name, want)
			}

		})
	}
	if count != 76 {
		t.Fatalf("got %d rows", count)
	}
}
