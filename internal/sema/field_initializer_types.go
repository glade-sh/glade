package sema

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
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
				if fieldModel.answers == nil {
					fieldModel.answers = &semaNameAnswers{}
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
			const returnPrefix = "return "
			program, err := vm.CompileAnonymous(returnPrefix + initializer + ";")
			if err != nil || len(program.Instructions) != 1 || program.Instructions[0].Op != ir.OpReturn {
				continue
			}
			if _, hidden := a.nestedTypeVisibilityMessage(fieldModel, typ, member.Type); hidden {
				continue
			}
			base := semaBodyBaseScope(typ, member, fieldModel)
			a.hideVariableTypes(typ, member, base, fieldModel)
			scope := newIRSemaScope(base)
			expr := program.Instructions[0].Expr
			initializerStart := offset + equals + 1 + strings.Index(afterEquals, initializer)
			rows := a.hiddenInitializerReferences(typ, member, expr, &scope, len(returnPrefix), initializerStart-len(returnPrefix), source, fieldModel)
			if rows = withoutPlatformInitializerErrors(rows, typ.EffectiveAPIVersion, fieldModel); len(rows) > 0 {
				diagnostics = append(diagnostics, rows...)
				continue
			}
			if expr.Kind == ir.ExprVariable {
				if d, rejected := a.variableOverTypeBeforeUse(typ, member, expr.Name, scope, initializerStart-len(returnPrefix)+int(expr.NamePos), source, fieldModel); rejected {
					diagnostics = append(diagnostics, d)
					continue
				}
			}
			if d, rejected := semaForwardReferenceInExpr(typ, member, expr, scope, fieldModel, offset+equals+1, source); rejected {
				diagnostics = append(diagnostics, d)
				continue
			}
			if d, rejected := a.variableOverTypeInExpr(typ, member, expr, scope, initializerStart-len(returnPrefix), source, fieldModel); rejected {
				diagnostics = append(diagnostics, d)
				continue
			}
			if apexversion.Before(typ.EffectiveAPIVersion, StringJoinSetMinAPI) {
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

// semaForwardReference rejects a name whose first part is a field of the same
// class that is not yet declared, in an initializer block or a field's
// initializer; a field is not yet declared in its own initializer. A field wins
// over a type of the same name (Account.Name with a later field account), but
// not over a class literal. The receiver of a method call and a name qualified
// by this or the class are allowed, and methods, accessors and constructors are not affected.
// NATIVE internal/apextest/testdata/conformance/increment-final-fields/org.tsv (Un*, Uf*, Ug*, Uh*, Ui*)
func semaForwardReference(typ typesys.TypeSymbol, member typesys.MemberSymbol, name string, scope irSemaScope, model *semaTypeMemberView, start int, source string) (diagnostic.Diagnostic, bool) {
	if member.Kind != apexast.DeclarationInitializer && member.Kind != apexast.DeclarationField {
		return diagnostic.Diagnostic{}, false
	}
	head, _, _ := strings.Cut(name, ".")
	head = strings.TrimSpace(strings.TrimSuffix(head, "?"))
	if scope.hasNonFieldBinding(head) || strings.HasSuffix(strings.ToLower(name), ".class") {
		return diagnostic.Diagnostic{}, false
	}
	field, ok := semaResolveField(model, typ.Name, head, make(map[string]bool))
	if !ok || !strings.EqualFold(field.owner, typ.Name) {
		return diagnostic.Diagnostic{}, false
	}
	if hasModifier(member.Modifiers, "static") && !hasModifier(field.member.Modifiers, "static") {
		return diagnostic.Diagnostic{}, false // Static code does not see an instance field.
	}
	own := member.Kind == apexast.DeclarationField && strings.EqualFold(field.member.Name, member.Name)
	if !own && field.member.Range.Start.Offset <= member.Range.Start.Offset {
		return diagnostic.Diagnostic{}, false
	}
	d := declarationContractDiagnostic(typ, *semaRange(source, start, start+max(1, len(head))), fmt.Sprintf("field %q is used before its declaration", field.member.Name))
	d.NativeMessage = "Illegal forward reference: " + field.member.Name
	return d, true
}

// semaForwardReferenceInQuery checks the bind expressions of an inline query.
func semaForwardReferenceInQuery(typ typesys.TypeSymbol, member typesys.MemberSymbol, query string, scope irSemaScope, model *semaTypeMemberView, start int, source string) (diagnostic.Diagnostic, bool) {
	if member.Kind != apexast.DeclarationInitializer && member.Kind != apexast.DeclarationField {
		return diagnostic.Diagnostic{}, false
	}
	binds, err := soql.InlineBindExpressions(query)
	if err != nil {
		return diagnostic.Diagnostic{}, false
	}
	for _, bind := range binds {
		expr, err := vm.CompileSOQLBindExpression(bind.Text)
		if err != nil {
			continue
		}
		if d, rejected := semaForwardReferenceInExpr(typ, member, expr, scope, model, start, source); rejected {
			return d, true
		}
	}
	return diagnostic.Diagnostic{}, false
}

func semaForwardReferenceInExpr(typ typesys.TypeSymbol, member typesys.MemberSymbol, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, start int, source string) (diagnostic.Diagnostic, bool) {
	switch expr.Kind {
	case ir.ExprVariable:
		return semaForwardReference(typ, member, expr.Name, scope, model, start, source)
	case ir.ExprSOQL:
		return semaForwardReferenceInQuery(typ, member, expr.Value, scope, model, start, source)
	}
	operands := append([]ir.Expr(nil), expr.Args...)
	if expr.Left != nil {
		operands = append(operands, *expr.Left)
	}
	// The right side of instanceof is a type name.
	if expr.Right != nil && !strings.EqualFold(expr.Operator, "instanceof") {
		operands = append(operands, *expr.Right)
	}
	for _, arg := range expr.NamedArgs {
		operands = append(operands, arg.Expr)
	}
	for _, operand := range operands {
		if d, rejected := semaForwardReferenceInExpr(typ, member, operand, scope, model, start, source); rejected {
			return d, true
		}
	}
	return diagnostic.Diagnostic{}, false
}
