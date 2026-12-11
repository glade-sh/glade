package apextest

import (
	"fmt"
	"testing"
)

// Replay the saved-class observations through the project test runner. The
// native probe checks the API 53.0 boundary for the Id on a failed partial
// update. Both overloads fail the legacy rows if the VM returns the record Id
// for all API versions.
func TestFailedUpdateSaveResultReceiver(t *testing.T) {
	const dir = "../vm/testdata/conformance/failed_update_id"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	updates := map[string]string{
		"scalar": "Database.SaveResult result = Database.update(a, false);",
		"list":   "Database.SaveResult[] results = Database.update(new List<Account>{a}, false); Database.SaveResult result = results[0];",
	}
	expectedGetID := make(map[string]string)
	for version := 50; version <= 68; version++ {
		expected := "recordId"
		if version < 53 {
			expected = "null"
		}
		expectedGetID[fmt.Sprintf("%d.0", version)] = expected
	}
	assertionValue := map[string]string{"null": "null", "recordId": "a.Id"}
	seen := map[string]bool{}
	for i, row := range rows[1:] {
		if row[1] != "istest" {
			continue
		}
		api, shape := row[0], row[2]
		update, ok := updates[shape]
		key := api + "/" + shape
		expected, capturedAPI := expectedGetID[api]
		if !ok || !capturedAPI || row[3] != expected || seen[key] {
			t.Fatalf("%s/org.tsv:%d: unexpected saved update row %q", dir, i+2, row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE failed update %s %s/org.tsv:%d istest %s", shape, dir, i+2, api)
			source := fmt.Sprintf(`@IsTest private class FailedUpdateReceiver {
	@IsTest static void probe() {
		Account a = new Account(Name='valid');
		insert a;
		System.assertNotEquals(null, a.Id);
		a.Name = null;
		%s
		System.assertEquals(false, result.isSuccess());
		System.assertEquals(StatusCode.REQUIRED_FIELD_MISSING, result.getErrors()[0].getStatusCode());
		System.assertEquals(%s, result.getId());
	}
}`, update, assertionValue[row[3]])
			runVMCoreSavedTest(t, "FailedUpdateReceiver.cls", []byte(source), nil, api,
				vmCoreNativeObservation{Status: "pass", Method: "probe"})
		})
	}
	if len(seen) != len(expectedGetID)*len(updates) {
		t.Fatalf("%s/org.tsv: got %d saved observations, want %d", dir, len(seen), len(expectedGetID)*len(updates))
	}
}
