package apextest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// replaySavedProjectNativeRows runs captured saved tests together with the
// classes and metadata that were staged for their native observations.
func replaySavedProjectNativeRows(t *testing.T, family string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	cases := make(map[string][]string)
	for _, row := range readVMCoreNativeTSV(t, dir, "cases.tsv")[1:] {
		cases[row[0]] = row
	}
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")[1:]
	if len(rows) == 0 {
		t.Fatal("missing native observations")
	}
	for _, row := range rows {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			fixture, ok := cases[id]
			if !ok || row[2] != "istest" || fixture[1] != row[2] {
				t.Fatal("missing saved test fixture")
			}
			class, method, ok := strings.Cut(fixture[3], ".")
			var want []vmCoreNativeObservation
			if !ok || json.Unmarshal([]byte(row[3]), &want) != nil || len(want) != 1 || want[0].Method != method {
				t.Fatal("invalid native saved test observation")
			}
			source, root := filepath.Join(dir, fixture[2]), t.TempDir()
			err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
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
				if rel == "sfdx-project.json" || strings.HasSuffix(rel, "-meta.xml") {
					body = []byte(strings.ReplaceAll(string(body), "__API__", api))
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				return nil
			})
			if err != nil {
				t.Fatal(fmt.Errorf("stage saved test project: %w", err))
			}
			assertVMCoreSavedTest(t, root, class, want[0])
		})
	}
}

func replaySavedObservationMessages(t *testing.T, family, file, class string, expectedRows int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	replaySavedMessagesWithProject(t, filepath.Join(dir, file), class, expectedRows, func(t *testing.T, api string) string {
		return copyPermsetMutingProject(t, filepath.Join(dir, "project"), api)
	})
}

func replaySavedMessagesWithProject(t *testing.T, path, class string, expectedRows int, projectAtAPI func(*testing.T, string) string) {
	t.Helper()
	rows := readReleaseGateTSV(t, path, "api,method,status,exception_type,message,source")
	if len(rows) != expectedRows {
		t.Fatalf("expected %d native observations, got %d", expectedRows, len(rows))
	}
	for _, row := range rows {
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			root := projectAtAPI(t, row[0])
			assertVMCoreSavedTest(t, root, class, vmCoreNativeObservation{
				Status: testreport.Status(row[2]), Method: row[1], ExceptionType: row[3], Message: row[4],
			})
		})
	}
}
