package debuglog

import (
	"strings"
	"testing"
)

func TestReplayResumesCodeUnitAfterTrigger(t *testing.T) {
	root := writeReplayProject(t, "public class Processor {\n"+
		"  public static void step() {\n"+
		"    System.debug('resumed');\n"+
		"    step('child');\n"+
		"  }\n"+
		"  public static void step(String s) {}\n}")
	raw := "00:00:00.001 (1)|CODE_UNIT_STARTED|[EXTERNAL]|Processor.step\n" +
		"00:00:00.002 (2)|CODE_UNIT_STARTED|[EXTERNAL]|AccountTrigger on Account trigger event BeforeInsert\n" +
		"00:00:00.003 (3)|METHOD_ENTRY|[EXTERNAL]|Processor.step(String)\n" +
		"00:00:00.004 (4)|METHOD_EXIT|[EXTERNAL]|Processor.step(String)\n" +
		"00:00:00.005 (5)|CODE_UNIT_FINISHED|AccountTrigger on Account trigger event BeforeInsert\n" +
		"00:00:00.006 (6)|STATEMENT_EXECUTE|[3]\n" +
		"00:00:00.007 (7)|USER_DEBUG|[3]|DEBUG|resumed\n" +
		"00:00:00.008 (8)|METHOD_ENTRY|[4]|Processor.step(String)\n" +
		"00:00:00.009 (9)|METHOD_EXIT|[4]|Processor.step(String)\n" +
		"00:00:00.010 (10)|CODE_UNIT_FINISHED|Processor.step\n"

	index := mustLoadDebugIndex(t, root)
	log := mustParseEditorLog(t, raw)
	annotated, err := Annotate(log, index, 5)
	if err != nil {
		t.Fatal(err)
	}
	analysis := BuildEditorAnalysis(log, index, EditorOptions{ProjectRoot: root})
	actions := map[int]bool{}
	for _, frame := range analysis.ReplayFrames {
		actions[frame.EntryIndex] = frame.CanReplay
	}

	for _, row := range []int{5, 6} {
		source := annotated.Entries[row].Best
		if !strings.EqualFold(source.Symbol, "Processor.step") || source.Line != 3 {
			t.Errorf("row %d source = %+v, want Processor.step at line 3", row, source)
		}
	}
	opts := ReplayOptions{SourceIndex: BuildSourceIndex(index)}
	for _, row := range []int{-1, 0, 5, 6} {
		opts.UseEntryIndex, opts.EntryIndex = row >= 0, row
		plan, err := SynthesizeReplayWithOptions(annotated, opts)
		if err != nil || !strings.Contains(plan.Source, "Processor.step();") {
			t.Errorf("row %d replay = %q, %v; want Processor.step()", row, plan.Source, err)
		}
		if row >= 0 && !actions[row] {
			t.Errorf("missing editor replay action for row %d", row)
		}
	}
}
