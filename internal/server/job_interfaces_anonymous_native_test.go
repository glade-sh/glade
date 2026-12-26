package server

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestJobInterfacesAnonymousNativeConformance submits the classes of the
// job-interfaces project from anonymous Apex. The compiler admits any object
// in System.enqueueJob and only the wanted interface elsewhere.
//
// NATIVE classes with several job interfaces ../apextest/testdata/conformance/job-interfaces/anonymous.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestJobInterfacesAnonymousNativeConformance(t *testing.T) {
	base := filepath.Join("..", "apextest", "testdata", "conformance", "job-interfaces")
	raw, err := os.ReadFile(filepath.Join(base, "anonymous.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")[1:]
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			source := filepath.Join(base, "project")
			if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() || strings.Contains(entry.Name(), "Test.cls") {
					return err
				}
				text, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				name, err := filepath.Rel(source, path)
				if err != nil {
					return err
				}
				writeServerTestFile(t, filepath.Join(root, name), strings.ReplaceAll(string(text), "__API__", api))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			handler := observationProjectServer(t, root)
			ran := 0
			for _, row := range rows {
				cells := strings.Split(row, "\t")
				if !strings.Contains(cells[1], api) {
					continue
				}
				ran++
				want := "exception"
				if cells[3] == "false" {
					want = "compile"
				} else if cells[4] == "OUT ok" {
					want, cells[4] = "success", ""
				}
				if stage, value := executeAnonymousObservation(t, handler, "anonymous", api, cells[5]); stage != want || value != cells[4] {
					t.Errorf("%s: native %s %q; Glade %s %q", cells[0], want, cells[4], stage, value)
				}
			}
			if ran < 15 {
				t.Errorf("ran %d rows", ran)
			}
		})
	}
}
