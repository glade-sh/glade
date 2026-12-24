package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

// Native ++ and -- in class code. Each case is one @IsTest class whose methods
// end in System.assert(false, 'OUT:...'), in the interpreter's own fault, or
// in a compile error.
//
// NATIVE a parameter or a final variable's object is an ordinary root testdata/conformance/increment-parameter-roots/org.tsv
// NATIVE the value of an element or indexed field increment testdata/conformance/increment-consumed-values/org.tsv
// NATIVE every assignable receiver testdata/conformance/increment-receivers/org.tsv
// NATIVE the field position decides a consumed increment testdata/conformance/increment-field-positions/org.tsv
// NATIVE a longer field path fails by the position of its first field testdata/conformance/increment-field-paths/org.tsv
// NATIVE what a held object does in every operation testdata/conformance/increment-held-values/org.tsv
// NATIVE a second write to a final field, and forward references testdata/conformance/increment-final-fields/org.tsv
// NATIVE static variables in the jobs of a test testdata/conformance/test-job-statics/org.tsv
// NATIVE the trigger runs of Test.loadData testdata/conformance/load-data-trigger-runs/org.tsv
// NATIVE a static count over the trigger runs of a test and its job testdata/conformance/static-count-trigger-runs/org.tsv
// NATIVE a class whose static code throws at its first use, and its second use testdata/conformance/static-initializer-failure/org.tsv
// NATIVE class objects as text and in String.join testdata/conformance/class-object-display/org.tsv
// NATIVE constructors, accessors, init blocks, loop headers, triggers testdata/conformance/increment-contexts/org.tsv
func TestIncrementNativeConformance(t *testing.T) {
	for _, dir := range []string{"increment-parameter-roots", "increment-consumed-values", "increment-receivers", "increment-contexts", "increment-field-positions", "increment-field-paths", "increment-held-values", "increment-final-fields", "test-job-statics", "static-initializer-failure", "load-data-trigger-runs", "static-count-trigger-runs", "class-object-display"} {
		t.Run(dir, func(t *testing.T) { runIncrementNativeRows(t, filepath.Join("testdata", "conformance", dir)) })
	}
}

// Separate native runs of one fault report different incident and cause numbers.
var incrementNativeFault = regexp.MustCompile(`(Internal Salesforce Error|Salesforce System Error): \S+ \(-?[0-9]+\) \(-?[0-9]+\)`)

// Each org run has its own class loader.
var classLoaderHash = regexp.MustCompile(`@[0-9a-f]+\b`)

