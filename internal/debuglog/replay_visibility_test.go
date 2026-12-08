package debuglog

import (
	"strings"
	"testing"
)

func TestSelectedFatalSkipsInaccessibleHelper(t *testing.T) {
	for _, access := range []string{"private", ""} {
		t.Run(access+" helper", func(t *testing.T) {
			root := writeReplayProject(t, "public class Processor {\n"+
				"public static void step(String value) {}\n"+
				access+" static void helper() { step(null); }\n"+
				"public static void run() { helper(); }\n}")
			log, opts := replayEvidence(t, root, "00:00:00.001 (1)|FATAL_ERROR|System.NullPointerException: error\n\n"+
				"Class.Processor.step: line 2, column 1\nClass.Processor.helper: line 3, column 1\nClass.Processor.run: line 4, column 1\n")
			opts.UseEntryIndex = true
			plan, err := SynthesizeReplayWithOptions(log, opts)
			if err != nil || !strings.Contains(plan.Source, "Processor.run();") {
				t.Fatalf("selected fatal replay = %q, %v; want Processor.run()", plan.Source, err)
			}
		})
	}
}
