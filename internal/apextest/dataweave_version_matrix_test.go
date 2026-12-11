package apextest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunDataWeaveTypedCsvVersionMatrix(t *testing.T) {
	home := os.Getenv("GLADE_DATAWEAVE_APEX_TEST_HOME")
	if home == "" {
		t.Skip("requires explicitly installed DataWeave toolchain")
	}
	t.Setenv("GLADE_HOME", home)
	fixture := filepath.Join("..", "..", "testdata", "local-tests", "dataweave-typed")
	type versionPair struct{ caller, script int }
	pairs := make([]versionPair, 0, 46)
	boundaries := []int{50, 62, 63, 68}
	for _, caller := range boundaries {
		for _, script := range boundaries {
			pairs = append(pairs, versionPair{caller, script})
		}
	}
	// Exercise the native boundary matrix, every matched caller/resource version,
	// and a mixed-version pair for each remaining caller. The typed CSV, text,
	// and malformed JSON observations include both matched-version replays in
	// docs/native-evidence/dataweave_api_window/org.tsv, lines 226-529.
	// See docs/native-evidence/dataweave_typed_csv/org.tsv for the saved tests.
	for version := 50; version <= 68; version++ {
		switch version {
		case 50, 62, 63, 68:
			continue
		}
		pairs = append(pairs, versionPair{version, version})
		next := version + 1
		switch next {
		case 62, 63:
			next = 64
		case 68:
			next = 51
		}
		pairs = append(pairs, versionPair{version, next})
	}
	for _, tc := range pairs {
		caller, script := fmt.Sprintf("%d.0", tc.caller), fmt.Sprintf("%d.0", tc.script)
		t.Run("caller "+caller+" resource "+script, func(t *testing.T) {
			root := t.TempDir()
			err := filepath.WalkDir(fixture, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil || entry.IsDir() {
					return walkErr
				}
				relative, err := filepath.Rel(fixture, path)
				if err != nil {
					return err
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				switch {
				case strings.HasSuffix(relative, ".dwl-meta.xml"):
					data = []byte(strings.ReplaceAll(string(data), "67.0", script))
				case strings.HasSuffix(relative, ".cls-meta.xml"), relative == "sfdx-project.json":
					data = []byte(strings.ReplaceAll(string(data), "67.0", caller))
				}
				writeFile(t, filepath.Join(root, relative), string(data))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			run := Run(loadTestIndex(t, root), Options{})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				payload, _ := json.Marshal(run)
				t.Fatalf("typed CSV API matrix: %s", payload)
			}
		})
	}
}
