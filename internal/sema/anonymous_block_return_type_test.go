package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestAnonymousBlockReturnTypeUsesApplicableScope(t *testing.T) {
	model := semaTypeMemberViewFromMembers(map[string]typeMembers{
		"caller": {
			name:      "Caller",
			kind:      apexast.DeclarationClass,
			modifiers: []string{vm.AnonymousClassModifier},
			methods: map[string][]typesys.MemberSymbol{
				"pick": {{
					Name: "pick", Kind: apexast.DeclarationMethod, Type: "Integer",
					Parameters: []apexast.Parameter{{Name: "value", Type: "Date"}},
				}},
			},
		},
	})
	model.state.anonymousEnclosingMethods = map[string][]resolvedMember{
		"pick": {{
			owner: anonymousLocalTypeName, enclosingBlock: true,
			member: typesys.MemberSymbol{
				Name: "pick", Kind: apexast.DeclarationMethod, Type: "String",
				Parameters: []apexast.Parameter{{Name: "value", Type: "Integer"}},
			},
		}},
	}
	for _, tc := range []struct{ input, want string }{
		{"Date", "Integer"},
		{"Integer", "String"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			args := []ir.Expr{{Kind: ir.ExprVariable, Name: "value"}}
			scope := newIRSemaScope(map[string]string{"value": tc.input})
			if got := semaResolvedIRCallReturnType(NewAnalyzer(), model, "Caller", "pick", args, scope, "Caller", "implicit"); got != tc.want {
				t.Errorf("pick(%s) return type = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
