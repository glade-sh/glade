package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestReplayDescribeAssignmentNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/replay_describe"
	dir := filepath.Join(fixture, "assignments", "ordinary_controls")
	capture := readFixtureFile(t, filepath.Join(dir, "RUN-FACTS.txt"))
	source := readFixtureFile(t, filepath.Join(fixture, "ordinary_controls.json"))
	raw := readFixtureFile(t, filepath.Join(dir, "org.tsv"))
	permission := readFixtureFile(t, filepath.Join(dir, "api59.permissionset-meta.xml"))
	for _, entry := range []string{
		"native_complete=true",
		fmt.Sprintf("fixture_sha256=%x", sha256.Sum256([]byte(source))),
		fmt.Sprintf("org_tsv_sha256=%x", sha256.Sum256([]byte(raw))),
		fmt.Sprintf("permission_sha256:59.0=%x", sha256.Sum256([]byte(permission))),
	} {
		if !slices.Contains(strings.Split(capture, "\n"), entry) {
			t.Fatalf("native assignment capture is missing %s", entry)
		}
	}

	var data struct {
		APIVersions []string            `json:"apiVersions"`
		Rows        []replayDescribeRow `json:"rows"`
	}
	if err := json.Unmarshal([]byte(source), &data); err != nil {
		t.Fatal(err)
	}

	reader := csv.NewReader(strings.NewReader(raw))
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], "\t") != "source_api\tconfiguration\troute\tcase_id\toutcome\tresult" {
		t.Fatal("unexpected native assignment columns")
	}
	type cell struct {
		configuration, route, id string
	}
	byAPI := map[string]map[cell]replayDescribeExpected{}
	for _, row := range rows[1:] {
		api := row[0]
		major, ok := apexversion.Major(api)
		if !ok || major < 50 || major > 68 || api != fmt.Sprintf("%d.0", major) {
			t.Fatalf("unexpected source API %q", api)
		}
		key := cell{row[1], row[2], row[3]}
		if byAPI[api] == nil {
			byAPI[api] = map[cell]replayDescribeExpected{}
		}
		if _, exists := byAPI[api][key]; exists {
			t.Fatalf("duplicate native assignment for %s/%s/%s/%s", api, key.configuration, key.route, key.id)
		}
		want := replayDescribeExpected{Outcome: row[4], Value: row[5]}
		switch want.Outcome {
		case "runtime":
			if !json.Valid([]byte(want.Value)) {
				t.Fatalf("invalid native assignment payload for %s/%s/%s/%s", api, key.configuration, key.route, key.id)
			}
		case "reject":
			if err := json.Unmarshal([]byte(want.Value), &want); err != nil || want.Primary == "" {
				t.Fatalf("invalid native assignment rejection for %s/%s/%s/%s", api, key.configuration, key.route, key.id)
			}
		default:
			t.Fatalf("unexpected native assignment outcome %q", want.Outcome)
		}
		byAPI[api][key] = want
	}

	apis := make([]string, 0, len(byAPI))
	for api := range byAPI {
		apis = append(apis, api)
	}
	slices.Sort(apis)
	if !slices.Contains(strings.Split(capture, "\n"), "source_apis="+strings.Join(apis, ",")) {
		t.Fatal("native assignment source APIs do not match the retained rows")
	}
	for _, api := range apis {
		cells := byAPI[api]
		if len(cells) != 4*len(data.Rows) {
			t.Fatalf("API %s has %d native assignments, want %d", api, len(cells), 4*len(data.Rows))
		}
		for _, row := range data.Rows {
			for _, configuration := range []string{"assigned", "unassigned"} {
				for _, route := range []string{"anonymous", "isTest"} {
					if _, exists := cells[cell{configuration, route, row.ID}]; !exists {
						t.Fatalf("missing native assignment for %s/%s/%s/%s", api, configuration, route, row.ID)
					}
				}
			}
		}
		historical := slices.Contains(data.APIVersions, api)
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			access := "C168A" + api[:2] + "00000000Access"
			metadata := strings.ReplaceAll(permission, "C168A59", "C168A"+api[:2])
			root := replayDescribeProject(t, api, nil)
			writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets", access+".permissionset-meta.xml"), metadata)
			anonymous := loadTestIndex(t, root)

			classes := map[string]string{}
			var names []string
			for _, row := range data.Rows {
				source := row.Routes["isTest"]
				for name, text := range source.Classes {
					classes[name] = text
					names = append(names, name)
				}
			}
			named := loadTestIndex(t, replayDescribeProject(t, api, classes))
			namedDiagnostics := append(append([]diagnostic.Diagnostic{}, named.Diagnostics...), sema.Analyze(named).Diagnostics...)
			if analysis := sema.Analyze(anonymous); anonymous.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native anonymous setup accepted; Glade diagnostics=%v %v", anonymous.Diagnostics, analysis.Diagnostics)
			}
			cases := Discover(named, Options{SelectedClasses: names, SelectedMethod: "observe"})
			if len(cases) != len(data.Rows) {
				t.Fatalf("native assignment test cases=%d, want %d", len(cases), len(data.Rows))
			}
			keys := map[string]string{}
			for _, tc := range cases {
				keys[tc.ClassName] = testCaseKey(tc)
			}
			methods, methodErrors := compileTestMethodsForIndex(&named, cases)
			programs, programErrors := compileTestInvokePrograms(cases)
			for _, configuration := range []string{"assigned", "unassigned"} {
				t.Run(configuration, func(t *testing.T) {
					org := projectConformanceOrg(t, anonymous, api)
					if configuration == "assigned" {
						assignCapturedPermissionSets(t, &org, access)
					}
					interactive := newConformanceRunner(t, anonymous, conformanceRunnerOptions{Org: &org, LinkProject: true})
					saved := newConformanceRunner(t, named, conformanceRunnerOptions{Org: &org, LinkProject: true})
					for _, row := range data.Rows {
						if historical && (configuration != "unassigned" || row.ID != "C168RP_075" && row.ID != "C168RP_077") {
							continue
						}
						t.Run("anonymous/"+row.ID, func(t *testing.T) {
							want := cells[cell{configuration, "anonymous", row.ID}]
							body := replayDescribeBind(row.Routes["anonymous"].Anonymous, api)
							machine := interactive.newMachine()
							_, analysis := sema.AnalyzeAnonymousWithFieldVisibility(anonymous, body, api, machine.AnonymousPolicyHiddenFields(api, body), machine.AnonymousConstructorFieldHidden, machine.Org)
							program, compileErr := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
							replayDescribeCompile(t, want, analysis.Diagnostics, compileErr)
							if want.Outcome == "reject" && (row.ID == "C168RP_075" || row.ID == "C168RP_077" && apexversion.Before(api, 62)) {
								if len(analysis.Diagnostics) == 0 {
									t.Fatal("missing semantic rejection")
								}
								first := analysis.Diagnostics[0]
								if row.ID == "C168RP_075" && first.Code != "GLADESEMA027" {
									t.Fatalf("expected a field access diagnostic, got %+v", first)
								}
								if first.NativeMessage != want.Primary || first.Range == nil ||
									fmt.Sprint(first.Range.Start.Line) != want.Line || fmt.Sprint(first.Range.Start.Column) != want.Column {
									t.Fatalf("native %s:%s %s; Glade %+v", want.Line, want.Column, want.Primary, first)
								}
							}
							if want.Outcome == "reject" {
								return
							}
							_, execErr := machine.Execute(program)
							replayDescribeValue(t, row.ID, want, execErr, nil)
						})
						if historical {
							continue
						}
						t.Run("isTest/"+row.ID, func(t *testing.T) {
							want := cells[cell{configuration, "isTest", row.ID}]
							source := row.Routes["isTest"]
							if len(source.Tests) != 1 || keys[source.Tests[0]] == "" {
								t.Fatal("one captured test class required")
							}
							name := source.Tests[0]
							key := keys[name]
							var diagnostics []diagnostic.Diagnostic
							for _, item := range namedDiagnostics {
								if filepath.Base(item.File) == name+".cls" {
									diagnostics = append(diagnostics, item)
								}
							}
							replayDescribeCompile(t, want, diagnostics, methodErrors[key])
							if want.Outcome == "reject" {
								return
							}
							if programErrors[key] != nil {
								t.Fatal(programErrors[key])
							}
							machine := saved.newMachine()
							if err := machine.RegisterMethod(methods[key]); err != nil {
								t.Fatal(err)
							}
							machine.EnableTestContext()
							_, execErr := machine.ExecuteTestInClass(programs[key], name)
							replayDescribeValue(t, row.ID, want, execErr, nil)
						})
					}
				})
			}
		})
	}
}
