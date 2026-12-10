package apextest

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const originalCalloutFixture = "testdata/conformance/g2p_callout_original"

func originalCalloutProject(t *testing.T, api, flowAPI string) string {
	t.Helper()
	root := t.TempDir()
	metadata := filepath.Join(root, "force-app/main/default")
	fixture := filepath.Join(platformTransactionFixture, "project/force-app/main/default")
	for _, group := range []string{"classes", "triggers", "flows", "objects", "queues"} {
		copyTreePlain(t, filepath.Join(fixture, group), filepath.Join(metadata, group))
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	for _, original := range []string{"V060Prior", "V060PriorTest"} {
		name := strings.ReplaceAll(original, "V060Prior", "Probe")
		path := filepath.Join(metadata, "classes", name+".cls")
		source := readSavedApexFixture(t, "testdata/conformance/g2p_callout_control/sources/"+original+".cls")
		writeFile(t, path, strings.ReplaceAll(source, "V060Prior", "Probe"))
	}
	copyTreePlain(t, filepath.Join(originalCalloutFixture, "LegacyNeighborTest.cls"), filepath.Join(metadata, "classes/LegacyNeighborTest.cls"))
	classMeta := readSavedApexFixture(t, filepath.Join(fixture, "classes/CapturePlatformProbe.cls-meta.xml"))
	for _, name := range []string{"CapturePlatformProbe", "CapturePlatformProbeTest", "Probe", "ProbeTest", "LegacyNeighborTest"} {
		writeFile(t, filepath.Join(metadata, "classes", name+".cls-meta.xml"), strings.ReplaceAll(classMeta, "62.0", api))
	}
	trigger := filepath.Join(metadata, "triggers/CaptureAccountChange.trigger-meta.xml")
	writeFile(t, trigger, strings.ReplaceAll(readSavedApexFixture(t, trigger), "62.0", api))
	flow := filepath.Join(metadata, "flows/CaptureEvent.flow-meta.xml")
	writeFile(t, flow, strings.ReplaceAll(readSavedApexFixture(t, flow), "<apiVersion>62.0", "<apiVersion>"+flowAPI))
	return root
}

func savedCalloutOutcome(result testreport.Case) string {
	if result.Problem != nil {
		return result.Problem.Type + ": " + result.Problem.NativeResultMessage()
	}
	if result.Status == testreport.StatusPass {
		return "Pass"
	}
	return string(result.Status)
}

func TestG2PCalloutOriginalNative(t *testing.T) {
	const table = originalCalloutFixture + "/org.tsv"
	rows := readNativeTSV(t, table)
	if len(rows) != 52 {
		t.Fatalf("expected 52 native saved results, got %d", len(rows))
	}
	type versions struct{ apex, flow string }
	groups := map[versions][]int{}
	for i, row := range rows {
		v := versions{row["api"], row["flow_api"]}
		groups[v] = append(groups[v], i)
	}
	for v, lines := range groups {
		t.Run(v.apex+"/flow"+v.flow, func(t *testing.T) {
			index := loadTestIndex(t, originalCalloutProject(t, v.apex, v.flow))
			type selection struct{ class, methods string }
			scopes := map[selection]map[string]testreport.Case{}
			for _, i := range lines {
				row := rows[i]
				class, method, ok := strings.Cut(row["case"], ".")
				if !ok {
					t.Fatalf("invalid saved test %q", row["case"])
				}
				scope := selection{class, row["selection"]}
				if scopes[scope] == nil {
					opts := Options{SelectedClasses: []string{class}, Parallelism: 2, ParallelMethods: true, NoDiskCache: true}
					var selected []TestCase
					if scope.methods != "class" {
						methods := strings.Split(scope.methods, ",")
						for _, c := range Discover(index, opts) {
							if slices.Contains(methods, c.MethodName) {
								selected = append(selected, c)
							}
						}
						if len(selected) != len(methods) {
							t.Fatalf("incomplete method selection %v", scope)
						}
					}
					run := RunCasesContext(context.Background(), index, opts, selected)
					scopes[scope] = map[string]testreport.Case{}
					for _, suite := range run.Suites {
						for _, result := range suite.Cases {
							scopes[scope][result.MethodName] = result
						}
					}
				}
				if class == "LegacyNeighborTest" {
					for _, sibling := range strings.Split(scope.methods, ",") {
						switch sibling {
						case "emptyWindow", "explicitDelivery", "stopDelivery", "rejectedFlowDecision":
							if got := savedCalloutOutcome(scopes[scope][sibling]); got != "Pass" {
								t.Errorf("NATIVE %s internal/apextest/%s:%d %s %s: Salesforce Pass, Glade %q", sibling, table, i+2, row["route"], v.apex, got)
							}
						}
					}
				}
				result, exists := scopes[scope][method]
				if got := savedCalloutOutcome(result); !exists || got != row["outcome"] {
					t.Errorf("NATIVE %s internal/apextest/%s:%d %s %s: Salesforce %q, Glade %q", method, table, i+2, row["route"], v.apex, row["outcome"], got)
				}
				// Only ProbeTest.observe retained the native stack for both selectors.
				if row["case"] == "ProbeTest.observe" {
					stack := ""
					if result.Problem != nil {
						stack = result.Problem.ApexStackTrace
					}
					if stack != row["stack"] {
						t.Errorf("NATIVE %s stack internal/apextest/%s:%d %s %s: Salesforce %q, Glade %q", method, table, i+2, row["route"], v.apex, row["stack"], stack)
					}
				}
			}
		})
	}
}
