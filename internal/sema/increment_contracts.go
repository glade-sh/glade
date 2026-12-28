package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func semaIRIncrementCall(expr ir.Expr) bool {
	return expr.Kind == ir.ExprCall && (expr.Callee == "__prefix:++" || expr.Callee == "__prefix:--" ||
		expr.Callee == "__postfix:++" || expr.Callee == "__postfix:--")
}

// semaIncrementRule is one increment shape in the native collection-increment
// captures at API 62.0 and 67.0. Named rows are
// deployed uncalled class methods (C) and @IsTest methods (R); anonymous rows
// are execute-anonymous bodies (R). Revision r4 rows (R4- with rejection twins
// C4-) are statements on both routes. Every other increment keeps the ordinary
// call path.
//
// A shape spells the operand from its root. L is a local or parameter and T a
// class name. .f is a user-class instance field in a dotted name and :f one
// after an index or call; .s and :s are the SObject equivalents; .S is a
// static field; ?f and ?s are safe-navigation fields. [lit] and [var] index a
// list with a literal or a local, and (path) is a field read on a local; .lget(...)
// and .mget(...) are List.get and Map.get. ! marks a private field the caller
// cannot see; # marks a final one.
type semaIncrementRule struct {
	anonymous, statement bool
	shape, types         string
	// Empty means all four operators.
	operators string
}

const (
	semaPostIncrementOnly = "__postfix:++"
	semaPreIncrement      = "__prefix:++"
	semaPreDecrement      = "__prefix:--"
	semaPostfixOnly       = "__postfix:++ __postfix:--"
	semaPostIncPreInc     = "__postfix:++ __prefix:++"
	semaPostIncPreDec     = "__postfix:++ __prefix:--"
	semaNotPreDecrement   = "__postfix:++ __prefix:++ __postfix:--"
)

var semaIncrementRules = []semaIncrementRule{
	// increment_value_routes/org.tsv: scalar results, collection statements
	// and Map.get rejection twins, independently captured on both routes.
	{anonymous: true, shape: "L.f", types: "Integer Long Double Decimal"},
	{anonymous: true, shape: "L.p", types: "Integer Long Double Decimal"},
	{anonymous: true, statement: true, shape: "L[lit]", types: "Integer Long Double Decimal"},
	{anonymous: true, statement: true, shape: "L.mget(lit):f", types: "Integer Long Double Decimal"},
	{anonymous: true, statement: true, shape: "L.mget(lit)", types: "Integer", operators: semaPostIncrementOnly},
	// Named result: T observed = <increment>;
	// Named statement: <increment>;
	// Named statement on a Map.get element's field. The r4 @IsTest rows hold
	// Map<String,Account> and Map<Id,Account> (Decimal AnnualRevenue, Integer
	// NumberOfEmployees, String Name) and Map<String,C> for a class C with
	// Long, Double and String fields; ?s and ?f are the safe-navigation twins.
	// Anonymous result and statement.
	{anonymous: true, shape: "L", types: "Integer"},                                  // R001-R004
	{anonymous: true, shape: "L.s", types: "Integer"},                                // R005-R008
	{anonymous: true, shape: "L.f", types: "Decimal"},                                // R009-R012
	{anonymous: true, statement: true, shape: "L[lit]", types: "Integer Decimal"},    // R013-R020
	{anonymous: true, statement: true, shape: "L[lit]", types: "Long Double String"}, // R4-40-R4-43; C4-40-C4-43
	{anonymous: true, statement: true, shape: "L[lit]:s", types: "Decimal"},          // R021-R024
	// Anonymous statement on a Map.get element's field, as in the named group.
	{anonymous: true, statement: true, shape: "L.mget(lit):s", types: "Decimal Integer String"},                            // R4-01-R4-04, R4-14-R4-17; C4-01-C4-04, C4-14-C4-17
	{anonymous: true, statement: true, shape: "L.mget(var):s", types: "Decimal Integer String"},                            // R4-05-R4-08, R4-13, R4-18-R4-21, R4-26; C4-05-C4-08, C4-18-C4-21
	{anonymous: true, statement: true, shape: "L.mget(path):s", types: "Decimal Integer String"},                           // R4-09-R4-12, R4-22-R4-25; C4-09-C4-12, C4-22-C4-25
	{anonymous: true, statement: true, shape: "L.mget(var)?s", types: "Decimal Integer", operators: semaPostIncrementOnly}, // C4-13, C4-26
	{anonymous: true, statement: true, shape: "L.mget(lit):f", types: "Long Double String"},                                // R4-27-R4-30; C4-27-C4-30
	{anonymous: true, statement: true, shape: "L.mget(var):f", types: "Long Double String"},                                // R4-31-R4-34, R4-39; C4-31-C4-34
	{anonymous: true, statement: true, shape: "L.mget(path):f", types: "Long Double String"},                               // R4-35-R4-38; C4-35-C4-38
	{anonymous: true, statement: true, shape: "L.mget(var)?f", types: "Long Double", operators: semaPostIncrementOnly},     // C4-39
}

