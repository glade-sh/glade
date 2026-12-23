package apextest

import (
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A field named in a query is not an object. The class selects Other__c just
// before FROM, which must not add an Other__c object to the org and take the
// first key prefix from the project's only custom object.
// NATIVE childProjection probes remaining-21729ffdd4ea997cdd7518f9 and
// remaining-7f9ab33dbb2885936e0cbaa9, isTest 50.0-68.0: the first custom object
// has record Ids that start a00. The muting probe
// recapture-loose-033853b492d8ed3059261e34, isTest 68.0, has the same with a
// queried Other__c field.
func TestQueriedFieldTakesNoKeyPrefixNativeConformance(t *testing.T) {
	const object = `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>T6 Mute</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>T6 Mutes</pluralLabel><sharingModel>Private</sharingModel></CustomObject>`
	const field = `<?xml version="1.0" encoding="UTF-8"?><CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Other__c</fullName><label>Other</label><length>80</length><type>Text</type></CustomField>`
	sources := map[string]string{"QueriedFieldTest": `@IsTest private class QueriedFieldTest {
 @IsTest static void read(){
  T6Mute__c a=new T6Mute__c(Name='a'); insert a;
  System.assertEquals('a00',String.valueOf(a.Id).left(3));
 }
 static List<T6Mute__c> notRun(Id i){ return [SELECT Id,Other__c FROM T6Mute__c WHERE Id=:i]; }
}`}
	for _, api := range []string{"50.0", "62.0", "68.0"} {
		index := flowRefsIndex(t, api, sources, map[string]string{
			"force-app/main/default/objects/T6Mute__c/T6Mute__c.object-meta.xml":      object,
			"force-app/main/default/objects/T6Mute__c/fields/Other__c.field-meta.xml": field,
		})
		org, err := OrgFromIndexWithConfiguredPermissions(index)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := storage.ResolveObjectName(org, "Other__c"); ok {
			t.Errorf("api %s: the queried field became an object", api)
		}
		report := Run(index, Options{SelectedClasses: []string{"QueriedFieldTest"}, NoDiskCache: true, Parallelism: 1})
		compared := 0
		for _, s := range report.Suites {
			for _, c := range s.Cases {
				compared++
				if c.Problem != nil {
					t.Errorf("api %s: %s %+v", api, c.Status, c.Problem)
				}
			}
		}
		if compared != 1 {
			t.Fatalf("api %s: %d cases", api, compared)
		}
	}
}

func TestTypedVariableMatchesSkipQueriedFields(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   []string
	}{
		{"A__c a;", []string{"A__c"}},
		{"x = [SELECT Id,F__c FROM A__c WHERE F__c LIKE :b ORDER BY G__c DESC]; B__c b;", []string{"A__c", "B__c"}},
		{"x = [SELECT F__c f, COUNT(Id) c FROM A__c a GROUP BY F__c LIMIT 1];", []string{"A__c"}},
		{"x = [SELECT Id,E__c FROM A__c WHERE P__c IN (SELECT Id,F__c FROM B__c WHERE G__c IN :ids[0]) AND H__c IN :c]; C__c c;", []string{"A__c", "B__c", "C__c"}},
		{"x = [FIND :q IN ALL FIELDS RETURNING A__c (Id, F__c WHERE G__c LIKE :b)]; C__c c;", []string{"C__c"}},
		{"x = [SELECT TYPEOF What WHEN A__c THEN F__c ELSE G__c END FROM Event];", []string{"A__c"}},
		{"Integer n = rows[0].size(); A__c a = list[ 1 ]; F__c f;", []string{"A__c", "F__c"}},
	} {
		var got []string
		for _, match := range typedVariableMatches(tc.source) {
			if isCustomDataObjectKey(match[1]) {
				got = append(got, match[1])
			}
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: objects %v, want %v", tc.source, got, tc.want)
		}
	}
}
