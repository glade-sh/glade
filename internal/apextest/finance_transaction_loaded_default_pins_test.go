package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// No capture covers these shapes. Each keeps the result it had before the
// API 67.0 and 68.0 saved-test rows were applied: a call chain that mixes
// source APIs, a Database.insert of more than one record, describe below
// API 50.0, and delete DML.
func TestFinanceTransactionLoadedDefaultMergeBasePins(t *testing.T) {
	const fixture = "testdata/conformance/finance_transaction_loaded_matrix"
	const missing = "REQUIRED_FIELD_MISSING|"
	const denied = "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|CreationMode"
	relay := `@IsTest
private class LoadedRelayPin {
    @IsTest static void probe() {
        System.assert(false, LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1));
    }
    @IsTest static void runAsProbe() {
        String outcome;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            outcome = LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1);
        }
        System.assert(false, outcome);
    }
    @IsTest static void databaseTwoRows() {
        String outcome = 'saved';
        try {
            Database.insert(new List<SObject>{
                FinanceTransaction.SObjectType.newSObject(null, true),
                FinanceTransaction.SObjectType.newSObject(null, true)
            });
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
        System.assert(false, outcome);
    }
    @IsTest static void databasePartialTwoRows() {
        List<Database.SaveResult> results = Database.insert(new List<SObject>{
            FinanceTransaction.SObjectType.newSObject(null, true),
            FinanceTransaction.SObjectType.newSObject(null, true)
        }, false);
        Database.Error error = results[0].getErrors()[0];
        System.assert(false, error.getStatusCode() + '|' + String.join(error.getFields(), ','));
    }
    @IsTest static void databaseSystemMode() {
        String outcome = 'saved';
        try {
            Database.insert(FinanceTransaction.SObjectType.newSObject(null, true), AccessLevel.SYSTEM_MODE);
        } catch (DmlException error) {
            outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
        System.assert(false, outcome);
    }
    @IsTest static void databaseDmlOptions() {
        Database.DMLOptions options = new Database.DMLOptions();
        options.OptAllOrNone = false;
        Database.SaveResult result = Database.insert(FinanceTransaction.SObjectType.newSObject(null, true), options);
        Database.Error error = result.getErrors()[0];
        System.assert(false, error.getStatusCode() + '|' + String.join(error.getFields(), ','));
    }
}`
	writer, err := os.ReadFile(filepath.Join(fixture, "classes", "LoadedDefaultWithoutWriter.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, cell := range []struct {
		name, method, testAPI, helperAPI, want string
	}{
		// Uniform chains follow the native rows.
		{"uniform-68", "probe", "68.0", "68.0", denied},
		{"uniform-68-runAs", "runAsProbe", "68.0", "68.0", denied},
		// Mixed chains keep the earlier executing-source rule.
		{"test-66-helper-68", "probe", "66.0", "68.0", missing},
		{"test-68-helper-66", "probe", "68.0", "66.0", missing},
		{"test-68-helper-67", "probe", "68.0", "67.0", denied},
		{"test-66-helper-67", "probe", "66.0", "67.0", denied},
		{"test-68-runAs-helper-67", "runAsProbe", "68.0", "67.0", missing},
		{"test-67-runAs-helper-68", "runAsProbe", "67.0", "68.0", missing},
		// More than one record through Database.insert.
		{"database-two-rows-68", "databaseTwoRows", "68.0", "68.0", missing},
		{"database-partial-two-rows-68", "databasePartialTwoRows", "68.0", "68.0", missing},
		// Explicit AccessLevel or DMLOptions arguments.
		{"database-system-mode-68", "databaseSystemMode", "68.0", "68.0", missing},
		{"database-dml-options-68", "databaseDmlOptions", "68.0", "68.0", missing},
	} {
		t.Run(cell.name, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, cell.testAPI,
				map[string]string{"LoadedRelayPin": relay, "LoadedDefaultWithoutWriter": string(writer)}, nil,
				map[string]string{"LoadedDefaultWithoutWriter": cell.helperAPI},
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`})
			got := strings.TrimSpace(strings.TrimPrefix(runIsTestRouteProbe(t, index, "LoadedRelayPin", cell.method), "Assertion Failed:"))
			if got != cell.want {
				t.Fatalf("Glade=%s, want %s", got, cell.want)
			}
		})
	}

	describe, err := os.ReadFile(filepath.Join(fixture, "anonymous-describe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("describe-49", func(t *testing.T) {
		index := nativeBoundaryIndexWithClassAPIs(t, "49.0", nil, nil, nil,
			nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`})
		got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, "49.0", string(describe)), "Assertion Failed:"))
		const want = "OBS del=true/true/true cre=true/true upd=true/true leNp=false/false acNp=false/false leRef=(LegalEntity)"
		if got != want {
			t.Fatalf("Glade=%s\nwant  %s", got, want)
		}
	})

	// The describe flag does not deny delete DML.
	t.Run("delete-dml-68", func(t *testing.T) {
		index := nativeBoundaryIndexWithClassAPIs(t, "68.0", nil, nil, nil,
			nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`})
		const source = `FinanceTransaction row = new FinanceTransaction(ReferenceEntityType = 'Other', TotalAmountWithTax = 1,
    TransactionDate = System.now(), EffectiveDate = System.now());
insert row;
String outcome = 'deleted';
try {
    delete row;
} catch (DmlException error) {
    outcome = String.valueOf(error.getDmlType(0));
}
System.debug(Schema.SObjectType.FinanceTransaction.isDeletable() + '|' + outcome);`
		got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, "68.0", source), "Assertion Failed:"))
		if got != "false|deleted" {
			t.Fatalf("Glade=%s, want false|deleted", got)
		}
	})
}

// The captures deployed every class at one source API. A one-record
// Database.insert or a FinanceTransaction describe in a helper whose source
// API differs from its caller has no capture, so it keeps the merge-base
// result: Database.insert reaches the required-field check, and describe
// reports the catalog flags. Uniform chains follow the native rows
// (finance_transaction_loaded_matrix/org.tsv:3-4 and 8-17).
func TestFinanceTransactionLoadedDefaultMixedAPIRelayPins(t *testing.T) {
	const fixture = "testdata/conformance/finance_transaction_loaded_matrix"
	const missing = "REQUIRED_FIELD_MISSING|"
	const denied = "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|CreationMode"
	const catalog = "OBS del=true/true/true cre=true/true upd=true/true leNp=false/false acNp=false/false leRef=(LegalEntity)"
	const native53 = "OBS del=false/false/false cre=true/true upd=true/true leNp=true/true acNp=false/false leRef=(LegalEntity)"
	describeBody, err := os.ReadFile(filepath.Join(fixture, "anonymous-describe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	observation := strings.Replace(strings.TrimSpace(string(describeBody)), "System.debug(", "return (", 1)
	helper := `public class LoadedRelayHelper {
    public static String databaseInsert(Boolean allOrNone) {
        SObject row = FinanceTransaction.SObjectType.newSObject(null, true);
        if (!allOrNone) {
            Database.Error error = Database.insert(new List<SObject>{ row }, false)[0].getErrors()[0];
            return error.getStatusCode() + '|' + String.join(error.getFields(), ',');
        }
        try {
            Database.insert(new List<SObject>{ row });
            return 'saved';
        } catch (DmlException error) {
            return String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
        }
    }
    public static String describeFlags() {
` + observation + `
    }
}`
	relay := `@IsTest
private class LoadedMixedRelay {
    @IsTest static void databaseAllOrNone() {
        System.assert(false, LoadedRelayHelper.databaseInsert(true));
    }
    @IsTest static void databasePartial() {
        System.assert(false, LoadedRelayHelper.databaseInsert(false));
    }
    @IsTest static void describeFlags() {
        System.assert(false, LoadedRelayHelper.describeFlags());
    }
}`
	metadata := nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`}
	for _, cell := range []struct {
		name, method, testAPI, helperAPI, want string
	}{
		// Uniform chains: NATIVE finance_transaction_loaded_matrix/org.tsv:3-4, 14-17.
		{"database-uniform-67", "databaseAllOrNone", "67.0", "67.0", denied},
		{"database-partial-uniform-68", "databasePartial", "68.0", "68.0", denied},
		{"describe-uniform-68", "describeFlags", "68.0", "68.0", native53},
		{"describe-uniform-53", "describeFlags", "53.0", "53.0", native53},
		// Mixed chains keep merge-base results.
		{"database-test-66-helper-67", "databaseAllOrNone", "66.0", "67.0", missing},
		{"database-test-68-helper-67", "databaseAllOrNone", "68.0", "67.0", missing},
		{"database-test-67-helper-68", "databaseAllOrNone", "67.0", "68.0", missing},
		{"database-partial-test-66-helper-68", "databasePartial", "66.0", "68.0", missing},
		{"describe-test-49-helper-68", "describeFlags", "49.0", "68.0", catalog},
		{"describe-test-68-helper-49", "describeFlags", "68.0", "49.0", catalog},
		{"describe-test-52-helper-68", "describeFlags", "52.0", "68.0", catalog},
		{"describe-test-68-helper-53", "describeFlags", "68.0", "53.0", catalog},
	} {
		t.Run(cell.name, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, cell.testAPI,
				map[string]string{"LoadedMixedRelay": relay, "LoadedRelayHelper": helper}, nil,
				map[string]string{"LoadedRelayHelper": cell.helperAPI}, metadata)
			got := strings.TrimSpace(strings.TrimPrefix(runIsTestRouteProbe(t, index, "LoadedMixedRelay", cell.method), "Assertion Failed:"))
			if got != cell.want {
				t.Fatalf("Glade=%s\nwant  %s", got, cell.want)
			}
		})
	}
	// Anonymous Apex that calls a saved helper at another source API.
	for _, cell := range []struct {
		name, anonymousAPI, helperAPI, want string
	}{
		{"anonymous-68-helper-68", "68.0", "68.0", native53},
		{"anonymous-49-helper-68", "49.0", "68.0", catalog},
		{"anonymous-52-helper-68", "52.0", "68.0", catalog},
	} {
		t.Run(cell.name, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, cell.anonymousAPI,
				map[string]string{"LoadedRelayHelper": helper}, nil,
				map[string]string{"LoadedRelayHelper": cell.helperAPI}, metadata)
			got := strings.TrimSpace(strings.TrimPrefix(runAnonymousRouteProbe(t, index, cell.anonymousAPI,
				"System.assert(false, LoadedRelayHelper.describeFlags());"), "Assertion Failed:"))
			if got != cell.want {
				t.Fatalf("Glade=%s\nwant  %s", got, cell.want)
			}
		})
	}
}
