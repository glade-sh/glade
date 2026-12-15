package gladecli

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const iterableNativeDir = "../sema/testdata/conformance/iterable_instanceof"

func TestExecIterableExpressionsNativeConformance(t *testing.T) {
	replayIterableExec(t, "anonymous_expressions", false)
}

func TestExecIterableTypeSpellingNativeConformance(t *testing.T) {
	replayIterableExec(t, "canonical_spelling", true)
}

func replayIterableExec(t *testing.T, caseDir string, sharedClass bool) {
	t.Helper()
	dir := filepath.Join(iterableNativeDir, caseDir)
	rows := csv.NewReader(strings.NewReader(readIterableProbe(t, filepath.Join(dir, "org.tsv"))))
	rows.Comma = '	'
	data, err := rows.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range data[1:] {
		if row[2] != "anonymous" {
			continue
		}
		t.Run(row[0], func(t *testing.T) {
			parts := strings.Split(row[0], "_")
			source := readIterableProbe(t, filepath.Join(dir, parts[3]+"-"+parts[4]+".apex"))
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+row[1]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if sharedClass {
				filename := filepath.Join(root, "force-app", "main", "default", "classes", "G2Family.cls")
				writeTestFile(t, filename, readIterableProbe(t, filepath.Join(iterableNativeDir, "shared-types.cls")))
			}
			err := runExec(context.Background(), []string{"--project", root, "--json", source}, io.Discard)
			if row[3] == "true" && row[4] == "true" && row[5] == "ok" {
				if err != nil {
					t.Fatalf("native execution succeeded, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("compiled, want %q", row[5])
			}
			_, got, ok := strings.Cut(err.Error(), ": ")
			if !ok {
				t.Fatalf("unexpected diagnostic format: %v", err)
			}
			want := strings.TrimPrefix(row[5], "compile error: ")
			position, message, _ := strings.Cut(want, " ")
			if sharedClass {
				// The positioned initializer uses exec's established coordinate
				// envelope. Match the captured coordinates and text exactly.
				line, column, ok := strings.Cut(position, ":")
				if !ok {
					t.Fatalf("native diagnostic lacks coordinates: %q", want)
				}
				want = "line " + line + ", column " + column + ": " + message
				if got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
				return
			}
			if got != position+": "+message && got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func readIterableProbe(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
