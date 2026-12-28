package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const triggerMethodsEvidence = "testdata/conformance/trigger-methods"

var triggerMethodsAPIs = []string{"50.0", "62.0", "67.0", "68.0"}

func triggerMethodsTable(t *testing.T, name string) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(triggerMethodsEvidence, name))
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n")[1:] {
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

// For result and diagnostic gaps the third column is the exact Glade answer.
type triggerMethodGap struct {
	kind, answer string
}

// triggerMethodsGaps lists the rows that Glade does not match yet, with what
// it does instead.
func triggerMethodsGaps(t *testing.T) map[string]triggerMethodGap {
	t.Helper()
	gaps := make(map[string]triggerMethodGap)
	for _, row := range triggerMethodsTable(t, "gaps.tsv") {
		gaps[row[0]] = triggerMethodGap{row[1], row[2]}
	}
	return gaps
}

func writeTriggerMethodsSource(t *testing.T, root, name, source, api string) {
	t.Helper()
	kind := "ApexClass"
	if strings.HasSuffix(name, ".trigger") {
		kind = "ApexTrigger"
	}
	writeFile(t, filepath.Join(root, name), source)
	writeFile(t, filepath.Join(root, name+"-meta.xml"), "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
}

// Every form of a method, a block variable, a nested type and a property that
// a trigger may declare, with its native answer.
func TestNativeConformanceTriggerMethods(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%t", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			checkTriggerMethods(t)
		})
	}
}

func checkTriggerMethods(t *testing.T) {
	gaps := triggerMethodsGaps(t)
	for _, api := range triggerMethodsAPIs {
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for _, row := range triggerMethodsTable(t, "org.tsv") {
				if row[1] == api {
					want[row[0]] = strings.ReplaceAll(row[3], `\n`, "\n")
				}
			}
			root := t.TempDir()
			files, err := filepath.Glob(filepath.Join(triggerMethodsEvidence, "run", "*.*"))
			if err != nil || len(files) == 0 {
				t.Fatalf("sources: %v", err)
			}
			for _, file := range files {
				source, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				writeTriggerMethodsSource(t, root, filepath.Base(file), string(source), api)
			}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			for _, excluded := range run.ExcludedClasses {
				t.Errorf("%s does not compile: %s", excluded.ClassName, excluded.Message)
			}
			if len(run.NotRun) != 0 {
				t.Errorf("not run: %+v", run.NotRun)
			}
			ran := 0
			for _, suite := range run.Suites {
				for _, testCase := range suite.Cases {
					ran++
					got := "passed"
					if testCase.Problem != nil {
						got = testCase.Problem.Message
					}
					native := want[testCase.MethodName]
					if gap, known := gaps[testCase.MethodName]; known {
						if gap.kind != "result" || got != gap.answer || native == "" || strings.HasSuffix(got, native) {
							t.Errorf("%s: got %q, recorded %q, native %q", testCase.MethodName, got, gap.answer, native)
						}
					} else if !strings.HasSuffix(got, native) || native == "" {
						t.Errorf("%s\n got %q\nwant %q", testCase.MethodName, got, want[testCase.MethodName])
					}
				}
			}
			if ran != 132 || ran != len(want) {
				t.Fatalf("%d forms ran for %d native rows, want 132", ran, len(want))
			}
		})
	}
}

// triggerMethodsCompile gives the answer of the compiler for one source: what
// the report says about the file, with the position of the error.
func triggerMethodsCompile(t *testing.T, name, source, host, api string) string {
	t.Helper()
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, name, source, api)
	if strings.HasSuffix(name, ".cls") {
		writeTriggerMethodsSource(t, root, "TmcOutsideHost.trigger", host, api)
	}
	writeTriggerMethodsSource(t, root, "TmcTest.cls", "@IsTest private class TmcTest { @IsTest static void one() { } }", api)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
	for _, excluded := range run.ExcludedClasses {
		if filepath.Base(excluded.File) == name {
			return fmt.Sprintf("%d:%d %s", excluded.Line, excluded.Column, excluded.Message)
		}
	}
	for _, source := range run.NotRun {
		if filepath.Base(source.File) == name {
			return "not run: " + source.Problems[0].Message
		}
	}
	if strings.HasSuffix(name, ".trigger") && !run.Summary().OK() {
		return "project: " + strings.ReplaceAll(firstRunProblem(run), root+string(filepath.Separator), "")
	}
	return "compiled"
}

