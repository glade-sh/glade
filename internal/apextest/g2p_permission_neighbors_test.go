package apextest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNativePermissionQueryNeighbors(t *testing.T) {
	const dir = "testdata/conformance/g2p_permission_projection"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type probe struct {
		name, input string
	}
	var groups []string
	cases := map[string][]probe{}
	for _, line := range strings.Split(strings.TrimSpace(read("cases.tsv")), "\n")[1:] {
		c := strings.Split(line, "\t")
		if len(c) != 5 {
			t.Fatal("invalid case", line)
		}
		group := c[0]
		if len(cases[group]) == 0 {
			groups = append(groups, group)
		}
		argument := strings.ReplaceAll(strings.Join(c[2:], "~"), "'", "\\'")
		cases[group] = append(cases[group], probe{c[1], "'" + argument + "'"})
	}
	type observation struct {
		outcome string
		line    int
	}
	native := map[string]observation{}
	for i, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		c := strings.Split(line, "\t")
		if len(c) != 5 {
			t.Fatal("invalid native row", i+2)
		}
		key := strings.Join(c[:4], "/")
		if native[key].line != 0 {
			t.Fatal("duplicate native row", i+2)
		}
		native[key] = observation{c[4], i + 2}
	}

	template := read("body.apex")
	const marker = "G2RESULT|"
	const report = "System.assert(false, 'G2RESULT|' + String.join(outcomes, '|'));"
	body := func(group, terminal string) string {
		var args []string
		for _, c := range cases[group] {
			args = append(args, c.input)
		}
		query := "Database.query(query)"
		if group == "access" {
			query = "(mode == 'user' ? Database.query(query, AccessLevel.USER_MODE) : Database.query(query, AccessLevel.SYSTEM_MODE))"
		}
		return strings.NewReplacer("/* G2_CASES */", strings.Join(args, ",\n"), "/* G2_QUERY */", query, "/* G2_REPORT */", terminal).Replace(template)
	}
	groupsByRoute := map[string][]string{
		"anonymous": groups, "istest": groups,
		"saved": {"projection"}, "trigger": {"projection"},
	}
	expected := make(map[string]bool)
	for v := 50; v <= 68; v++ {
		for route, routeGroups := range groupsByRoute {
			for _, group := range routeGroups {
				for _, c := range cases[group] {
					key := fmt.Sprintf("%d.0/%s/%s/%s", v, route, group, c.name)
					if expected[key] || native[key].line == 0 {
						t.Fatalf("duplicate case or missing native observation for %s", key)
					}
					expected[key] = true
				}
			}
		}
	}
	if len(expected) != 3420 || len(native) != len(expected) {
		t.Fatalf("native matrix has %d rows for %d cases, expected 3420", len(native), len(expected))
	}
	seen := make(map[string]bool)
	selectedRows := 0
	for v := 50; v <= 68; v++ {
		api := strconv.Itoa(v) + ".0"
		t.Run(api, func(t *testing.T) {
			suffix := strconv.Itoa(v)
			saved := "G2PermissionSaved" + suffix
			trigger := "G2PermissionTrigger" + suffix
			mainClass, accessClass := "G2PermissionMain"+suffix, "G2PermissionAccess"+suffix
			methods := map[string]string{}
			for _, g := range groups {
				class := mainClass
				if g == "access" {
					class = accessClass
				}
				methods[class] += "@IsTest static void " + g + "Probe() {\n" + body(g, report) + "\n}\n"
			}
			classes := map[string]string{saved: "public class " + saved + " { public static void probe() {\n" + body("projection", report) + "\n} }"}
			for class, src := range methods {
				classes[class] = "@IsTest private class " + class + " {\n" + src + "}\n"
			}
			triggerBody := "trigger " + trigger + " on Account (before insert) { if (Trigger.new[0].Name == '" + trigger + "') {\n" + body("projection", "Trigger.new[0].addError('G2RESULT|' + String.join(outcomes, '|'));") + "\n} }"
			index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{
				triggers: map[string]string{trigger: triggerBody}, scratchDefinition: `{"edition":"Enterprise"}`,
			})
			writeFile(t, filepath.Join(index.Project.Root, "force-app/main/default/permissionsets/G2Standalone097.permissionset-meta.xml"), "<PermissionSet><label>G2 Standalone 097</label></PermissionSet>")
			index = loadTestIndex(t, index.Project.Root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("Salesforce deployed the project at %s; Glade diagnostics: %v %v", api, index.Diagnostics, analysis.Diagnostics)
			}
			org := capturedFixtureOrg(t, index, api)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			triggers, failures := compileProjectTriggers(index)
			if len(failures) != 0 || len(triggers) != 1 {
				t.Fatalf("trigger compilation: %v", failures)
			}
			if err := runner.base.RegisterTrigger(triggers[0]); err != nil {
				t.Fatal(err)
			}
			testCases := Discover(index, Options{SelectedClasses: []string{mainClass, accessClass}})
			named, methodErrors := compileTestMethods(testCases)
			programs, programErrors := compileTestInvokePrograms(testCases)
			if len(testCases) != len(groups) || len(methodErrors) != 0 || len(programErrors) != 0 {
				t.Fatalf("test compilation: %d methods, %v %v", len(testCases), methodErrors, programErrors)
			}

			for _, route := range []string{"anonymous", "istest", "saved", "trigger"} {
				for _, g := range groupsByRoute[route] {
					t.Run(route+"/"+g, func(t *testing.T) {
						selectedRows += len(cases[g])
						machine := runner.newMachine()
						var execErr error
						if route == "istest" {
							machine.EnableTestContext()
							for _, c := range testCases {
								if c.MethodName != g+"Probe" {
									continue
								}
								key := testCaseKey(c)
								if err := machine.RegisterMethod(named[key]); err != nil {
									t.Fatal(err)
								}
								_, execErr = machine.ExecuteInClass(programs[key], c.ClassName)
							}
						} else {
							source := body(g, report)
							switch route {
							case "saved":
								source = saved + ".probe();"
							case "trigger":
								source = fmt.Sprintf("Database.SaveResult result=Database.insert(new Account(Name='%s'),false); System.assert(false,result.getErrors()[0].getMessage());", trigger)
							}
							if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
								t.Fatalf("Salesforce compiled the anonymous body at %s; Glade diagnostics: %v", api, analysis.Diagnostics)
							}
							p, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
							if err != nil {
								t.Fatal(err)
							}
							_, execErr = machine.Execute(p)
						}
						var fault *vm.RuntimeError
						if !errors.As(execErr, &fault) {
							t.Fatalf("missing native observation: %v", execErr)
						}
						got := []string{fault.Type}
						if strings.HasSuffix(fault.Type, "AssertException") {
							_, values, ok := strings.Cut(fault.ExceptionMessage(), marker)
							if !ok {
								t.Fatal(fault.ExceptionMessage())
							}
							got = strings.Split(values, "|")
						}
						if len(got) != len(cases[g]) {
							t.Fatalf("incomplete observation: %v", fault)
						}
						for i, c := range cases[g] {
							key := strings.Join([]string{api, route, g, c.name}, "/")
							want, ok := native[key]
							if !ok {
								t.Fatalf("missing native capture for %s", key)
							}
							seen[key] = true
							citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", c.name, dir, want.line, route, api)
							if got[i] != want.outcome {
								t.Errorf("%s: native=%s Glade=%s", citation, want.outcome, got[i])
							}
						}
					})
				}
			}
		})
	}
	if !t.Failed() && len(seen) != selectedRows {
		t.Errorf("replayed %d of %d native observations", len(seen), selectedRows)
	}
}
