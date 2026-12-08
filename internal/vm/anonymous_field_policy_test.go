package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestInstalledManagedPackageObjectRequiresNamespace(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Local__c", "pkg__Managed__c"} {
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	for _, tc := range []struct {
		name string
		want bool
	}{{"Local__c", false}, {"pkg__Managed__c", true}} {
		if got := machine.installedManagedPackageObject(tc.name); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
