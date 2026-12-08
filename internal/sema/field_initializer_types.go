package sema

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func (a *Analyzer) checkFieldInitializerTypes(index typesys.Index, model *semaTypeMemberView, sources *semaSources) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		var source string
		var loaded bool
		fieldModel := model
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationField {
				continue
			}
			if !loaded {
				source, _ = sources.normalizedForType(typ)
				loaded = true
				if semaSourceUnitHasDuplicate(model, typ) {
					fieldModel = semaModelWithCurrentType(model, typ)
				}
				fieldModel = paginationDeclarationView(fieldModel, &index, typ)
			}
			declaration, offset, ok := memberSource(source, member.Range)
			if !ok {
				continue
			}
			masked := maskSemaBindingText(declaration, newSemaCodeSpans(declaration))
			equals := semaTopLevelByte(masked, '=')
			if equals < 0 {
				continue
			}
			afterEquals := declaration[equals+1:]
			initializer := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(afterEquals), ";"))
			if d, rejected := semaStaticFieldSelfReference(typ, member, initializer); rejected {
				diagnostics = append(diagnostics, d)
				continue
			}
			const returnPrefix = "return "
			program, err := vm.CompileAnonymous(returnPrefix + initializer + ";")
			if err != nil || len(program.Instructions) != 1 || program.Instructions[0].Op != ir.OpReturn {
				continue
			}
			scope := newIRSemaScope(semaBodyBaseScope(typ, member, fieldModel))
			expr := program.Instructions[0].Expr
			if apexversion.Before(typ.EffectiveAPIVersion, StringJoinSetMinAPI) {
				initializerStart := offset + equals + 1 + strings.Index(afterEquals, initializer)
				// Map the synthetic return's expression positions back to the declaration.
				diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, expr, scope, initializerStart-len(returnPrefix), source, fieldModel)
			}
			if expr.Kind == ir.ExprVariable && hasModifier(member.Modifiers, "static") {
				if item, rejected := savedSObjectTokenDiagnostic(typ, member, expr.Name, scope, fieldModel, offset+equals+1, source, false); rejected {
					diagnostics = append(diagnostics, item)
					continue
				}
			}
			diagnostics = append(diagnostics, a.checkIRAssignmentType(typ, member, member.Type, member.Name,
				expr, &scope, offset, 0, source, fieldModel, "initializes")...)
		}
	}
	return diagnostics
}

// Field initializers use a synthetic return for type inference. Check the
// String.join version rule on its calls without rerunning declaration checks.
func (a *Analyzer) checkIRFieldInitializerStringJoins(diagnostics []diagnostic.Diagnostic, typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if d, rejected := a.checkIRStringJoinSetStaticCall(typ, member, expr, scope, bodyOffset, source, model); rejected {
		diagnostics = append(diagnostics, d)
	}
	if expr.Left != nil {
		diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, *expr.Left, scope, bodyOffset, source, model)
	}
	if expr.Right != nil {
		diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, *expr.Right, scope, bodyOffset, source, model)
	}
	for _, arg := range expr.Args {
		diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, arg, scope, bodyOffset, source, model)
	}
	for _, arg := range expr.NamedArgs {
		diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, arg.Expr, scope, bodyOffset, source, model)
	}
	return diagnostics
}

var semaStaticFieldMemberAccess = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*\.\s*[A-Za-z_][A-Za-z0-9_]*$`)

// Native inner_type_shapes field_enum_collision (API 62/67): in
// "static Level level = Level.LOW" the head name binds to the field being
// declared, not to the same-spelled type, and the read is rejected.
func semaStaticFieldSelfReference(typ typesys.TypeSymbol, member typesys.MemberSymbol, initializer string) (diagnostic.Diagnostic, bool) {
	if !hasModifier(member.Modifiers, "static") {
		return diagnostic.Diagnostic{}, false
	}
	match := semaStaticFieldMemberAccess.FindStringSubmatch(initializer)
	if match == nil || !strings.EqualFold(match[1], member.Name) {
		return diagnostic.Diagnostic{}, false
	}
	d := declarationContractDiagnostic(typ, member.Range, fmt.Sprintf("static field %q reads itself in its initializer", member.Name))
	d.NativeMessage = "Illegal forward reference: " + member.Name
	return d, true
}
