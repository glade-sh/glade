package vm

import (
	"fmt"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The native fixture captures the anonymous direct call at APIs 50.0–68.0.
func TestCartOrchestratorDirectAnonymousNativeRoutes(t *testing.T) {
	source, err := os.ReadFile("../sema/testdata/cart_orchestrator_visibility/direct.apex")
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			for i := 0; i < 2; i++ {
				if _, err := machine.Execute(program); err != nil {
					t.Fatalf("pass %d: %v", i, err)
				}
			}
		})
	}
}
