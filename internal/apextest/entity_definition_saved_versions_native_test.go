package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestEntityDefinitionSavedSearchVersionsNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_sosl_saved"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "source_api,route,observation")
	if len(rows) != 19 {
		t.Fatalf("got %d source APIs, want 19", len(rows))
	}
	index, runner := entitySearchVersionRunner(t)
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row[0] != api || row[1] != "anonymous-to-saved" {
			t.Fatalf("unexpected source or route on row %d: %s %s", i+2, row[0], row[1])
		}
		t.Run(api, func(t *testing.T) {
			t.Logf("NATIVE sorted EntityDefinition search windows internal/apextest/%s/org.tsv:%d %s %s", fixture, i+2, row[1], api)
			machine := runner.newMachine()
			machine.Org.APIVersion = api
			machine.SetToolingExecuteAnonymous(true)
			source := fmt.Sprintf("System.assert(false, 'OBS|' + JSON.serialize(EntitySoslProbe%d.observe()));", 50+i)
			_, err := runAnonymousObservationOnMachine(t, machine, index, source, api)
			compareMethodObservation(t, row[2], anonymousAssertionMessage(t, err))
		})
	}
}

func entitySearchVersionRunner(t *testing.T) (typesys.Index, *conformanceRunner) {
	t.Helper()
	root := copyNativeBehaviorProject(t, "testdata/conformance/entity_definition_sosl/project", "68.0")
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["Communities"],"settings":{"quoteSettings":{"enableQuote":true},"communitiesSettings":{"enableNetworksEnabled":true}}}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	source := readTestFile(t, filepath.Join(classes, "EntitySoslProbe.cls"))
	for major := 50; major <= 68; major++ {
		name := fmt.Sprintf("EntitySoslProbe%d", major)
		path := filepath.Join(classes, name+".cls")
		writeFile(t, path, strings.Replace(source, "class EntitySoslProbe {", "class "+name+" {", 1))
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", major))
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	return index, runner
}

func TestEntityDefinitionMetadataSearchNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_sosl_metadata"
	rows := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "source_api,route,source,observation")
	if len(rows) != 40 {
		t.Fatalf("got %d native projection observations, want 40", len(rows))
	}
	index, runner := entitySearchVersionRunner(t)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			seen := map[string]bool{}
			for i, row := range rows {
				if row[0] != api {
					continue
				}
				source := row[2]
				if row[1] != "Search.query" || seen[source] {
					t.Fatalf("invalid native row %d", i+2)
				}
				seen[source] = true
				t.Run(source, func(t *testing.T) {
					t.Logf("NATIVE EntityDefinition metadata projections internal/apextest/%s/org.tsv:%d %s %s", fixture, i+2, row[1], api)
					b, err := os.ReadFile(filepath.Join(fixture, source))
					if err != nil {
						t.Fatal(err)
					}
					machine := runner.newMachine()
					machine.Org.APIVersion = api
					machine.SetToolingExecuteAnonymous(true)
					result, err := runAnonymousObservationOnMachine(t, machine, index, string(b), api)
					if err != nil || len(result.Debug) != 1 {
						t.Fatalf("result %v, error %v", result.Debug, err)
					}
					compareMethodObservation(t, row[3], "OBS|"+strings.TrimSpace(result.Debug[0]))
				})
			}
			wantCount := 2
			if major == 62 || major == 67 {
				wantCount++
			}
			if len(seen) != wantCount || !seen["facets.apex"] || !seen["identifiers.apex"] || ((major == 62 || major == 67) && !seen["identifierWindow.apex"]) {
				t.Fatalf("missing native metadata observations at %s: %v", api, seen)
			}
		})
	}
}
