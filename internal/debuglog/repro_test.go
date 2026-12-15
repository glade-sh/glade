package debuglog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSynthesizeTestBuildsSetupAndCall(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("testdata", "subscriber.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	source, err := SynthesizeTest(annotated, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"private class TestProcessorRunReproTest",
		"List<Account> setup_accountRows",
		"new Account(Name = 'Acme')",
		"ns.TestProcessor.run();",
		"System.assert(accountRows.size() >= 1",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("source missing %q:\n%s", want, source)
		}
	}
	if strings.Contains(source, deferredWorkLabel()) {
		t.Fatalf("source contains deferred-work label:\n%s", source)
	}
}

func TestSynthesizeReplayBuildsAnonymousSetupAndCall(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("testdata", "subscriber.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"List<Account> setup_accountRows",
		"new Account(Name = 'Acme')",
		"insert setup_accountRows;",
		"ns.TestProcessor.run();",
	} {
		if !strings.Contains(plan.Source, want) {
			t.Fatalf("source missing %q:\n%s", want, plan.Source)
		}
	}
	if plan.EntryPoint.ClassName != "TestProcessor" || plan.EntryPoint.Method != "run" {
		t.Fatalf("entry point = %#v, want TestProcessor.run", plan.EntryPoint)
	}
	if len(plan.SetupObjects) != 1 || plan.SetupObjects[0].ObjectName != "Account" {
		t.Fatalf("setup objects = %#v, want Account", plan.SetupObjects)
	}
	if len(plan.Warnings) == 0 || !strings.Contains(strings.Join(plan.Warnings, "\n"), "METHOD_ENTRY") {
		t.Fatalf("warnings = %#v, want METHOD_ENTRY guidance", plan.Warnings)
	}
	if strings.Contains(plan.Source, "@IsTest") || strings.Contains(plan.Source, "private class") {
		t.Fatalf("replay source should be anonymous Apex, got:\n%s", plan.Source)
	}
	if !strings.Contains(plan.Source, "\nList<Account> setup_accountRows") {
		t.Fatalf("replay setup should be top-level anonymous Apex, got:\n%s", plan.Source)
	}
}

func TestSynthesizeReplayRejectsEntryPointBelowMinConfidence(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("testdata", "subscriber.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.99, SourceIndex: BuildSourceIndex(index)})
	if err == nil {
		t.Fatalf("expected replay confidence error, plan=%#v", plan)
	}
}

func TestSynthesizeReplayRejectsLogOnlyEntryPoint(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("testdata", "subscriber.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5})
	if err == nil {
		t.Fatalf("expected missing source index error, plan=%#v", plan)
	}
	if !strings.Contains(err.Error(), "source index") {
		t.Fatalf("error = %v, want source index", err)
	}
}

func TestSynthesizeReplayUsesExecuteAnonymousSource(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("..", "apexlog", "testdata", "anonymous.log"))
	log.AnonymousApex = "\n\n" + log.AnonymousApex
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplay(annotated, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(plan.Source, log.AnonymousApex) {
		t.Fatalf("captured source moved in replay:\n%s", plan.Source)
	}
	for _, want := range []string{
		"System.debug(\n    TestProcessor.run()\n);",
		"Replay uses the Execute Anonymous source captured in the log.",
	} {
		if !strings.Contains(plan.Source, want) {
			t.Fatalf("source missing %q:\n%s", want, plan.Source)
		}
	}
	if strings.Contains(plan.Source, "insert setup_accountRows") {
		t.Fatalf("execute anonymous replay should not run inferred setup inserts first:\n%s", plan.Source)
	}
	if plan.EntryPoint.ClassName != "TestProcessor" || plan.EntryPoint.Method != "run" {
		t.Fatalf("entry point = %#v, want TestProcessor.run", plan.EntryPoint)
	}
	if len(plan.SetupObjects) == 0 || plan.SetupObjects[0].ObjectName != "Account" {
		t.Fatalf("setup evidence = %#v, want Account evidence", plan.SetupObjects)
	}
}

func TestSynthesizeReplayWithEntryIndexUsesSelectedMethodFrame(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("..", "apexlog", "testdata", "exception.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	entryIndex := -1
	for i, entry := range annotated.Log.Entries {
		if entry.Kind == "EXCEPTION_THROWN" {
			entryIndex = i
			break
		}
	}
	if entryIndex < 0 {
		t.Fatal("missing exception entry")
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, EntryIndex: entryIndex, UseEntryIndex: true, SourceIndex: BuildSourceIndex(index)})
	if err != nil {
		t.Fatal(err)
	}
	if plan.EntryPoint.ClassName != "TestProcessor" || plan.EntryPoint.Method != "fail" {
		t.Fatalf("entry point = %#v, want TestProcessor.fail", plan.EntryPoint)
	}
	if !strings.Contains(plan.Source, "ns.TestProcessor.fail();") {
		t.Fatalf("source missing fail call:\n%s", plan.Source)
	}
}

func TestSynthesizeReplaySkipsExternalEntryPoint(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|EXCEPTION_THROWN|[21]|System.AuraHandledException: Nope",
		"External entry point",
		"Class.ns.TestProcessor.fail: line 21, column 1",
		"00:00:00.002 (2000000)|FATAL_ERROR|System.AuraHandledException: Nope",
		"External entry point",
		"Class.ns.TestProcessor.fail: line 21, column 1",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name     string
		selected bool
		entry    int
	}{
		{name: "automatic"},
		{name: "selected throw", selected: true, entry: 0},
		{name: "selected fatal", selected: true, entry: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{
				MinConfidence: 0.5,
				EntryIndex:    tc.entry,
				UseEntryIndex: tc.selected,
				SourceIndex:   BuildSourceIndex(index),
			})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(plan.Source, "ns.TestProcessor.fail();") {
				t.Fatalf("source missing fail call:\n%s", plan.Source)
			}
		})
	}
}

