package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The Status put rows run the put in saved code, including a saved class
// called from anonymous Apex. A put written directly in anonymous Apex has
// no native row and keeps the merge-base result.
func TestApexTestQueueStatusPutAnonymousBoundary(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
SObject entry = ApexTestQueueItem.SObjectType.newSObject(null, true);
entry.put('Status', 'Completed');
System.assertEquals('Completed', entry.get('Status'));
`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
