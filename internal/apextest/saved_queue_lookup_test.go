package apextest

import (
	"testing"
)

// These shapes have no native row and keep the merge-base result.
func TestSavedQueueRouteBoundary(t *testing.T) {
	const outside = `List<ApexTestQueueItem> rows=new List<ApexTestQueueItem>{new ApexTestQueueItem(ApexClassId=null)};
try {insert rows;}catch(DmlException e){System.assertNotEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',String.valueOf(e.getDmlStatusCode(0)));}`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "(SeeAllData=true)", outside)
	checkLookupBoundary(t, "68.0", `{"edition":"Enterprise"}`, "", outside)
	const queued = "new List<ApexTestQueueItem>{new ApexTestQueueItem(ApexClassId=null)}"
	for _, statement := range []string{
		"Database.insert(" + queued + ");",
		"insert new ApexTestQueueItem(ApexClassId=null);",
		"insert as user " + queued + ";",
	} {
		checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
try {`+statement+`}catch(DmlException e){System.assertNotEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',String.valueOf(e.getDmlStatusCode(0)));}`)
	}
}

// NATIVE queue-runAs internal/apextest/testdata/conformance/nulls_order_remaining_lookup/org.tsv:6,194,3598 saved-system 62,67,68
func TestSavedQueueRunAsRejected(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `System.runAs(new User(Id=UserInfo.getUserId())){
  List<ApexTestQueueItem> rows=new List<ApexTestQueueItem>{new ApexTestQueueItem(ApexClassId=null)};
  String code='SUCCESS';
  try {insert rows;}catch(DmlException e){code=String.valueOf(e.getDmlType(0));}
  System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',code);
 }`)
}

// NATIVE blank-row internal/apextest/testdata/conformance/apex_test_queue_insert/org.tsv:10-12 istest 62,67,68
func TestSavedQueueBlankInput(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  List<ApexTestQueueItem> rows=new List<ApexTestQueueItem>{new ApexTestQueueItem()};
  String code='SUCCESS';
  try {insert rows;}catch(DmlException e){code=String.valueOf(e.getDmlType(0));}
  System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',code);
 `)
}

// The Status put rows start at API 62. API 61 keeps the merge-base result.
func TestSavedQueueStatusPutBoundary(t *testing.T) {
	checkLookupBoundary(t, "61.0", plainLookupOrg, "", `
  SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
  entry.put('Status', 'Completed');
  System.assertEquals('Completed', entry.get('Status'));
 `)
}

// runAs of a non-administrator and an insert executed by a helper at another
// API have no native row and keep the merge-base result.
func TestSavedQueuePrincipalAndVersionBoundary(t *testing.T) {
	const check = `try {insert new List<ApexTestQueueItem>{new ApexTestQueueItem(ApexClassId=null)};}
catch(DmlException e){System.assertNotEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY',String.valueOf(e.getDmlStatusCode(0)));}`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
  Profile standard=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
  User other=new User(Alias='qbound',Email='qbound@example.com',EmailEncodingKey='UTF-8',LastName='Boundary',
    LanguageLocaleKey='en_US',LocaleSidKey='en_US',ProfileId=standard.Id,TimeZoneSidKey='America/Los_Angeles',
    UserName='qbound'+DateTime.now().getTime()+'@example.com');
  System.runAs(other){`+check+`}
 `)
	classes := map[string]string{
		"QueueHelper": "public class QueueHelper {\n public static void run() {\n" + check + "\n }\n}",
		"QueueProbe":  "@IsTest private class QueueProbe {\n @IsTest static void probe() { QueueHelper.run(); }\n}",
	}
	index := nativeBoundaryIndexWithClassAPIs(t, "68.0", classes, nil, map[string]string{"QueueHelper": "67.0"},
		nativeBoundaryMetadata{scratchDefinition: plainLookupOrg})
	run := Run(index, Options{SelectedClasses: []string{"QueueProbe"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
		t.Fatalf("expected the API 67 helper insert to keep its earlier result: %+v", run.Summary())
	}
}
