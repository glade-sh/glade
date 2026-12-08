package debuglog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaySelectedRowRespectsCodeUnitAndSourceLine(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public class Processor {",
		"    public static void step() {",
		"        System.debug('same message');",
		"    }",
		"    public static void step(String input) {",
		"        System.debug('same message');",
		"    }",
		"}",
	}, "\n"))
	for _, tc := range []struct {
		name     string
		codeUnit string
		line     int
		callable bool
	}{
		{"absent namespace", "missing.Processor.step", 3, false},
		{"parameterized overload", "Processor.step", 6, false},
		{"callable overload", "Processor.step", 3, true},
	} {
		for _, kind := range []string{"USER_DEBUG", "STATEMENT_EXECUTE"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				raw := fmt.Sprintf("00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|%s\n00:00:00.002 (2)|%s|[%d]", tc.codeUnit, kind, tc.line)
				if kind == "USER_DEBUG" {
					raw += "|DEBUG|same message"
				}
				log, opts := replayEvidence(t, root, raw+"\n")
				opts.UseEntryIndex = true
				opts.EntryIndex = 1
				plan, err := SynthesizeReplayWithOptions(log, opts)
				if (err == nil) != tc.callable {
					t.Errorf("selected replay = %q, %v; want callable %t", plan.Source, err, tc.callable)
				}
				if got := replayableEntryIndexes(log, opts.SourceIndex, 0.5)[1]; got != tc.callable {
					t.Errorf("editor replayable = %t, want %t", got, tc.callable)
				}
			})
		}
	}
}

func TestReplaySelectedRowInNestedMethod(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\n"+
		"  public static void step() { step('x'); } public static void step(String x) { System.debug('nested'); }\n}")
	for _, callee := range []string{"missing.Processor.step()", "Processor.step(String)"} {
		for _, event := range []string{"STATEMENT_EXECUTE|[2]", "USER_DEBUG|[2]|DEBUG|nested"} {
			t.Run(callee+"/"+event, func(t *testing.T) {
				raw := "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n" +
					"00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|Processor.step()\n" +
					"00:00:00.003 (3)|METHOD_ENTRY|[2]|" + callee + "\n" +
					"00:00:00.004 (4)|" + event + "\n" +
					"00:00:00.005 (5)|METHOD_EXIT|[2]|" + callee + "\n" +
					"00:00:00.006 (6)|STATEMENT_EXECUTE|[2]\n"
				log, opts := replayEvidence(t, root, raw)
				opts.UseEntryIndex = true
				flags := replayableEntryIndexes(log, opts.SourceIndex, 0.5)
				for _, row := range []int{3, 5} {
					opts.EntryIndex = row
					_, err := SynthesizeReplayWithOptions(log, opts)
					if want := row == 5; (err == nil) != want || flags[row] != want {
						t.Errorf("row %d: replay error = %v, editor replayable = %v; want callable %v", row, err, flags[row], want)
					}
				}
			})
		}
	}
}

func TestReplaySelectedSystemDebug(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\n  public static void run() { System.debug('message'); }\n}")
	log, opts := replayEvidence(t, root, "00:00:00.001 (1)|METHOD_ENTRY|[1]|Processor.run()\n"+
		"00:00:00.002 (2)|SYSTEM_METHOD_ENTRY|[2]|System.debug(ANY)\n"+
		"00:00:00.003 (3)|USER_DEBUG|[2]|DEBUG|message\n"+
		"00:00:00.004 (4)|SYSTEM_METHOD_EXIT|[2]|System.debug(ANY)\n"+
		"00:00:00.005 (5)|METHOD_EXIT|[1]|Processor.run()\n")
	opts.UseEntryIndex, opts.EntryIndex = true, 2
	plan, err := SynthesizeReplayWithOptions(log, opts)
	if err != nil || !strings.Contains(plan.Source, "Processor.run();") {
		t.Errorf("selected replay = %q, %v; want Processor.run()", plan.Source, err)
	}
	if !replayableEntryIndexes(log, opts.SourceIndex, 0.5)[2] {
		t.Error("editor did not offer replay on USER_DEBUG")
	}
}