// Formatted Glade logs put the stack only on the fatal event.
func TestSynthesizeReplayUsesFatalStack(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|EXCEPTION_THROWN|[21]|System.AuraHandledException: Nope",
		"00:00:00.002 (2000000)|FATAL_ERROR|System.AuraHandledException: Nope",
		"",
		"Class.ns.TestProcessor.fail: line 21, column 1",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.Source, "ns.TestProcessor.fail();") {
		t.Fatalf("source missing fail call:\n%s", plan.Source)
	}
}

// A fatal frame names the overload whose body holds its line. A zero-argument
// overload of the same name elsewhere in the class is not the recorded frame,
// so replay calls the next callable caller instead.
func TestSynthesizeReplayFatalFrameLineSelectsOverload(t *testing.T) {
	root := t.TempDir()
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if err := os.MkdirAll(classes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"66.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	source := strings.Join([]string{
		"public with sharing class Processor {",
		"    public static void run() {",
		"        step('x');",
		"    }",
		"    public static void step() {",
		"        System.debug('no argument');",
		"    }",
		"    public static void step(String value) {",
		"        System.debug(value.length());",
		"    }",
		"}",
		"",
	}, "\n")
	if err := os.WriteFile(filepath.Join(classes, "Processor.cls"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	index := mustLoadDebugIndex(t, root)
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.002 (2000000)|FATAL_ERROR|System.NullPointerException: Attempt to de-reference a null object",
		"",
		"Class.Processor.step: line 9, column 1",
		"Class.Processor.run: line 3, column 1",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plan.Source, "Processor.step();") || !strings.Contains(plan.Source, "Processor.run();") {
		t.Fatalf("replay must call run(), not the step() overload absent from the stack:\n%s", plan.Source)
	}
}

func writeReplayProject(t *testing.T, source string) string {
	t.Helper()
	root := t.TempDir()
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if err := os.MkdirAll(classes, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"66.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(classes, "Processor.cls"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// METHOD_ENTRY records the signature it entered. A recorded step(String) is
// not the zero-argument step() overload, whichever is declared first, so
// automatic replay falls through to the callable run() frame and selected
// replay rejects the entry.
func TestSynthesizeReplayMethodEntrySignatureSelectsOverload(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public with sharing class Processor {",
		"    public static void step(String value) {",
		"        System.debug(value.length());",
		"    }",
		"    public static void step() {",
		"        System.debug('no argument');",
		"    }",
		"    public static void run() {",
		"        step(null);",
		"    }",
		"}",
		"",
	}, "\n"))
	index := mustLoadDebugIndex(t, root)
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[9]|01p000000000001|Processor.step(String)",
		"00:00:00.002 (2000000)|FATAL_ERROR|System.NullPointerException: Attempt to de-reference a null object",
		"",
		"Class.Processor.step: line 3, column 1",
		"Class.Processor.run: line 9, column 1",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plan.Source, "Processor.step();") || !strings.Contains(plan.Source, "Processor.run();") {
		t.Fatalf("automatic replay must call run(), not step():\n%s", plan.Source)
	}
	plan, err = SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, EntryIndex: 0, UseEntryIndex: true, SourceIndex: BuildSourceIndex(index)})
	if err == nil {
		t.Fatalf("selected step(String) entry must not replay as step():\n%s", plan.Source)
	}
}