type semaIncrementTarget struct {
	shape   string
	private *diagnostic.Diagnostic
	final   *resolvedMember
	// readOnly is the native spelling of a formula field.
	readOnly string
}

// checkIRIncrementOrExprVariables checks a declaration initializer or an
// expression statement. A captured increment there gets its storage contract;
// anything else, including an increment elsewhere, keeps the ordinary check.
func (a *Analyzer) checkIRIncrementOrExprVariables(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope *irSemaScope, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	if diagnostics, captured := a.semaFinalCollectionSkippedIncrement(typ, member, inst, scope, bodyOffset, source, model, constructability); captured {
		return diagnostics
	}
	target, operand, ok := a.semaCapturedIncrement(typ, member, inst, *scope, bodyOffset, source, model)
	if !ok {
		if scope.uncapturedPrefix != nil && semaPrefixFallbackStatement(inst, bodyOffset, source) {
			if scope.anonymous && a.semaNumericIncrementTarget(typ, member, inst, *scope, bodyOffset, source, model) {
				if scope.approvedPrefix != nil {
					scope.approvedPrefix[bodyOffset+inst.Pos] = true
				}
				return a.checkIRIncrementOperand(typ, member, *inst.Expr.Left, scope, inst.Pos, bodyOffset, source, model, constructability)
			}
			*scope.uncapturedPrefix = true
		}
		return a.checkIRExprVariables(typ, member, inst.Expr, scope, inst.Pos, bodyOffset, source, model, constructability)
	}
	if scope.approvedPrefix != nil && semaPrefixFallbackStatement(inst, bodyOffset, source) {
		// The runtime lowers exactly the candidates a captured rule covers.
		scope.approvedPrefix[bodyOffset+inst.Pos] = true
	}
	diagnostics := semaIncrementDiagnostics(typ, member, inst.Expr.Callee, target, operand, bodyOffset+inst.Pos, source)
	return append(diagnostics, a.checkIRIncrementOperand(typ, member, *inst.Expr.Left, scope, inst.Pos, bodyOffset, source, model, constructability)...)
}

// semaNumericIncrementTarget reports an operand of ++ or -- that class code
// may write: a numeric variable, field or list element. Anonymous Apex takes
// the statement form for every such target, not only for the captured ones.
// NATIVE plainPrefix, mapGetPrefix internal/apextest/testdata/conformance/increment_of_a_list_element/org.tsv
func (a *Analyzer) semaNumericIncrementTarget(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) bool {
	if inst.Expr.Left == nil {
		return false
	}
	operand := *inst.Expr.Left
	target, _ := a.semaNamedIncrementTarget(operand, typ, member, scope, model, bodyOffset+inst.Pos, source)
	return target == (semaIncrementTarget{}) && semaWordListContains("Integer Long Double Decimal", a.inferIRExprType(operand, scope, model, typ.Name))
}

