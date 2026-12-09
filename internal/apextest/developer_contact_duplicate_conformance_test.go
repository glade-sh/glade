package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Replay the four saved Apex observations in g3fix_ledger/g3fix-089-replay.tsv
// against a plain Developer project. The captured Alert and Block inputs use
// the seeded Contact rule without installing either custom rule.
func TestDeveloperContactDuplicateRulesNativeConformance(t *testing.T) {
	t.Setenv("GLADE_STANDARD_DUPLICATE_RULES", "")
	const classes = "force-app/main/default/classes"
	const fixture = "testdata/conformance/dml_policies/project"
	probes := make(map[string]string)
	for _, class := range []string{"DmlPolicyProbe", "DmlPolicyRouteProbe"} {
		body, err := os.ReadFile(filepath.Join(fixture, classes, class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		probes[class] = string(body)
	}

	const assertions = `@IsTest
private class DeveloperContactDuplicateTest {
    @IsTest static void U0087Alert() {
        checkSingle('duplicate_Alert_insert_options_false', 'Alert');
    }
    @IsTest static void U0087Block() {
        checkSingle('duplicate_Block_insert_options_false', 'Block');
    }
    @IsTest static void U0095Alert() {
        checkBatch('batch_Alert_options_false', 'Alert');
    }
    @IsTest static void U0095Block() {
        checkBatch('batch_Block_options_false', 'Block');
    }
    private static void checkSingle(String key, String policy) {
        System.assertEquals('DUPLICATES_DETECTED|false',
            DmlPolicyProbe.duplicateRow(key, policy, 'insert', 'options', 'false'));
        String email = key + '@example.invalid';
        System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE Email = :email]);
    }
    private static void checkBatch(String key, String policy) {
        System.assertEquals('ok,DUPLICATES_DETECTED|2',
            DmlPolicyRouteProbe.duplicateBatch(key, policy, 'options', false));
        String email = key + '@example.invalid';
        String uniqueEmail = 'new-' + email;
        System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE Email = :email]);
        System.assertEquals(1, [SELECT COUNT() FROM Contact WHERE Email = :uniqueEmail]);
    }
}
`
	probes["DeveloperContactDuplicateTest"] = assertions
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			metadata := fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api)
			for class, body := range probes {
				writeFile(t, filepath.Join(root, classes, class+".cls"), body)
				writeFile(t, filepath.Join(root, classes, class+".cls-meta.xml"), metadata)
			}

			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != 4 {
				t.Fatalf("expected four native cases, got %+v", summary)
			}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					if result.Status != testreport.StatusPass {
						t.Errorf("%s: %s: %+v", result.MethodName, result.Status, result.Problem)
					}
				}
			}
		})
	}
}
