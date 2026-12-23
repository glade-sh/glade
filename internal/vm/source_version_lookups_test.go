package vm

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSourceAPIVersionIsThatOfThePolicy(t *testing.T) {
	org := storage.NewOrgState()
	machine := New(nil)
	machine.SetOrg(&org)
	for _, version := range []string{"", "50.0", " 62.0 ", "66.0", "67.0", "68.0", "odd"} {
		for _, trigger := range []bool{false, true} {
			machine.currentMethod.APIVersion, machine.currentTrigger = version, trigger
			policy := machine.currentSourceExecutionPolicy()
			if got := machine.currentSourceAPIVersion(); got != policy.APIVersion || got != strings.TrimSpace(version) {
				t.Errorf("version %q: %q, the policy has %q", version, got, policy.APIVersion)
			}
			if got := machine.defaultAccessLevelMode(); got != policy.DataMode {
				t.Errorf("version %q: data mode %q, the policy has %q", version, got, policy.DataMode)
			}
		}
	}
	if got := (*VM)(nil).currentSourceAPIVersion(); got != "" {
		t.Errorf("no VM has version %q", got)
	}
}

// The answer for a list in a record is the one a look at every object gives,
// also after another object was installed and under another API version. The
// objects are looked at once for each question.
func TestChildRelationshipFieldIsLookedUpOnce(t *testing.T) {
	org := storage.NewOrgState()
	child := func(name, field, parent, relationship string) {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: name, PluralLabel: "Parts",
			Fields:    map[string]storage.Field{field: {APIName: field, Type: storage.FieldReference, ReferenceTo: []string{parent}}},
			Relations: []storage.Relationship{{Field: field, ParentObjects: []string{parent}, ChildRelationship: relationship}},
		}}
	}
	child("Machine__c", "Owner__c", "Account", "Machines")
	child("Part__c", "Machine__c", "Machine__c", "Parts")
	child("Manual__c", "Machine__c", "Machine__c", "")
	machine := New(nil)
	machine.SetOrg(&org)
	fields := []string{"Parts__r", "parts__r", "Parts", "Machines__r", "Manuals__r", "Notes__r", "Contacts", "Name", " "}
	check := func(when string) {
		t.Helper()
		for _, version := range []string{"50.0", "62.0", "68.0"} {
			machine.currentMethod.APIVersion = version
			for name, object := range machine.Org.Objects {
				for _, field := range fields {
					want := machine.scanChildRelationshipField(object.Definition, field) && strings.TrimSpace(field) != ""
					before := childRelationshipScanVisits.Load()
					for range 3 {
						if got := machine.isChildRelationshipField(object.Definition, field); got != want {
							t.Fatalf("%s: %s.%s at %s = %v, want %v", when, name, field, version, got, want)
						}
					}
					if visits := childRelationshipScanVisits.Load() - before; visits > uint64(len(machine.Org.Objects)) {
						t.Fatalf("%s: %s.%s at %s looked at %d objects", when, name, field, version, visits)
					}
				}
			}
		}
	}
	check("at first")
	machineObject := machine.Org.Objects["Machine__c"].Definition
	if !machine.isChildRelationshipField(machineObject, "Parts__r") || machine.isChildRelationshipField(machineObject, "Notes__r") {
		t.Fatal("the test objects do not have the relationships it needs")
	}
	child("Note__c", "Machine__c", "Machine__c", "Notes")
	machine.Org.Objects["Note__c"] = org.Objects["Note__c"]
	if !machine.isChildRelationshipField(machineObject, "Notes__r") {
		t.Error("an object installed later is not seen")
	}
	check("after an object was installed")

	other := machineObject
	other.Fields = map[string]storage.Field{}
	before := childRelationshipScanVisits.Load()
	for range 2 {
		if !machine.isChildRelationshipField(other, "Parts__r") {
			t.Error("a definition of the caller's own gets another answer")
		}
	}
	if visits := childRelationshipScanVisits.Load() - before; visits != uint64(2*len(machine.Org.Objects)) {
		t.Errorf("a definition the org does not hold was remembered: %d visits", visits)
	}
}

// The machines of a run share what the first one learned about relationships.
// An org can hold an object of its own when it is attached, after a test setup
// that installed one on demand, and another org as many. So the answers about a
// field belong to one machine.
func TestChildRelationshipFieldAnswersStayInOneMachine(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["Machine__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Machine__c", KeyPrefix: "a01",
		Fields: map[string]storage.Field{"Name": {APIName: "Name", Type: storage.FieldString}},
	}}
	template := NewRestoredRuntimeTemplate(org, New(nil))
	relationships := []string{"Parts__r", "Notes__r"}
	var shared *childRelationshipLookupCache
	for _, installed := range relationships {
		machine, own := template.CloneMachine(nil), template.CloneOrg()
		own.Objects["Child__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
			APIName: "Child__c", KeyPrefix: "a02",
			Relations: []storage.Relationship{{Field: "Machine__c", ParentObjects: []string{"Machine__c"}, ChildRelationship: installed}},
		}}
		machine.SetRuntimeTemplateOrg(&own)
		if shared == nil {
			shared = machine.childRelationshipLookupCache
		} else if machine.childRelationshipLookupCache != shared {
			t.Fatal("the machines share no relationship cache, so this shows nothing")
		}
		parent := machine.Org.Objects["Machine__c"].Definition
		for _, asked := range relationships {
			if got := machine.isChildRelationshipField(parent, asked); got != (asked == installed) {
				t.Errorf("an org with %s answers %v for %s", installed, got, asked)
			}
		}
	}
}
