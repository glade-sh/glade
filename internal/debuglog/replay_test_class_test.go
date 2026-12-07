package debuglog

import "testing"

func TestReplayRejectsHelperOnIsTestClass(t *testing.T) {
	const stack = "00:00:00.001 (1)|FATAL_ERROR|System.NullPointerException: error\n\n" +
		"Class.Processor.helper: line 2, column 1\n"
	for _, tc := range []struct {
		name       string
		annotation string
		callable   bool
	}{
		{"production class", "", true},
		{"test class", "@IsTest ", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := writeReplayProject(t, tc.annotation+"public class Processor {\npublic static void helper() {}\n}")
			log, opts := replayEvidence(t, root, stack)
			for _, selected := range []bool{false, true} {
				opts.UseEntryIndex = selected
				plan, err := SynthesizeReplayWithOptions(log, opts)
				if (err == nil) != tc.callable {
					t.Errorf("selected=%v replay = %q, %v; want callable %v", selected, plan.Source, err, tc.callable)
				}
			}
			if got := replayableEntryIndexes(log, opts.SourceIndex, 0.5)[0]; got != tc.callable {
				t.Errorf("editor replayable = %v, want %v", got, tc.callable)
			}
		})
	}
}
