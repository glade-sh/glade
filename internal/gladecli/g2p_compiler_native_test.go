package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

const gateCompilerEvidence = "internal/apextest/testdata/conformance/g2p_compiler/org.tsv"

type gateCompilerRow struct {
	line                                    int
	behavior, api, route, component, source string
	errors                                  []testreport.CompileProblem
}

func TestGateCompilerNativeEvidence(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("../..", gateCompilerEvidence))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if lines[0] != "case\tapi\troute\tcomponent\tsource_json\tdiagnostics_json" {
		t.Fatal("unexpected compiler evidence header")
	}
	byCase := map[string][]gateCompilerRow{}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 6 {
			t.Fatalf("%s:%d has %d columns", gateCompilerEvidence, i+2, len(fields))
		}
		row := gateCompilerRow{line: i + 2, behavior: fields[0], api: fields[1], route: fields[2], component: fields[3]}
		if err := json.Unmarshal([]byte(fields[4]), &row.source); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(fields[5]), &row.errors); err != nil {
			t.Fatal(err)
		}
		byCase[row.behavior] = append(byCase[row.behavior], row)
	}
	cases := strings.Fields("AuthAccountRead AuthAccountWrite AuthProfileRead AuthProfileWrite AuthMix AuthCommentLines AuthMultiple AuthOK EventParcel EventOther EventPackage EventOK CategoryOKCheck CategoryOKTest CategoryCheck0 CategoryCheck1 CategoryCheck2 CategoryCheck3 CategoryTest0 CategoryTest1 CategoryTest2 CategoryTest3 CategoryFirst BodyReject")
	if len(cases) != len(byCase) {
		t.Fatalf("captured %d cases, expected %d", len(byCase), len(cases))
	}
	for _, name := range cases {
		t.Run(name, func(t *testing.T) {
			rows := byCase[name]
			if len(rows) != 19 {
				t.Fatalf("expected all 19 source APIs, found %d", len(rows))
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			shape := `{"edition":"Developer"}`
			if strings.HasPrefix(name, "Category") || name == "BodyReject" {
				shape = `{"edition":"Developer","settings":{"knowledgeSettings":{"enableKnowledge":true}}}`
			}
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), shape)
			sources := make(map[string]string)
			for i, row := range rows {
				sources[row.component] = row.source
				if row.api != fmt.Sprintf("%d.0", 50+i) || row.component != fmt.Sprintf("Gate%s%d", name, 50+i) {
					t.Fatalf("unexpected component or source version on evidence line %d", row.line)
				}
				if row.route == "named-trigger" {
					file := filepath.Join(root, "force-app/main/default/triggers", row.component+".trigger")
					writeTestFile(t, file, row.source)
					writeTestFile(t, file+"-meta.xml", fmt.Sprintf("<ApexTrigger><apiVersion>%s</apiVersion><status>Active</status></ApexTrigger>", row.api))
				} else {
					writeNeighborOverrideClass(t, root, row.component, row.api, row.source)
				}
			}
			actual := make(map[string][]testreport.CompileProblem)
			if rows[0].route == "named-test" {
				actual = gateCompilerTestDiagnostics(t, root, rows)
			} else {
				var stdout bytes.Buffer
				_, err := runCheck(context.Background(), []string{"--project", root, "--no-cache", "--json"}, &stdout, io.Discard)
				if err != nil {
					t.Fatal(err)
				}
				var report struct {
					Diagnostics []struct {
						diagnostic.Diagnostic
						Line, Column int
					}
				}
				if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
					t.Fatal(err)
				}
				for _, d := range report.Diagnostics {
					if d.Severity == diagnostic.Error {
						if d.Range == nil {
							t.Fatalf("missing source range: %+v", d)
						}
						component := strings.TrimSuffix(filepath.Base(d.File), filepath.Ext(d.File))
						if d.Line != d.Range.Start.Line || d.Column != d.Range.Start.Column {
							t.Errorf("%s: JSON location %d:%d differs from range %+v", component, d.Line, d.Column, d.Range)
						}
						if name == "AuthMix" {
							field := strings.TrimPrefix(d.Message, "Variable does not exist: ")
							source := sources[component]
							offset := strings.Index(source, field)
							lines := apexast.NewLineMap(source)
							want := diagnostic.Range{Start: lines.Position(offset), End: lines.Position(offset + len(field))}
							if offset < 0 || *d.Range != want {
								t.Errorf("%s: physical range for %s = %+v, want %+v", component, field, *d.Range, want)
							}
						}
						caret := d.Range.Start
						if d.NativePosition != nil {
							caret = *d.NativePosition
						}
						actual[component] = append(actual[component], testreport.CompileProblem{Message: d.Message, Line: caret.Line, Column: caret.Column})
					}
				}
			}
			for _, row := range rows {
				t.Run(row.api, func(t *testing.T) {
					t.Logf("NATIVE %s %s:%d %s %s", row.behavior, gateCompilerEvidence, row.line, row.route, row.api)
					if !slices.Equal(row.errors, actual[row.component]) {
						t.Errorf("Salesforce %+v, Glade %+v", row.errors, actual[row.component])
					}
				})
				delete(actual, row.component)
			}
			if len(actual) > 0 {
				t.Errorf("unexpected additional compiler problems: %+v", actual)
			}
		})
	}
}

