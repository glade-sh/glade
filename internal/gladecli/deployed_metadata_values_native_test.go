package gladecli

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	deployedMetadataValuesFixture = "../apextest/testdata/conformance/deployed_metadata_values"
	flowAPIVersionFixture         = "../apextest/testdata/conformance/flow_api_version"
)

// deployedMetadataRows returns the native rows of a file by bundle and API.
func deployedMetadataRows(t *testing.T, fixture, name string) map[string]map[deployedComponentRow]int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixture, name))
	if err != nil {
		t.Fatal(err)
	}
	unescape := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "\t")
	native := make(map[string]map[deployedComponentRow]int)
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 8 {
			t.Fatalf("%s:%d has %d cells", name, i+2, len(cells))
		}
		key := cells[0] + "/" + cells[1]
		if native[key] == nil {
			native[key] = make(map[deployedComponentRow]int)
		}
		native[key][deployedComponentRow{cells[4], cells[5] + ":" + cells[6], unescape.Replace(cells[7])}]++
	}
	return native
}

// The labels, field defaults, standard fields, object files and custom
// metadata records a deployment refuses, with the position in the file it
// sends. gaps.txt lists the rows where Glade reports nothing or another problem.
//
// NATIVE deployed_metadata_values internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func TestDeployedMetadataValuesNativeRows(t *testing.T) {
	compareDeployedBundles(t, deployedMetadataValuesFixture)
}

// The text and the numbers a flow's apiVersion may hold, and what a flow
// refused for it does to the flows and the Apex that use it.
//
// NATIVE flow_api_version internal/apextest/testdata/conformance/flow_api_version/deploy.tsv deploy 50.0, 55.0, 62.0, 66.0, 67.0, 68.0
func TestDeployedFlowAPIVersionNativeRows(t *testing.T) {
	compareDeployedBundles(t, flowAPIVersionFixture)
}

// compareDeployedBundles compares every bundle of a fixture with the org's rows.
func compareDeployedBundles(t *testing.T, fixture string) {
	t.Helper()
	text, err := os.ReadFile(filepath.Join(fixture, "gaps.txt"))
	if err != nil {
		t.Fatal(err)
	}
	gaps := strings.Fields(string(text))
	native := deployedMetadataRows(t, fixture, "deploy.tsv")
	for _, key := range slices.Sorted(maps.Keys(native)) {
		t.Run(key, func(t *testing.T) {
			bundle, api, _ := strings.Cut(key, "/")
			root := writePlainDeveloperProject(t, api)
			copyDeployedSources(t, filepath.Join(fixture, bundle), root, "__API__", api)
			glade := deployedComponentRows(t, root)
			for row := range native[key] {
				if gap := bundle + "/" + row.file + ":" + row.position; slices.Contains(gaps, gap) {
					if glade[row] != 0 {
						t.Errorf("%s matches the org; remove it from gaps.txt", gap)
					}
					delete(native[key], row)
				}
			}
			maps.DeleteFunc(glade, func(row deployedComponentRow, _ int) bool {
				return slices.Contains(gaps, bundle+"/"+row.file+":"+row.position)
			})
			compareDeployedComponents(t, native[key], glade)
		})
	}
}

// Standard fields whose presence in the feature-rich org Glade does not know:
// Account.IsCustomerPortal and Tier, Opportunity.Territory2Id,
// User.IsPortalEnabled and PortalRole. The label is refused either way; only
// the message differs.
var featureOrgFieldGaps = []string{"Account.object:23:13", "Account.object:59:13", "Opportunity.object:11:13", "User.object:11:13", "User.object:15:13"}

// An org with person accounts, multiple currencies, teams, territories and
// communities refuses the same share, feed, history and case team objects, and
// a label on every standard field it has.
//
// NATIVE never_deployed_object internal/apextest/testdata/conformance/deployed_metadata_values/rich-org.tsv deploy 50.0, 68.0
func TestDeployedMetadataValuesFeatureOrgNativeRows(t *testing.T) {
	const definition = `{"orgName":"f2","edition":"Developer","features":["PersonAccounts","MultiCurrency","ServiceCloud","Communities","ContactsToMultipleAccounts"],"settings":{"accountSettings":{"enableAccountTeams":true,"enableAccountHistoryTracking":true},"opportunitySettings":{"enableOpportunityTeam":true},"caseSettings":{"enableCaseFeed":true},"territory2Settings":{"enableTerritoryManagement2":true}}}`
	native := deployedMetadataRows(t, deployedMetadataValuesFixture, "rich-org.tsv")
	for _, key := range slices.Sorted(maps.Keys(native)) {
		t.Run(key, func(t *testing.T) {
			bundle, api, _ := strings.Cut(key, "/")
			root := writePlainDeveloperProject(t, api)
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), definition)
			if bundle == "never-deployed" {
				for row := range native[key] {
					name := strings.TrimSuffix(row.file, ".object")
					writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml"),
						fmt.Sprintf("<CustomObject xmlns=%q><label>T</label><pluralLabel>Ts</pluralLabel></CustomObject>", "http://soap.sforce.com/2006/04/metadata"))
				}
			} else {
				copyDeployedSources(t, filepath.Join(deployedMetadataValuesFixture, bundle), root, "__API__", api)
			}
			glade := deployedComponentRows(t, root)
			for _, rows := range []map[deployedComponentRow]int{native[key], glade} {
				maps.DeleteFunc(rows, func(row deployedComponentRow, _ int) bool {
					return slices.Contains(featureOrgFieldGaps, row.file+":"+row.position)
				})
			}
			compareDeployedComponents(t, native[key], glade)
		})
	}
}
