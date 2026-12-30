package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// NATIVE upsert_key_match/org.tsv istest 50.0 and 62.0. Spaces at the ends of a key do not
// count, letter case only for a case-sensitive field. The stored key stays as it is, and
// two rows with the same key are both refused before any trigger.
func TestUpsertKeyNamesTheStoredRecordNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "upsert_key_match")
}

// NATIVE upsert_key_more/org.tsv istest 62.0: which characters fall away at the ends, what
// letter case ignores, what triggers and the caller see, other types of key, and a parent
// that is named by a key.
func TestUpsertKeyEdgesNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "upsert_key_more")
}

// NATIVE upsert_key_versions/org.tsv istest 30.0, 49.0 and 62.0.
func TestUpsertKeyAtEveryVersionNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "upsert_key_versions")
}

// NATIVE parent_key_in_apex/org.tsv istest 50.0 and 62.0: a parent record with an Id is
// ignored, one without is a reference by one key, or the row is refused.
func TestParentKeyInApexNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "parent_key_in_apex")
}

// NATIVE parent_key_of_a_master/org.tsv istest 62.0: the same for a master-detail, and for
// a kid whose empty lookup was queried.
func TestParentKeyOfAMasterNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "parent_key_of_a_master")
}

var capturedKeyIDs = regexp.MustCompile(`external id field: \[[0-9A-Za-z]{15,18}, [0-9A-Za-z]{15,18}\]`)

// The answers whose text the capture hides: upsert_key_match/RUN-FACTS.txt, and the row
// keys.tiny of the capture saverules, which shows the key in small letters.
func TestUpsertKeyOfAnAddressAndOfTwoRecords(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "force-app/main/default")
	if err := os.CopyFS(filepath.Join(src, "objects"), os.DirFS("testdata/conformance/upsert_key_match/force-app/main/default/objects")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(src, "classes/KeyTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(src, "classes/KeyTest.cls"), `@IsTest private class KeyTest {
    static void go(SObjectField f, List<String> stored, List<String> sent) {
        SObjectType kind = f == SkType__c.Mail__c ? SkType__c.SObjectType : SeKey__c.SObjectType;
        for (String k : stored) { SObject r = kind.newSObject(); r.put(f, k); insert r; }
        List<String> o = new List<String>();
        List<Database.UpsertResult> results;
        if (kind == SkType__c.SObjectType) {
            List<SkType__c> rows = new List<SkType__c>(); for (String k : sent) rows.add(new SkType__c(Mail__c = k)); results = Database.upsert(rows, f, false);
        } else {
            List<SeKey__c> rows = new List<SeKey__c>(); for (String k : sent) rows.add(new SeKey__c(KeyN__c = k)); results = Database.upsert(rows, f, false);
        }
        for (Database.UpsertResult r : results) o.add(r.isSuccess() ? 'created ' + r.isCreated() : r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage());
        System.assert(false, String.join(o, ' / ') + ' | ' + Database.countQuery('SELECT COUNT() FROM ' + kind));
    }
    @IsTest static void mail() { go(SkType__c.Mail__c, new List<String>(), new List<String>{ 'A@B.CO ', 'a@b.co' }); }
    @IsTest static void mailStored() { go(SkType__c.Mail__c, new List<String>{ 'a@b.co' }, new List<String>{ 'A@B.CO ' }); }
    @IsTest static void capitals() { go(SeKey__c.KeyN__c, new List<String>(), new List<String>{ 'NEW ', 'new' }); }
    @IsTest static void twice() { go(SeKey__c.KeyN__c, new List<String>{ 'abc', 'ABC' }, new List<String>{ 'abc ' }); }
}`)
	want := map[string]string{
		"mail":       "DUPLICATE_VALUE Duplicate external id specified: a@b.co / DUPLICATE_VALUE Duplicate external id specified: a@b.co | 0",
		"mailStored": "created false | 1",
		"capitals":   "DUPLICATE_VALUE Duplicate external id specified: new / DUPLICATE_VALUE Duplicate external id specified: new | 0",
		"twice":      "DUPLICATE_EXTERNAL_ID KeyN: more than one record found for external id field: [ID, ID] | 2",
	}
	ids := regexp.MustCompile(`\ba0[0-9A-Za-z]{16}\b`)
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			got := "no answer"
			if c.Problem != nil {
				got = ids.ReplaceAllString(strings.TrimPrefix(c.Problem.ResultMessage(), "Assertion Failed: "), "ID")
			}
			if got != want[c.MethodName] {
				t.Errorf("%s: %s, want %s", c.MethodName, got, want[c.MethodName])
			}
			delete(want, c.MethodName)
		}
	}
	if len(want) != 0 {
		t.Errorf("no answer for %v", want)
	}
}
