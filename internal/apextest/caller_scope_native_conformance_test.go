package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const callerScopeEvidence = "testdata/conformance/caller-scope"

// callerScopeRows reads the native rows whose id starts with prefix, by API
// version and by the rest of the id.
func callerScopeRows(t *testing.T, prefix string) map[string]map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(callerScopeEvidence, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		name, ok := strings.CutPrefix(cells[0], prefix+".")
		if !ok {
			continue
		}
		if rows[cells[1]] == nil {
			rows[cells[1]] = make(map[string]string)
		}
		rows[cells[1]][name] = cells[3]
	}
	if len(rows) != 4 {
		t.Fatalf("%s: rows for %d API versions, want 4", prefix, len(rows))
	}
	return rows
}

// callerScopeProject writes the captured sources of one request at an API version.
func callerScopeProject(t *testing.T, request, api string) string {
	t.Helper()
	root := t.TempDir()
	sources, err := filepath.Glob(filepath.Join(callerScopeEvidence, request, "*.*"))
	if err != nil || len(sources) == 0 {
		t.Fatalf("no sources for %s: %v", request, err)
	}
	for _, path := range sources {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		name, kind := filepath.Base(path), "ApexClass"
		if strings.HasSuffix(name, ".trigger") {
			kind = "ApexTrigger"
		}
		writeFile(t, filepath.Join(root, name), string(data))
		writeFile(t, filepath.Join(root, name+"-meta.xml"), "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
	}
	return root
}

var callerScopeObserved = regexp.MustCompile(`OBS\|[^\n]*`)

func checkCallerScopeRequest(t *testing.T, request string, suites map[string]string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(callerScopeEvidence, "gaps.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	gaps := string(data)
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			run := Run(loadTestIndex(t, callerScopeProject(t, request, api)), Options{NoDiskCache: true})
			got := make(map[string]string)
			for _, suite := range run.Suites {
				for _, testCase := range suite.Cases {
					message := "passed"
					if testCase.Problem != nil {
						message = testCase.Problem.Message
					}
					got[suites[testCase.ClassName]+"."+testCase.MethodName] = message
				}
			}
			for _, prefix := range suites {
				for name, native := range callerScopeRows(t, prefix)[api] {
					want := callerScopeObserved.FindString(strings.ReplaceAll(native, `\n`, "\n"))
					message, ran := got[prefix+"."+name]
					observed := callerScopeObserved.FindString(message)
					if !ran {
						t.Errorf("%s.%s did not run", prefix, name)
					} else if strings.Contains(gaps, "\n"+prefix+"."+name+"\t") {
						if observed == want {
							t.Errorf("%s.%s matches native: remove it from gaps.tsv", prefix, name)
						}
					} else if observed != want {
						t.Errorf("%s.%s = %q, want %q", prefix, name, message, want)
					}
				}
			}
		})
	}
}

// A class sees none of the variables of the trigger, class method or
// anonymous block that calls it.
func TestNativeConformanceCallerScope(t *testing.T) {
	checkCallerScopeRequest(t, "callers", map[string]string{
		"TsgTrgTest": "trg", "TsgTopTest": "top", "TsgStatTest": "stat", "TsgInstTest": "inst",
	})
}

// A method declared in a trigger reads and writes the variables of the trigger.
func TestNativeConformanceTriggerMethodScope(t *testing.T) {
	checkCallerScopeRequest(t, "trigger-methods", map[string]string{"TsgsTest": "mhelper"})
	checkCallerScopeRequest(t, "trigger-methods-more", map[string]string{"TsgmTest": "methods"})
}

func TestNativeConformanceCallerScopeAnonymous(t *testing.T) {
	for api, rows := range callerScopeRows(t, "anon") {
		t.Run(api, func(t *testing.T) {
			index := loadTestIndex(t, callerScopeProject(t, "callers", api))
			org := orgFromIndex(index)
			org.APIVersion = api
			for name, want := range rows {
				source, err := os.ReadFile(filepath.Join(callerScopeEvidence, "callers", "anon", name+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				result, err := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program)
				if err != nil {
					t.Errorf("%s: %v", name, err)
				} else if len(result.Debug) != 1 || !strings.HasSuffix(result.Debug[0], want) {
					t.Errorf("%s = %q, want %q", name, result.Debug, want)
				}
			}
		})
	}
}

// A name that only the caller declares does not compile in the class.
func TestNativeConformanceCallerOnlyName(t *testing.T) {
	for name, body := range map[string]string{
		"onlyCaller":      "public class TsgOnly { public static String go() { return 'x' + onlyCaller; } }",
		"onlyCallerWrite": "public class TsgOnly { public static void go() { onlyCaller = 'x'; } }",
	} {
		for api, native := range callerScopeRows(t, "cls") {
			t.Run(name+"/"+api, func(t *testing.T) {
				const message = "Variable does not exist: onlyCaller"
				if !strings.Contains(native[name], message) {
					t.Fatalf("native row = %q", native[name])
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "TsgOnly.cls"), body)
				writeFile(t, filepath.Join(root, "TsgOnly.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				writeFile(t, filepath.Join(root, "TsgOnlyTest.cls"), "@IsTest private class TsgOnlyTest { @IsTest static void m() { String onlyCaller = 'L'; TsgOnly.go(); } }")
				writeFile(t, filepath.Join(root, "TsgOnlyTest.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
				if got := firstRunProblem(run); !strings.Contains(got, message) {
					t.Fatalf("problem = %q, want %q", got, message)
				}
			})
		}
	}
}
