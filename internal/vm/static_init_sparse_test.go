package vm

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/ir"
)

func TestRegisterClassKeepsStaticInitializationStateSparse(t *testing.T) {
	machine := New(nil)
	for i := 0; i < 5000; i++ {
		if err := machine.RegisterClass(Class{Name: fmt.Sprintf("Unused%04d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(machine.staticInitState); got != 0 {
		t.Fatalf("registered unused classes created %d initialization-state entries, want 0", got)
	}
}

func TestCloneRuntimeStartsWithSparseStaticInitializationState(t *testing.T) {
	template := New(nil)
	if err := template.RegisterClass(Class{Name: "Done"}); err != nil {
		t.Fatal(err)
	}
	if err := template.RegisterClass(Class{Name: "Running"}); err != nil {
		t.Fatal(err)
	}
	template.staticInitState = map[string]staticInitState{
		"Done":    staticInitDone,
		"Running": staticInitRunning,
	}

	clone := template.CloneRuntime(nil)
	if got := len(clone.staticInitState); got != 0 {
		t.Fatalf("clone copied %d template initialization-state entries, want 0", got)
	}
}

func TestStaticInitializationStateUsesOneCanonicalAliasKey(t *testing.T) {
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "Worker", Namespace: "pkg"}); err != nil {
		t.Fatal(err)
	}
	if err := machine.ensureClassInitialized("Worker"); err != nil {
		t.Fatal(err)
	}
	if err := machine.ensureClassInitialized("pkg.Worker"); err != nil {
		t.Fatal(err)
	}
	if got := len(machine.staticInitState); got != 1 {
		t.Fatalf("alias initialization created %d state entries, want 1", got)
	}
	if got := machine.staticInitState["pkg.Worker"]; got != staticInitDone {
		t.Fatalf("canonical state = %v, want done", got)
	}
	if _, ok := machine.staticInitState["Worker"]; ok {
		t.Fatal("short alias has a duplicate initialization-state entry")
	}
}

// NATIVE static code that threw does not run again
// apextest/testdata/conformance/static-initializer-order/org.tsv ThrTwice, ThrFirst
func TestStaticInitializerRunsOnceWhenItFails(t *testing.T) {
	fail, err := CompileAnonymous("Date.valueOf();")
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "Broken",
		StaticInitializers: []Method{{
			Name:      "Broken.<static_init>",
			ClassName: "Broken",
			IsStatic:  true,
			Program:   fail,
		}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.ensureClassInitialized("Broken"); err == nil {
		t.Fatal("initializer succeeded, want failure")
	}
	first := machine.staticFailures["Broken"]
	// No statement of Apex has ended with the error: the next lookup gets it too.
	err = machine.ensureClassInitialized("Broken")
	if err == nil || machine.staticFailures["Broken"] != first {
		t.Fatalf("second lookup: error %v, want the first one without another run", err)
	}
	if machine.seeStaticFailures(errors.New("another error")); machine.ensureClassInitialized("Broken") == nil {
		t.Fatal("another error counts as the error of the static code")
	}
	machine.seeStaticFailures(fmt.Errorf("wrapped: %w", err))
	if err := machine.ensureClassInitialized("Broken"); err != nil {
		t.Fatalf("a statement ended with the error, the class still raises %v", err)
	}
	// A new transaction and a new test method start anew.
	if clone := machine.CloneRuntime(nil); len(clone.staticFailures) != 0 || clone.ensureClassInitialized("Broken") == nil {
		t.Fatal("the clone kept the state of the class")
	}
	if err := machine.ResetStatics(); err != nil || len(machine.staticFailures) != 0 || machine.ensureClassInitialized("Broken") == nil {
		t.Fatalf("the reset kept the state of the class: %v", err)
	}
}

func TestNamespacedRegistrationDoesNotResetLocalCanonicalStaticState(t *testing.T) {
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "Shared"}); err != nil {
		t.Fatal(err)
	}
	if err := machine.ensureClassInitialized("Shared"); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "Shared", Namespace: "pkg", Dependency: true}); err != nil {
		t.Fatal(err)
	}
	if got := machine.staticInitState["Shared"]; got != staticInitDone {
		t.Fatalf("local canonical state = %v, want done", got)
	}
	if _, ok := machine.staticInitState["pkg.Shared"]; ok {
		t.Fatal("new dependency class allocated an initialization-state entry")
	}
}

func BenchmarkSparseStaticInitClone(b *testing.B) {
	for _, classCount := range []int{1, 100, 5000} {
		b.Run(fmt.Sprintf("classes_%d", classCount), func(b *testing.B) {
			template := New(nil)
			for i := 0; i < classCount; i++ {
				if err := template.RegisterClass(Class{Name: fmt.Sprintf("Class%04d", i)}); err != nil {
					b.Fatal(err)
				}
			}
			template.FreezeClassLookup()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				clone := template.CloneRuntime(nil)
				if len(clone.staticInitState) != 0 {
					b.Fatalf("clone state entries = %d, want 0", len(clone.staticInitState))
				}
			}
		})
	}
}