// What the compiler accepts and refuses in a trigger, with the text and the
// position of the first error.
func TestNativeConformanceTriggerMethodsCompile(t *testing.T) {
	gaps := triggerMethodsGaps(t)
	sources := make(map[string]string)
	for _, row := range triggerMethodsTable(t, "compile-sources.tsv") {
		sources[row[0]] = strings.NewReplacer(`\\`, `\`, `\n`, "\n").Replace(row[1])
	}
	for _, api := range triggerMethodsAPIs {
		t.Run(api, func(t *testing.T) {
			for _, row := range triggerMethodsTable(t, "compile.tsv") {
				if row[1] != api {
					continue
				}
				name, want := row[0], row[3]
				got := triggerMethodsCompile(t, name, sources[name], sources["TmcOutsideHost.trigger"], api)
				gap, known := gaps[name]
				if line, text, ok := strings.Cut(got, ":0 "); ok {
					// The report has a line but no column.
					if _, native, _ := strings.Cut(want, " "); native == text && strings.HasPrefix(want, line+":") {
						got = want
					}
				}
				switch {
				case got == want:
					if known {
						t.Errorf("%s matches native: remove it from gaps.tsv", name)
					}
				case !known:
					t.Errorf("%s\n got %s\nwant %s", name, got, want)
				case gap.kind == "diagnostic":
					if got == "compiled" || want == "compiled" || got != gap.answer {
						t.Errorf("%s: got %s, recorded %s, native %s", name, got, gap.answer, want)
					}
				case gap.kind == "accepted" && got != "compiled",
					gap.kind == "text" && (got == "compiled" || want == "compiled"),
					gap.kind == "refused" && got == "compiled":
					t.Errorf("%s is no longer %s: got %s, native %s", name, gap.kind, got, want)
				}
			}
		})
	}
}

// The methods of a trigger count lines as the methods of a class do: the line
// of the name and the statements, not the parameters or an annotation.
func TestNativeConformanceTriggerMethodsCoverage(t *testing.T) {
	want := make(map[string]map[string]string)
	for _, row := range triggerMethodsTable(t, "coverage.tsv") {
		if want[row[1]] == nil {
			want[row[1]] = make(map[string]string)
		}
		want[row[1]][row[0]] = row[3] + " lines, not covered: " + row[4]
	}
	for api, triggers := range want {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			var forms strings.Builder
			for name := range triggers {
				source, err := os.ReadFile(filepath.Join(triggerMethodsEvidence, "run", name+".trigger"))
				if err != nil {
					t.Fatal(err)
				}
				writeTriggerMethodsSource(t, root, name+".trigger", string(source), api)
				form := strings.ToLower(name[3:4]) + name[4:]
				fmt.Fprintf(&forms, "  @IsTest static void %s() { try { insert new Account(Name = '%s'); } catch (DmlException e) { } }\n", form, form)
			}
			writeTriggerMethodsSource(t, root, "CoverTest.cls", "@IsTest private class CoverTest {\n"+forms.String()+"}", api)
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, CodeCoverage: true})
			if !run.Summary().OK() || run.Coverage == nil {
				t.Fatalf("summary = %+v, problem %s", run.Summary(), firstRunProblem(run))
			}
			seen := 0
			for _, component := range run.Coverage.Components {
				var lines []string
				for _, line := range component.UncoveredLines {
					lines = append(lines, fmt.Sprint(line))
				}
				seen++
				uncovered := strings.Join(lines, ",")
				if strings.HasSuffix(triggers[component.Name], " of them") {
					// This version of the API gives no line numbers.
					uncovered = fmt.Sprintf("%d of them", len(lines))
				}
				if got := fmt.Sprintf("%d lines, not covered: %s", component.TotalLines, uncovered); got != triggers[component.Name] {
					t.Errorf("%s = %s, want %s", component.Name, got, triggers[component.Name])
				}
			}
			if seen != len(triggers) {
				t.Fatalf("%d of %d triggers in the report", seen, len(triggers))
			}
		})
	}
}
