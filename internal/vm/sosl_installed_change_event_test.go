package vm

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSOSLInstalledCustomChangeEventKeepsSearchLabel(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "Communities", "NetworksEnabled", "Quotes"})
	for _, name := range []string{"FSL__Time_Dependency__c", "Probe__c", "Pkg__Probe__c"} {
		org.Objects[name] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: name, Label: "Project Label"})
	}
	storage.EnsureStandardObject(&org, "EntityDefinition")
	machine := New(nil)
	machine.SetOrg(&org)
	global := machine.globalDescribeMapValue()
	for _, name := range []string{"FSL__Time_Dependency__ChangeEvent", "Probe__ChangeEvent", "Pkg__Probe__ChangeEvent"} {
		wantEvent := name != "FSL__Time_Dependency__ChangeEvent"
		_, listed := global.Coll.GetMap()[mapKey(String(strings.ToLower(name)))]
		_, definition, _ := machine.describeObjectDefinition(name)
		if listed != wantEvent || (definition.Label == "Change Event: Project Label") != wantEvent {
			t.Errorf("%s listed=%t, label=%q, want generated event=%t", name, listed, definition.Label, wantEvent)
		}
	}
	for _, installed := range []bool{false, true} {
		if installed && !storage.EnsureChangeEventObject(&org, "Probe__ChangeEvent") {
			t.Fatal("could not install change event schema")
		}
		got := entityDefinitionSearchNames(t, machine, "FIND 'Change*' RETURNING EntityDefinition(QualifiedApiName)")
		if !slices.Contains(got, "Probe__ChangeEvent") {
			t.Errorf("installed=%t: Change* returned %v, missing Probe__ChangeEvent", installed, got)
		}
	}
}