func (a *Analyzer) checkIRIncrementOperand(typ typesys.TypeSymbol, member typesys.MemberSymbol, operand ir.Expr, scope *irSemaScope, pos, bodyOffset int, source string, model *semaTypeMemberView, constructability map[string]typesys.TypeSymbol) []diagnostic.Diagnostic {
	outer := scope.incrementOperand
	scope.incrementOperand = true
	diagnostics := a.checkIRExprVariables(typ, member, operand, scope, pos, bodyOffset, source, model, constructability)
	scope.incrementOperand = outer
	return diagnostics
}

func (a *Analyzer) semaCapturedIncrement(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) (semaIncrementTarget, string, bool) {
	if target, operand, captured := a.semaFinalCollectionIncrement(typ, member, inst, scope, bodyOffset+inst.Pos, source, model); captured {
		return target, operand, true
	}
	expr := inst.Expr
	if !semaIRIncrementCall(expr) || expr.Left == nil || hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
		return semaIncrementTarget{}, "", false
	}
	if !scope.anonymous {
		target, ok := a.semaNamedIncrementTarget(*expr.Left, typ, member, scope, model, bodyOffset+inst.Pos, source)
		if !ok {
			return semaIncrementTarget{}, "", false
		}
		operand := a.inferIRExprType(*expr.Left, scope, model, typ.Name)
		return target, operand, target != (semaIncrementTarget{}) || operand != ""
	}
	if scope.incrementHeader || typ.Kind != apexast.DeclarationClass || member.Kind != apexast.DeclarationMethod {
		return semaIncrementTarget{}, "", false
	}
	var target semaIncrementTarget
	shape, ok := a.semaIncrementShape(*expr.Left, typ, member, scope, model, bodyOffset+inst.Pos, source, &target)
	if !ok {
		return semaIncrementTarget{}, "", false
	}
	if target.readOnly != "" {
		return semaIncrementTarget{}, "", false
	}
	target.shape = shape
	operand := a.inferIRExprType(*expr.Left, scope, model, typ.Name)
	statement := inst.Op == ir.OpExpr
	// Every result row declares a local of the operand's own type.
	if !statement && !strings.EqualFold(resolveNestedTypeReference(model, typ.Name, inst.Type), operand) {
		return semaIncrementTarget{}, "", false
	}
	for _, rule := range semaIncrementRules {
		if rule.anonymous == scope.anonymous && rule.statement == statement && rule.shape == shape &&
			semaWordListContains(rule.types, operand) && (rule.operators == "" || semaWordListContains(rule.operators, expr.Callee)) {
			return target, operand, true
		}
	}
	return semaIncrementTarget{}, "", false
}

// semaPrefixFallbackStatement reports a statement ++x...; or --x...; that the
// VM lowered as an expression: its name path stops at an index or a get call.
// A name-path prefix statement lowers to an assignment instead. Whitespace
// and comments may follow the operator.
func semaPrefixFallbackStatement(inst ir.Instruction, bodyOffset int, source string) bool {
	if inst.Op != ir.OpExpr || inst.Expr.Callee != "__prefix:++" && inst.Expr.Callee != "__prefix:--" {
		return false
	}
	start := bodyOffset + inst.Pos
	if start < 0 || start+2 >= len(source) || !strings.HasPrefix(source[start:], "++") && !strings.HasPrefix(source[start:], "--") {
		return false
	}
	next := start + 2
	for next < len(source) {
		if isWhitespace(source[next]) {
			next++
		} else if end, comment := skipSemaComment(source, next); comment {
			next = end + 1
		} else {
			break
		}
	}
	return next < len(source) && ('a' <= source[next] && source[next] <= 'z' || 'A' <= source[next] && source[next] <= 'Z' || source[next] == '_')
}

