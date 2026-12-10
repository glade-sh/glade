package apextest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE testdata/conformance/test_runner_stacks/org.tsv records the message
// and stackTrace of every A30NativeOracle method at APIs 50.0 through 68.0. The
// class is rebuilt from the owned case table in the captured one-line-per-method
// layout, so each captured line number applies unchanged. Every row's stack
// text is checked: plain Apex frames, "External entry point" above the frame
// for Assert class failures, and "(System Code)" above the frame for
// Test.startTest()/Test.stopTest() state errors.
func TestTestRunnerNamedStackTraceConformance(t *testing.T) {
	var data struct {
		Declarations, TestHeads  map[string]string
		Resources, MetadataFiles map[string]string
		NativeCases              []struct{ ID, Code, Class string }
	}
	raw, err := os.ReadFile("testdata/conformance/test_runner.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	const class = "A30NativeOracle"
	var source strings.Builder
	source.WriteString(data.TestHeads[class])
	methods := 0
	for _, tc := range data.NativeCases {
		if tc.Class != class {
			continue
		}
		methods++
		fmt.Fprintf(&source, " @IsTest static void %s(){Object r; try{%s}catch(Exception e){r='EXC|'+e.getTypeName()+'|'+e.getMessage();} System.assert(false,'P|%s|'+String.valueOf(r));}\n", tc.ID, tc.Code, tc.ID)
	}
	source.WriteString("}\n")

	type nativeRow struct{ message, stack string }
	native := map[string]map[string]nativeRow{}
	rows, err := os.ReadFile("testdata/conformance/test_runner_stacks/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	unescape := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t")
	for i, line := range strings.Split(strings.TrimRight(string(rows), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 4 {
			t.Fatalf("org.tsv line %d: %d fields", i+1, len(fields))
		}
		if i == 0 {
			continue
		}
		if native[fields[0]] == nil {
			native[fields[0]] = map[string]nativeRow{}
		}
		if _, exists := native[fields[0]][fields[1]]; exists {
			t.Fatalf("org.tsv line %d: duplicate row for API %s, method %s", i+1, fields[0], fields[1])
		}
		native[fields[0]][fields[1]] = nativeRow{message: unescape.Replace(fields[2]), stack: unescape.Replace(fields[3])}
	}
	const firstAPI, lastAPI = 50, 68
	if len(native) != lastAPI-firstAPI+1 {
		t.Fatalf("captured %d APIs, want %d", len(native), lastAPI-firstAPI+1)
	}

	for version := firstAPI; version <= lastAPI; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			observed := native[api]
			shapes := map[string]int{}
			for _, row := range observed {
				head, _, more := strings.Cut(row.stack, "\n")
				if !more {
					head = ""
				}
				shapes[head]++
			}
			if len(observed) != methods || shapes["(System Code)"] != 4 ||
				shapes["External entry point"] != 30 || shapes[""] != methods-34 {
				t.Fatalf("captured %d rows for %d methods, shapes %v", len(observed), methods, shapes)
			}
			t.Setenv("GLADE_HOME", t.TempDir())
			t.Cleanup(EnableDiskCacheForTesting())
			t.Cleanup(InvalidateRuntimeCaches)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			classes := map[string]string{class: source.String()}
			for name, declaration := range data.Declarations {
				classes[name] = declaration
			}
			for name, body := range classes {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			for name, content := range data.Resources {
				path := filepath.Join(root, "force-app/main/default/staticresources", name+".resource")
				writeFile(t, path, content)
				writeFile(t, path+"-meta.xml", "<StaticResource><cacheControl>Private</cacheControl><contentType>text/csv</contentType></StaticResource>")
			}
			for path, content := range data.MetadataFiles {
				writeFile(t, filepath.Join(root, "force-app/main/default", path), content)
			}
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			InvalidateRuntimeCaches()
			run := Run(index, Options{SelectedClasses: []string{class}, Parallelism: 1})
			var report bytes.Buffer
			if err := testreport.WriteJSON(&report, run); err != nil {
				t.Fatal(err)
			}
			var decoded testreport.Run
			if err := json.Unmarshal(report.Bytes(), &decoded); err != nil {
				t.Fatal(err)
			}
			seen := 0
			for _, suite := range decoded.Suites {
				for _, tc := range suite.Cases {
					want, ok := observed[tc.MethodName]
					if !ok {
						t.Errorf("%s: no captured row", tc.MethodName)
						continue
					}
					seen++
					if tc.Problem == nil {
						t.Errorf("%s: passed, native failed with %q", tc.MethodName, want.message)
						continue
					}
					if tc.Problem.ApexStackTrace != want.stack {
						t.Errorf("%s stackTrace = %q, want %q", tc.MethodName, tc.Problem.ApexStackTrace, want.stack)
					}
					got := tc.Problem.Message
					if tc.Problem.Type != "" {
						got = tc.Problem.Type + ": " + got
					}
					if got != want.message {
						t.Errorf("%s message = %q, want %q", tc.MethodName, got, want.message)
					}
				}
			}
			if seen != methods {
				t.Errorf("reported %d methods, want %d", seen, methods)
			}
		})
	}
}
