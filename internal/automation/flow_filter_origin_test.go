package automation

import (
	"encoding/xml"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The origin of the value of a filter is certain for a fixed value, a field of $Record
// that shares its name with nothing in the flow, a field of the record of a Get Records
// element, and a simple variable that only Assignments of fixed values or of stored
// fields of these records fill, or that the caller gives. The engine compares every other filter as release 0.5.4 did.
func TestFlowMarkFilterOrigins(t *testing.T) {
	const head = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">`
	variable := func(name, kind, more string) string {
		return `<variables><name>` + name + `</name><dataType>` + kind + `</dataType><isCollection>false</isCollection><isInput>false</isInput><isOutput>false</isOutput>` + more + `</variables>`
	}
	assign := func(target, value string) string {
		return `<assignments><name>Set` + target + `</name><assignmentItems><assignToReference>` + target + `</assignToReference><operator>Assign</operator><value>` + value + `</value></assignmentItems></assignments>`
	}
	resources := variable("plain", "String", "") + variable("given", "String", "") + variable("fromField", "String", "") + variable("copied", "String", "") +
		variable("fromGet", "Number", "") + variable("looped", "String", "") + variable("acc", "SObject", "<objectType>Account</objectType>") + variable("Amount", "Number", "") +
		assign("given", `<stringValue>x</stringValue>`) + assign("fromField", `<elementReference>$Record.Name</elementReference>`) +
		assign("copied", `<elementReference>fromField</elementReference>`) + assign("fromGet", `<elementReference>Found.Pct__c</elementReference>`) +
		variable("fromUser", "String", "") + assign("fromUser", `<elementReference>$User.Id</elementReference>`) + assign("$Record.Site", `<stringValue>x</stringValue>`) +
		variable("merged", "String", "") + assign("merged", `<stringValue>a {!Twice}</stringValue>`) +
		variable("fromStored", "String", "") + assign("fromStored", `<elementReference>Found.Name</elementReference>`) + `<start><object>Account</object></start>` +
		`<formulas><name>Twice</name><dataType>Number</dataType><expression>{!$Record.Amount} * 2</expression></formulas>` +
		`<constants><name>fixed</name><dataType>String</dataType><value><stringValue>x</stringValue></value></constants>` +
		`<loops><name>Each</name><assignNextValueToReference>looped</assignNextValueToReference><collectionReference>All</collectionReference></loops>` +
		`<recordLookups><name>Found</name><getFirstRecordOnly>true</getFirstRecordOnly><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>` +
		`<recordLookups><name>Account</name><getFirstRecordOnly>true</getFirstRecordOnly><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>` +
		`<recordLookups><name>All</name><getFirstRecordOnly>false</getFirstRecordOnly><object>Account</object><storeOutputAutomatically>true</storeOutputAutomatically></recordLookups>`
	for _, c := range []struct {
		name, value string
		certain     bool
	}{
		{"a fixed text", `<stringValue>x</stringValue>`, true},
		{"a constant", `<elementReference>fixed</elementReference>`, true},
		{"a field of $Record", `<elementReference>$Record.Name</elementReference>`, true},
		{"a field of $Record__Prior", `<elementReference>$Record__Prior.Name</elementReference>`, true},
		{"a field of $Record with the name of a variable", `<elementReference>$Record.Amount</elementReference>`, false},
		{"a field of a parent of $Record", `<elementReference>$Record.Account.Id</elementReference>`, false},
		{"a field of the record that Get Records found", `<elementReference>Found.Name</elementReference>`, true},
		{"a field of a record of a list that Get Records found", `<elementReference>All.Name</elementReference>`, false},
		{"a field of a record variable", `<elementReference>acc.Id</elementReference>`, false},
		{"a variable that nothing sets", `<elementReference>plain</elementReference>`, true},
		{"a variable set to a fixed value", `<elementReference>given</elementReference>`, true},
		{"a variable set from a stored field of $Record", `<elementReference>fromField</elementReference>`, true},
		{"a variable set from such a variable", `<elementReference>copied</elementReference>`, true},
		{"a variable set from a calculated field of a Get Records", `<elementReference>fromGet</elementReference>`, false},
		{"a variable set from a stored field of a Get Records", `<elementReference>fromStored</elementReference>`, true},
		{"a variable that a loop fills", `<elementReference>looped</elementReference>`, false},
		{"a formula", `<elementReference>Twice</elementReference>`, false},
		{"a global variable", `<elementReference>$Label.Here</elementReference>`, false},
		{"the time of the flow", `<elementReference>$Flow.CurrentDateTime</elementReference>`, true},
		{"a field of the running user", `<elementReference>$User.Id</elementReference>`, true},
		{"a variable set from a field of the running user", `<elementReference>fromUser</elementReference>`, true},
		{"a field of $Record that an Assignment fills", `<elementReference>$Record.Site</elementReference>`, false},
		{"a text with a merge field", `<stringValue>a {!Twice}</stringValue>`, false},
		{"a variable set to such a text", `<elementReference>merged</elementReference>`, false},
	} {
		data := []byte(head + resources + `<recordDeletes><name>Do</name><filters><field>Name</field><operator>EqualTo</operator><value>` + c.value + `</value></filters><object>Account</object></recordDeletes></Flow>`)
		var raw flowXML
		if err := xml.Unmarshal(data, &raw); err != nil {
			t.Fatal(err)
		}
		flowMarkFilterOrigins(&raw, data, map[string]storage.ObjectDefinition{"Account": {APIName: "Account", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString}, "Pct__c": {APIName: "Pct__c", Type: storage.FieldDecimal, Formula: "0.05"},
		}}})
		if got := raw.RecordDeletes[0].Filters[0].certain; got != c.certain {
			t.Errorf("%s: certain %t, want %t", c.name, got, c.certain)
		}
	}
}
