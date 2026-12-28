package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/overload"
	"github.com/glade-sh/glade/internal/soql"
)

// localTypes knows the declared types of the locals that a place in a body can
// see.
type localTypes interface {
	// localType returns the declared type, resolved, of the local called name.
	localType(name string) (typ string, found bool)
}

// declaredTypes works out the declared type of expressions from the source, the
// classes, the schema and the platform's own declarations. No value goes in, and
// no local of the running frame but for its type, so the answer is the same
// every time the code runs.
type declaredTypes struct {
	vm     *VM
	locals localTypes
	class  string // whose code it is
	this   string // the type of this, empty in static code
	static bool
}

// declaredType returns the declared type of an expression in the running method:
// a resolved name, "null" for the literal null, and "" when it is not known. A
// null with a type, a variable or a cast for example, has that type.
func (vm *VM) declaredType(e *ir.Expr, locals localTypes) string {
	d := vm.declaredTypesOf(locals)
	return d.of(e)
}

func (vm *VM) declaredTypesOf(locals localTypes) declaredTypes {
	d := declaredTypes{vm: vm, locals: locals, class: vm.currentMethod.ClassName, static: vm.currentMethod.IsStatic}
	if d.class == "" {
		d.class = vm.currentClass
	}
	if !d.static {
		if d.this = vm.methodTypeResolutionClass(&vm.currentMethod); d.this == "" {
			d.this = d.class
		}
	}
	return d
}

// A mixed Integer and Long expression produces a Long even when the
// result is boxed. Inspect the other operand without evaluating it.
// NATIVE internal/apextest/testdata/conformance/member_receiver_ternary/org.tsv:34-37,53-55
func (vm *VM) conditionalNumber(expr *ir.Expr, value Value) Value {
	if value.Kind == ValueInt && !isLongIntValue(value) && strings.EqualFold(vm.declaredType(expr, runningLocals{vm}), "Long") {
		value.Type, value.Static = "Long", "Long"
	}
	return value
}

// runningLocals are the locals of the running frame of the interpreter.
type runningLocals struct{ vm *VM }

func (f runningLocals) localType(name string) (string, bool) {
	vm := f.vm
	actual, ok := vm.lookupGlobalName(name)
	types := vm.VarTypes
	if !ok {
		if _, types, actual, ok = vm.outerLocal(name); !ok {
			return "", false
		}
	}
	return vm.resolveTypeNameInClass(vm.currentClass, types[actual]), true
}

func (d *declaredTypes) resolved(typ string) string { return d.vm.resolveTypeNameInClass(d.class, typ) }

// implicit is the type of a plain name that is no local: a static field of the
// class, a field of this, or a static field of a class around it.
func (d *declaredTypes) implicit(name string) string {
	vm := d.vm
	if class, ok := vm.lookupClass(d.class); ok {
		if field, ok := vm.lookupFieldInMapWithOptions(class.StaticFields, name, vm.currentMethod.Dependency); ok {
			return vm.resolveTypeNameInClass(runtimeClassName(class), field.Type)
		}
	}
	if !d.static && !vm.bindsToEnclosingStatic(name) {
		if field, owner, ok := vm.instanceFieldDeclaration(d.class, name, false); ok && !field.Static {
			return vm.resolveTypeNameInClass(owner, field.Type)
		}
	}
	if field, owner, ok := vm.staticFieldDeclaration(d.class, name, false); ok {
		return vm.resolveTypeNameInClass(owner, field.Type)
	}
	return ""
}

func (d *declaredTypes) of(e *ir.Expr) string {
	switch e.Kind {
	case ir.ExprLiteral:
		v, err := parseLiteral(e.Value)
		if err != nil {
			return ""
		}
		switch v.Kind {
		case ValueNull:
			return "null"
		case ValueInt:
			if v.Type == "Long" {
				return "Long"
			}
			return "Integer"
		case ValueBool:
			return "Boolean"
		case ValueString:
			return "String"
		case ValueDecimal:
			if isFloatBackedDecimal(v) {
				return "Double"
			}
			return "Decimal"
		}
	case ir.ExprSOQL:
		return d.queried(e.Value)
	case ir.ExprVariable:
		return d.declaredName(e.Name)
	case ir.ExprUnary:
		if e.Operator == "!" {
			return "Boolean"
		}
		if e.Left != nil {
			return d.of(e.Left)
		}
	case ir.ExprBinary:
		switch e.Operator {
		case "==", "!=", "<", ">", "<=", ">=", "&&", "||", "===", "!==", "instanceof", "<>":
			return "Boolean"
		}
		if e.Left == nil || e.Right == nil {
			return ""
		}
		l, r := d.of(e.Left), d.of(e.Right)
		if e.Operator == "+" && (strings.EqualFold(l, "String") || strings.EqualFold(r, "String")) {
			return "String"
		}
		for _, typ := range []string{"Datetime", "Date", "Time", "Decimal", "Double", "Long", "Integer", "Boolean"} {
			if strings.EqualFold(l, typ) || strings.EqualFold(r, typ) {
				if l == "" || r == "" {
					return ""
				}
				return typ
			}
		}
	case ir.ExprCall:
		return d.declaredResult(e)
	}
	return ""
}