// Without a source index the repro test cannot confirm that a fatal frame is
// callable, so a fatal-only log yields the fill-in stub.
func TestSynthesizeTestFatalOnlyFrameLeavesFillInStub(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public with sharing class Processor {",
		"    public static void step(String value) {",
		"        System.debug(value.length());",
		"    }",
		"}",
		"",
	}, "\n"))
	index := mustLoadDebugIndex(t, root)
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.002 (2000000)|FATAL_ERROR|System.NullPointerException: Attempt to de-reference a null object",
		"",
		"Class.Processor.step: line 3, column 1",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}
	source, err := SynthesizeTest(annotated, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(source, "Processor.step()") || !strings.Contains(source, "Fill in the entry point") {
		t.Fatalf("repro test must leave the fill-in stub:\n%s", source)
	}
}

// Overloads share a name but not their locals: each insert takes the type of
// the rec declared in its own overload.
func TestBuildSourceIndexKeepsLocalTypesPerOverload(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public with sharing class Processor {",
		"    public static void save() {",
		"        Account rec = new Account(Name = 'a'); insert rec;",
		"    }",
		"    public static void save(String lastName) {",
		"        Contact rec = new Contact(LastName = lastName); insert rec;",
		"    }",
		"}",
		"",
	}, "\n"))
	index := BuildSourceIndex(mustLoadDebugIndex(t, root))
	got := map[int]string{}
	for _, dmls := range index.dmlByFile {
		for _, dml := range dmls {
			got[dml.Line] = dml.ObjectType
		}
	}
	if got[3] != "Account" || got[6] != "Contact" {
		t.Fatalf("insert object types by line = %v, want 3:Account 6:Contact", got)
	}
}

// A fatal stack frame that needs arguments does not displace the callable
// method the log recorded in METHOD_ENTRY.
func TestSynthesizeReplayPrefersCallableEntryOverParameterizedFatalFrame(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	for _, tc := range []struct {
		name  string
		lines []string
	}{
		{name: "method entry", lines: []string{
			"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
			"00:00:00.002 (2000000)|EXCEPTION_THROWN|[15]|System.NullPointerException: Attempt to de-reference a null object",
			"00:00:00.003 (3000000)|FATAL_ERROR|System.NullPointerException: Attempt to de-reference a null object",
			"",
			"Class.ns.TestProcessor.withParam: line 15, column 1",
			"",
		}},
		{name: "outer stack frame", lines: []string{
			"00:00:00.002 (2000000)|EXCEPTION_THROWN|[15]|System.NullPointerException: Attempt to de-reference a null object",
			"00:00:00.003 (3000000)|FATAL_ERROR|System.NullPointerException: Attempt to de-reference a null object",
			"",
			"Class.ns.TestProcessor.withParam: line 15, column 1",
			"Class.ns.TestProcessor.run: line 3, column 1",
			"",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := mustParseEditorLog(t, strings.Join(tc.lines, "\n"))
			annotated, err := Annotate(log, index, 5)
			if err != nil {
				t.Fatal(err)
			}
			plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(plan.Source, "ns.TestProcessor.run();") {
				t.Fatalf("source missing run call:\n%s", plan.Source)
			}
		})
	}
}

