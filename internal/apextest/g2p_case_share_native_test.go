package apextest

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// The capture masks native record IDs in Apex. Glade's local Case IDs
// have a different fourth character, so apply the same placeholder in Go.
var localCaseShareProbeID = regexp.MustCompile(`\b5001[[:alnum:]]{11}(?:[[:alnum:]]{3})?\b`)

func TestG2PCaseShareNativeConformance(t *testing.T) {
	classes := readVersionOracleClasses(t, "testdata/conformance/case_share_probes", "Gp", "T_owd", "T_share_read", "T_share_edit", "T_grant")
	for _, topic := range []string{"g2p_case_share_read", "g2p_case_share_default"} {
		scratch := `{"edition":"Developer"}`
		if topic == "g2p_case_share_read" {
			scratch = readTestFile(t, filepath.Join("testdata/conformance", topic, "project-scratch-def.json"))
		}
		outcomes := map[string]string{}
		for _, row := range g2pTopicRows(t, topic) {
			key := row["api"] + "/" + row["id"]
			if outcomes[key] != "" || row["route"] != "istest" || row["class_api"] != row["api"] ||
				row["compiled"] != "true" || row["success"] != "Failed" || row["outcome"] == "" {
				t.Fatalf("%s: invalid native row %s", topic, key)
			}
			outcomes[key] = row["outcome"]
		}
		if len(outcomes) != 19*4 {
			t.Fatalf("%s: got %d native rows, want 76", topic, len(outcomes))
		}
		for _, api := range conformanceAPIs50Through68() {
			t.Run(topic+"/"+api, func(t *testing.T) {
				index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{scratchDefinition: scratch})
				run := Run(index, Options{SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 4 {
					t.Fatalf("expected four probes, got %+v", run.Summary())
				}
				for _, suite := range run.Suites {
					id := strings.ToLower(suite.Name)
					t.Run(id, func(t *testing.T) {
						if len(suite.Cases) != 1 || suite.Cases[0].Status != testreport.StatusFail || suite.Cases[0].Problem == nil {
							t.Fatalf("expected one failing probe, got %+v", suite.Summary())
						}
						problem := *suite.Cases[0].Problem
						problem.Message = localCaseShareProbeID.ReplaceAllString(problem.Message, "[ID]")
						want := outcomes[api+"/"+id]
						if got := "probe=Fail " + problem.Type + ": " + problem.NativeResultMessage(); got != want {
							t.Errorf("Glade %q\nnative %q", got, want)
						}
					})
				}
			})
		}
	}
}