// semaIncrementTypeName spells a scalar type the way the compiler reports it.
func semaIncrementTypeName(typ string) string {
	for _, name := range strings.Fields("String Boolean Date Datetime Time Blob Id Object") {
		if strings.EqualFold(name, typ) {
			return name
		}
	}
	return typ
}

func semaWordListContains(list, word string) bool {
	for _, item := range strings.Fields(list) {
		if strings.EqualFold(item, word) {
			return true
		}
	}
	return false
}

// semaIncrementShape spells an operand as a semaIncrementRule shape. It fails
// for any receiver the rules cannot name.
func (a *Analyzer) semaIncrementShape(node ir.Expr, typ typesys.TypeSymbol, member typesys.MemberSymbol, scope irSemaScope, model *semaTypeMemberView, start int, source string, target *semaIncrementTarget) (string, bool) {
	switch node.Kind {
	case ir.ExprVariable:
		return a.semaIncrementPathShape(node.Name, typ, member, scope, model, start, source, target)
	case ir.ExprCall:
		if node.Left == nil {
			// The parser flattens a get call on a bare local: l.get(0), m.get(k).
			root, method, found := strings.Cut(node.Callee, ".")
			rootType, final, local := semaIncrementRoot(root, scope)
			if !found || method != "get" || !local || final || len(node.Args) != 1 {
				return "", false
			}
			argument, ok := semaIncrementArgument(node.Args[0], scope, model)
			switch base, _ := semaGenericBaseAndArgs(rootType); {
			case ok && strings.EqualFold(base, "List"):
				return "L.lget(" + argument + ")", true
			case ok && strings.EqualFold(base, "Map"):
				return "L.mget(" + argument + ")", true
			}
			return "", false
		}
		left, ok := a.semaIncrementShape(*node.Left, typ, member, scope, model, start, source, target)
		if !ok {
			return "", false
		}
		receiverType := a.inferIRExprType(*node.Left, scope, model, typ.Name)
		switch {
		case node.Callee == "get" && node.Operator == "[]" && len(node.Args) == 1:
			argument, ok := semaIncrementArgument(node.Args[0], scope, model)
			if base, _ := semaGenericBaseAndArgs(receiverType); !ok || !strings.EqualFold(base, "List") {
				return "", false
			}
			return left + "[" + argument + "]", true
		case strings.HasPrefix(node.Callee, "__field:"):
			step, ok := semaIncrementFieldStep(":", receiverType, strings.TrimPrefix(node.Callee, "__field:"), false, typ, member, model, start, source, target)
			return left + step, ok
		case strings.HasPrefix(node.Callee, "__safe_field:"):
			step, ok := semaIncrementFieldStep("?", receiverType, strings.TrimPrefix(node.Callee, "__safe_field:"), false, typ, member, model, start, source, target)
			return left + step, ok
		}
	}
	return "", false
}

// A dotted name starts at a local or parameter or, for a static field, a class.
// Final fixes the variable, not the fields of the object it holds.
func (a *Analyzer) semaIncrementPathShape(name string, typ typesys.TypeSymbol, member typesys.MemberSymbol, scope irSemaScope, model *semaTypeMemberView, start int, source string, target *semaIncrementTarget) (string, bool) {
	if strings.Contains(name, "?") {
		return "", false
	}
	parts := strings.Split(name, ".")
	shape := "L"
	current, final, local := semaIncrementRoot(parts[0], scope)
	if final && len(parts) == 1 {
		return "", false
	}
	if !local {
		if _, bound := scope.binding(parts[0]); bound || len(parts) != 2 {
			return "", false
		}
		members, ok := model.lookup(normalizeName(parts[0]))
		if !ok || members.sobject || semaIRReceiverType(parts[0], scope, model, typ.Name) == "" {
			return "", false
		}
		shape, current = "T", parts[0]
	}
	for i := 1; i < len(parts); i++ {
		step, ok := semaIncrementFieldStep(".", current, parts[i], shape == "T", typ, member, model, start, source, target)
		if !ok {
			return "", false
		}
		shape += step
		current = a.inferIRExprType(ir.Expr{Kind: ir.ExprVariable, Name: strings.Join(parts[:i+1], ".")}, scope, model, typ.Name)
	}
	return shape, true
}

