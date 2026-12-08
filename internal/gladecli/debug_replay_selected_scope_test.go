package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/debuglog"
)

// The editor offers a replay action per log row and runs it through
// `debug replay --entry-index`. Both must agree on every row, and a selected
// row replays its own call instead of the captured Execute Anonymous body.
func TestRunDebugReplayEntryIndexMatchesEditorActions(t *testing.T) {
	projectRoot := filepath.Join("..", "debuglog", "testdata", "project")
	logPath := filepath.Join("..", "apexlog", "testdata", "anonymous.log")

	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"debug", "editor", "--log", logPath, "--project", projectRoot, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("debug editor exit code = %d; stderr=%q", code, stderr.String())
	}
	var analysis debuglog.EditorAnalysis
	if err := json.Unmarshal(stdout.Bytes(), &analysis); err != nil {
		t.Fatalf("debug editor output is not an analysis: %v", err)
	}
	actions := map[int]bool{}
	for _, frame := range analysis.ReplayFrames {
		if frame.CanReplay {
			actions[frame.EntryIndex] = true
		}
	}
	if len(actions) == 0 || len(analysis.Entries) == 0 {
		t.Fatalf("editor offered %d replay actions over %d entries", len(actions), len(analysis.Entries))
	}

	for i := range analysis.Entries {
		stdout.Reset()
		stderr.Reset()
		code := Run(context.Background(), []string{"debug", "replay", "--log", logPath, "--project", projectRoot, "--entry-index", strconv.Itoa(i), "--json"}, &stdout, &stderr)
		if (code == 0) != actions[i] {
			t.Errorf("entry %d: editor action = %t, replay exit code = %d; stderr=%q", i, actions[i], code, stderr.String())
			continue
		}
		if code != 0 {
			continue
		}
		var plan debuglog.ReplayPlan
		decodeCLIEnvelopeData(t, stdout.Bytes(), "debug replay", &plan)
		if !strings.Contains(plan.Source, "TestProcessor.run();") || strings.Contains(plan.Source, "System.debug(") {
			t.Errorf("entry %d: replay source is not the selected call alone:\n%s", i, plan.Source)
		}
	}
}
