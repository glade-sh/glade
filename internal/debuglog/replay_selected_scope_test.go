package debuglog

import (
	"strings"
	"testing"
)

// editorReplayActions returns the entries the editor offers a replay action on.
func editorReplayActions(t *testing.T, root string, log AnnotatedLog) map[int]bool {
	t.Helper()
	actions := map[int]bool{}
	for _, frame := range BuildEditorAnalysis(log.Log, mustLoadDebugIndex(t, root), testEditorOptions()).ReplayFrames {
		if frame.CanReplay {
			actions[frame.EntryIndex] = true
		}
	}
	return actions
}

// A code unit names its method without a signature. A row the unit runs
// itself records a source line, and that line lies in the overload it entered.
func TestReplayCodeUnitOverloadFromExecutionRowLine(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public class Processor {",
		"    public static void step(String input) {",
		"        System.debug(input);",
		"    }",
		"    public static void step() {",
		"        System.debug('none');",
		"    }",
		"}",
	}, "\n"))
	for _, tc := range []struct {
		name     string
		row      string
		callable bool
	}{
		{"statement in zero-argument overload", "STATEMENT_EXECUTE|[6]", true},
		{"debug in zero-argument overload", "USER_DEBUG|[6]|DEBUG|none", true},
		{"statement in parameterized overload", "STATEMENT_EXECUTE|[3]", false},
		{"statement outside the method", "STATEMENT_EXECUTE|[1]", false},
		// A nested call's rows belong to the callee, not to the unit's overload.
		{"statement inside a callee", "METHOD_ENTRY|[3]|Helper.work()\n00:00:00.002 (2)|STATEMENT_EXECUTE|[6]\n00:00:00.002 (2)|METHOD_EXIT|[3]|Helper.work()", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			log, opts := replayEvidence(t, root, "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n"+
				"00:00:00.002 (2)|"+tc.row+"\n"+
				"00:00:00.003 (3)|CODE_UNIT_FINISHED|Processor.step\n")
			check := func(route string, plan ReplayPlan, err error) {
				t.Helper()
				if (err == nil) != tc.callable || (tc.callable && !strings.HasSuffix(plan.Source, "\nProcessor.step();\n")) {
					t.Errorf("%s replay = %q, %v; want callable %t", route, plan.Source, err, tc.callable)
				}
			}
			plan, err := SynthesizeReplayWithOptions(log, opts)
			check("automatic", plan, err)
			opts.UseEntryIndex = true
			plan, err = SynthesizeReplayWithOptions(log, opts)
			check("code unit", plan, err)
			if got := editorReplayActions(t, root, log)[0]; got != tc.callable {
				t.Errorf("editor code unit action = %t, want %t", got, tc.callable)
			}
		})
	}
}

// Selecting a row replays the call that row belongs to. The Execute Anonymous
// body captured in the log also holds the calls made before and after it.
func TestSelectedReplayOmitsSiblingAnonymousStatements(t *testing.T) {
	root := writeReplayProject(t, strings.Join([]string{
		"public class Processor {",
		"    public static void first() {",
		"        System.debug('first');",
		"    }",
		"    public static void run() {",
		"        System.debug('run');",
		"    }",
		"    public static void load(String name) {",
		"        System.debug(name);",
		"    }",
		"}",
	}, "\n"))
	log, opts := replayEvidence(t, root, strings.Join([]string{
		"67.0 APEX_CODE,FINEST;SYSTEM,DEBUG",
		"Execute Anonymous: Processor.first();",
		"Execute Anonymous: Processor.run();",
		"Execute Anonymous: Processor.load('x');",
		"00:00:00.001 (1)|EXECUTION_STARTED",
		"00:00:00.002 (2)|CODE_UNIT_STARTED|[EXTERNAL]|execute_anonymous_apex",
		"00:00:00.003 (3)|METHOD_ENTRY|[1]|01p000000000001|Processor.first()",
		"00:00:00.004 (4)|STATEMENT_EXECUTE|[3]",
		"00:00:00.005 (5)|METHOD_EXIT|[1]|Processor.first()",
		"00:00:00.006 (6)|METHOD_ENTRY|[2]|01p000000000001|Processor.run()",
		"00:00:00.007 (7)|STATEMENT_EXECUTE|[6]",
		"00:00:00.008 (8)|USER_DEBUG|[6]|DEBUG|run",
		"00:00:00.009 (9)|METHOD_EXIT|[2]|Processor.run()",
		"00:00:00.010 (10)|METHOD_ENTRY|[3]|01p000000000001|Processor.load(String)",
		"00:00:00.011 (11)|STATEMENT_EXECUTE|[9]",
		"00:00:00.012 (12)|METHOD_EXIT|[3]|Processor.load(String)",
		"00:00:00.013 (13)|CODE_UNIT_FINISHED|execute_anonymous_apex",
		"00:00:00.014 (14)|EXECUTION_FINISHED",
	}, "\n")+"\n")

	automatic, err := SynthesizeReplayWithOptions(log, opts)
	if err != nil || !strings.Contains(automatic.Source, "Processor.first();\nProcessor.run();\nProcessor.load('x');") {
		t.Fatalf("automatic replay = %q, %v; want the captured anonymous body", automatic.Source, err)
	}

	wantCall := map[int]string{}
	for i, entry := range log.Log.Entries {
		switch {
		case strings.Contains(entry.Raw, "(3)|"), strings.Contains(entry.Raw, "(4)|"):
			wantCall[i] = "first"
		case strings.Contains(entry.Raw, "(6)|"), strings.Contains(entry.Raw, "(7)|"), strings.Contains(entry.Raw, "(8)|"):
			wantCall[i] = "run"
		}
	}
	if len(wantCall) != 5 {
		t.Fatalf("located %d of 5 replayable rows", len(wantCall))
	}
	actions := editorReplayActions(t, root, log)
	opts.UseEntryIndex = true
	for i, entry := range log.Log.Entries {
		opts.EntryIndex = i
		plan, err := SynthesizeReplayWithOptions(log, opts)
		method, replayable := wantCall[i]
		if (err == nil) != replayable {
			t.Errorf("entry %d %s: replay = %q, %v; want replayable %t", i, entry.Kind, plan.Source, err, replayable)
		}
		if actions[i] != replayable {
			t.Errorf("entry %d %s: editor action = %t, replay error = %v; the two must agree", i, entry.Kind, actions[i], err)
		}
		if err != nil || !replayable {
			continue
		}
		if plan.EntryPoint.Method != method {
			t.Errorf("entry %d %s: entry point = %+v, want %s", i, entry.Kind, plan.EntryPoint, method)
		}
		var calls []string
		for _, line := range strings.Split(plan.Source, "\n") {
			if line != "" && !strings.HasPrefix(line, "//") {
				calls = append(calls, line)
			}
		}
		if want := "Processor." + method + "();"; len(calls) != 1 || calls[0] != want {
			t.Errorf("entry %d %s: replay runs %q, want only %q", i, entry.Kind, calls, want)
		}
	}
}