// semaIncrementRoot resolves a local or parameter. Both are variables of the
// method body, so they share every rule that starts at L.
func semaIncrementRoot(name string, scope irSemaScope) (typ string, final, ok bool) {
	binding, ok := scope.binding(name)
	if !ok || name == "" || strings.Contains(name, ".") {
		return "", false, false
	}
	switch binding.origin {
	case irSemaOriginField:
		// An anonymous method inherits the block's variables in its base scope.
		// NATIVE groupBad trigger_qualified_operands/org.tsv:14-17,38-41
		if scope.anonymous {
			return binding.typ, false, true
		}
	case irSemaOriginLocal:
		return binding.typ, false, true
	case irSemaOriginFinalLocal:
		return binding.typ, true, true
	case irSemaOriginParam:
		// A parameter written final still accepts ++ and --.
		return binding.typ, false, true
	}
	return "", false, false
}

// semaIncrementArgument names an index or key: a literal, a local, or (path)
// one SObject field read on a local, as acc.Name and acc.Id in R4-09-R4-12,
// R4-22-R4-25 and R4-35-R4-38. A property or method key is not captured.
func semaIncrementArgument(arg ir.Expr, scope irSemaScope, model *semaTypeMemberView) (string, bool) {
	if arg.Kind == ir.ExprLiteral {
		return "lit", true
	}
	if arg.Kind != ir.ExprVariable || strings.Contains(arg.Name, "?") {
		return "", false
	}
	root, field, dotted := strings.Cut(arg.Name, ".")
	rootType, _, local := semaIncrementRoot(root, scope)
	if !local {
		return "", false
	}
	if !dotted {
		return "var", true
	}
	if strings.Contains(field, ".") || !isSemaSObjectLike(rootType, model) {
		return "", false
	}
	if resolved, ok := semaResolveFieldPath(model, rootType, field); !ok || resolved.member.Kind != apexast.DeclarationField {
		return "", false
	}
	return "path", true
}

// semaIncrementFieldStep names one field of the operand. User-class fields
// must be public, or private and invisible to the caller; SObject fields must
// be writable.
func semaIncrementFieldStep(separator, receiverType, field string, static bool, typ typesys.TypeSymbol, member typesys.MemberSymbol, model *semaTypeMemberView, start int, source string, target *semaIncrementTarget) (string, bool) {
	reader := semaBehindValue
	if static {
		reader = semaBehindType
	}
	resolved, ok := semaResolveFieldPathFor(model, receiverType, field, reader)
	if !ok {
		return "", false
	}
	if resolved.member.Kind == apexast.DeclarationProperty {
		// Only the captured public instance auto-property is admitted here.
		if static || hasModifier(resolved.member.Modifiers, "static") ||
			normalizeName(resolved.owner) != normalizeName(receiverType) ||
			accessModifier(resolved.member.Modifiers) != "public" ||
			!typeContractPropertyHasAccessor(resolved.member, "get") || !typeContractPropertyHasAccessor(resolved.member, "set") {
			return "", false
		}
		for _, accessor := range resolved.member.Accessors {
			if accessor.HasBody || len(accessor.Modifiers) != 0 {
				return "", false
			}
		}
		return separator + "p", true
	}
	if resolved.member.Kind != apexast.DeclarationField {
		return "", false
	}
	// Standard SObject field members carry a static marker; SObject fields
	// are only reached through a record.
	if isSemaSObjectLike(receiverType, model) {
		fieldName, readOnly := semaFormulaReadOnlyField(model, receiverType, field)
		if !readOnly && semaStandardFieldAssignmentReadOnly(model, receiverType, field, false) {
			fieldName, readOnly = resolved.owner+"."+resolved.member.Name, true
		} else if !readOnly && semaDescribedReadOnlyField(resolved) {
			fieldName, readOnly = resolved.owner+"."+resolved.member.Name, true
		}
		if readOnly && !static {
			target.readOnly = fieldName
			return separator + "s", true
		}
		if static || !semaIncrementSObjectFieldWritable(model, receiverType, field, resolved) {
			return "", false
		}
		return separator + "s", true
	}
	if hasModifier(resolved.member.Modifiers, "static") != static {
		return "", false
	}
	// Every captured user-class field is declared on the receiver's own class.
	if normalizeName(resolved.owner) != normalizeName(receiverType) {
		return "", false
	}
	marker := ""
	switch accessModifier(resolved.member.Modifiers) {
	case "public":
	case "private":
		d, blocked := checkSemaMemberAccess(typ, member, field, resolved, start, start+1, source, model)
		if !blocked || target.private != nil {
			return "", false
		}
		d.NativeMessage = "Variable is not visible: " + resolved.owner + "." + resolved.member.Name
		target.private = &d
		marker = "!"
	default:
		return "", false
	}
	if hasModifier(resolved.member.Modifiers, "final") {
		if marker != "" || target.final != nil {
			return "", false
		}
		target.final = &resolved
		marker = "#"
	}
	if static {
		return separator + marker + "S", true
	}
	return separator + marker + "f", true
}

