package gladecli

import (
	"bytes"
	"path/filepath"
	"testing"
)

// TestParameterCustomFieldIncrementExecRoute replays the route of
// NATIVE internal/sema/testdata/conformance/parameter-custom-field-increment/org.tsv:2-20
// (anonymous apex calling saved classes, API 50.0-68.0): anonymous Apex calls a
// public with-sharing class whose static method consumes ++ and -- results on
// a custom Number(18,0) field of its custom-object parameter. Native compiles
// at every API; only compilation is asserted, since the grid records no value
// for these cells.
func TestParameterCustomFieldIncrementExecRoute(t *testing.T) {
	const writer = `public with sharing class LedgerWriter {
    public static Ledger__c apply(Ledger__c r, String mode) {
        if (mode == 'preinc') { Decimal changed = ++r.Count__c; }
        else if (mode == 'postinc') { Decimal changed = r.Count__c++; }
        else if (mode == 'predec') { Decimal changed = --r.Count__c; }
        else if (mode == 'postdec') { Decimal changed = r.Count__c--; }
        return r;
    }
}
`
	for _, api := range []string{"50.0", "55.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeTestFile(t, filepath.Join(classes, "LedgerWriter.cls"), writer)
			writeTestFile(t, filepath.Join(classes, "LedgerWriter.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			object := filepath.Join(root, "force-app/main/default/objects/Ledger__c")
			writeTestFile(t, filepath.Join(object, "Ledger__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Ledger</label><pluralLabel>Ledgers</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			writeTestFile(t, filepath.Join(object, "fields/Count__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Count__c</fullName><label>Count</label><precision>18</precision><scale>0</scale><type>Number</type></CustomField>`)
			// The anonymous body names no field, so only the saved class's
			// compilation decides the exit code.
			var stdout, stderr bytes.Buffer
			source := "LedgerWriter.apply(new Ledger__c(), 'none');\n"
			if code := Run(t.Context(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr); code != 0 {
				t.Fatalf("exec exit %d: %s %s", code, stderr.String(), stdout.String())
			}
		})
	}
}
