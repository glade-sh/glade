package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// queryBindTypeDiagnostics compares the type of each bind with the place it is
// used in. The query compiler checks LIMIT and OFFSET first and then the
// filters in source order, and stops at the first problem.
//
// NATIVE soql_bind_types internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (c querySemanticsChecker) queryBindTypeDiagnostics(ctx queryTextContext, bindings map[string]string) []diagnostic.Diagnostic {
	if !strings.Contains(ctx.queryText, ":") {
		return nil
	}
	binds, err := soql.InlineBindExpressions(ctx.queryText)
	if err != nil || len(binds) == 0 {
		return nil
	}
	columns, err := soql.InlineBindColumns(ctx.queryText)
	if err != nil {
		return nil
	}
	binds = slices.DeleteFunc(binds, func(bind soql.BindExpression) bool { return c.hiddenBind(ctx, bind) })
	report := func(bind soql.BindExpression, message string) []diagnostic.Diagnostic {
		item := ctx.diagnostic("GLADESEMA_QUERY_BIND", message, ":"+bind.Text, bind.Offset)
		return []diagnostic.Diagnostic{c.deployedQueryMessage(ctx, item)}
	}
	for _, bind := range binds {
		clause := queryBindWord(ctx.queryText[:bind.Offset])
		if _, filter := columns[bind.Offset]; filter || clause != "LIMIT" && clause != "OFFSET" {
			continue
		}
		if typeName, _ := c.queryBindType(bind.Text, bindings); typeName != "" && !strings.EqualFold(typeName, "Integer") {
			return report(bind, clause[:1]+strings.ToLower(clause[1:])+" expression must be of type Integer")
		}
	}
	for _, bind := range binds {
		column, filter := columns[bind.Offset]
		if !filter {
			continue
		}
		typeName, declared := c.queryBindType(bind.Text, bindings)
		if typeName == "" {
			continue
		}
		element, collection := queryBindCollectionElementType(typeName)
		_, _, columnType := c.queryColumnType(column.Object, column.Field)
		value := c.queryBindValue(typeName, ctx.file)
		if collection {
			value = c.queryBindValue(element, ctx.file)
		} else if queryBindWord(ctx.queryText[:bind.Offset]) == "IN" {
			// Without parentheses IN takes one collection.
			if value.scalar && (declared || value.shown != "APEX_OBJECT") {
				return report(bind, "IN operator must be used with an iterable expression")
			}
		}
		shown := queryBindColumnType(columnType)
		if shown == "" {
			continue
		}
		accepted := queryFieldAcceptsBindType(columnType, value.shown)
		switch {
		case value.shown == "APEX_OBJECT" && !declared:
			// The type of an expression is a guess here.
			accepted = true
		case value.element != "":
			// A class that iterates over the exact type of the column stands
			// for its elements. Only Ids and Strings were captured.
			known := func(typeName string) bool {
				return slices.Contains([]string{"id", "string"}, strings.ToLower(typeName))
			}
			accepted = strings.EqualFold(value.element, shown) || !known(value.element) || !known(shown)
		case value.scalar:
			accepted = queryBindAccepted(shown, value, collection)
		}
		if !accepted {
			return report(bind, "Invalid bind expression type of "+value.shown+" for column of type "+shown)
		}
	}
	return nil
}

// queryBindWord returns the upper-case word before a bind, or "" when other
// text such as an opening parenthesis comes first.
func queryBindWord(before string) string {
	before = strings.TrimRight(before, " \t\r\n\f")
	start := len(before)
	for start > 0 && isApexIdentifierChar(before[start-1]) {
		start--
	}
	return strings.ToUpper(before[start:])
}

// queryBindType returns the type of a bind, and whether a declaration gives it.
func (c querySemanticsChecker) queryBindType(text string, bindings map[string]string) (string, bool) {
	typeName, declared := bindings[strings.ToLower(text)]
	if !declared && !semaBindName(text) {
		expr, err := vm.CompileSOQLBindExpression(text)
		if err != nil {
			return "", false
		}
		typeName = c.soqlBindExpressionType(expr, bindings)
	}
	if typeName = strings.TrimSpace(typeName); strings.EqualFold(typeName, "null") {
		typeName = ""
	}
	return typeName, declared
}

// queryBindValue describes the type of one bound value. scalar is false when
// the type is not known, or may be an Iterable. element is what a class
// iterates over, or "?" when that is not known.
type queryBindValue struct {
	shown, element  string
	scalar, sobject bool
}

