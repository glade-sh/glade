package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These probes add refused setup rows to the ordinary partial inserts of
// ordinary_partial_insert_differential_test.go. Each one runs the ordinary
// list first and then the same list with refused rows added, and compares
// what the caller sees for the ordinary rows: results, Ids, trigger lists and
// the submitted list. The native rows are in
// testdata/conformance/setup_insert_row_refusal/org.tsv
// (TestSetupInsertRowRefusalNativeConformance); these probes are the
// reviewer reproductions and the differential checks around them.
const setupInsertRowRefusalProbes = `
	static String ordinaryPart(String observed) {
		List<String> kept = new List<String>();
		for (String part : observed.split('\\|')) {
			if (part.startsWith('accounts=') || part.startsWith('before=') || part.startsWith('after=') || part.startsWith('statements=')) {
				kept.add(part);
			}
		}
		return String.join(kept, '|');
	}
	static String rowsPart(String observed) {
		List<String> kept = new List<String>();
		for (String part : observed.split('\\|')) {
			if (part.startsWith('accounts=') || part.startsWith('statements=')) {
				kept.add(part);
			}
		}
		return String.join(kept, '|');
	}
	static void assertRefused(String observed, Integer index, String objectName) {
		String row = index + '=false:false:true:false:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:DML not allowed on ' + objectName;
		System.assert(observed.contains('=' + row + ',') || observed.contains(',' + row + ',') || observed.contains(row + '|'), objectName + ' row ' + index + ' in ' + observed);
	}

	// Reviewer repro (t2fix-u3): one ChatterExtension and 201 Accounts. The
	// Accounts cross the 200-row trigger chunk and must keep their Ids.
	@IsTest static void chunkedListKeepsIds() {
		PartialInsertProbeState.editDescription = true;
		List<SObject> plain = accounts('Plain', 201);
		String ordinary = observe(plain, 'system');
		List<SObject> rows = new List<SObject>{blank('ChatterExtension')};
		rows.addAll(accounts('Mixed', 201));
		String mixed = observe(rows, 'system');
		System.assert(ordinary.contains('|accounts=201xtrue:true:true:true|'), ordinary);
		System.assertEquals(ordinaryPart(ordinary), ordinaryPart(mixed), mixed);
		System.assert(mixed.startsWith('results=202/202|'), mixed);
		System.assert(mixed.contains('|list=202|statements=1|rows=202'), mixed);
		assertRefused(mixed, 0, 'ChatterExtension');
		for (SObject row : rows) {
			System.assertEquals(row.getSObjectType() == Account.SObjectType, row.Id != null);
		}
		for (Integer i = 0; i < plain.size(); i++) {
			System.assertEquals(plain[i].get('Description'), rows[i + 1].get('Description'), 'mixed row ' + i);
		}
		List<Account> stored = [SELECT Description FROM Account];
		System.assertEquals(402, stored.size());
		for (Account row : stored) {
			System.assertEquals('Before insert', row.Description);
		}
	}

	// Refused rows inside and after the ordinary rows keep input order. A
	// refused row ends the trigger chunk before it (PIRuns and PITriggerClear
	// native rows).
	@IsTest static void refusedRowsKeepInputOrder() {
		String ordinary = observe(accounts('Plain', 201), 'system');
		List<SObject> rows = accounts('Head', 100);
		rows.add(blank('EmailServicesFunction'));
		rows.addAll(accounts('Tail', 101));
		rows.add(new AuthProvider(ExecutionUserId = UserInfo.getUserId()));
		String mixed = observe(rows, 'system');
		System.assertEquals(rowsPart(ordinary), rowsPart(mixed), mixed);
		System.assert(mixed.contains('|before=(100, 101)|after=(100, 101)|list=203|statements=1|rows=203'), mixed);
		assertRefused(mixed, 100, 'EmailServicesFunction');
		assertRefused(mixed, 202, 'AuthProvider');
		System.assertEquals(402, [SELECT COUNT() FROM Account]);
	}

	@IsTest static void refusalSplitsRunsWithDifferentSurvivingTypes() {
		Account first = new Account(Name = 'First');
		Account last = new Account(Name = 'Last');
		Contact contact = new Contact(LastName = 'Contact after refusal');
		List<SObject> rows = new List<SObject>{first, blank('ChatterExtension'), last, contact};
		List<Database.SaveResult> saved = Database.insert(rows, false, AccessLevel.SYSTEM_MODE);
		System.assertEquals(4, saved.size());
		System.assertEquals('DML not allowed on ChatterExtension', saved[1].getErrors()[0].getMessage());
		System.assertEquals(new List<Integer>{1, 1}, PartialInsertProbeState.beforeSizes);
		System.assertEquals(new List<Integer>{1, 1}, PartialInsertProbeState.afterSizes);
		for (Integer index : new List<Integer>{0, 2, 3}) {
			System.assert(saved[index].isSuccess(), 'row ' + index);
			System.assertEquals(saved[index].getId(), rows[index].Id, 'row ' + index);
		}
		System.assertEquals(saved[0].getId(), first.Id, 'first Account alias');
		System.assertEquals(saved[2].getId(), last.Id, 'last Account alias');
		System.assertEquals(saved[3].getId(), contact.Id, 'Contact alias');
	}

	// Reviewer repro (t2fix-u3): an after-insert trigger clears the static
	// list passed to Database.insert. The list stays empty, as it does for
	// the ordinary partial insert.
	@IsTest static void afterTriggerListEditSurvives() {
		List<SObject> plain = accounts('Plain', 2);
		PartialInsertProbeState.submitted = plain;
		PartialInsertProbeState.clearSubmitted = true;
		String ordinary = observe(plain, 'system');
		System.assert(ordinary.contains('|list=0|'), ordinary);

		List<SObject> rows = accounts('Mixed', 2);
		rows.add(1, blank('ChatterExtension'));
		PartialInsertProbeState.submitted = rows;
		String mixed = observe(rows, 'system');
		System.assert(mixed.startsWith('results=3/3|'), mixed);
		System.assert(mixed.contains('|before=(1, 1)|after=(1, 1)|list=0|statements=1|rows=3'), mixed);
		System.assertEquals(0, rows.size());
		System.assertEquals(0, PartialInsertProbeState.submitted.size());
		System.assertEquals(4, [SELECT COUNT() FROM Account]);
	}

	// Reviewer repro (t2fix-u1): a refused AuthProvider row in an explicit
	// USER_MODE partial insert leaves the Account row to save.
	@IsTest static void userModeSavesOrdinaryRows() {
		String ordinary = observe(accounts('Plain', 1), 'user');
		Account account = new Account(Name = 'Mixed user mode');
		List<SObject> rows = new List<SObject>{account, new AuthProvider(ExecutionUserId = UserInfo.getUserId())};
		String mixed = observe(rows, 'user');
		System.assert(ordinary.contains('|accounts=1xtrue:true:true:true|'), ordinary);
		System.assertEquals(ordinaryPart(ordinary), ordinaryPart(mixed), mixed);
		System.assert(mixed.contains('|list=2|statements=1|rows=2'), mixed);
		assertRefused(mixed, 1, 'AuthProvider');
		System.assertNotEquals(null, account.Id);
		System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Mixed user mode']);

		rows = new List<SObject>{new AuthProvider(ExecutionUserId = UserInfo.getUserId()), new Account(Name = 'Mixed user mode')};
		mixed = observe(rows, 'user');
		System.assertEquals(ordinaryPart(ordinary), ordinaryPart(mixed), mixed);
		assertRefused(mixed, 0, 'AuthProvider');
		System.assertEquals(2, [SELECT COUNT() FROM Account WHERE Name = 'Mixed user mode']);
	}

	// The default overload is the natively captured call.
	@IsTest static void defaultOverloadSavesOrdinaryRows() {
		String ordinary = observe(accounts('Plain', 2), 'default');
		List<SObject> rows = accounts('Mixed', 2);
		rows.add(0, new AuthProvider(ExecutionUserId = UserInfo.getUserId()));
		rows.add(blank('ChatterExtension'));
		String mixed = observe(rows, 'default');
		System.assertEquals(ordinaryPart(ordinary), ordinaryPart(mixed), mixed);
		System.assert(mixed.contains('|list=4|statements=1|rows=4'), mixed);
		assertRefused(mixed, 0, 'AuthProvider');
		assertRefused(mixed, 3, 'ChatterExtension');
	}

	@IsTest static void optionsApplyToSurvivingRows() {
		Database.DMLOptions options = new Database.DMLOptions();
		options.optAllOrNone = false;
		options.emailHeader.triggerUserEmail = false;
		Account ordinary = new Account(Name = 'Ordinary options');
		System.assert(Database.insert(ordinary, options).isSuccess());

		Account account = new Account(Name = 'Mixed options');
		List<SObject> rows = new List<SObject>{blank('ChatterExtension'), account};
		Integer statements = Limits.getDmlStatements();
		Integer submitted = Limits.getDmlRows();
		List<Database.SaveResult> saved = Database.insert(rows, options);
		System.assertEquals(2, saved.size());
		System.assertEquals('DML not allowed on ChatterExtension', saved[0].getErrors()[0].getMessage());
		System.assert(saved[1].isSuccess());
		System.assertNotEquals(null, account.Id);
		System.assertEquals(saved[1].getId(), account.Id);
		System.assertEquals(1, Limits.getDmlStatements() - statements);
		System.assertEquals(2, Limits.getDmlRows() - submitted);
	}

	// An ordinary row that fails on its own still fails beside a refused row.
	@IsTest static void ordinaryFailureKeepsItsRow() {
		List<SObject> plain = accounts('Plain', 2);
		plain.add(1, new Account());
		String ordinary = observe(plain, 'default');
		List<SObject> rows = accounts('Mixed', 2);
		rows.add(1, new Account());
		rows.add(2, blank('EmailServicesFunction'));
		String mixed = observe(rows, 'default');
		System.assertEquals(rowsPart(ordinary), rowsPart(mixed), mixed);
		assertRefused(mixed, 2, 'EmailServicesFunction');
		System.assert(mixed.contains('|list=4|statements=1|rows=4'), mixed);
	}

	// A list of refused rows alone names each row's own object, saves nothing
	// and still charges the statement (PISetupOnly native rows).
	@IsTest static void setupOnlyListNamesEachRow() {
		List<SObject> rows = new List<SObject>{blank('ChatterExtension'), blank('EmailServicesFunction'), new AuthProvider(ExecutionUserId = UserInfo.getUserId())};
		String observed = observe(rows, 'default');
		System.assert(observed.startsWith('results=3/3|accounts=|'), observed);
		assertRefused(observed, 0, 'ChatterExtension');
		assertRefused(observed, 1, 'EmailServicesFunction');
		assertRefused(observed, 2, 'AuthProvider');
		System.assert(observed.contains('|before=()|after=()|list=3|statements=1|rows=3'), observed);
	}

	// Profile fails on its own row beside the other refused and ordinary rows
	// (PIWholeList and PIWMixed native rows).
	@IsTest static void profileFailsItsOwnRow() {
		String ordinary = observe(accounts('Plain', 1), 'default');
		List<SObject> rows = new List<SObject>{blank('ChatterExtension')};
		rows.addAll(accounts('Mixed', 1));
		rows.add(blank('Profile'));
		String mixed = observe(rows, 'default');
		System.assertEquals(ordinaryPart(ordinary), ordinaryPart(mixed), mixed);
		assertRefused(mixed, 0, 'ChatterExtension');
		assertRefused(mixed, 2, 'Profile');
		System.assert(mixed.contains('|list=3|statements=1|rows=3'), mixed);
		System.assertEquals(2, [SELECT COUNT() FROM Account]);
	}

	// All-or-none calls and statements raise before any row saves.
	@IsTest static void allOrNoneRaises() {
		for (String objectName : new List<String>{'AuthProvider', 'ChatterExtension', 'EmailServicesFunction'}) {
			List<SObject> rows = accounts(objectName, 1);
			rows.add(blank(objectName));
			for (Integer call = 0; call < 3; call++) {
				try {
					if (call == 0) {
						insert rows;
					} else if (call == 1) {
						Database.insert(rows);
					} else {
						Database.insert(rows, true, AccessLevel.USER_MODE);
					}
					System.assert(false, objectName + ' insert did not raise');
				} catch (TypeException e) {
					System.assertEquals('DML not allowed on ' + objectName, e.getMessage());
				}
			}
			System.assertEquals(null, rows[0].Id);
		}
		System.assertEquals(0, [SELECT COUNT() FROM Account]);
		System.assertEquals(0, Limits.getDmlStatements());
	}
`

