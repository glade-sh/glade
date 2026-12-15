package apextest

import (
	"path/filepath"
	"testing"
)

func TestEmailRecipientAccessModeNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/email_recipient_access_mode"
	for _, suite := range []struct {
		family string
		probes []string
	}{
		{"g2p_email", []string{"GpE01", "GpE02", "GpE09"}},
		{"g2p_async", []string{"GpE20", "GpE20N", "GpE21", "GpE21N"}},
	} {
		t.Run(suite.family, func(t *testing.T) {
			type observation struct {
				outcome string
				line    int
			}
			apis := conformanceAPIs50Through68()
			path := filepath.Join(fixture, suite.family, "org.tsv")
			rows := readReleaseGateTSV(t, path, "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
			if len(rows) != len(apis)*len(suite.probes) {
				t.Fatalf("%s has %d rows, want %d", path, len(rows), len(apis)*len(suite.probes))
			}
			observations := make(map[[2]string]observation, len(rows))
			for i, row := range rows {
				probe, api := row[0], row[1]
				key := [2]string{api, probe}
				if row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || row[6] != api || observations[key].line != 0 {
					t.Fatalf("unexpected capture at %s:%d for %s at %s", path, i+2, probe, api)
				}
				observations[key] = observation{row[5], i + 2}
			}
			for _, api := range apis {
				t.Run(api, func(t *testing.T) {
					root := copyNativeBehaviorProject(t, filepath.Join(fixture, "project"), api)
					if suite.family == "g2p_async" {
						writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [GpLogFls]\n")
					}
					report := Run(loadTestIndex(t, root), Options{
						SelectedClasses: suite.probes, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
					})
					if len(report.Suites) != len(suite.probes) {
						t.Fatalf("got %d probe suites, want %d", len(report.Suites), len(suite.probes))
					}
					seen := make(map[string]bool, len(suite.probes))
					for _, run := range report.Suites {
						t.Run(run.Name, func(t *testing.T) {
							want := observations[[2]string{api, run.Name}]
							if want.line == 0 || seen[run.Name] || len(run.Cases) != 1 || run.Cases[0].MethodName != "probe" {
								t.Fatalf("unexpected suite for %s at %s", run.Name, api)
							}
							seen[run.Name] = true
							result := run.Cases[0]
							got := "probe=" + string(result.Status)
							if result.Problem != nil {
								got = "probe=Fail " + result.Problem.Type + ": " + result.Problem.Message
							}
							if got != want.outcome {
								t.Fatalf("%s:%d native = %q, Glade = %q", path, want.line, want.outcome, got)
							}
						})
					}
				})
			}
		})
	}
}
