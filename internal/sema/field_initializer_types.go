package sema

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func (a *Analyzer) checkFieldInitializerTypes(index typesys.Index, model *semaTypeMemberView, sources *semaSources) []diagnostic.Diagnostic {
	if diagnostics, ok := a.checkFieldInitializerTypesTogether(index, model, sources); ok {
		return diagnostics
	}
	return a.checkFieldInitializerTypesOf(index, index.Types, model, func(i int) string {
		source, _ := sources.normalizedForType(index.Types[i])
		return source
	})
}

// checkFieldInitializerTypesTogether runs the pass on all processors, each
// worker with a view of its own. What the check of one type adds to its view
// can change the answer another type gets only through a field that no type is
// known to have. So the attempt counts if nobody missed a field that became
// visible, which is the rule of checkMethodBodiesSpeculative.
func (a *Analyzer) checkFieldInitializerTypesTogether(index typesys.Index, model *semaTypeMemberView, sources *semaSources) (diagnostics []diagnostic.Diagnostic, ok bool) {
	workers := semaMethodBodyWorkerCount()
	if workers <= 1 || model == nil || model.state == nil || model.trace != nil || model.state.unknownHistory != nil || len(index.Types) < 64 {
		return nil, false
	}
	watch := newSemaUnknownHistory()
	watch.seed(model)
	probed := &semaTypeMemberState{base: model.state.base, platform: model.state.platform, unknownHistory: watch, anonymousEnclosingMethods: model.state.anonymousEnclosingMethods}
	texts := make([]string, len(index.Types))
	for i, typ := range index.Types {
		if !skipProjectDiagnosticType(typ) && slices.ContainsFunc(typ.Members, func(member typesys.MemberSymbol) bool { return member.Kind == apexast.DeclarationField }) {
			texts[i], _ = sources.normalizedForType(typ)
		}
	}
	const chunk = 16
	results := make([][]diagnostic.Diagnostic, (len(index.Types)+chunk-1)/chunk)
	views := make([]*semaTypeMemberView, workers)
	var next atomic.Int64
	var failed atomic.Bool
	var group sync.WaitGroup
	for worker := range views {
		views[worker] = model.cloneOnto(probed)
		group.Go(func() {
			defer func() {
				if recover() != nil {
					failed.Store(true) // The serial pass finds the panic again.
				}
			}()
			for c := int(next.Add(1)) - 1; c < len(results) && !failed.Load(); c = int(next.Add(1)) - 1 {
				first := c * chunk
				results[c] = a.checkFieldInitializerTypesOf(index, index.Types[first:min(first+chunk, len(index.Types))], views[worker], func(i int) string { return texts[first+i] })
			}
		})
	}
	group.Wait()
	if failed.Load() || watch.conflict() {
		return nil, false
	}
	for _, view := range views {
		model.mergeHydrated(view)
	}
	for _, rows := range results {
		diagnostics = append(diagnostics, rows...)
	}
	return diagnostics, true
}

// checkFieldInitializerTypesOf checks some of the index's types in order. text
// gives the source of the type at a position.
func (a *Analyzer) checkFieldInitializerTypesOf(index typesys.Index, types []typesys.TypeSymbol, model *semaTypeMemberView, text func(position int) string) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for position, typ := range types {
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
				source = text(position)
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
			initializerStart := offset + equals + 1 + strings.Index(afterEquals, initializer)
			bodyOffset := initializerStart - len(returnPrefix)
			program, err := vm.CompileAnonymous(returnPrefix + initializer + ";")
			if syntax, ok := err.(*vm.ApexSyntaxError); ok && syntax.NativeMessage == "Expression cannot be assigned" {
				start := bodyOffset + syntax.Offset
				diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, syntax.NativeMessage, start, start+1, source))
				continue
			}
			if len(program.SafeWrites()) > 0 && newRefusals(typ) {
				start := bodyOffset + program.SafeWrites()[0]
				diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Expression cannot be assigned", start, start+1, source))
				continue
			}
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
			rows := a.initializerDiagnostics(typ, member, expr, &scope, len(returnPrefix), bodyOffset, source, fieldModel)
			rows = slices.DeleteFunc(rows, func(d diagnostic.Diagnostic) bool {
				return !hiddenReference(d) && !fieldExpressionError(d)
			})
			if rows = withoutPlatformInitializerErrors(rows, typ.EffectiveAPIVersion, fieldModel); len(rows) > 0 {
				diagnostics = append(diagnostics, rows...)
				continue
			}
			if expr.Kind == ir.ExprVariable {
				if d, rejected := a.variableOverTypeBeforeUse(typ, member, expr.Name, scope, bodyOffset+int(expr.NamePos), source, fieldModel); rejected {
					diagnostics = append(diagnostics, d)
					continue
				}
			}
			if d, rejected := semaForwardReferenceInExpr(typ, member, expr, scope, fieldModel, offset+equals+1, source); rejected {
				diagnostics = append(diagnostics, d)
				continue
			}
			if d, rejected := a.variableOverTypeInExpr(typ, member, expr, scope, bodyOffset, source, fieldModel); rejected {
				diagnostics = append(diagnostics, d)
				continue
			}
			if apexversion.Before(typ.EffectiveAPIVersion, StringJoinSetMinAPI) {
				// Map the synthetic return's expression positions back to the declaration.
				diagnostics = a.checkIRFieldInitializerStringJoins(diagnostics, typ, member, expr, scope, bodyOffset, source, fieldModel)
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

// Keep expression errors that also apply outside a method. The synthetic
// return does not supply a method's scope or its statement contracts.
// NATIVE testdata/member_expressions/org.tsv:26-117 saved 50,62,67,68
// NATIVE testdata/receiver_calls/org.tsv:98-169 saved 50,62,67,68
func fieldExpressionError(d diagnostic.Diagnostic) bool {
	switch d.Code {
	case "GLADESEMA019":
		return strings.HasPrefix(d.NativeMessage, "Constructor not defined: [") ||
			strings.HasPrefix(d.Message, "Comparison arguments must be compatible types: ") ||
			strings.HasPrefix(d.Message, "List index must be of type Integer: ") ||
			strings.HasPrefix(d.Message, hiddenFieldPrefix) ||
			d.Message == "Arithmetic expressions are not allowed on void types" ||
			d.Message == "Operation instanceof is not allowed on type: void"
	case "GLADESEMA025":
		return strings.HasPrefix(d.NativeMessage, "Invalid initializer type ")
	case "GLADESEMA027":
		return strings.HasPrefix(d.NativeMessage, staticFieldThroughValue) || strings.HasPrefix(d.NativeMessage, staticMethodThroughValue)
	case "GLADESEMA028":
		return isPaymentConstructorVersionError(d)
	}
	return false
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
	if scope.hasNonFieldBinding(head) || semaHasLowerSuffix(name, ".class") {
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
