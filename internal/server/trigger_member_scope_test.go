package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE direct types_in_trigger/org.tsv anonymous. Both server entry points
// must run the same source generation as the anonymous VM.
func TestTriggerMemberScopeFromAnonymousRequests(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/types_in_trigger", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, line := range strings.Split(read("org.tsv"), "\n") {
		row := strings.Split(line, "\t")
		if row[0] != "direct" {
			continue
		}
		api, want := row[1], "System.AssertException: Assertion Failed: "+row[3]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			base := filepath.Join(root, "force-app/main/default")
			writeServerTestFile(t, filepath.Join(base, "classes/MemberLog.cls"), read("MemberLog.cls"))
			writeServerTestFile(t, filepath.Join(base, "triggers/MemberScope.trigger"), read("MemberScope.trigger"))
			handler := observationProjectServer(t, root)
			for _, route := range []string{"anonymous", "apex-soap"} {
				stage, got := executeAnonymousObservation(t, handler, route, api, read("observe.apex"))
				if stage != "exception" || got != want {
					t.Errorf("%s: %s %q, want exception %q", route, stage, got, want)
				}
			}
		})
	}
}

// NATIVE direct types_in_trigger_more/org.tsv anonymous. Both server entry points
// must run the same source generation as the anonymous VM.
func TestRetainedTriggerTypeFromAnonymousRequests(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance/types_in_trigger_more", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, line := range strings.Split(read("org.tsv"), "\n") {
		row := strings.Split(line, "\t")
		if row[0] != "direct" {
			continue
		}
		api, want := row[1], "System.AssertException: Assertion Failed: "+strings.ReplaceAll(row[3], `\n`, "\n")
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			base := filepath.Join(root, "force-app/main/default")
			for _, path := range []string{"classes/Keep.cls", "classes/T.cls", "triggers/T.trigger", "triggers/HeldScope.trigger", "triggers/WriteScope.trigger"} {
				writeServerTestFile(t, filepath.Join(base, path), read(filepath.Base(path)))
			}
			handler := observationProjectServer(t, root)
			for _, route := range []string{"anonymous", "apex-soap"} {
				stage, got := executeAnonymousObservation(t, handler, route, api, read("direct.apex"))
				if stage != "exception" || got != want {
					t.Errorf("%s: %s %q, want exception %q", route, stage, got, want)
				}
			}
		})
	}
}