// The recorded METHOD_ENTRY is the caller the transaction went through. A
// callable frame at the top of the fatal stack must not replace it: calling
// fail() directly would skip the setup run() performs first.
func TestSynthesizeReplayKeepsRecordedMethodEntryOverCallableFatalFrame(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	for _, tc := range []struct {
		name  string
		lines []string
	}{
		{name: "fatal stack with caller", lines: []string{
			"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
			"00:00:00.002 (2000000)|METHOD_ENTRY|[3]|01p000000000001|ns.TestProcessor.fail()",
			"00:00:00.003 (3000000)|EXCEPTION_THROWN|[21]|System.AuraHandledException: Nope",
			"00:00:00.004 (4000000)|FATAL_ERROR|System.AuraHandledException: Nope",
			"",
			"Class.ns.TestProcessor.fail: line 21, column 1",
			"Class.ns.TestProcessor.run: line 3, column 1",
			"",
		}},
		{name: "fatal stack with failing frame only", lines: []string{
			"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
			"00:00:00.003 (3000000)|EXCEPTION_THROWN|[21]|System.AuraHandledException: Nope",
			"00:00:00.004 (4000000)|FATAL_ERROR|System.AuraHandledException: Nope",
			"",
			"Class.ns.TestProcessor.fail: line 21, column 1",
			"",
		}},
		{name: "system code lead", lines: []string{
			"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.TestProcessor.run()",
			"00:00:00.003 (3000000)|EXCEPTION_THROWN|[21]|System.FinalException: Testing already started",
			"00:00:00.004 (4000000)|FATAL_ERROR|System.FinalException: Testing already started",
			"",
			"(System Code)",
			"Class.ns.TestProcessor.fail: line 21, column 1",
			"",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log := mustParseEditorLog(t, strings.Join(tc.lines, "\n"))
			annotated, err := Annotate(log, index, 5)
			if err != nil {
				t.Fatal(err)
			}
			plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, SourceIndex: BuildSourceIndex(index)})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(plan.Source, "ns.TestProcessor.run();") || strings.Contains(plan.Source, "ns.TestProcessor.fail();") {
				t.Fatalf("replay must call the recorded run() entry only:\n%s", plan.Source)
			}
		})
	}
}

func TestSynthesizeReplayEntryIndexRejectsNonReplayableEntry(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("testdata", "subscriber.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, EntryIndex: 5, UseEntryIndex: true, SourceIndex: BuildSourceIndex(index)})
	if err == nil {
		t.Fatalf("expected non-replayable entry error, plan=%#v", plan)
	}
	if !strings.Contains(err.Error(), "not replayable") {
		t.Fatalf("error = %v, want not replayable", err)
	}
}

func TestSynthesizeReplayEntryIndexRejectsParameterizedMethod(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[14]|01p000000000001|ns.TestProcessor.withParam(String)",
		"00:00:00.002 (2000000)|METHOD_EXIT|[14]|ns.TestProcessor.withParam(String)",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, EntryIndex: 0, UseEntryIndex: true, SourceIndex: BuildSourceIndex(index)})
	if err == nil {
		t.Fatalf("expected parameterized method to be non-replayable, plan=%#v", plan)
	}
}

func TestSynthesizeReplayEntryIndexRejectsMissingSource(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustParseEditorLog(t, strings.Join([]string{
		"00:00:00.001 (1000000)|METHOD_ENTRY|[2]|01p000000000001|ns.MissingClass.run()",
		"00:00:00.002 (2000000)|METHOD_EXIT|[2]|ns.MissingClass.run()",
		"",
	}, "\n"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: 0.5, EntryIndex: 0, UseEntryIndex: true, SourceIndex: BuildSourceIndex(index)})
	if err == nil {
		t.Fatalf("expected missing source to be non-replayable, plan=%#v", plan)
	}
}

func TestParseMethodEntrySymbolAcceptsCandidateAndConstructorForms(t *testing.T) {
	ns, typ, method := parseMethodEntrySymbol("|METHOD_ENTRY|ns.TestProcessor.run")
	if ns != "ns" || typ != "TestProcessor" || method != "run" {
		t.Fatalf("candidate symbol = %q %q %q", ns, typ, method)
	}
	ns, typ, method = parseMethodEntrySymbol("00:00:00.001 (1)|CONSTRUCTOR_ENTRY|[2]|01p|ns.TestProcessor.TestProcessor()")
	if ns != "ns" || typ != "TestProcessor" || method != "TestProcessor" {
		t.Fatalf("constructor symbol = %q %q %q", ns, typ, method)
	}
}