// Statement lowering represents a dotted-name postfix operator as assignment
// of a binary expression. Recover only the captured spelling before ordinary
// assignment checks permit String concatenation or an Object numeric value.
func (a *Analyzer) semaCapturedUnaryAssignment(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, start int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if hasModifier(typ.Modifiers, vm.AnonymousClassModifier) ||
		inst.Op != ir.OpAssign || inst.Expr.Kind != ir.ExprBinary || inst.Expr.Operator != "+" && inst.Expr.Operator != "-" || start < 0 || start >= len(source) {
		return diagnostic.Diagnostic{}, false
	}
	end := start
	for end < len(source) && source[end] != ';' && source[end] != ')' && source[end] != ',' {
		if next, comment := skipSemaComment(source, end); comment {
			end = next + 1
		} else {
			end++
		}
	}
	if end == len(source) {
		return diagnostic.Diagnostic{}, false
	}
	operator := ""
	switch text := strings.Join(strings.Fields(sourceSyntaxCodeText(source[start:end])), ""); {
	case strings.EqualFold(text, inst.Name+"++"), !scope.anonymous && strings.EqualFold(text, inst.Name+"--"):
		operator = "postfix increment/decrement"
	case !scope.anonymous && strings.EqualFold(text, "++"+inst.Name):
		operator = "prefix increment"
	case !scope.anonymous && strings.EqualFold(text, "--"+inst.Name):
		operator = "prefix decrement"
	default:
		return diagnostic.Diagnostic{}, false
	}
	variable := ir.Expr{Kind: ir.ExprVariable, Name: inst.Name}
	operand := a.inferIRExprType(variable, scope, model, typ.Name)
	var target semaIncrementTarget
	captured := false
	if scope.anonymous {
		shape, ok := a.semaIncrementPathShape(inst.Name, typ, member, scope, model, start, source, &target)
		captured = ok && (shape == "L" && semaWordListContains("String Object", operand) || shape == "L.s" && strings.EqualFold(operand, "String"))
	} else {
		// NATIVE internal/apextest/testdata/conformance/increment-receivers/org.tsv UxDateLoc, UxGetterOnly
		target, captured = a.semaNamedIncrementTarget(variable, typ, member, scope, model, start, source)
		if captured && target.private != nil {
			return *target.private, true
		}
		captured = captured && target == (semaIncrementTarget{}) && operand != "" && !semaWordListContains("Integer Long Double Decimal", operand)
	}
	if !captured {
		return diagnostic.Diagnostic{}, false
	}
	return typeContractNativeDiagnostic(typ, "Unary "+operator+" can only be applied to numeric expressions: "+semaIncrementTypeName(operand), start, end, source), true
}