// runIncrementNativeRows compares every row of org.tsv. A folder's gaps.tsv lists
// the answers that still differ, by class and method, with what Glade reports.
func runIncrementNativeRows(t *testing.T, dir string) {
	raw, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Source, Trigger string
		Resources           map[string]string // CSV files that Test.loadData reads
		Helper              bool              // a class other cases use; it has no rows
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	gaps := map[string]string{}
	if text, err := os.ReadFile(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(text)), "\n")[1:] {
			id, glade, _ := strings.Cut(line, "\t")
			gaps[id] = glade
		}
	}
	native := map[string]map[string][]string{}
	for _, row := range rows[1:] {
		if native[row[1]] == nil {
			native[row[1]] = map[string][]string{}
		}
		native[row[1]][row[0]] = row
	}
	for api, want := range native {
		t.Run(api, func(t *testing.T) {
			accepted, rejected := t.TempDir(), t.TempDir()
			for _, root := range []string{accepted, rejected} {
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			}
			for _, c := range cases {
				row := want[c.ID]
				if row == nil && !c.Helper {
					continue
				}
				roots := []string{accepted}
				if c.Helper {
					roots = []string{accepted, rejected}
				} else if row[3] == "false" {
					roots = []string{rejected}
				}
				for _, root := range roots {
					class := filepath.Join(root, "force-app", "main", "default", "classes", c.ID+".cls")
					writeFile(t, class, c.Source)
					writeFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
					if c.Trigger != "" {
						name := strings.TrimSuffix(c.ID, "Test")
						if c.Resources != nil {
							name = strings.Fields(c.Trigger)[1]
						}
						trigger := filepath.Join(root, "force-app", "main", "default", "triggers", name+".trigger")
						writeFile(t, trigger, c.Trigger)
						writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion></ApexTrigger>")
					}
				}
			}
			for _, c := range cases {
				for name, text := range c.Resources {
					resource := filepath.Join(accepted, "force-app", "main", "default", "staticresources", name)
					writeFile(t, resource+".csv", text)
					writeFile(t, resource+".resource-meta.xml", "<StaticResource><cacheControl>Public</cacheControl><contentType>text/csv</contentType></StaticResource>")
				}
			}
			firstError := func(root string) map[string]string {
				got := map[string]string{}
				for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if id := strings.TrimSuffix(filepath.Base(d.File), ".cls"); got[id] == "" {
						got[id] = d.Message
						if d.NativeMessage != "" {
							got[id] = d.NativeMessage
						}
					}
				}
				return got
			}
			refused, broken := firstError(rejected), firstError(accepted)
			got := map[string]map[string]string{}
			for _, suite := range Run(loadTestIndex(t, accepted), Options{NoDiskCache: true, Parallelism: 1}).Suites {
				for _, c := range suite.Cases {
					if got[c.ClassName] == nil {
						got[c.ClassName] = map[string]string{}
					}
					got[c.ClassName][c.MethodName] = "Pass"
					if c.Problem != nil {
						got[c.ClassName][c.MethodName] = "Fail " + c.Problem.Message
					}
				}
			}
			for id, row := range want {
				if row[3] == "false" {
					if message := strings.TrimPrefix(row[4], id+": "); refused[id] != message {
						t.Errorf("%s: native rejects with %q; Glade reports %q", id, message, refused[id])
					}
					continue
				}
				if broken[id] != "" {
					t.Errorf("%s: native compiles; Glade reports %q", id, broken[id])
					continue
				}
				for method, message := range incrementNativeOutcomes(row[4]) {
					// The runner reports an exception's type apart from its message.
					message = regexp.MustCompile(`^Fail (?:System\.\w+|(?:\w+\.)?\w*Exception): `).ReplaceAllString(message, "Fail ")
					actual := strings.TrimRight(got[id][method], " ") // The capture trims each outcome.
					if strings.Contains(message, `\n`) {
						actual = strings.ReplaceAll(actual, "\n", `\n`) // as org.tsv writes a line break
					}
					message = classLoaderHash.ReplaceAllString(message, "@<hash>")
					actual = classLoaderHash.ReplaceAllString(actual, "@<hash>")
					if incrementNativeFault.MatchString(message) {
						message, actual = incrementNativeFault.ReplaceAllString(message, "$1"), incrementNativeFault.ReplaceAllString(actual, "$1")
					}
					gap, declared := gaps[id+"."+method]
					if declared && actual == message {
						t.Errorf("%s.%s: Glade now matches the native answer; remove it from gaps.tsv", id, method)
					}
					if actual != message && !(declared && actual == gap) {
						t.Errorf("%s.%s: native %q; Glade %q", id, method, message, actual)
					}
				}
			}
		})
	}
}

// incrementNativeOutcomes splits "a=Pass; b=Fail message" at each method name.
func incrementNativeOutcomes(outcome string) map[string]string {
	outcomes := map[string]string{}
	starts := regexp.MustCompile(`(?:^|; )(\w+)=(?:Pass|Fail )`).FindAllStringSubmatchIndex(outcome, -1)
	for i, start := range starts {
		end := len(outcome)
		if i+1 < len(starts) {
			end = starts[i+1][0]
		}
		outcomes[outcome[start[2]:start[3]]] = outcome[start[3]+1 : end]
	}
	return outcomes
}
