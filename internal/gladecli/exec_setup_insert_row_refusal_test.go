package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The anonymous rows of setup_insert_row_refusal/org.tsv, through glade exec.
// internal/apextest runs the isTest rows.
func TestRunExecSetupInsertRowRefusalNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "setup_insert_row_refusal")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for number, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		row := strings.Split(line, "\t")
		if len(row) != 9 || row[2] != "anonymous" {
			continue
		}
		id, api := row[0], row[1]
		name, _, _ := strings.Cut(id, "-")
		_, native, ok := strings.Cut(strings.ReplaceAll(row[5], "&#124;", "|"), "OBS|")
		if !ok || strings.HasPrefix(row[8], "tainted") {
			t.Fatalf("org.tsv:%d: unusable native row", number+1)
		}
		ran++
		// NATIVE partial list insert with setup rows setup_insert_row_refusal/org.tsv:<line> anonymous <api>
		t.Run(id+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			source := filepath.Join(fixture, "project")
			err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				text := strings.ReplaceAll(string(body), "__API__", api)
				if rel == "sfdx-project.json" {
					text = strings.ReplaceAll(text, "62.0", api)
				}
				writeTestFile(t, filepath.Join(root, rel), text)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			apex, err := os.ReadFile(filepath.Join(fixture, "anonymous", name+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), []string{"exec", "--project", root, "--json", string(apex)}, &stdout, &stderr); code != 0 {
				t.Fatalf("exit %d\n%s\n%s", code, stdout.String(), stderr.String())
			}
			var envelope struct {
				Data struct {
					Debug []string `json:"debug"`
				} `json:"data"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
				t.Fatalf("exec JSON: %v\n%s", err, stdout.String())
			}
			got := ""
			for _, debug := range envelope.Data.Debug {
				if _, observed, found := strings.Cut(debug, "OBS|"); found {
					got = observed
				}
			}
			if got != native {
				t.Fatalf("org.tsv:%d anonymous %s\nnative: %s\nGlade:  %s", number+1, api, native, got)
			}
		})
	}
	const wantAnonymous = 8*18 + 1
	if ran != wantAnonymous {
		t.Fatalf("ran %d anonymous native rows, want %d", ran, wantAnonymous)
	}
}
