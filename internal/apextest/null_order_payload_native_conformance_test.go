package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestPlainNullOrderPayloadNativeConformance(t *testing.T) {
	fixture := plainGlobalDescribeFixture
	definition, err := os.ReadFile(filepath.Join(fixture, "shapes", "plain.json"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	// The second null-order observation combines these independently captured rows.
	fields := []string{
		"Contact.V35H_Acc__c", "Contact.Email", "Account.Site", "Case.ContactId",
		"Case.SuppliedEmail", "Asset.ContactId", "Task.WhoId", "Lead.Title",
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			native := make(map[string]any)
			for _, line := range strings.Split(string(rows), "\n") {
				row := strings.SplitN(line, "\t", 5)
				if len(row) != 5 || row[0] != api || row[1] != "isTest" || row[2] != "plain" {
					continue
				}
				field, ok := strings.CutPrefix(row[3], "nullOrder:")
				if !ok {
					continue
				}
				value := any(row[4])
				if strings.HasPrefix(row[4], "{") || strings.HasPrefix(row[4], `"`) {
					if err := json.Unmarshal([]byte(row[4]), &value); err != nil {
						t.Fatal(err)
					}
				}
				native[field] = value
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), string(definition))
			index := loadTestIndex(t, root)
			class := "LaneHProbe" + strings.TrimSuffix(api, ".0") + "Test"
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "nullOrder2", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing nullOrder2 assertion: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			payload, ok := strings.CutPrefix(problem.Message, "Assertion Failed: OBS|")
			var actual map[string]any
			if problem.Type != "System.AssertException" || !ok || json.Unmarshal([]byte(payload), &actual) != nil || len(actual) != len(fields) {
				t.Fatalf("invalid nullOrder2 assertion: %s", problem.Type)
			}
			for _, field := range fields {
				want, captured := native[field]
				got, present := actual[field]
				if !captured || !present || !reflect.DeepEqual(got, want) {
					t.Errorf("%s: native=%v; Glade=%v", field, want, got)
				}
			}
		})
	}
}

func TestAssetContactParentNativeConformance(t *testing.T) {
	// Native API 50.0, 62.0 and 68.0 captures reject contacts without an Account.
	const source = `
Account a1 = new Account(Name='Asset Parent A');
Account a2 = new Account(Name='Asset Parent B');
insert new List<Account>{a1, a2};
Contact privateContact = new Contact(LastName='Private Contact');
Contact parented = new Contact(LastName='Parented Contact', AccountId=a1.Id);
insert new List<Contact>{privateContact, parented};
List<Database.SaveResult> inserted = Database.insert(new List<Asset>{
    new Asset(Name='private with account', AccountId=a1.Id, ContactId=privateContact.Id),
    new Asset(Name='private without account', ContactId=privateContact.Id),
    new Asset(Name='parented without account', ContactId=parented.Id),
    new Asset(Name='matched account', AccountId=a1.Id, ContactId=parented.Id),
    new Asset(Name='different account', AccountId=a2.Id, ContactId=parented.Id)
}, false);
Asset changed = new Asset(Name='update private', AccountId=a1.Id);
insert changed;
changed.ContactId = privateContact.Id;
Database.SaveResult updated = Database.update(changed, false);
for (Database.SaveResult denied : new List<Database.SaveResult>{inserted[0], inserted[1], updated}) {
    System.assertEquals(false, denied.isSuccess());
    Database.Error failure = denied.getErrors()[0];
    System.assertEquals('PRIVATE_CONTACT_ON_ASSET', String.valueOf(failure.getStatusCode()));
    System.assertEquals('Cannot parent an asset to an unparented contact', failure.getMessage());
    System.assertEquals(0, failure.getFields().size());
}
System.assert(inserted[2].isSuccess());
System.assert(inserted[3].isSuccess());
System.assert(inserted[4].isSuccess());
`
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := plainGlobalDescribeProject(t, api, "")
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := runner.newMachine().Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
