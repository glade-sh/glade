package apextest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestTriggerTypeDisplayNames(t *testing.T) {
	const api = "68.0"
	const file = "Parcel.trigger"
	root := t.TempDir()
	writeTriggerMethodsSource(t, root, file, `trigger Parcel on Account (before insert) {
    interface Reader {}
    class Box {
        public String label = 'sample';
        public void show() {
            System.debug(this);
            System.debug(String.valueOf(this));
            System.debug(JSON.serialize(this));
        }
    }
    Box item = new Box();
    List<Box> items = new List<Box>{item};
    Type token = Reader.class;
    Map<List<Type>,Integer> tokens = new Map<List<Type>,Integer>{new List<Type>{Box.class} => 1};
    Map<Box,Integer> boxes = new Map<Box,Integer>{item => 2};
    System.debug(token.getName());
    try { token.newInstance(); }
    catch (Exception e) {
        System.debug(e.getMessage());
        System.debug(e.getStackTraceString());
    }
    item.show();
}`, api)
	writeTriggerMethodsSource(t, root, "ParcelTest.cls", `@IsTest private class ParcelTest {
    @IsTest static void runIt() { insert new Account(Name='one'); }
}`, api)
	check := func(route string, v any) {
		t.Helper()
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(route, err)
		}
		if strings.Contains(string(data), "@trigger") {
			pos := strings.Index(string(data), "@trigger")
			t.Errorf("%s: %s", route, data[max(0, pos-60):min(len(data), pos+80)])
		}
	}
	msg := triggerMethodsCompile(t, "Broken.trigger", "trigger Broken on Account (before insert) { class Box { void show() { missing(); } } }", "", api)
	if msg == "compiled" {
		t.Fatal("expected a diagnostic")
	}
	check("compile", msg)
	index := loadTestIndex(t, root)
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprint(bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			run := Run(index, Options{NoDiskCache: true, CodeCoverage: true, Parallelism: 1})
			if run.Summary().Passed != 1 || len(run.ExcludedClasses) != 0 || run.Coverage == nil || len(run.Coverage.Components) != 1 || run.Coverage.Components[0].Name != "Parcel" {
				t.Fatalf("%+v %+v %s", run.Summary(), run.ExcludedClasses, firstRunProblem(run))
			}
			check("coverage", run.Coverage)
			machine, err := NewProjectRuntimeForRequest(index)
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			machine.SetOrg(&org)
			machine.SetTraceEnabled(true)
			paused := false
			machine.SetDebugHooks(vm.DebugHooks{Breakpoints: []vm.DebugBreakpoint{{File: file, Line: 16}}, OnPause: func(p vm.DebugPause) vm.DebugAction {
				paused = true
				check("debugger", p)
				check("local type", p.Vars["item"].Type)
				check("local value", p.Vars["item"].String())
				for _, name := range []string{"tokens", "boxes"} {
					if len(p.Vars[name].Coll.GetMap()) != 1 {
						t.Errorf("missing %s map", name)
					}
				}
				if p.Vars["item"].Type == "" || len(p.Vars["items"].Coll.GetList()) != 1 {
					t.Error("missing debugger values")
				}
				return vm.DebugActionContinue
			}})
			program, err := vm.CompileAnonymousWithOptions("insert new Account(Name='one');", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if !paused || len(result.Trace) == 0 || len(result.Debug) != 6 {
				t.Fatalf("pause %t, trace %d, log %q", paused, len(result.Trace), result.Debug)
			}
			for i, want := range []string{"Parcel.Reader", "Parcel.Reader cannot be constructed", "Trigger.Parcel", "sample", "sample", `"label":"sample"`} {
				if !strings.Contains(result.Debug[i], want) {
					t.Errorf("log %d = %q, want %q", i, result.Debug[i], want)
				}
			}
			check("logs", result.Debug)
			check("trace", result.Trace)
			check("result", result)
		})
	}
}