// queried is the type of an inline query: a count, or a list.
func (d *declaredTypes) queried(text string) string {
	if first := strings.Fields(text); len(first) != 0 && strings.EqualFold(first[0], "FIND") {
		return "List<List<SObject>>"
	}
	query, err := soql.ParseInline(text)
	if err != nil {
		return ""
	}
	// SELECT COUNT() alone is a number; the parser lists it as an aggregate too.
	if query.Count && len(query.GroupBy) == 0 && query.Having == nil {
		return "Integer"
	}
	if len(query.GroupBy) != 0 || query.Having != nil || len(query.Aggregates) != 0 {
		return "List<AggregateResult>"
	}
	name, ok := d.vm.resolveObjectName(query.Object)
	if !ok {
		return ""
	}
	return "List<" + name + ">"
}

func (d *declaredTypes) declaredName(name string) string {
	vm := d.vm
	if strings.EqualFold(name, "this") {
		return d.this
	}
	if strings.HasSuffix(strings.ToLower(name), ".class") {
		return "Type"
	}
	parts := strings.Split(name, ".")
	path := func(typ string, rest []string) string {
		if typ == "" || len(rest) == 0 {
			return typ
		}
		return d.declaredPath(typ, rest)
	}
	// this is a keyword. The running locals hold it without a declared type.
	if strings.EqualFold(parts[0], "this") {
		return path(d.class, parts[1:])
	}
	if typ, ok := d.locals.localType(parts[0]); ok {
		return path(typ, parts[1:])
	}
	if typ := d.triggerContext(parts); typ != "" {
		return path(typ, parts[2:])
	}
	if typ, rest := describedType(parts); typ != "" {
		return path(typ, rest)
	}
	if typ := d.implicit(parts[0]); typ != "" {
		return path(typ, parts[1:])
	}
	if owner, member, ok := vm.splitStaticFieldMember(name); ok {
		member, rest, _ := strings.Cut(member, ".")
		if class, ok := vm.lookupClass(owner); ok {
			for _, constant := range class.EnumValues {
				if strings.EqualFold(constant, member) {
					return runtimeClassName(class)
				}
			}
		}
		if field, in, ok := vm.staticFieldDeclaration(owner, member, false); ok {
			if rest == "" {
				return vm.resolveTypeNameInClass(in, field.Type)
			}
			return path(vm.resolveTypeNameInClass(in, field.Type), strings.Split(rest, "."))
		}
		if generated, ok := lookupGeneratedPlatformType(strings.ToLower(owner)); ok {
			for key, field := range generated.StaticFields {
				if strings.EqualFold(key, member) {
					return field.Type
				}
			}
		}
	}
	if n := len(parts); (n == 2 || n == 3 && strings.EqualFold(parts[0], "Schema")) && strings.EqualFold(parts[n-1], "SObjectType") {
		return "Schema.SObjectType"
	}
	if token, ok := vm.lookupSObjectFieldToken(parts); ok {
		return token.Type
	}
	return ""
}

// triggerContext is the type of the records of the trigger whose body runs. A
// class called by it sees lists and maps of SObject, as the catalog says.
func (d *declaredTypes) triggerContext(parts []string) string {
	object := d.vm.currentMethod.triggerObject
	if len(parts) < 2 || object == "" || !strings.EqualFold(parts[0], "Trigger") {
		return ""
	}
	switch strings.ToLower(parts[1]) {
	case "new", "old":
		return d.resolved("List<" + object + ">")
	case "newmap", "oldmap":
		return d.resolved("Map<Id," + object + ">")
	}
	return ""
}