// A class registered again is initialized again while it keeps the values of
// the earlier run. The second run is not a second write to the final fields;
// a second write inside one run still is.
// NATIVE final statics keep their value through a queueable and a future call
// apextest/testdata/conformance/increment-final-fields/org.tsv UxQueue, UxFuture
func TestStaticInitializersRunAgainOverFinalFields(t *testing.T) {
	for body, wantErr := range map[string]string{
		"LABEL = 'a' + 1; NAMES = new List<String>{LABEL};":     "",
		"LABEL = 'a'; LABEL = 'b'; NAMES = new List<String>();": "Final variable has already been initialized",
	} {
		program, err := CompileAnonymous(body)
		if err != nil {
			t.Fatal(err)
		}
		machine := New(nil)
		if err := machine.RegisterClass(Class{
			Name: "Constants",
			StaticFields: map[string]Field{
				"LABEL": {Name: "LABEL", Type: "String", Static: true, Modifiers: []string{"static", "final"}},
				"NAMES": {Name: "NAMES", Type: "List<String>", Static: true, Modifiers: []string{"static", "final"}},
				"SEEN":  {Name: "SEEN", Type: "Set<String>", Static: true},
			},
			StaticFieldOrder:   []string{"LABEL", "NAMES", "SEEN"},
			StaticInitializers: []Method{{Name: "Constants.<static_init>", ClassName: "Constants", IsStatic: true, Program: program}},
		}); err != nil {
			t.Fatal(err)
		}
		err = machine.ensureClassInitialized("Constants")
		if err == nil && wantErr == "" {
			machine.markStaticInitializationUninitialized(machine.Classes["Constants"])
			err = machine.ensureClassInitialized("Constants")
		}
		if got := fmt.Sprint(err); wantErr == "" && err != nil || wantErr != "" && !strings.Contains(got, wantErr) {
			t.Fatalf("%s: %v, want %q", body, err, wantErr)
		}
	}
}

// A class held by a project and its dependency runs the bodies of both copies
// on one set of fields, and each constructor copy runs the base constructor
// again. One org holds one copy, so no such write is a second one. A class
// with one copy still raises.
// NATIVE a second write in one constructor or block raises FinalException
// apextest/testdata/conformance/increment-final-fields/org.tsv UxHideTwice, UxHideInit
func TestMergedSourceCopiesEachWriteFinalFieldsOnce(t *testing.T) {
	compile := func(body string) ir.Program {
		t.Helper()
		program, err := CompileAnonymous(body)
		if err != nil {
			t.Fatal(err)
		}
		return program
	}
	both, one := []bool{true, false}, []bool{false}
	for _, tc := range []struct {
		name, static, block, constructor, child string
		copies, childCopies                     []bool
		wantErr                                 bool
	}{
		{name: "static", static: "S = new List<String>{'a'};", copies: both},
		{name: "block", block: "n = 3;", copies: both},
		{name: "constructor", constructor: "n = 3;", copies: both},
		{name: "this", constructor: "this.n = 3;", copies: both},
		{name: "super of merged child", constructor: "n = 3;", child: "super(); m = 4;", copies: both, childCopies: both},
		{name: "super of merged child, one base", constructor: "n = 3;", child: "super(); m = 4;", copies: []bool{true}, childCopies: both},
		{name: "one child of merged base", constructor: "n = 3;", child: "super(); m = 4;", copies: both, childCopies: one},
		{name: "one copy", static: "S = new List<String>();", constructor: "n = 3;", child: "super(); m = 4;", copies: one, childCopies: one},
		{name: "static twice", static: "S = new List<String>{'a'}; S = new List<String>{'b'};", copies: one, wantErr: true},
		{name: "block twice", block: "n = 3; n = 4;", copies: one, wantErr: true},
		{name: "constructor twice", constructor: "this.n = 3; n = 4;", copies: one, wantErr: true},
		{name: "block then constructor", block: "n = 3;", constructor: "n = 4;", copies: one, wantErr: true},
		{name: "base twice", constructor: "n = 3; n = 4;", child: "super(); m = 4;", copies: one, childCopies: one, wantErr: true},
		{name: "child twice", constructor: "n = 3;", child: "super(); m = 4; m = 5;", copies: one, childCopies: one, wantErr: true},
	} {
		machine := New(nil)
		register := func(class Class, dependency bool, field, static, block, constructor string) {
			t.Helper()
			name := class.Name
			class.Access, class.Dependency = "public", dependency
			class.Fields = map[string]Field{field: {Name: field, Type: "Integer", Access: "public", Modifiers: []string{"public", "final"}, Dependency: dependency}}
			class.Constructors = []Method{{Name: name + ".<init>", ClassName: name, Access: "public", IsConstructor: true, Dependency: dependency, Program: compile(constructor)}}
			if static != "" {
				class.StaticFields = map[string]Field{"S": {Name: "S", Type: "List<String>", Access: "public", Static: true, Modifiers: []string{"public", "static", "final"}, Dependency: dependency}}
				class.StaticFieldOrder = []string{"S"}
				class.StaticInitializers = []Method{{Name: name + ".<static_init>", ClassName: name, IsStatic: true, Dependency: dependency, Program: compile(static)}}
			}
			if block != "" {
				class.InstanceInitializers = []Method{{Name: name + ".<init_block>", ClassName: name, Dependency: dependency, Program: compile(block)}}
			}
			if err := machine.RegisterClass(class); err != nil {
				t.Fatal(err)
			}
		}
		for _, dependency := range tc.copies {
			register(Class{Name: "Shared", Modifiers: []string{"public", "virtual"}}, dependency, "n", tc.static, tc.block, tc.constructor)
		}
		target := "Shared"
		for _, dependency := range tc.childCopies {
			target = "Child"
			register(Class{Name: "Child", SuperClass: "Shared", Modifiers: []string{"public"}}, dependency, "m", "", "", tc.child)
		}
		if got := machine.Classes["Shared"]; len(got.Constructors) != len(tc.copies) {
			t.Fatalf("%s: %d constructors, want %d", tc.name, len(got.Constructors), len(tc.copies))
		}
		_, err := machine.Execute(compile(target + " a = new " + target + "(); " + target + " b = new " + target + "();"))
		if !tc.wantErr && err != nil || tc.wantErr && (err == nil || !strings.Contains(err.Error(), "Final variable has already been initialized")) {
			t.Fatalf("%s: %v, want error %v", tc.name, err, tc.wantErr)
		}
	}
}
