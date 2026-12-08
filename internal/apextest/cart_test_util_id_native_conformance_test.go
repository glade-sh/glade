package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCartTestUtilIDNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/cart-test-util-id"
	const class = "VersionProbe2f21eadb8ec0"
	const sourceAPIFormat = `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`
	org, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer org.Close()
	reader := csv.NewReader(org)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("native grid rows = %d, err = %v", len(rows), err)
	}
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	source := read(class + ".cls")
	dependency := read("R5Noop.cls")
	scratchDef := read("project-scratch-def.json")

	for offset, row := range rows[1:] {
		api := strconv.Itoa(50+offset) + ".0"
		if row[1] != api {
			t.Fatalf("native grid API = %s, want %s", row[1], api)
		}
		want := strings.ReplaceAll(row[2], "&#124;", "|")
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(sourceAPIFormat, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDef)
			classes := filepath.Join(root, "force-app/main/default/classes")
			meta := "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
			writeFile(t, filepath.Join(classes, class+".cls"), source)
			writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), meta)
			writeFile(t, filepath.Join(classes, "R5Noop.cls"), dependency)
			writeFile(t, filepath.Join(classes, "R5Noop.cls-meta.xml"), meta)
			var debug []string
			report := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{class},
				SelectedMethod:  "probe",
				NoDiskCache:     true,
				Parallelism:     1,
				debugSink:       func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if s := report.Summary(); s.Total != 1 || s.Passed != 1 {
				t.Fatalf("saved test run: %+v", report)
			}
			if len(debug) != 1 || debug[0] != want {
				t.Fatalf("native %q; Glade %q", want, debug)
			}
		})
	}
}