// describedType is the type of Schema.SObjectType.Account and of the fields
// below it.
func describedType(parts []string) (string, []string) {
	if len(parts) > 0 && strings.EqualFold(parts[0], "Schema") {
		parts = parts[1:]
	}
	switch {
	case len(parts) < 2 || !strings.EqualFold(parts[0], "SObjectType"):
		return "", nil
	case len(parts) >= 4 && strings.EqualFold(parts[2], "fields"):
		return "Schema.DescribeFieldResult", parts[4:]
	case len(parts) == 2:
		return "Schema.DescribeSObjectResult", nil
	}
	return "", nil
}

// declaredPath is the type of a field path below typ. The children of a record
// are a list.
func (d *declaredTypes) declaredPath(typ string, parts []string) string {
	for i := range parts {
		next := d.vm.fieldPathTargetType(typ, parts[i:i+1])
		if typ != "" && d.vm.isSObjectLikeType(typ) {
			standard, custom := hasSuffixFold(parts[i], "id"), hasSuffixFold(parts[i], "__c")
			switch {
			case standard && (next == "" || strings.EqualFold(next, "String")),
				(standard || custom) && next != "" && d.vm.isSObjectLikeType(next):
				// The schema names a lookup field's target, not the Id it holds.
				next = "Id"
			case next == "":
				next, _ = d.vm.jsonSObjectChildRelationshipType(typ, parts[i])
			}
		}
		if typ = next; typ == "" {
			return ""
		}
	}
	return typ
}

func (d *declaredTypes) declaredResult(e *ir.Expr) string {
	vm := d.vm
	prefix, rest, special := strings.Cut(e.Callee, ":")
	if special {
		switch prefix {
		case "__cast", "new", "newlit":
			return d.resolved(rest)
		case "__assign":
			return d.declaredName(rest)
		case "__assignField":
			if e.Left == nil {
				return ""
			}
			return d.declaredPath(d.of(e.Left), []string{rest})
		case "__prefix", "__postfix":
			if e.Left != nil {
				return d.of(e.Left)
			}
			return ""
		case "__field", "__safe_field":
			if e.Left == nil {
				return ""
			}
			typ := d.of(e.Left)
			if row, ok := collectionElementType(typ); ok && e.Left.Kind == ir.ExprSOQL {
				typ = row // [SELECT ...].Name reads the only row
			}
			return d.declaredPath(typ, splitFieldPath(rest))
		case "__newArray":
			return "List<" + d.resolved(strings.TrimSuffix(rest, "[]")) + ">"
		case "__safe_call":
			call := *e
			call.Callee = rest
			return d.declaredResult(&call)
		}
		return ""
	}
	if e.Operator == "[]=" && e.Left != nil {
		element, _ := collectionElementType(d.of(e.Left))
		return element
	}
	switch e.Callee {
	case "__ternary", "__coalesce":
		if len(e.Args) < 2 {
			return ""
		}
		a, b := d.of(&e.Args[len(e.Args)-2]), d.of(&e.Args[len(e.Args)-1])
		switch {
		case a == "null":
			return b
		case b == "null" || strings.EqualFold(a, b):
			return a
		case a == "" || b == "":
			return ""
		}
		// Two types that accept each other leave the first one: Id and String,
		// List<Account> and List<SObject>, Decimal and Double.
		if vm.typeAssignableTo(b, a) || canonicalApexScalarType(a) == "Decimal" && canonicalApexScalarType(b) == "Double" {
			return a
		}
		if vm.typeAssignableTo(a, b) {
			return b
		}
		return ""
	}
	args := make([]string, len(e.Args))
	for i := range e.Args {
		args[i] = d.of(&e.Args[i])
	}
	call := d.callOf(e)
	call.Args = args
	switch {
	case call.Type == "":
		return ""
	case call.Kind == overload.Static:
		return d.declaredStatic(call.Type, call.Name, args)
	case call.Kind == overload.Instance:
		return d.declaredMember(call.Type, call.Name, args)
	}
	return d.declaredCall(call)
}

