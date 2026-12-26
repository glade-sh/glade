package vm

import (
	"strings"
	"testing"
	"unicode"
)

// A member that only reads the describe result costs nothing beyond the read.
func TestDescribeGettersOnlyRead(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	field, object := describeKeptField(t, machine, "Widget__c", "Status__c"), describeKeptObject(t, machine, "Widget__c")
	entry := field.Fields["picklistValues"].Coll.GetList()[0]
	recordType := object.Fields["recordTypeInfos"].Coll.GetList()[0]
	child := machine.describeChildRelationships("Account")[0]
	for _, read := range []struct {
		receiver Value
		methods  string
	}{
		{field, "getName getLabel getLocalName getType isNillable isCustom getLength isExternalId isUnique isCalculated getInlineHelpText getRelationshipName"},
		{object, "getName getLabel getLabelPlural getKeyPrefix isCustomSetting"},
		{entry, "getValue getLabel isActive isDefaultValue"},
		{recordType, "getName getDeveloperName getRecordTypeId isAvailable isMaster isActive"},
		{child, "getRelationshipName getChildSObject getField isCascadeDelete"},
	} {
		for _, method := range strings.Fields(read.methods) {
			allocations := testing.AllocsPerRun(20, func() {
				if _, _, _, handled, err := machine.callPlatformObjectMember(read.receiver, method, nil, nil); err != nil || !handled {
					t.Fatalf("%s.%s: handled %v, %v", read.receiver.Type, method, handled, err)
				}
			})
			if allocations != 0 {
				t.Errorf("%s.%s allocates %.0f times", read.receiver.Type, method, allocations)
			}
		}
	}
}

// The size of a global describe is counted without putting its keys in order.
func TestGlobalDescribeSizeOrdersNoKeys(t *testing.T) {
	machine := keptDescribeMachine(t, true)
	describe := machine.globalDescribeMapValue()
	want := 0
	for _, key := range orderedValueMapKeys(describe) {
		if !strings.ContainsFunc(mapStoredKey(describe, key).Text, unicode.IsUpper) {
			want++
		}
	}
	got := 0
	if allocations := testing.AllocsPerRun(5, func() { got = globalDescribeCanonicalSize(describe) }); allocations != 0 {
		t.Errorf("counting allocates %.0f times", allocations)
	}
	if got != want || want == 0 || want == len(describe.Coll.GetMap()) {
		t.Fatalf("size %d, want %d of %d keys", got, want, len(describe.Coll.GetMap()))
	}
}

// Members every platform object has, names in another case and arguments a
// getter does not take keep their answers.
func TestDescribeMembersBesideTheGetters(t *testing.T) {
	machine := keptDescribeMachine(t, false)
	field := describeKeptField(t, machine, "Widget__c", "Status__c")
	if value, _, _, handled, err := machine.callPlatformObjectMember(field, "GETLABEL", nil, nil); err != nil || !handled || value.Text != "Status" {
		t.Fatalf("GETLABEL: %v %v %v", value, handled, err)
	}
	if _, _, _, _, err := machine.callPlatformObjectMember(field, "getLabel", []Value{Int(1)}, nil); err == nil || !strings.Contains(err.Error(), "expects 0 arguments") {
		t.Fatalf("getLabel with an argument: %v", err)
	}
	if _, handled, err := machine.callDescribeMember(field, "getNothing", nil, nil); handled || err != nil {
		t.Fatalf("a member no describe has is not left to the rest: %v %v", handled, err)
	}
	own := Object("Schema.DescribeFieldResult")
	own.classInstance = true
	if describeReceiver(own) {
		t.Fatal("an object of a project class counts as a describe")
	}
}
