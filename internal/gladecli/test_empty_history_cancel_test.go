package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type cancelDuringEmptyHistoryWrite struct {
	bytes.Buffer
	cancel context.CancelFunc
}

func TestEmptyFailedRerunStdoutContract(t *testing.T) {
	want := "`glade test failed --json` with no saved failures writes a JSON result with status `empty`, exit code `0`, and zero tests."
	for _, path := range []string{
		"../../docs/CLI_OUTPUT_CONTRACT.md",
		"../../site/docs-src/guide/cli-output.md",
		"../../site/docs-src/guide/automation.md",
	} {
		doc, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.Join(strings.Fields(string(doc)), " ")
		if !strings.Contains(text, want) {
			t.Errorf("%s must document the empty failed-test JSON result: %s", path, want)
		}
	}
}

func (w *cancelDuringEmptyHistoryWrite) Write(p []byte) (int, error) {
	w.cancel()
	return w.Buffer.Write(p)
}

func TestEmptyHistoryCancellationDuringOutput(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := &cancelDuringEmptyHistoryWrite{cancel: cancel}
	_, err := runTest(ctx, []string{"--project", t.TempDir(), "--last-failed", "--json"}, out, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(out.Bytes()) {
		t.Fatalf("invalid JSON output: %s", out.String())
	}
}
