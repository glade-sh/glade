package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// The capture runner's org.tsv rows replayed case by case. The outcome is the
// observation after OBS|, or the whole fault when the case stops earlier.
var captureRowIDs = regexp.MustCompile(`\b(005|00D|001|003|006|00e|0PS|0PG|0Pa)[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b|<[A-Z]+_ID>`)

func captureObservation(outcome string) string {
	if _, observed, found := strings.Cut(outcome, "OBS|"); found {
		outcome = observed
	}
	// Stored outcomes keep newlines written as \n.
	outcome, _, _ = strings.Cut(outcome, `\n`)
	outcome, _, _ = strings.Cut(outcome, "\n")
	return strings.TrimSpace(captureRowIDs.ReplaceAllString(outcome, "ID"))
}

func runCaptureRows(t *testing.T, family string, replayAPIs ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	table := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	gaps := map[string]string{}
	if family == "assignment_joins" {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,api,glade") {
			key := row[0] + "/" + row[1]
			if row[2] == "" || gaps[key] != "" {
				t.Fatalf("empty or duplicate gap %s", key)
			}
			gaps[key] = row[2]
		}
	}
	files := map[string]string{}
	for _, row := range table("cases.tsv") {
		files[row[0]] = row[2]
	}
	var settings map[string]string
	if data, err := os.ReadFile(filepath.Join(dir, "user-settings.json")); err == nil {
		if err := json.Unmarshal(data, &settings); err != nil {
			t.Fatal(err)
		}
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	replayed := 0
	for line, row := range table("org.tsv")[1:] {
		id, api, route, compiled, native := row[0], row[1], row[2], strings.EqualFold(row[3], "true"), row[5]
		if !slices.Contains(replayAPIs, api) || !compiled {
			continue
		}
		replayed++
		rowKey := id + "/" + api
		gap, hasGap := gaps[rowKey]
		delete(gaps, rowKey)
		t.Run(rowKey, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", family, dir, line+2, route, api)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+nativeRuntimeReplayManifestAPI(api)+`"}`)
			// Only the case's own class is loaded: another case may not compile
			// at this API.
			needed := files[id]
			if route == "anonymous" {
				body, err := os.ReadFile(filepath.Join(dir, files[id]))
				if err != nil {
					t.Fatal(err)
				}
				needed = string(body)
			}
			// The scratch definition gives the captured Developer org shape.
			shape, err := os.ReadFile(filepath.Join(dir, "config", "project-scratch-def.json"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(shape))
			source := filepath.Join(dir, "force-app")
			err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				if class, _, isClass := strings.Cut(filepath.Base(path), ".cls"); isClass && !regexp.MustCompile(`\b`+class+`\b`).MatchString(needed) {
					return nil
				}
				name, err := filepath.Rel(dir, path)
				if err != nil {
					return err
				}
				if strings.HasSuffix(name, ".cls-meta.xml") {
					body = []byte(strings.ReplaceAll(string(body), "68.0", api))
				}
				writeFile(t, filepath.Join(root, name), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			got := ""
			if route == "anonymous" {
				body, err := os.ReadFile(filepath.Join(dir, files[id]))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("native anonymous compiled; Glade: %v", err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				applyConformanceScratchCountry(t, &org, root)
				if len(settings) != 0 {
					users := org.Objects["User"]
					user := users.Records[storage.DefaultUserID].Clone()
					for name, value := range settings {
						user.Fields[name] = storage.StringValue(value)
					}
					users.PutRecord(user.ID, user)
					org.Objects["User"] = users
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				_, err = runner.execute(program)
				var fault *vm.RuntimeError
				switch {
				case errors.As(err, &fault):
					got = fault.Type + ": " + fault.ExceptionMessage()
				case err != nil:
					got = err.Error()
				}
			} else {
				run := Run(index, Options{SelectedClasses: []string{files[id]}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected one observation: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				got = problem.Type + ": " + problem.Message
			}
			want := captureObservation(native)
			observed := captureObservation(got)
			// A fault that no handler sees is compared by its message.
			if !strings.Contains(native, "OBS|") {
				_, want, _ = strings.Cut(want, ": ")
				_, observed, _ = strings.Cut(observed, ": ")
			}
			// Saved test faults truncate the list. The anonymous and saved
			// class drivers return every field, including the total.
			if route == "istest" && strings.Contains(want, "names=") {
				want, _, _ = strings.Cut(want, "names=")
				observed, _, _ = strings.Cut(observed, "names=")
			}
			if hasGap {
				// NATIVE assignment_joins/org.tsv:7-9. Top-level SYSTEM_MODE
				// raises before the join. Compare every other result directly.
				const exception = "|mode=System.SecurityException|children=System.SecurityException|"
				const counts = "|direct=2|join=0|children=2|"
				if observed == want || observed != gap || strings.Replace(want, exception, counts, 1) != gap {
					t.Fatalf("native=%s\nGlade=%s\nrecorded gap=%s", want, observed, gap)
				}
				return
			}
			if observed != want {
				t.Fatalf("native=%s\nGlade=%s", want, got)
			}
		})
	}
	if len(gaps) != 0 {
		t.Fatalf("unreplayed gaps: %v", gaps)
	}
	if replayed == 0 {
		t.Fatal("no native rows replayed")
	}
}

// A User field that describe lists is a SOQL column in every query shape.
func TestUserDescribeFieldQueryNativeConformance(t *testing.T) {
	runCaptureRows(t, "user_describe_field_soql", "50.0", "56.0", "62.0", "67.0", "68.0")
}

// One permission set or group is assigned to a user once. A revoked or expired
// assignment still counts.
func TestPermissionSetAssignmentDuplicateNativeConformance(t *testing.T) {
	runCaptureRows(t, "permission_set_assignment_duplicate", "50.0", "52.0", "57.0", "62.0", "67.0", "68.0")
}

// A semi-join on User and TYPEOF ... WHEN User take every field that User
// describe lists, as a direct query does.
//
// NATIVE user_field_semi_join_typeof internal/apextest/testdata/conformance/user_field_semi_join_typeof/org.tsv:2-20 istest 50.0-68.0
func TestUserFieldSemiJoinAndTypeofNativeConformance(t *testing.T) {
	runCaptureRows(t, "user_field_semi_join_typeof", userRolePortalAPIs()...)
}

// NATIVE assignment_visibility/org.tsv:3-5,7-9 anonymous and istest 62.0, 67.0, 68.0
func TestAssignmentVisibilityNativeConformance(t *testing.T) {
	runCaptureRows(t, "assignment_visibility", "62.0", "67.0", "68.0")
}

// NATIVE assignment_joins/org.tsv:3-5,7-9 and user_describe_locale/org.tsv:2-9.
func TestAssignmentJoinsAndLocalizedUserFields(t *testing.T) {
	for _, tier := range []string{"bound", "interpreter"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			t.Run("joins", func(t *testing.T) { runCaptureRows(t, "assignment_joins", "62.0", "67.0", "68.0") })
			t.Run("fields", func(t *testing.T) { runCaptureRows(t, "user_describe_locale", "50.0", "62.0", "67.0", "68.0") })
		})
	}
}
