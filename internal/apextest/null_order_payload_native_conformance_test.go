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
			// Both test classes call the API 67 LaneHProbe. Its captured sort reads
			// the custom Contact lookup granted through LaneHFields.
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [LaneHFields]\n")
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

func TestContactSortFieldGrantNativeControls(t *testing.T) {
	fixture := plainGlobalDescribeFixture
	rows := readNativeTSV(t, filepath.Join(fixture, "sort-grant-controls", "org.tsv"))
	// sort-grant-controls/org.tsv retains the original sort observations (lines 2–9),
	// the 19-version capture (10–123), and its independent repeat (124–237).
	apis := nativeAPIs50Through68()
	if want := 8 + 2*len(apis)*2*3; len(rows) != want {
		t.Fatalf("want %d native grant observations, got %d", want, len(rows))
	}
	native := map[[4]string]map[string]string{}
	for _, row := range rows {
		native[[4]string{row["api"], row["permission_set"], row["method"], row["capture"]}] = row
	}
	for _, api := range apis {
		for _, grants := range []string{"unassigned", "assigned"} {
			t.Run(api+"/"+grants, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, filepath.Join(fixture, "project"), root, api)
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
				if grants == "assigned" {
					writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [LaneHFields]\n")
				}
				index := loadTestIndex(t, root)
				for _, method := range []string{"nullOrder0", "nullOrder2", "assignmentCount"} {
					run := Run(index, Options{SelectedClasses: []string{"LaneHProbe67Test"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
						t.Fatalf("%s missing assertion: %+v", method, run.Summary())
					}
					problem := run.Suites[0].Cases[0].Problem
					if problem.Type != "System.AssertException" {
						t.Fatalf("%s: expected an assertion, got %s", method, problem.Type)
					}
					captures := []string{"first", "repeat"}
					if method != "assignmentCount" && (api == "67.0" || api == "68.0") {
						captures = append(captures, "original")
					}
					for _, capture := range captures {
						row := native[[4]string{api, grants, method, capture}]
						if row == nil {
							t.Fatalf("missing %s native observation for %s", capture, method)
						}
						checkContactGrantObservation(t, row, problem.Message)
					}
				}
			})
		}
	}
}

func checkContactGrantObservation(t *testing.T, row map[string]string, message string) {
	t.Helper()
	if row["method"] == "assignmentCount" {
		if want := "Assertion Failed: COUNT|" + row["observation"]; message != want {
			t.Errorf("%s assignment count: got %q, want %q", row["capture"], message, want)
		}
		return
	}
	payload, ok := strings.CutPrefix(message, "Assertion Failed: OBS|")
	var got map[string]any
	if !ok || json.Unmarshal([]byte(payload), &got) != nil {
		t.Fatalf("%s invalid observation: %s", row["method"], message)
	}
	var want any = row["observation"]
	if row["permission_set"] == "assigned" || strings.HasPrefix(row["observation"], "{") {
		if err := json.Unmarshal([]byte(row["observation"]), &want); err != nil {
			t.Fatal(err)
		}
	}
	if !reflect.DeepEqual(got[row["field"]], want) {
		t.Errorf("%s %s.%s: got %v, want %v", row["capture"], row["method"], row["field"], got[row["field"]], want)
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