func semaIncrementSObjectFieldWritable(model *semaTypeMemberView, receiverType, field string, resolved resolvedMember) bool {
	if semaStandardFieldAssignmentReadOnly(model, receiverType, field, false) || semaPlatformEventWriteMessage(receiverType, field, model) != "" {
		return false
	}
	return semaProjectTypeShadowsPlatform(model, receiverType) || !semaAPI67ReadOnlyPlatformField(resolved.owner+"."+resolved.member.Name)
}

// semaDescribedReadOnlyField reports a standard field described as neither
// createable nor updateable, such as a calculated one.
func semaDescribedReadOnlyField(resolved resolvedMember) bool {
	definition, known := storage.StandardObjectDefinition(resolved.owner)
	if !known {
		return false
	}
	for name, described := range definition.Fields {
		if strings.EqualFold(name, resolved.member.Name) {
			return !storage.FieldFlagValue(described.Createable, true) && !storage.FieldFlagValue(described.Updateable, true)
		}
	}
	return false
}

// semaIncrementDiagnostics reports the native verdict for a captured shape.
func semaIncrementDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, callee string, target semaIncrementTarget, operand string, start int, source string) []diagnostic.Diagnostic {
	switch {
	case strings.Contains(target.shape, "?") || strings.HasSuffix(target.shape, ")"):
		// C114-C136 even: safe navigation. C042-C056 even: get() results.
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Expression cannot be assigned", start, start+1, source)}
	case target.private != nil:
		// C138-C160 even.
		return []diagnostic.Diagnostic{*target.private}
	case target.readOnly != "":
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Field is not writeable: "+target.readOnly, start, start+1, source)}
	case target.final != nil:
		// C177-C195 odd.
		return []diagnostic.Diagnostic{semaFinalMemberDiagnostic(typ, *target.final, start, start+1, source)}
	case operand != "" && !semaWordListContains("Integer Long Double Decimal", operand):
		operator := "postfix increment/decrement"
		if callee == "__prefix:++" {
			operator = "prefix increment"
		} else if callee == "__prefix:--" {
			operator = "prefix decrement"
		}
		return []diagnostic.Diagnostic{typeContractNativeDiagnostic(typ, "Unary "+operator+" can only be applied to numeric expressions: "+semaIncrementTypeName(operand), start, start+1, source)}
	}
	return nil
}

// semaIRDeclaredFinal reports a local declaration written final. The VM
// records the declaration at its type, so the modifier comes just before it.
func semaIRDeclaredFinal(source string, typeStart int) bool {
	end := min(max(typeStart, 0), len(source))
	for end > 0 && strings.IndexByte(" \t\r\n", source[end-1]) >= 0 {
		end--
	}
	begin := end - len("final")
	return begin >= 0 && strings.EqualFold(source[begin:end], "final") && (begin == 0 || !isSemaIdentifierChar(source[begin-1]))
}

// Saved test methods can consume an indexed Decimal increment in a Decimal
// return or list initializer. Validate the indexed operand as an lvalue.
func (a *Analyzer) savedDecimalPostfixOperand(typ typesys.TypeSymbol, expr ir.Expr, destination string, scope irSemaScope, model *semaTypeMemberView) ir.Expr {
	if typ.IsTest && !scope.anonymous && expr.Callee == semaPostIncrementOnly && strings.EqualFold(destination, "Decimal") &&
		expr.Left != nil && expr.Left.Operator == "[]" && expr.Left.Left != nil && expr.Left.Left.Kind == ir.ExprVariable &&
		strings.EqualFold(a.inferIRExprType(*expr.Left, scope, model, typ.Name), "Decimal") {
		return *expr.Left
	}
	return expr
}
