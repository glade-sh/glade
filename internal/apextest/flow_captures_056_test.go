package apextest

import (
	"strings"
	"testing"
)

// NATIVE flow_get_before_creates, flow_refused_delete, flow_id_in_text,
// flow_same_record_twice, flow_before_save_refusal, flow_refused_delete_writes,
// flow_fault_path_writes, flow_query_rows and refused_pass_fault, org.tsv, istest
// 50.0 62.0 67.0 68.0.
func TestFlowSaveAnswersNativeConformance(t *testing.T) {
	for _, name := range []string{"flow_get_before_creates", "flow_refused_delete", "flow_id_in_text", "flow_same_record_twice", "flow_before_save_refusal", "flow_refused_delete_writes", "flow_fault_path_writes", "flow_query_rows", "refused_pass_fault"} {
		t.Run(name, func(t *testing.T) { compareCapturedAnswers(t, name, "62.0") })
	}
}

// A failed update, and a failed upsert by Id, has no Id in its result before API 53 and
// the Id from 53.0 (NATIVE api52_53_gates getid_fail istest 52.0 53.0). A flow that
// refuses the record before the save makes no difference. NATIVE refused_row_ids/org.tsv
// CtTest.flowBefore_x istest.
func TestFlowRefusalHasTheIdFromAPI53(t *testing.T) {
	files := createRoundFiles()
	orderedFlow(files, "Refuse", "Src__c", "RecordBeforeSave", "Refuse", createRoundElement("customErrors", "Refuse", "", `<customErrorMessages><errorMessage>stop</errorMessage><isFieldError>false</isFieldError></customErrorMessages>`), 1)
	path := summaryRoot + "flows/Refuse.flow-meta.xml"
	files[path] = strings.Replace(files[path], `<recordTriggerType></recordTriggerType>`, `<filterLogic>and</filterLogic><filters><field>Note__c</field><operator>EqualTo</operator><value><stringValue>no</stringValue></value></filters><recordTriggerType>Update</recordTriggerType>`, 1)
	for version, kept := range map[string]string{"52.0": "null", "53.0": "rows[1].Id"} {
		name := "Test" + strings.TrimSuffix(version, ".0")
		saveRepairSource(files, "classes/"+name+".cls", "ApexClass", `@IsTest private class `+name+` {
    @IsTest static void refused() {
        List<Src__c> rows = new List<Src__c>{ new Src__c(Name='a'), new Src__c(Name='b') }; insert rows; rows[1].Note__c = 'no';
        List<Database.SaveResult> saved = Database.update(rows, false); List<Database.UpsertResult> put = Database.upsert(rows, false);
        System.assertEquals('true false true false', saved[0].isSuccess() + ' ' + saved[1].isSuccess() + ' ' + put[0].isSuccess() + ' ' + put[1].isSuccess());
        System.assertEquals('stop', saved[1].getErrors()[0].getMessage()); System.assertEquals(rows[0].Id, saved[0].getId()); System.assertEquals(rows[0].Id, put[0].getId());
        System.assertEquals(`+kept+`, saved[1].getId(), 'update'); System.assertEquals(`+kept+`, put[1].getId(), 'upsert');
    }
}`)
		meta := summaryRoot + "classes/" + name + ".cls-meta.xml"
		files[meta] = strings.Replace(files[meta], "62.0", version, 1)
	}
	checkSummaryCases(t, files, 2)
}

// The Id in the result of a row that a flow, a rule or a trigger refuses, for update,
// insert and upsert. NATIVE refused_row_ids/org.tsv istest, classes and trigger saved at
// the version of the row.
func TestRefusedRowIdsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "refused_row_ids", "62.0")
}

// Delete Records by one filter whose value can be empty, on an insert and then on an
// update. NATIVE flow_delete_empty_filter/org.tsv istest 50.0 62.0 67.0 68.0.
func TestFlowDeleteByAnEmptyFilterNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_delete_empty_filter", "62.0")
}

// The filters of Get, Update and Delete Records with each operator, type and form
// of the value. xToday of the capture depends on the hour of the run and is
// TestFlowFilterLogicAndToday. NATIVE flow_filter_operators/org.tsv istest.
func TestFlowFilterOperatorsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_filter_operators", "62.0")
}
