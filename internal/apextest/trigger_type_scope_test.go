package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestTriggerTypeShadowsBrokenDependency(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"outer", "String box = 'x'; class C { Integer size() { return box.length(); } }", "Box>"},
		{"property", "String box = 'x'; Integer size { get { return box.length(); } }", "Box>"},
		{"parameter", "class C { Integer size(String box) { return box.length(); } }", "Box>"},
		{"loop", "class C { void read() { for (String box : new List<String>()) { box.length(); } } }", "Box>"},
		{"local", "class C { Integer size() { String box = 'x'; return box.length(); } }", "Box>"},
		{"afterLoop", "for (String box : new List<String>()) { box.length(); } class C { String read() { return Box.read(); } }", "Box>,Scope>Box"},
		{"afterMethod", "void f(String box) { box.length(); } class C { String read() { return Box.read(); } }", "Box>,Scope>Box"},
		{"forward", "Box b = new Box(); class Box { }", "Box>"},
		{"signature", "List<BOX> copy(List<Box> items) { return items; } class Box { }", "Box>"},
		{"nested", "class Other { Box b; }", "Box>,Scope>Box"},
		{"getter", "String prop { get { return Box.read(); } }", "Box>,Scope>Box"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "Box.cls"), "public class Box { public static String read() { Integer i = 'x'; return ''; } }")
			writeFile(t, filepath.Join(root, "Scope.trigger"), "trigger Scope on Account (before insert) { "+tc.body+" }")
			writeFile(t, filepath.Join(root, "PlainTest.cls"), "@IsTest private class PlainTest { @IsTest static void one() { insert new Account(Name='one'); } }")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
			var got []string
			for _, excluded := range run.ExcludedClasses {
				got = append(got, excluded.ClassName+">"+excluded.DependsOn)
			}
			if strings.Join(got, ",") != tc.want || run.Summary().Passed != 1 {
				t.Errorf("excluded %v, want %s, %s", got, tc.want, firstRunProblem(run))
			}
		})
	}
}

func TestTriggerTypeNamespace(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"pkg","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	dir := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(dir, "triggers/Stamp.trigger"), `trigger Stamp on Account (before insert) {
		String s = 'ok';
		String prop { get { return s; } }
		String suffix() { return '!'; }
		class Box {
			Box() { Trigger.new[0].Description = s; }
			String read() { return prop + suffix(); }
		}
		Box item = new Box();
		Trigger.new[0].Description += item.read();
	}`)
	writeFile(t, filepath.Join(dir, "classes/CheckStamp.cls"), `@IsTest private class CheckStamp {
		@IsTest static void one() {
			insert new Account(Name='one');
			System.assertEquals('okok!', [SELECT Description FROM Account].Description);
		}
	}`)
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprint(bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if run.Summary().Passed != 1 || len(run.ExcludedClasses) != 0 {
				t.Errorf("%+v %s %+v", run.Summary(), firstRunProblem(run), run.ExcludedClasses)
			}
		})
	}
}

func TestTriggerDeclarationWork(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 500; i++ {
		name := fmt.Sprintf("Stamp%d", i)
		body := "System.debug(Trigger.size);"
		if i%100 == 0 {
			body = "class Marker { }"
		}
		writeFile(t, filepath.Join(root, name+".trigger"), "trigger "+name+" on Account (before insert) { "+body+" }")
	}
	path := filepath.Join(root, "Helper.cls")
	writeFile(t, path, "public class Helper { public static void work() { } }")
	index := loadTestIndex(t, root)
	if len(index.Triggers) != 500 {
		t.Fatalf("triggers: %d", len(index.Triggers))
	}
	typed := 0
	for _, trigger := range index.Triggers {
		if trigger.TriggerSource().HasMembers() {
			typed++
		}
	}
	if typed != 5 {
		t.Fatalf("indexed %d declaration sets, want 5", typed)
	}
	projections := 0
	previous := apexast.SetSourceObserver(func(text string) {
		if strings.HasPrefix(text, "class ") && strings.Contains(text, "class Marker") {
			projections++
		}
	})
	defer apexast.SetSourceObserver(previous)
	cache := newSourceCache()
	methods := compileProjectMethods(index, cache)
	classes := compileProjectClasses(index, methods, cache)
	triggers, errs := compileProjectTriggers(index, cache)
	markers := 0
	for _, c := range classes {
		if strings.HasSuffix(c.Name, ".Marker") {
			markers++
		}
	}
	if len(errs) != 0 || len(triggers) != 500 || markers != 5 || projections > 5 {
		t.Errorf("full: %d triggers, %d types, %d projections, %v", len(triggers), markers, projections, errs)
	}
	if n := len(cache.triggerDeclarations); n != 5 || projections != 0 {
		t.Errorf("%d cached declaration sets, %d reparses", n, projections)
	}
	cache = newSourceCache()
	projections = 0
	include := runtimePatchOwnerSelector([]runtimePatchAffectedOwner{{Name: "Helper", Path: path}})
	methods = compileProjectMethodsWhere(index, include, cache)
	classes = compileProjectClassesWhere(index, methods, include, cache)
	if len(classes) != 1 || projections != 0 || len(cache.files) != 1 {
		t.Errorf("class patch: %d classes, %d projections, %d sources", len(classes), projections, len(cache.files))
	}
}

// Initializers and property events carry an owner, without a source position.
func TestTriggerCoverageOwner(t *testing.T) {
	root := t.TempDir()
	const body = `{
    public class Box {
        Integer n = 1;
        String label { get; set; }
    }
}`
	writeFile(t, filepath.Join(root, "Stamp.cls"), "public class Stamp "+body)
	writeFile(t, filepath.Join(root, "Stamp.trigger"), "trigger Stamp on Account (before insert) "+body)
	project := coverageProject(loadTestIndex(t, root), newSourceCache())
	for _, tc := range []struct{ owner, kind string }{
		{typesys.TriggerOwner("", "Stamp"), apexcov.KindTrigger},
		{"Stamp", apexcov.KindClass},
	} {
		r := apexcov.NewRecorder()
		r.CoverClassInit(tc.owner+".Box", false)
		r.CoverProperty(tc.owner+".Box", "label")
		lines := project.Resolve(r)
		if len(lines) != 1 {
			t.Errorf("%s touched %d components", tc.kind, len(lines))
		}
		for c, got := range lines {
			if c.Kind != tc.kind || fmt.Sprint(got) != "[3 4]" {
				t.Errorf("%s touched %s lines %v", tc.kind, c.Kind, got)
			}
		}
	}
}
