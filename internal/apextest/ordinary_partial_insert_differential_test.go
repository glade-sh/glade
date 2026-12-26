package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// partialInsertProbeSources is the shared project for the partial-insert
// probes. The trigger records the lists it sees and can clear the list the
// caller submitted. observe() reports what the caller sees for each Account
// row, the trigger lists, and the DML statement and row charges.
func partialInsertProbeSources(testBody string) map[string]string {
	return map[string]string{
		"classes/PartialInsertProbeState.cls": `public class PartialInsertProbeState {
	public static List<SObject> submitted;
	public static Boolean clearSubmitted = false;
	public static Boolean editDescription = false;
	public static Boolean renameAccounts = false;
	public static List<Integer> beforeSizes = new List<Integer>();
	public static List<Integer> afterSizes = new List<Integer>();
}`,
		"triggers/PartialInsertProbeTrigger.trigger": `trigger PartialInsertProbeTrigger on Account (before insert, after insert) {
	if (Trigger.isBefore) {
		PartialInsertProbeState.beforeSizes.add(Trigger.new.size());
		if (PartialInsertProbeState.editDescription) {
			for (Account row : Trigger.new) {
				row.Description = 'Before insert';
			}
		}
	} else {
		PartialInsertProbeState.afterSizes.add(Trigger.new.size());
		if (PartialInsertProbeState.renameAccounts) {
			List<Account> renamed = new List<Account>();
			for (Account row : Trigger.new) {
				renamed.add(new Account(Id = row.Id, Name = 'Renamed'));
			}
			update renamed;
		}
		if (PartialInsertProbeState.clearSubmitted) {
			PartialInsertProbeState.submitted.clear();
		}
	}
}`,
		"classes/PartialInsertProbeTest.cls": `@IsTest private class PartialInsertProbeTest {
	static SObject blank(String objectName) {
		return Schema.getGlobalDescribe().get(objectName).newSObject();
	}
	static List<SObject> accounts(String prefix, Integer count) {
		List<SObject> rows = new List<SObject>();
		for (Integer i = 0; i < count; i++) {
			rows.add(new Account(Name = prefix + i));
		}
		return rows;
	}
	static String observe(List<SObject> rows, String mode) {
		PartialInsertProbeState.beforeSizes.clear();
		PartialInsertProbeState.afterSizes.clear();
		Integer submitted = rows.size();
		Integer statements = Limits.getDmlStatements();
		Integer dmlRows = Limits.getDmlRows();
		List<Database.SaveResult> saves;
		if (mode == 'user') {
			saves = Database.insert(rows, false, AccessLevel.USER_MODE);
		} else if (mode == 'system') {
			saves = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
		} else {
			saves = Database.insert(rows, false);
		}
		List<String> accountRows = new List<String>();
		List<String> otherRows = new List<String>();
		for (Integer i = 0; i < saves.size() && i < rows.size(); i++) {
			Database.SaveResult save = saves[i];
			String row = save.isSuccess() + ':' + (save.getId() != null) + ':' + (rows[i].Id == save.getId()) + ':' + (rows[i].Id != null);
			for (Database.Error failure : save.getErrors()) {
				row += ':' + failure.getStatusCode() + ':' + failure.getMessage();
			}
			if (rows[i].getSObjectType() == Account.SObjectType) {
				accountRows.add(row);
			} else {
				otherRows.add(i + '=' + row);
			}
		}
		// Collapse runs of identical Account rows so long lists stay readable.
		List<String> collapsed = new List<String>();
		Integer run = 0;
		for (Integer i = 0; i < accountRows.size(); i++) {
			run++;
			if (i + 1 == accountRows.size() || accountRows[i + 1] != accountRows[i]) {
				collapsed.add(run + 'x' + accountRows[i]);
				run = 0;
			}
		}
		return 'results=' + saves.size() + '/' + submitted
			+ '|accounts=' + String.join(collapsed, ',')
			+ '|others=' + String.join(otherRows, ',')
			+ '|before=' + PartialInsertProbeState.beforeSizes
			+ '|after=' + PartialInsertProbeState.afterSizes
			+ '|list=' + rows.size()
			+ '|statements=' + (Limits.getDmlStatements() - statements)
			+ '|rows=' + (Limits.getDmlRows() - dmlRows);
	}
` + testBody + `
}`,
	}
}

func runPartialInsertProbe(t *testing.T, api, testBody, method string) string {
	t.Helper()
	return runPartialInsertProbeInProject(t, t.TempDir(), api, testBody, method)
}

