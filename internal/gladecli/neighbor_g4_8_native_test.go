package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestG4AnonymousUserRecordAccessSystemModeNativeConformance(t *testing.T) {
	const base = "testdata/conformance/anonymous_named_case_lead_access/neighbor-g4-8"
	for _, row := range readCriteriaTSV(t, filepath.Join(base, "org.tsv")) {
		t.Run(row["api"], func(t *testing.T) {
			observeG4AnonymousRecordAccess(t, base, row["api"], "LarkStandard.apex", "probe.apex", true, row["outcome"])
		})
	}
}

func observeG4AnonymousRecordAccess(t *testing.T, base, api, seed, probe string, metadata bool, want string) {
	t.Helper()
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(base, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, object := range []string{"Case", "Lead"} {
		if metadata {
			path := filepath.Join("force-app/main/default/objects", object, object+".object-meta.xml")
			writeTestFile(t, filepath.Join(root, path), read(path))
		}
	}
	db := filepath.Join(root, "state.sqlite")
	runCriteriaExec(t, root, db, read(seed)+"\nSystem.debug('OBS|setup');")
	logPath := filepath.Join(root, "observe.log")
	var out bytes.Buffer
	if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--log-out", logPath, read(probe)}, &out); err != nil {
		t.Fatalf("anonymous probe execution failed: %v", err)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	var observations []string
	for _, line := range strings.Split(string(log), "\n") {
		if _, value, ok := strings.Cut(line, "|DEBUG|G4:"); ok {
			observations = append(observations, value)
		}
	}
	if got := strings.Join(observations, ","); got != want {
		t.Errorf("Glade=%q native=%q", got, want)
	}
}