func TestSetupInsertRowRefusalKeepsOrdinaryPath(t *testing.T) {
	for _, method := range []string{
		"chunkedListKeepsIds",
		"refusedRowsKeepInputOrder",
		"refusalSplitsRunsWithDifferentSurvivingTypes",
		"afterTriggerListEditSurvives",
		"userModeSavesOrdinaryRows",
		"defaultOverloadSavesOrdinaryRows",
		"optionsApplyToSurvivingRows",
		"ordinaryFailureKeepsItsRow",
		"setupOnlyListNamesEachRow",
		"profileFailsItsOwnRow",
		"allOrNoneRaises",
	} {
		t.Run(method, func(t *testing.T) {
			body := setupInsertRowRefusalProbes + "\n\t@IsTest static void run() { " + method + "(); System.assert(false, 'OBS|done'); }\n"
			body = strings.ReplaceAll(body, "@IsTest static void "+method+"()", "static void "+method+"()")
			if got := runPartialInsertProbe(t, "62.0", body, "run"); got != "done" {
				t.Fatalf("%s: %s", method, got)
			}
		})
	}
}

func TestSetupInsertRowRefusalWithFieldDenial(t *testing.T) {
	root := t.TempDir()
	const objects = "force-app/main/default/objects"
	if err := os.CopyFS(filepath.Join(root, objects), os.DirFS("testdata/conformance/admin_optional_field_api_matrix/project/"+objects)); err != nil {
		t.Fatal(err)
	}
	const body = `
	@IsTest static void probe() {
		Account first = new Account(Name = 'First');
		Account last = new Account(Name = 'Last');
		CapObj__c denied = new CapObj__c(Name = 'Denied', Required__c = 'required', Optional__c = 'inaccessible');
		List<SObject> rows = new List<SObject>{first, blank('ChatterExtension'), denied, last};
		PartialInsertProbeState.editDescription = true;
		Integer statements = Limits.getDmlStatements();
		Integer submitted = Limits.getDmlRows();
		List<Database.SaveResult> saved = Database.insert(rows, false);
		System.assertEquals(4, saved.size());
		System.assertEquals('DML not allowed on ChatterExtension', saved[1].getErrors()[0].getMessage());
		System.assertEquals('Operation failed due to fields being inaccessible on Sobject CapObj__c, check errors on Exception or Result!  fieldNames: Optional__c', saved[2].getErrors()[0].getMessage());
		System.assertEquals(new List<Integer>{1, 1}, PartialInsertProbeState.beforeSizes);
		System.assertEquals(new List<Integer>{1, 1}, PartialInsertProbeState.afterSizes);
		System.assertEquals(1, Limits.getDmlStatements() - statements);
		System.assertEquals(4, Limits.getDmlRows() - submitted);
		System.assert(saved[0].isSuccess());
		System.assert(saved[3].isSuccess());
		System.assertEquals(saved[0].getId(), rows[0].Id, 'first submitted row');
		System.assertEquals(saved[3].getId(), rows[3].Id, 'last submitted row');
		System.assertEquals(saved[0].getId(), first.Id, 'first Account alias');
		System.assertEquals(saved[3].getId(), last.Id, 'last Account alias');
		List<Account> stored = [SELECT Description FROM Account];
		System.assertEquals(2, stored.size());
		for (Account row : stored) {
			System.assertEquals('Before insert', row.Description);
		}
		System.assert(false, 'OBS|done');
	}
`
	if got := runPartialInsertProbeInProject(t, root, "67.0", body, "probe"); got != "done" {
		t.Fatal(got)
	}
}
