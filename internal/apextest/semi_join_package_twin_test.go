package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE a semi-join on a packaged object that the org lacks fails on that object,
// also beside a local object of the same name
// internal/apextest/testdata/conformance/semi_join_package_twin/org.tsv anonymous 50.0, 62.0, 67.0, 68.0
func TestSemiJoinPackageTwinNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		runAnonymousSchemaFixture(t, "testdata/conformance/semi_join_package_twin", nil, "objects", map[string]string{"*": "SBQQ"})
	})
}

// The project's own object does not change what a semi-join on a packaged
// object of the same local name compiles to, whether the source uses the
// packaged type elsewhere or not.
func TestSemiJoinOnPackagedObjectIgnoresLocalTwin(t *testing.T) {
	for name, use := range map[string]string{
		"queryOnly":   "",
		"generic":     "static List<SBQQ__Quote__c> quotes;",
		"declaration": "static SBQQ__Quote__c quote;",
		"read":        "static Id use(SBQQ__Quote__c q) { return q.SBQQ__Account__c; }",
		"assigned":    "static void use(SBQQ__Quote__c q, Id v) { q.SBQQ__Account__c = v; }",
		"created":     "static SObject use() { return new SBQQ__Quote__c(SBQQ__Account__c = null); }",
	} {
		for _, query := range []string{
			"SELECT Id FROM Account WHERE Id IN (SELECT SBQQ__Account__c FROM SBQQ__Quote__c)",
			"SELECT Id FROM SBQQ__Quote__c WHERE SBQQ__Account__c IN (SELECT Id FROM Account)",
		} {
			errors := map[bool]string{}
			for _, twin := range []bool{false, true} {
				root := emptyProjectAtAPI(t, "68.0")
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
				// Declared nowhere, the prefix would stand for the local twin.
				writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"SBQQ\"]\n")
				local := "Order_Note__c"
				if twin {
					local = "Quote__c"
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/objects", local, local+".object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Local</label><pluralLabel>Locals</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls"), "public class Q {\n"+use+"\nstatic List<SObject> run() { return ["+query+"]; }\n}")
				writeFile(t, filepath.Join(root, "force-app/main/default/classes/Q.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
				var messages []string
				for _, item := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
					if item.Severity == diagnostic.Error {
						messages = append(messages, item.Message)
					}
				}
				errors[twin] = strings.Join(messages, "; ")
				if (name == "generic" || name == "declaration") && len(messages) != 0 {
					t.Errorf("source stub %s refused: %s", name, errors[twin])
				}
			}
			if errors[true] != errors[false] {
				t.Errorf("%s: %s\nwith a local twin %q\n          without %q", name, query, errors[true], errors[false])
			}
		}
	}
}
