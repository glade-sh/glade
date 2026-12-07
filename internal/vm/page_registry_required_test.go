package vm

import (
	"strings"
	"testing"
)

// A project whose only page fails validation registers no page. The required
// registry still rejects the token, in the template and in each clone.
func TestRequiredPageRegistryRejectsUnregisteredTokenAfterClone(t *testing.T) {
	program, err := CompileAnonymous(`PageReference ref = Page.ProbeScreen;`)
	if err != nil {
		t.Fatal(err)
	}
	template := New(nil)
	template.RequirePageRegistration()
	for name, machine := range map[string]*VM{
		"template":     template,
		"clone":        template.CloneRuntime(nil),
		"frozen clone": template.CloneRuntimeFrozenShared(nil),
	} {
		_, err := machine.Execute(program)
		if err == nil || !strings.Contains(err.Error(), "unknown Visualforce page Page.ProbeScreen") {
			t.Errorf("%s: Page.ProbeScreen error = %v, want an unknown page", name, err)
		}
	}
	template.RegisterPageReference("ProbeScreen")
	if _, err := template.CloneRuntime(nil).Execute(program); err != nil {
		t.Fatalf("registered page: %v", err)
	}
}