func TestSynthesizeTestWrapsLoggedException(t *testing.T) {
	index := mustLoadDebugIndex(t, filepath.Join("testdata", "project"))
	log := mustReadApexLog(t, filepath.Join("..", "apexlog", "testdata", "exception.log"))
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}

	source, err := SynthesizeTest(annotated, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"try {",
		"ns.TestProcessor.fail();",
		"catch (Exception e)",
		"System.assertEquals('System.AuraHandledException', e.getTypeName());",
		"System.assert(e.getMessage().contains('Nope'));",
	} {
		if !strings.Contains(source, want) {
			t.Fatalf("source missing %q:\n%s", want, source)
		}
	}
	if strings.Contains(source, deferredWorkLabel()) {
		t.Fatalf("source contains deferred-work label:\n%s", source)
	}
}

func deferredWorkLabel() string {
	return "TO" + "DO:"
}

// A selected exception uses the callable caller within that event's stack.
func TestReplaySelectedFatalCaller(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String value) {}\npublic static void run() { step('x'); }\n}")
	log, options := replayEvidence(t, root, "00:00:00.001 (1)|FATAL_ERROR|System.NullPointerException: error\n\nClass.Processor.step: line 2, column 1\nClass.Processor.run: line 3, column 1\n")
	options.UseEntryIndex = true
	plan, err := SynthesizeReplayWithOptions(log, options)
	if err != nil || !strings.Contains(plan.Source, "Processor.run();") {
		t.Fatalf("selected fatal replay = %q, %v; want Processor.run()", plan.Source, err)
	}
}

func TestReplaySameLineOverloads(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String value){System.debug(value);} public static void step(){System.debug(0);}\n}")
	log, options := replayEvidence(t, root, "00:00:00.001 (1)|METHOD_ENTRY|[2]|Processor.step()\n")
	plan, err := SynthesizeReplayWithOptions(log, options)
	if err != nil || !strings.Contains(plan.Source, "Processor.step();") {
		t.Fatalf("signed entry replay = %q, %v; want Processor.step()", plan.Source, err)
	}
}

func TestReplayRejectsAbsentNamespace(t *testing.T) {
	log, options := replayEvidence(t, filepath.Join("testdata", "project"), "00:00:00.001 (1)|FATAL_ERROR|System.NullPointerException: error\n\nClass.unrelated.TestProcessor.fail: line 11, column 1\n")
	if plan, err := SynthesizeReplayWithOptions(log, options); err == nil {
		t.Fatalf("replayed absent namespace: %s", plan.Source)
	}
}

func TestReplayCodeUnitOverloadEvidence(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String value) {}\npublic static void step() {}\npublic static void run() { step('x'); }\n}")
	const codeUnit = "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n"
	const signed = "00:00:00.002 (2)|METHOD_ENTRY|[4]|Processor.step(String)\n"
	const fatal = "00:00:00.003 (3)|FATAL_ERROR|System.NullPointerException: error\n\nClass.Processor.step: line 2, column 1\n"
	for _, tc := range []struct {
		name string
		log  string
	}{
		{"entry and stack", codeUnit + signed + fatal},
		{"entry", codeUnit + signed},
		{"stack", codeUnit + fatal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log, options := replayEvidence(t, root, tc.log)
			for _, selected := range []bool{false, true} {
				options.UseEntryIndex = selected
				if plan, err := SynthesizeReplayWithOptions(log, options); err == nil {
					t.Errorf("selected=%v replayed unrecorded overload: %s", selected, plan.Source)
				}
			}
		})
	}
}

func replayEvidence(t *testing.T, root, raw string) (AnnotatedLog, ReplayOptions) {
	t.Helper()
	index := mustLoadDebugIndex(t, root)
	log, err := Annotate(mustParseEditorLog(t, raw), index, 5)
	if err != nil {
		t.Fatal(err)
	}
	return log, ReplayOptions{SourceIndex: BuildSourceIndex(index)}
}