var gateCompileErrorLine = regexp.MustCompile(`^.*[/\\]([^/\\]+)\.cls:(\d+):(\d+): [A-Z_0-9]+: (.*)$`)

func gateCompilerTestDiagnostics(t *testing.T, root string, rows []gateCompilerRow) map[string][]testreport.CompileProblem {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"test", "--project", root, "--json", "--no-progress", "--read-only", "--no-cache", "--no-serve", "--parallelism", "1"}, &stdout, &stderr)
	var result struct {
		Tests []testreport.Case `json:"tests"`
		Data  testreport.Run    `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	wantExit, wantStatus := 0, testreport.StatusPass
	if len(rows[0].errors) > 0 {
		wantExit, wantStatus = 1, testreport.StatusCompileError
		if len(result.Data.ExcludedClasses) != len(rows) {
			t.Fatalf("got %d exclusions, want %d", len(result.Data.ExcludedClasses), len(rows))
		}
		for i, entry := range result.Data.ExcludedClasses {
			row := rows[i]
			first := testreport.CompileProblem{Message: entry.Message, Line: entry.Line, Column: entry.Column}
			if entry.ClassName != row.component || first != row.errors[0] {
				t.Errorf("%s: first exclusion problem = %+v, want %s %+v", entry.ClassName, first, row.component, row.errors[0])
			}
			if len(row.errors) > 1 && !slices.Equal(entry.Problems, row.errors) {
				t.Errorf("%s: structured problems = %+v, want %+v", row.component, entry.Problems, row.errors)
			}
		}
	}
	if code != wantExit || len(result.Tests) != len(rows) {
		t.Fatalf("Glade exit %d with %d tests; expected exit %d and %d tests (%s)", code, len(result.Tests), wantExit, len(rows), stderr.String())
	}
	for i, test := range result.Tests {
		if test.Status != wantStatus || test.ClassName != rows[i].component {
			t.Fatalf("unexpected result for %s: %+v", rows[i].component, test)
		}
	}
	actual := make(map[string][]testreport.CompileProblem)
	for _, test := range result.Tests {
		if wantStatus != testreport.StatusCompileError {
			continue
		}
		if test.Problem == nil {
			t.Fatal("Glade omitted compile diagnostics")
		}
		// Each test class has an independent dependency scope.
		for _, line := range strings.Split(test.Problem.ResultMessage(), "\n") {
			m := gateCompileErrorLine.FindStringSubmatch(line)
			if len(m) != 5 {
				t.Fatalf("unexpected compile diagnostic %q", line)
			}
			l, _ := strconv.Atoi(m[2])
			c, _ := strconv.Atoi(m[3])
			if m[1] != test.ClassName {
				t.Fatalf("unexpected cross-class compile diagnostic %q", line)
			}
			actual[m[1]] = append(actual[m[1]], testreport.CompileProblem{Message: m[4], Line: l, Column: c})
		}
	}
	return actual
}

// GATE2-05P puts an invalid method signature before an earlier body error,
// including in the primary error inherited by a dependent class.
func TestKnowledgeQueryPreservesDeclarationPriority(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","settings":{"knowledgeSettings":{"enableKnowledge":true}}}`)
	writeNeighborOverrideClass(t, root, "CategoryDependent", "67.0", `@IsTest private class CategoryDependent {
    @IsTest static void probe() { CategoryRoot.countRows(); }
}`)
	for _, tc := range []struct{ member, first string }{
		{"public static AbsentType broken() { return null; }", "Invalid type: AbsentType"},
		{"public static void broken(System.\nString value) {}", "Extra ')', at 'value'."},
		{"public static Integer broken() { return missingValue; }", "Invalid data category group name provided: Guides."},
	} {
		writeNeighborOverrideClass(t, root, "CategoryRoot", "67.0", `public class CategoryRoot {
    public static Integer countRows() {
        return [SELECT COUNT() FROM Knowledge__kav WHERE PublishStatus = 'Online' WITH DATA CATEGORY Guides__c AT General__c];
    }
    `+tc.member+`
}`)
		result := runSemaNativeTest(t, root, "CategoryDependent", 1)
		if result.Problem == nil || !strings.Contains(result.Problem.ResultMessage(), "Class CategoryRoot : "+tc.first) {
			t.Errorf("with %q, expected dependent to inherit %q: %+v", tc.member, tc.first, result.Problem)
		}
	}
}
