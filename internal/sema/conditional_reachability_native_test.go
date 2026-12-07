package sema

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestConditionalReachabilityNativeRoutes(t *testing.T) {
	runCapturedSemanticBodyAnalysis(t, "testdata/conditional_reachability")
}

// Native return and break diagnostics at API 50: conditional_reachability/org.tsv:43-45,53-55.
func TestConditionalReachabilityStatementNativeRows(t *testing.T) {
	cases, rows := readCapturedBodyRows(t, "testdata/conditional_reachability")
	for _, row := range rows {
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			body := cases[row[2]].Body
			program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			typ := typesys.TypeSymbol{Name: "GardenBodyProbe", Kind: apexast.DeclarationClass, EffectiveAPIVersion: row[0]}
			member := typesys.MemberSymbol{Name: "observe", Kind: apexast.DeclarationMethod, Type: "void"}
			model := buildSemaTypeMemberView(typesys.Index{})
			scope := newIRSemaScope(nil)
			scope.anonymous = row[1] == "anonymous"
			result := Result{Diagnostics: NewAnalyzer().checkIRStatementContracts(typ, member, program.Instructions, scope, 0, body, model)}
			if result.HasErrors() != (row[3] == "rejected") {
				t.Fatalf("native %s (%s); statement diagnostics=%v", row[3], row[4], result.Diagnostics)
			}
			if row[3] == "rejected" {
				var nativeMessages []string
				for _, d := range result.Diagnostics {
					nativeMessages = append(nativeMessages, d.NativeMessage)
				}
				if got := strings.Join(nativeMessages, "; "); got != row[4] {
					t.Fatalf("got %q, native %s/%s/%s reports %q", got, row[0], row[1], row[2], row[4])
				}
			}
		})
	}
}