func (c querySemanticsChecker) queryBindValue(typeName, file string) queryBindValue {
	name := missingTypeDisplay(typeName)
	if symbol, ok := c.projectBindType(name, file); ok {
		value := queryBindValue{shown: symbol.Name, scalar: symbol.SuperClass == "" && len(symbol.Interfaces) == 0}
		if !value.scalar {
			value.element = "?"
		}
		for _, implemented := range symbol.Interfaces {
			if base, elements := semaGenericBaseAndArgs(implemented); (strings.EqualFold(base, "Iterable") || strings.EqualFold(base, "System.Iterable")) && len(elements) == 1 {
				value.element = missingTypeDisplay(elements[0])
			}
		}
		return value
	}
	switch strings.ToLower(name) {
	case "object":
		return queryBindValue{shown: "APEX_OBJECT", scalar: true}
	case "double", "decimal":
		return queryBindValue{shown: "Decimal", scalar: true}
	case "sobject":
		return queryBindValue{shown: "SObject", scalar: true, sobject: true}
	}
	for _, primitive := range []string{"Blob", "Boolean", "Date", "Datetime", "Id", "Integer", "Long", "String", "Time"} {
		if strings.EqualFold(primitive, name) {
			return queryBindValue{shown: primitive, scalar: true}
		}
	}
	if lower := strings.ToLower(name); strings.HasPrefix(lower, "map<") || strings.HasPrefix(lower, "list<") {
		return queryBindValue{shown: name, scalar: true}
	}
	if object, ok := c.object(name); ok && !strings.EqualFold(name, "Name") {
		return queryBindValue{shown: object.Name, scalar: true, sobject: true}
	}
	return queryBindValue{shown: name}
}

// projectBindType finds the class a declared type names: a class nested in the
// same file first, then a class by its full name.
func (c querySemanticsChecker) projectBindType(name, file string) (typesys.TypeSymbol, bool) {
	var full *typesys.TypeSymbol
	for i := range c.bindingTypes {
		symbol := &c.bindingTypes[i]
		switch symbol.Kind {
		case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
		default:
			continue
		}
		if !symbol.HasSourceSnapshot() || symbol.Dependency {
			continue
		}
		if symbol.NestingDepth > 0 && file != "" && symbol.File == file &&
			strings.EqualFold(symbol.Name[strings.LastIndexByte(symbol.Name, '.')+1:], name) {
			return *symbol, true
		}
		if full == nil && strings.EqualFold(symbol.Name, name) {
			full = symbol
		}
	}
	if full == nil {
		return typesys.TypeSymbol{}, false
	}
	return *full, true
}

// queryBindColumnType returns the Apex type native shows for a column, or ""
// for a column type without captured rows.
func queryBindColumnType(columnType string) string {
	switch columnType {
	case "id", "reference", "lookup", "masterdetail", "hierarchy":
		return "Id"
	case "integer", "int":
		return "Integer"
	case "number", "currency", "percent", "double", "decimal":
		return "Decimal"
	case "text", "string", "textarea", "longtextarea", "richtextarea", "email", "phone", "url", "picklist", "multipicklist", "encryptedtext":
		return "String"
	case "checkbox", "boolean":
		return "Boolean"
	case "date":
		return "Date"
	case "datetime":
		return "Datetime"
	}
	return ""
}

func queryBindAccepted(column string, value queryBindValue, element bool) bool {
	switch column {
	case "Id":
		// A list of records counts as a list of their Ids. One record does not.
		return value.shown == "Id" || value.shown == "String" || element && value.sobject
	case "String":
		return value.shown == "String" || value.shown == "Id"
	case "Decimal":
		return slices.Contains([]string{"Integer", "Long", "Decimal"}, value.shown)
	case "Datetime":
		return value.shown == "Datetime" || value.shown == "Date"
	}
	return value.shown == column
}

// soqlBindStaticType returns the type of a static field, or of the only static
// method with this number of arguments, of a project class.
func (c querySemanticsChecker) soqlBindStaticType(owner, name string, method bool, args int) string {
	symbol, ok := c.projectBindType(owner, "")
	if !ok {
		return ""
	}
	found := ""
	for _, member := range symbol.Members {
		isMethod := member.Kind == apexast.DeclarationMethod
		if isMethod != method || !strings.EqualFold(member.Name, name) || !hasModifier(member.Modifiers, "static") ||
			method && len(member.Parameters) != args {
			continue
		}
		if found != "" {
			return ""
		}
		found = member.Type
	}
	return c.bindTypeInside(symbol.Name, found)
}

// bindTypeInside gives a type that a class writes by the bare name of a nested
// type, its own or that of a class around it, the full name of that type. It
// returns "" for a type that is not known, such as one a superclass nests.
func (c querySemanticsChecker) bindTypeInside(owner, typeName string) string {
	if base, elements := semaGenericBaseAndArgs(typeName); len(elements) != 0 {
		shown := make([]string, len(elements))
		for i, element := range elements {
			if shown[i] = c.bindTypeInside(owner, element); shown[i] == "" {
				return ""
			}
		}
		return base + "<" + strings.Join(shown, ",") + ">"
	}
	name, array := strings.CutSuffix(strings.TrimSpace(typeName), "[]")
	suffix := ""
	if array {
		suffix = "[]"
	}
	for ; owner != ""; owner = owner[:max(strings.LastIndexByte(owner, '.'), 0)] {
		symbol, known := c.projectBindType(owner, "")
		if _, nested := c.projectBindType(owner+"."+name, ""); nested {
			return owner + "." + name + suffix
		}
		for depth := 0; known && symbol.SuperClass != ""; depth++ {
			super := symbol.SuperClass
			if symbol, known = c.projectBindType(super, ""); !known || depth == 16 {
				// The superclass is not known here, and so are its nested types.
				if !c.queryBindValue(name, "").scalar {
					return ""
				}
				break
			}
			if _, nested := c.projectBindType(symbol.Name+"."+name, ""); nested {
				return ""
			}
		}
	}
	if _, class := c.projectBindType(name, ""); !class && !c.queryBindValue(name, "").scalar {
		return ""
	}
	return name + suffix
}
