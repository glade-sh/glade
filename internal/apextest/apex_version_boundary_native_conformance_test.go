package apextest

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApexVersionBoundaryNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/apex_version_boundary_capture"
	known := map[string]bool{}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "cases.tsv")) {
		known[row["id"]] = true
	}
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	for _, row := range rows {
		id, api, route, compiled, success, outcome := row[0], row[1], row[2], row[3], row[4], row[5]
		if !known[id] || route != "istest" || row[6] != api || row[7] != "n/a" || row[8] != "n/a" {
			t.Fatalf("invalid boundary row %q", row)
		}
		t.Run(id+"@"+api, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			source, err := os.ReadFile(filepath.Join(fixture, "source", id+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			index, messages := analyzeFloor50CProbe(t, floor50CProbe{class: id, source: string(source)}, api)
			if compiled == "false" && success == "false" {
				want, ok := strings.CutPrefix(outcome, id+": ")
				if !ok {
					t.Fatalf("invalid compile outcome %q", outcome)
				}
				for _, message := range messages {
					if strings.Contains(message, want) {
						return
					}
				}
				t.Fatalf("native compile rejection %q; Glade diagnostics %q", want, messages)
			}
			if compiled != "true" || len(messages) > 0 {
				t.Fatalf("native outcome %q; Glade diagnostics %q", outcome, messages)
			}
			result := Run(index, Options{SelectedClasses: []string{id}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
				t.Fatalf("expected one probe result: %+v", result.Summary())
			}
			problem := result.Suites[0].Cases[0].Problem
			if success == "Passed" && outcome == "probe=Pass" && problem == nil && result.Summary().Passed == 1 {
				return
			}
			const marker = "Assertion Failed: "
			want, ok := strings.CutPrefix(outcome, "probe=Fail ")
			wantType, wantMessage, found := strings.Cut(want, ": ")
			if success != "Failed" || !ok || !found || problem == nil {
				t.Fatalf("native %q; Glade problem %+v", outcome, problem)
			}
			gotMessage := strings.TrimPrefix(problem.Message, marker)
			if wantMessage == marker+"URL_OBS|Url:[delegate=<instance-url>]" {
				if text, ok := strings.CutPrefix(gotMessage, "URL_OBS|Url:[delegate="); ok {
					if parsed, err := url.Parse(strings.TrimSuffix(text, "]")); err == nil && parsed.Scheme == "https" && parsed.Hostname() != "" && strings.HasSuffix(text, "]") {
						gotMessage = "URL_OBS|Url:[delegate=<instance-url>]"
					}
				}
			}
			if problem.Type != wantType || gotMessage != strings.TrimPrefix(wantMessage, marker) {
				t.Fatalf("native %q; Glade %s: %s", want, problem.Type, problem.Message)
			}
		})
	}
}
