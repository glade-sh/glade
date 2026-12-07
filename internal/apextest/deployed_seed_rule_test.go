package apextest

import (
	"os"
	"path/filepath"
	"testing"
)

// Isolated Apex tests can query deployed custom metadata:
// https://trailhead.salesforce.com/content/learn/modules/custom_metadata_types_adv/cmt_develop
func TestDeployedSeedRuleFactorySelection(t *testing.T) {
	for _, tc := range []struct {
		method     string
		withRecord bool
	}{
		{"withDeployedRule", true},
		{"withoutDeployedRule", false},
	} {
		t.Run(tc.method, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, "testdata/deployed_seed_rule", root)
			if !tc.withRecord {
				err := os.Remove(filepath.Join(root, "force-app/main/default/customMetadata/SeedRule.AccountDefault.md-meta.xml"))
				if err != nil {
					t.Fatal(err)
				}
			}

			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"SeedRuleFactoryTest"},
				SelectedMethod:  tc.method,
			})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("summary=%#v problem=%q", got, firstRunProblem(run))
			}
		})
	}
}
