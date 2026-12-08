package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDuplicateIndexedProjectRunnerBulk(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := copyDuplicateRuleProject(t, api)
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "matchingRules/Contact.matchingRule-meta.xml"), `<MatchingRules xmlns="http://soap.sforce.com/2006/04/metadata"><matchingRules><fullName>BulkName</fullName><label>Bulk Name</label><matchingRuleItems><blankValueBehavior>NullNotAllowed</blankValueBehavior><fieldName>LastName</fieldName><matchingMethod>LastName</matchingMethod></matchingRuleItems><ruleStatus>Active</ruleStatus></matchingRules></MatchingRules>`)
			writeFile(t, filepath.Join(base, "duplicateRules/Contact.BulkName.duplicateRule-meta.xml"), `<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><actionOnInsert>Block</actionOnInsert><duplicateRuleMatchRules><matchRuleSObjectType>Contact</matchRuleSObjectType><matchingRule>BulkName</matchingRule></duplicateRuleMatchRules><isActive>true</isActive><masterLabel>Bulk Name</masterLabel><securityOption>BypassSharingRules</securityOption><sortOrder>1</sortOrder></DuplicateRule>`)
			class := filepath.Join(base, "classes/DuplicateBulkTest.cls")
			const source = `@IsTest private class DuplicateBulkTest {
			  @IsTest static void observe() {
			    List<Contact> seed = new List<Contact>();
			    for (Integer i=0; i<300; i++) seed.add(new Contact(LastName=String.valueOf(i)));
			    insert seed;
			    List<Contact> rows = new List<Contact>{new Contact(LastName='44'),new Contact(LastName='45'),new Contact(LastName='99999')};
			    List<Datacloud.FindDuplicatesResult> found = %s;
			    List<Database.SaveResult> saved = %s;
			    System.assert(false, 'bulk:' + JSON.serialize(new List<Object>{found,saved}));
			  }

			  private static List<Datacloud.FindDuplicatesResult> findOneAtATime(List<Contact> rows) {
			    List<Datacloud.FindDuplicatesResult> found = new List<Datacloud.FindDuplicatesResult>();
			    for (Contact row : rows) {
			      found.add(Datacloud.FindDuplicates.findDuplicates(new List<Contact>{row})[0]);
			    }
			    return found;
			  }

			  private static List<Database.SaveResult> saveOneAtATime(List<Contact> rows) {
			    List<Database.SaveResult> saved = new List<Database.SaveResult>();
			    for (Contact row : rows) {
			      saved.add(Database.insert(row, false));
			    }
			    return saved;
			  }
			}`
			writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			observe := func(find, save string) [][]any {
				t.Helper()
				writeFile(t, class, fmt.Sprintf(source, find, save))
				index := loadTestIndex(t, root)
				run := Run(index, Options{SelectedClasses: []string{"DuplicateBulkTest"}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("runner report: %+v", run)
				}
				result := run.Suites[0].Cases[0]
				if result.Status != "fail" || result.Problem == nil {
					t.Fatalf("runner report: %+v", result)
				}
				problem := result.Problem
				_, payload, ok := strings.Cut(problem.Message, "bulk:")
				if problem.Type != "System.AssertException" || !ok || !strings.Contains(payload, "DUPLICATES_DETECTED") || !strings.Contains(payload, `"matchConfidence":100.0`) {
					t.Fatalf("runner report: %+v", problem)
				}
				if problem.Detail != "" || len(problem.Stack) != 1 {
					t.Fatalf("runner problem details: %+v", problem)
				}
				frame := problem.Stack[0]
				if frame.Symbol != "DuplicateBulkTest.observe" || filepath.Base(frame.File) != "DuplicateBulkTest.cls" || frame.Line != 9 || frame.Column != 8 {
					t.Fatalf("runner stack: %+v", frame)
				}
				var rows [][]any
				if err := json.Unmarshal([]byte(payload), &rows); err != nil || len(rows) != 2 || len(rows[0]) != 3 || len(rows[1]) != 3 {
					t.Fatalf("expected three find and three save results: %s (decode error: %v)", payload, err)
				}
				return rows
			}

			// Each scalar call has its own candidate scan. Compare the entire
			// decoded report, preserving row and match order.
			want := observe("findOneAtATime(rows)", "saveOneAtATime(rows)")
			got := observe("Datacloud.FindDuplicates.findDuplicates(rows)", "Database.insert(rows, false)")
			if !reflect.DeepEqual(got, want) {
				bulk, _ := json.Marshal(got)
				scalar, _ := json.Marshal(want)
				t.Fatalf("bulk report differs from scalar report:\nbulk: %s\nscalar: %s", bulk, scalar)
			}
		})
	}
}
