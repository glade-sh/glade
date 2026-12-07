package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSuperclassMethodWalkersTerminateOnCycle(t *testing.T) {
	model := allocationTestView(
		typeMembers{name: "CycleA", superClass: "CycleB"},
		typeMembers{name: "CycleB", superClass: "cyclea"},
	)
	owner := typesys.TypeSymbol{Name: "CycleA", SuperClass: "CycleB"}
	method := typesys.MemberSymbol{Kind: apexast.DeclarationMethod, Name: "missing", Type: "void"}
	t.Run("override lookup", func(t *testing.T) {
		if _, _, found, _ := overridableInheritedMethod(model, owner, method); found {
			t.Fatal("found a missing override target")
		}
	})
	t.Run("interface method lookup", func(t *testing.T) {
		if hasConcreteMethodSignature(model, owner.Name, method, true) {
			t.Fatal("found a missing interface implementation")
		}
	})
}