func TestReplayCodeUnitUsesOuterOverload(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String value) {}\npublic static void step() { step('x'); }\n}")
	const prefix = "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n" +
		"00:00:00.002 (2)|METHOD_ENTRY|[3]|Processor.step(String)\n"
	for _, tc := range []struct{ name, tail string }{
		{"completed", "00:00:00.003 (3)|METHOD_EXIT|[3]|Processor.step(String)\n" +
			"00:00:00.004 (4)|CODE_UNIT_FINISHED|Processor.step\n"},
		{"fatal", "00:00:00.003 (3)|FATAL_ERROR|System.NullPointerException: error\n\n" +
			"Class.Processor.step: line 2, column 1\nClass.Processor.step: line 3, column 1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log, options := replayEvidence(t, root, prefix+tc.tail)
			for _, selected := range []bool{false, true} {
				options.UseEntryIndex = selected
				plan, err := SynthesizeReplayWithOptions(log, options)
				if err != nil || !strings.Contains(plan.Source, "Processor.step();") {
					t.Errorf("selected=%v replay = %q, %v; want outer Processor.step()", selected, plan.Source, err)
				}
			}
		})
	}
}

func TestSourceIndexResolvesQualifiedNestedMethod(t *testing.T) {
	for _, ns := range []string{"", "pkg"} {
		root := writeReplayProject(t, "public class Processor { public class Nested { public String label() { return 'inner'; } } }")
		index := mustLoadDebugIndex(t, root)
		for i := range index.Types {
			index.Types[i].Namespace = ns
		}
		source := BuildSourceIndex(index)
		qualifier := "Processor"
		if ns != "" {
			qualifier = ns + "." + qualifier
		}
		methods := methodBySymbol(source, qualifier, "Nested", "label")
		if len(methods) != 1 || methods[0].Namespace != ns || methods[0].TypeName != "Processor.Nested" {
			t.Errorf("%s.Nested.label matched %#v", qualifier, methods)
		}
		if methods := methodBySymbol(source, "unrelated.Processor", "Nested", "label"); len(methods) != 0 {
			t.Errorf("unrelated.Processor.Nested.label matched %#v", methods)
		}
	}
}

func TestCodeUnitKeepsNamespaceWhenCalleeSharesName(t *testing.T) {
	root := writeReplayProject(t, "public class Processor { public static void run() {} }")
	log, opts := replayEvidence(t, root, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.run\n"+
		"00:00:00.002 (2)|METHOD_ENTRY|[1]|pkg.Processor.run()\n")
	source, err := SynthesizeTest(log, 0.5)
	if err != nil || !strings.Contains(source, "        Processor.run();") {
		t.Errorf("synthesized test = %q, %v; want Processor.run()", source, err)
	}
	for _, selected := range []bool{false, true} {
		opts.UseEntryIndex = selected
		plan, err := SynthesizeReplayWithOptions(log, opts)
		if err != nil || plan.EntryPoint != (ReplayEntryPoint{ClassName: "Processor", Method: "run"}) {
			t.Errorf("selected=%v replay entry point = %+v, %v", selected, plan.EntryPoint, err)
		}
	}
}

func TestAutomaticReplayRejectsDirectOverloadCallee(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String s) { step(); }\npublic static void step() { System.debug(1); }\n}")
	const unit = "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n"
	const outer = "00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|Processor.step(String)\n"
	const inner = "00:00:00.003 (3)|METHOD_ENTRY|[2]|Processor.step()\n"
	const fatal = "00:00:00.004 (4)|FATAL_ERROR|System.NullPointerException: error\n\nClass.Processor.step: line 3, column 1\nClass.Processor.step: line 2, column 1\n"
	for _, tc := range []struct{ name, raw string }{
		{"method entries", unit + outer + inner},
		{"fatal frames", unit + fatal},
		{"entries without code unit", outer + inner},
		{"fatal without code unit", fatal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log, opts := replayEvidence(t, root, tc.raw)
			if plan, err := SynthesizeReplayWithOptions(log, opts); err == nil {
				t.Errorf("automatic replay selected the inner overload: %s", plan.Source)
			}
		})
	}
}

func TestReplayUnsignedCodeUnitWithOverloads(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step(String s) {}\npublic static void step() {}\n}")
	log, opts := replayEvidence(t, root, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n")
	for _, selected := range []bool{false, true} {
		opts.UseEntryIndex = selected
		if plan, err := SynthesizeReplayWithOptions(log, opts); err == nil {
			t.Errorf("selected=%t replay guessed an overload: %s", selected, plan.Source)
		}
	}
}
