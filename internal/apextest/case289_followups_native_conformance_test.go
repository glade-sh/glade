package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// Replay the follow-up captures: CustomNotification validation
// precedence, targetPageRef and Id shapes, an org-only notification type, and
// ObjectPermissions.PermissionsViewAllFields access at source APIs 50 through 68.
// Org-only rows name a type that no project metadata declares; their local
// answers are pinned in localAnswers.
func TestCase289FollowupsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/case289_followups"
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Code string
		Routes   []string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) != 88 {
		t.Fatal("incomplete owned case table", err)
	}
	sources := map[string]string{}
	routes := map[string][]string{}
	for _, row := range cases {
		if sources[row.ID] != "" || row.Code == "" {
			t.Fatal("duplicate or empty case", row.ID)
		}
		sources[row.ID] = row.Code
		routes[row.ID] = row.Routes
	}
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*172 || strings.Join(rows[0], ",") != "source_api,route,case_id,observation" {
		t.Fatalf("incomplete native matrix: rows=%d err=%v", len(rows), err)
	}
	capture, err := os.ReadFile(filepath.Join(dir, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			project := filepath.Join(dir, "project")
			if err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				text := strings.ReplaceAll(string(body), "62.0", api)
				if !strings.Contains(string(capture), fmt.Sprintf("source_sha256:%s:%s=%x\n", api, filepath.ToSlash(name), sha256.Sum256([]byte(text)))) {
					t.Errorf("source differs from capture: %s", name)
				}
				writeFile(t, filepath.Join(root, name), text)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native setup compiled: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			messages := map[string]string{}
			run := Run(index, Options{SelectedClasses: []string{"Case289ObservationTest"}, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 84 {
				t.Fatalf("project discovery: %+v", run.Summary())
			}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
						t.Fatalf("%s: missing observation: %+v", result.MethodName, result.Problem)
					}
					messages[result.MethodName] = result.Problem.Message
				}
			}
			seen := map[string]bool{}
			for line, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				key := row[1] + "/" + row[2]
				if seen[key] || !slices.Contains(routes[row[2]], row[1]) {
					t.Fatal("invalid native row", key)
				}
				seen[key] = true
				t.Run(key, func(t *testing.T) {
					var got, want any
					if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
						t.Fatal(err)
					}
					if local, ok := localAnswers[key]; ok {
						if !reflect.DeepEqual(want, map[string]any{"returned": true}) {
							t.Fatalf("unexpected org-only observation at org.tsv:%d: %s", line+2, row[3])
						}
						want = local
					}
					var payload string
					switch row[1] {
					case "istest":
						_, payload, _ = strings.Cut(messages[row[2]], "OBS|"+row[2]+"|")
					case "anonymous":
						marker := "OBS|" + row[2] + "|"
						source := sources[row[2]] + fmt.Sprintf("System.debug('%s'+JSON.serialize(o));", marker)
						if strings.HasPrefix(row[2], "OPV") {
							source = "Savepoint point=Database.setSavepoint();\n" + sources[row[2]] +
								fmt.Sprintf("Database.rollback(point);System.debug('%s'+JSON.serialize(o));", marker)
						}
						if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
							t.Fatal(analysis.Diagnostics)
						}
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						result, err := runner.execute(program)
						if err != nil || len(result.Debug) != 1 {
							t.Fatalf("debug=%v err=%v", result.Debug, err)
						}
						payload = strings.TrimPrefix(result.Debug[0], marker)
						if reflect.DeepEqual(want, map[string]any{"returned": true}) {
							// Accepted anonymous sends retain the explicit local hosted-delivery boundary.
							want = map[string]any{"stage": "send", "exceptionType": "System.UnsupportedOperationException", "exceptionMessage": "Messaging.CustomNotification.send requires hosted notification delivery"}
						}
					case "static":
						obs, ok := want.(map[string]any)
						if !ok {
							t.Fatal("invalid static observation")
						}
						compiled := obs["compiled"] == true
						source := sources[row[2]]
						analysis := sema.AnalyzeAnonymous(index, source, api)
						program, compileErr := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if !compiled {
							if !analysis.HasErrors() {
								t.Fatalf("native rejected %q; Glade accepted %s", obs["problem"], row[2])
							}
							return
						}
						if analysis.HasErrors() || compileErr != nil {
							t.Fatalf("native compiled; Glade diagnostics=%v err=%v", analysis.Diagnostics, compileErr)
						}
						result, err := runner.execute(program)
						if err != nil {
							t.Fatal(err)
						}
						marker := "OBS|" + row[2] + "|"
						debug, ok := obs["debug"].(string)
						if !ok || len(result.Debug) != 1 || result.Debug[0] != marker+debug {
							t.Fatalf("org.tsv:%d native debug %v; Glade %v", line+2, obs["debug"], result.Debug)
						}
						return
					default:
						t.Fatal("unobserved route", key)
					}
					if err := json.Unmarshal([]byte(payload), &got); err != nil {
						t.Fatalf("missing JSON: %q: %v", payload, err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("org.tsv:%d native=%s; Glade=%s", line+2, row[3], payload)
					}
				})
			}
			if len(seen) != 172 {
				t.Fatalf("incomplete route matrix: %d", len(seen))
			}
		})
	}
}

// Pinned local answers where the native org holds state that project metadata
// cannot declare. Each entry names why Glade differs.
var localAnswers = func() map[string]any {
	// OT01, OT02: CustomNotificationType OrgOnlyNotice exists only in the org.
	// A SOQL lookup finds no local row, and a literal Id is indistinguishable
	// from an unknown Id, so the send reports an invalid type. Native returned.
	noRow := map[string]any{"stage": "mutation", "exceptionType": "System.QueryException", "exceptionMessage": "List has no rows for assignment to SObject"}
	unknownType := map[string]any{"stage": "send", "exceptionType": "System.HandledException", "exceptionMessage": "Invalid parameter value for: customNotifTypeId"}
	return map[string]any{
		"istest/OT01":    noRow,
		"anonymous/OT01": noRow,
		"anonymous/OT02": unknownType,
	}
}()