func runPartialInsertProbeInProject(t *testing.T, root, api, testBody, method string) string {
	t.Helper()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	for rel, source := range partialInsertProbeSources(testBody) {
		path := filepath.Join(root, "force-app/main/default", rel)
		writeFile(t, path, source)
		kind := "ApexClass"
		if strings.HasSuffix(rel, ".trigger") {
			kind = "ApexTrigger"
		}
		writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
	}
	index := loadTestIndex(t, root)
	run := Run(index, Options{SelectedClasses: []string{"PartialInsertProbeTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one result for %s: %+v", method, run.Summary())
	}
	problem := run.Suites[0].Cases[0].Problem
	if problem == nil {
		t.Fatalf("%s reported no observation", method)
	}
	_, observation, ok := strings.Cut(problem.Message, "OBS|")
	if !ok {
		t.Fatalf("%s: %s: %s", method, problem.Type, problem.Message)
	}
	return observation
}

// ordinaryPartialInsertProbes are partial list inserts without a setup
// object. The expected observations were recorded on
// api62-68/v040-int3 (ba6e149269), before the setup row refusals. They pin
// the ordinary path around the native cases checked by PIRuns.
const ordinaryPartialInsertProbes = `
	@IsTest static void chunked() {
		System.assert(false, 'OBS|' + observe(accounts('Chunk', 201), 'system'));
	}
	@IsTest static void afterTriggerClearsList() {
		List<SObject> rows = accounts('Clear', 2);
		PartialInsertProbeState.submitted = rows;
		PartialInsertProbeState.clearSubmitted = true;
		String observed = observe(rows, 'system');
		System.assert(false, 'OBS|' + observed + '|saved=' + [SELECT COUNT() FROM Account]);
	}
	@IsTest static void userMode() {
		System.assert(false, 'OBS|' + observe(accounts('User', 2), 'user'));
	}
`

var ordinaryPartialInsertBase = map[string]string{
	"chunked":                "results=201/201|accounts=201xtrue:true:true:true|others=|before=(200, 1)|after=(200, 1)|list=201|statements=1|rows=201",
	"afterTriggerClearsList": "results=2/2|accounts=|others=|before=(2)|after=(2)|list=0|statements=1|rows=2|saved=2",
	"userMode":               "results=2/2|accounts=2xtrue:true:true:true|others=|before=(2)|after=(2)|list=2|statements=1|rows=2",
}

func TestOrdinaryPartialInsertMatchesBase(t *testing.T) {
	for method, want := range ordinaryPartialInsertBase {
		t.Run(method, func(t *testing.T) {
			if got := runPartialInsertProbe(t, "62.0", ordinaryPartialInsertProbes, method); got != want {
				t.Fatalf("ordinary partial insert moved from the base\nbase:  %s\nGlade: %s", want, got)
			}
		})
	}
}

// The Name of an account names no record for a lookup, whether an account of that
// name is stored, in the same list, or nowhere. The row fails and the others are
// saved.
//
// NATIVE internal/apextest/testdata/conformance/insert_with_whole_parent/org.tsv WprTV62.insertParentWithoutAnId, WprTV67.insertParentWithoutAnId istest 68.0
// NATIVE internal/apextest/testdata/conformance/setup_insert_row_refusal/org.tsv PINameKey-test istest 62.0, 67.0
func TestOrdinaryMixedPartialInsertRefusesAParentNamedByItsName(t *testing.T) {
	const probe = `
	@IsTest static void parentLink() {
		PartialInsertProbeState.renameAccounts = true;
		Account parent = new Account(Name = 'Original');
		Contact child = new Contact(LastName = 'Child', Account = new Account(Name = parent.Name));
		List<Database.SaveResult> saves = Database.insert(new List<SObject>{parent, child}, false, AccessLevel.SYSTEM_MODE);
		Id parentId = saves[0].getId();
		Account savedParent = [SELECT Name FROM Account WHERE Id = :parentId];
		System.assert(false, 'OBS|parent=' + saves[0].isSuccess()
			+ '|child=' + saves[1].getErrors()[0].getStatusCode() + '|children=' + [SELECT COUNT() FROM Contact WHERE LastName = 'Child']
			+ '|renamed=' + (savedParent.Name == 'Renamed'));
	}
`
	const want = "parent=true|child=INVALID_FIELD|children=0|renamed=true"
	if got := runPartialInsertProbe(t, "67.0", probe, "parentLink"); got != want {
		t.Fatalf("want %s, got %s", want, got)
	}
}

// The default-mode field policy fails a denied row before the row pipeline
// and saves the rest as a second pass. These charges match origin/main;
// the native captures do not record statement counts for this shape.
func TestOrdinaryFieldDeniedPartialInsertChargesMatchBase(t *testing.T) {
	const api = "67.0"
	program, err := vm.CompileAnonymousWithOptions(`
		CapObj__c denied = new CapObj__c(Name = 'Permission denied', Required__c = 'required', Optional__c = 'inaccessible');
		List<Database.SaveResult> saves = Database.insert(new List<SObject>{new Account(Name = 'Ordinary probe'), denied}, false);
		System.assertEquals(2, saves.size());
		System.assert(saves[0].isSuccess());
		System.assertEquals(new List<String>{'Optional__c'}, saves[1].getErrors()[0].getFields());
	`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, "testdata/conformance/admin_optional_field_api_matrix/project")
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	machine := runner.newMachine()
	machine.EnableTestContext()
	result, err := machine.ExecuteInClass(program, "AdminProbe")
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintf("statements=%d rows=%d accounts=%d", result.Limits.DMLStatements, result.Limits.DMLRows, len(machine.Org.Objects["Account"].Records))
	if want := ordinaryFieldDeniedPartialInsertBase; got != want {
		t.Fatalf("ordinary field-denied partial insert charges moved from the base\nbase:  %s\nGlade: %s", want, got)
	}
}

const ordinaryFieldDeniedPartialInsertBase = "statements=2 rows=2 accounts=1"