func TestReplaySharedOverloadLine(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step() {} public static void step(String s) { step(); }\n}")
	log, opts := replayEvidence(t, root, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n"+
		"00:00:00.002 (2)|STATEMENT_EXECUTE|[2]\n"+
		"00:00:00.003 (3)|METHOD_ENTRY|[2]|Processor.step()\n"+
		"00:00:00.004 (4)|METHOD_EXIT|[2]|Processor.step()\n"+
		"00:00:00.005 (5)|FATAL_ERROR|System.NullPointerException: error\n\nClass.Processor.step: line 2, column 1\n")
	if plan, err := SynthesizeReplayWithOptions(log, opts); err == nil {
		t.Errorf("automatic replay called inner overload: %s", plan.Source)
	}
	opts.UseEntryIndex = true
	flags := replayableEntryIndexes(log, opts.SourceIndex, 0.5)
	for _, row := range []int{0, 1, 2, 4} {
		opts.EntryIndex = row
		_, err := SynthesizeReplayWithOptions(log, opts)
		want := row == 2 // Only this row identifies its overload by signature.
		if (err == nil) != want || flags[row] != want {
			t.Errorf("row %d: replay error = %v, editor replayable = %v; want %v", row, err, flags[row], want)
		}
	}
}

func TestReplaySharedLineInDifferentCaller(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step() {} public static void step(String s) { Bridge.forward(s); }\n}")
	bridge := filepath.Join(root, "force-app", "main", "default", "classes", "Bridge.cls")
	if err := os.WriteFile(bridge, []byte("public class Bridge {\npublic static void forward(String s) { Processor.step(); }\n}"), 0600); err != nil {
		t.Fatal(err)
	}
	log, opts := replayEvidence(t, root, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n"+
		"00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|Processor.step(String)\n"+
		"00:00:00.003 (3)|METHOD_ENTRY|[2]|Bridge.forward(String)\n"+
		"00:00:00.004 (4)|METHOD_ENTRY|[2]|Processor.step()\n")
	plan, err := SynthesizeReplayWithOptions(log, opts)
	if err != nil || !strings.Contains(plan.Source, "Processor.step();") {
		t.Errorf("signed fallback = %q, %v; want Processor.step()", plan.Source, err)
	}
}

func TestSelectedCodeUnitKeepsOuterSignatureOnSharedStackLine(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\npublic static void step() { step('x'); } public static void step(String s) { step(); }\n}")
	index := mustLoadDebugIndex(t, root)
	for _, tc := range []struct {
		outer      string
		inner      string
		replayable bool
	}{
		{"step()", "step(String)", true},
		{"step(String)", "step()", false},
	} {
		t.Run(tc.outer, func(t *testing.T) {
			raw := "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n" +
				"00:00:00.002 (2)|METHOD_ENTRY|[EXTERNAL]|Processor." + tc.outer + "\n" +
				"00:00:00.003 (3)|METHOD_ENTRY|[2]|Processor." + tc.inner + "\n" +
				"00:00:00.004 (4)|FATAL_ERROR|System.NullPointerException: error\n" +
				"Class.Processor.step: line 2, column 1\nClass.Processor.step: line 2, column 1\n"
			log, opts := replayEvidence(t, root, raw)
			opts.UseEntryIndex = true
			plan, err := SynthesizeReplayWithOptions(log, opts)
			if (err == nil) != tc.replayable || (tc.replayable && !strings.Contains(plan.Source, "Processor.step();")) {
				t.Errorf("selected code unit replay = %q, %v; want replayable %t", plan.Source, err, tc.replayable)
			}
			analysis := BuildEditorAnalysis(log.Log, index, testEditorOptions())
			action := false
			for _, frame := range analysis.ReplayFrames {
				if frame.EntryIndex == 0 && frame.CanReplay {
					action = true
				}
			}
			if action != tc.replayable {
				t.Errorf("editor code unit replay action = %t; want %t", action, tc.replayable)
			}
		})
	}
}