// callOf tells what a method call or a constructor reaches, without the types
// of its arguments. The type is empty where the receiver is not known.
func (d *declaredTypes) callOf(e *ir.Expr) overloadCall {
	callee := strings.TrimPrefix(e.Callee, "__safe_call:")
	if made, ok := strings.CutPrefix(callee, "new:"); ok {
		return overloadCall{Kind: overload.Constructor, Type: d.resolved(made)}
	}
	receiver, member := "", callee
	switch {
	case e.Left != nil:
		if typ := d.of(e.Left); typ != "" {
			return overloadCall{Kind: overload.Instance, Type: typ, Name: member}
		}
		receiver = exprReceiverName(*e.Left)
		callee = receiver + "." + member
	case strings.Contains(callee, "."):
		dot := strings.LastIndexByte(callee, '.')
		receiver, member = callee[:dot], callee[dot+1:]
		if !d.static && callee == e.Callee && d.vm.startsAtInheritedField(callee) {
			root, _, _ := strings.Cut(receiver, ".")
			if _, local := d.locals.localType(root); !local {
				receiver = "this." + receiver
			}
		}
		if typ := d.declaredName(receiver); typ != "" {
			return overloadCall{Kind: overload.Instance, Type: typ, Name: member}
		}
	default:
		return overloadCall{Kind: overload.Plain, Type: d.class, Name: member, InStatic: d.static}
	}
	// Use the same qualifier as dispatch before looking up the return type.
	// NATIVE field_and_method_owners/org.tsv:2-5,10-13 callType and calls
	if owner, method, ok := d.vm.splitClassMember(callee); ok && strings.EqualFold(method, member) {
		receiver = owner
	} else {
		receiver = d.resolved(receiver)
	}
	return overloadCall{Kind: overload.Static, Type: receiver, Name: member}
}

func (d *declaredTypes) declaredMember(receiver, member string, args []string) string {
	vm := d.vm
	lower := strings.ToLower(member)
	switch collectionBase(receiver) {
	case "Iterator":
		elem, _ := collectionElementType(receiver)
		switch lower {
		case "next":
			return elem
		case "hasnext":
			return "Boolean"
		}
	case "List", "Set":
		elem, _ := collectionElementType(receiver)
		switch lower {
		case "get", "remove":
			if strings.HasPrefix(strings.ToLower(receiver), "list") {
				return elem
			}
			return "Boolean"
		case "size", "indexof":
			return "Integer"
		case "isempty", "contains", "containsall", "add", "addall", "removeall", "retainall", "equals":
			return "Boolean"
		case "clone", "deepclone":
			return receiver
		case "iterator":
			return "Iterator<" + elem + ">"
		}
	}
	if key, value, ok := mapTypeArgs(receiver); ok {
		switch lower {
		case "get", "put", "remove":
			return value
		case "size":
			return "Integer"
		case "isempty", "containskey", "equals":
			return "Boolean"
		case "clone", "deepclone":
			return receiver
		case "keyset":
			return "Set<" + key + ">"
		case "values":
			return "List<" + value + ">"
		}
	}
	if typ := d.declaredCall(overloadCall{Kind: overload.Instance, Type: receiver, Name: member, Args: args}); typ != "" {
		return typ
	}
	if vm.isSObjectLikeType(receiver) {
		if lower == "clone" {
			return receiver // Account b = a.clone() needs no cast
		}
		receiver = "SObject"
	}
	return platformResult(receiver, member, len(args), false)
}

func (d *declaredTypes) declaredStatic(class, member string, args []string) string {
	if typ := d.declaredCall(overloadCall{Kind: overload.Static, Type: class, Name: member, Args: args}); typ != "" {
		return typ
	}
	if enum, ok := d.vm.lookupClass(class); ok && len(enum.EnumValues) != 0 {
		switch strings.ToLower(member) {
		case "values":
			return "List<" + runtimeClassName(enum) + ">"
		case "valueof":
			return runtimeClassName(enum)
		}
	}
	return platformResult(class, member, len(args), true)
}

func platformResult(class, member string, arity int, static bool) string {
	class = strings.ToLower(class)
	for _, name := range []string{class, "system." + class, strings.TrimPrefix(class, "system.")} {
		result := ""
		for _, m := range lookupGeneratedPlatformMethods(name)[strings.ToLower(member)] {
			if len(m.Params) == arity && m.IsStatic == static {
				if result != "" && !strings.EqualFold(result, m.ReturnType) {
					return ""
				}
				result = m.ReturnType
			}
		}
		if strings.EqualFold(result, "String") && !strings.EqualFold(member, "getSessionId") && hasSuffixFold(member, "id") {
			// The catalog calls some Ids a String, UserInfo.getProfileId for
			// example, and no row tells which it is.
			return ""
		}
		if result != "" {
			return result
		}
	}
	switch strings.ToLower(member) {
	case "tostring":
		return "String"
	case "hashcode":
		return "Integer"
	case "equals":
		return "Boolean"
	}
	return ""
}

// declaredCall is the type of the result of a declared method.
func (d *declaredTypes) declaredCall(call overloadCall) string {
	choice := d.vm.chooseOverload(call)
	if choice.Method == nil {
		return ""
	}
	return d.vm.resolveTypeNameInClass(d.vm.methodTypeResolutionClass(choice.Method), choice.Method.ReturnType)
}
