package sema

import (
	"maps"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// semaGuessedFieldTypeModifier marks an SObject field whose type or target
// Glade read off the project's own use of it (schema.Field.TypeGuessed).
const semaGuessedFieldTypeModifier = "__glade_guessed_field_type"

// semaGuessedFieldType reports a field whose type is only a guess. The guess
// AsyncApexJob.ApexClass = String, made from "job.ApexClass.Name" in another
// class, must not prove that ApexClass has no Name. A type that the standard
// catalog also gives the field is not a guess.
func semaGuessedFieldType(owner, field string, member typesys.MemberSymbol) bool {
	if !hasModifier(member.Modifiers, semaGuessedFieldTypeModifier) {
		return false
	}
	known, ok := semaStandardSObjectFieldMember(owner, field)
	return !ok || !strings.EqualFold(known.member.Type, member.Type)
}

// semaGuessedFieldPath reports a guess at any step of a field path.
func semaGuessedFieldPath(model *semaTypeMemberView, receiverType, path string) bool {
	current := receiverType
	for _, part := range strings.Split(path, ".") {
		part = strings.TrimSpace(part)
		target, ok := semaResolveFieldFor(model, current, part, semaBehindValue)
		if !ok {
			return false
		}
		if semaGuessedFieldType(target.owner, part, target.member) {
			return true
		}
		current = resolveNestedTypeReference(model, target.owner, target.member.Type)
	}
	return false
}

// semaReadsGuessedFieldType reports an expression whose type inferIRExprType
// takes from a guessed field. It follows the same forms as that function; a
// declared variable, a cast and a method result have a type of their own.
func (a *Analyzer) semaReadsGuessedFieldType(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	switch expr.Kind {
	case ir.ExprVariable:
		if _, ok := scope.lookup(expr.Name); ok {
			return false
		}
		root, path, ok := strings.Cut(expr.Name, ".")
		if !ok {
			return false
		}
		receiverType := semaIRReceiverType(root, scope, model, currentType)
		return receiverType != "" && semaGuessedFieldPath(model, receiverType, path)
	case ir.ExprCall:
		switch {
		case strings.EqualFold(expr.Callee, "__coalesce") && len(expr.Args) == 2:
			return a.semaReadsGuessedFieldType(expr.Args[0], scope, model, currentType) ||
				a.semaReadsGuessedFieldType(expr.Args[1], scope, model, currentType)
		case strings.EqualFold(expr.Callee, "__ternary") && len(expr.Args) == 3:
			return a.semaReadsGuessedFieldType(expr.Args[1], scope, model, currentType) ||
				a.semaReadsGuessedFieldType(expr.Args[2], scope, model, currentType)
		case (strings.HasPrefix(expr.Callee, "__field:") || strings.HasPrefix(expr.Callee, "__safe_field:")) && expr.Left != nil:
			if a.semaReadsGuessedFieldType(*expr.Left, scope, model, currentType) {
				return true
			}
			receiverType := resolveNestedTypeReference(model, currentType, a.inferIRExprType(*expr.Left, scope, model, currentType))
			if semaReadsQueryRow(*expr.Left) {
				receiverType = semaSOQLRowType(receiverType)
			}
			field := strings.TrimPrefix(strings.TrimPrefix(expr.Callee, "__safe_field:"), "__field:")
			return receiverType != "" && semaGuessedFieldPath(model, receiverType, field)
		}
	}
	return false
}

// certainFieldType gives the schema type of a field for the checks of a query.
// The catalog's type replaces a guess, and a field that the catalog lacks has
// no certain type: Widget__c.Start__c may be a Datetime.
func (c querySemanticsChecker) certainFieldType(objectName string, field schema.Field) string {
	if !field.TypeGuessed {
		return field.Type
	}
	object, ok := c.object(objectName)
	if !ok {
		return ""
	}
	definition, ok := storage.StandardObjectDefinition(object.Name)
	if !ok {
		return ""
	}
	name, ok := storage.ResolveFieldName(definition, "", field.Name)
	if !ok {
		return ""
	}
	for _, known := range semaSchemaFieldsFromStandardDefinition(storage.ObjectDefinition{Fields: map[string]storage.Field{name: definition.Fields[name]}}) {
		return known.Type
	}
	return ""
}

// semaMayReadSObject reports an expression whose value may be an SObject while
// inferIRExprType gives a class of the project with the SObject's name. A name
// that the code writes (a declared variable, a new object, a cast) means the
// class. An SObject's field, a query row, Trigger.new and its like and the
// result of a method keep the SObject's bare name, which can find a class
// anywhere in the project. That class proves nothing about the value: with a
// class Account { private String Owner; }, the Owner of contacts[0].Account is
// still a User. A field of a project class is written in that class: read from
// a class with an inner class of the same bare name, it finds that one instead,
// be it an SObject or a top-level class. The checks for missing and hidden
// members of project classes ask here and report nothing when it is true. The
// names of platform types are left out: hiddenMemberType keeps those apart from
// a hidden nested type.
//
// NATIVE SnPath SnCall SnChild SnRow SnMiss SrPath SrWrite SrDeep SrChild SrCall SrRow SrTypes SrArg SpRead SpRow SpWrite SfWrite internal/apextest/testdata/conformance/class_named_like_sobject/deploy.tsv deploy 50.0, 62.0, 68.0
func (a *Analyzer) semaMayReadSObject(expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	names := semaAmbiguousTypeNames(model)
	return len(names) != 0 && a.semaMayReadSObjectOf(names, expr, scope, model, currentType)
}

func (a *Analyzer) semaMayReadSObjectOf(names map[string]bool, expr ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	reads := func(part ir.Expr) bool {
		return a.semaMayReadSObjectOf(names, part, scope, model, currentType)
	}
	inferred := func(part ir.Expr) string {
		return resolveNestedTypeReference(model, currentType, a.inferIRExprType(part, scope, model, currentType))
	}
	switch expr.Kind {
	case ir.ExprSOQL:
		return semaTypeUsesSObjectName(names, semaSOQLLiteralType(expr.Value))
	case ir.ExprVariable:
		root, path, dotted := strings.Cut(expr.Name, ".")
		binding, declared := scope.binding(root)
		if declared && binding.origin == irSemaOriginField {
			for _, owner := range append([]string{currentType}, semaEnclosingTypeNames(currentType)...) {
				if semaPathMayReadSObject(names, model, owner, expr.Name, currentType) {
					return true
				}
			}
		}
		if _, ok := scope.lookup(expr.Name); ok {
			return false
		}
		receiverType := semaIRReceiverType(root, scope, model, currentType)
		if !declared && !strings.EqualFold(root, "this") && !strings.EqualFold(root, "super") && names[normalizeName(root)] {
			// Account.SObjectType is not a variable of the class Account.
			first, _, _ := strings.Cut(path, ".")
			if _, ok := semaResolveFieldPath(model, receiverType, strings.TrimSpace(first)); !dotted || !ok {
				return true
			}
		}
		return dotted && semaPathMayReadSObject(names, model, receiverType, path, currentType)
	case ir.ExprCall:
		for _, prefix := range []string{"new:", "newlit:", "__cast:"} {
			if strings.HasPrefix(expr.Callee, prefix) {
				return false
			}
		}
		switch {
		case strings.EqualFold(expr.Callee, "__coalesce") && len(expr.Args) == 2:
			return reads(expr.Args[0]) || reads(expr.Args[1])
		case strings.EqualFold(expr.Callee, "__ternary") && len(expr.Args) == 3:
			return reads(expr.Args[1]) || reads(expr.Args[2])
		case expr.Left != nil && reads(*expr.Left):
			return true
		case expr.Left != nil && expr.Operator == "[]":
			return false
		}
		for _, prefix := range []string{"__field:", "__safe_field:", "__assignField:"} {
			if field, ok := strings.CutPrefix(expr.Callee, prefix); ok && expr.Left != nil {
				return semaPathMayReadSObject(names, model, inferred(*expr.Left), field, currentType)
			}
		}
		if receiver, _, ok := splitSemaMethodPath(expr.Callee); ok && expr.Left == nil && reads(ir.Expr{Kind: ir.ExprVariable, Name: receiver}) {
			return true
		}
		result := a.inferIRExprType(expr, scope, model, currentType)
		return semaTypeUsesSObjectName(names, result) || semaTypeReadElsewhere(names, model, result, currentType)
	}
	return false
}

// semaPathReadsDeclaredClasses reports a variable path that semaMayReadSObject
// distrusts only because the bare name of a class on it means another class in
// currentType. A check that follows each field in its own class is right about
// such a path.
func (a *Analyzer) semaPathReadsDeclaredClasses(name string, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	shared := maps.Clone(semaAmbiguousTypeNames(model))
	maps.DeleteFunc(shared, func(_ string, sobject bool) bool { return !sobject })
	return !a.semaMayReadSObjectOf(shared, ir.Expr{Kind: ir.ExprVariable, Name: name}, scope, model, currentType)
}

// semaCallMayReadSObject is semaMayReadSObject for the receiver of a call.
func (a *Analyzer) semaCallMayReadSObject(call ir.Expr, scope irSemaScope, model *semaTypeMemberView, currentType string) bool {
	if call.Left != nil {
		return a.semaMayReadSObject(*call.Left, scope, model, currentType)
	}
	receiver, _, ok := splitSemaMethodPath(call.Callee)
	return ok && a.semaMayReadSObject(ir.Expr{Kind: ir.ExprVariable, Name: receiver}, scope, model, currentType)
}

// semaPathMayReadSObject reports a field path that takes one of the names from
// a field of an SObject or of a platform type such as Trigger, or from a field
// of a class that means another type by it than currentType does.
func semaPathMayReadSObject(names map[string]bool, model *semaTypeMemberView, receiverType, path, currentType string) bool {
	for _, part := range strings.Split(path, ".") {
		if receiverType == "" {
			return false
		}
		target, ok := semaResolveFieldPath(model, receiverType, strings.TrimSpace(part))
		if !ok {
			return false
		}
		owner, _, known := semaLookupTypeMembers(model, receiverType)
		if known && (owner.sobject || owner.platform) && semaTypeUsesSObjectName(names, target.member.Type) {
			return true
		}
		receiverType = resolveNestedTypeReference(model, target.owner, target.member.Type)
		if semaTypeReadElsewhere(names, model, receiverType, currentType) {
			return true
		}
	}
	return false
}

// semaTypeReadElsewhere reports a type whose bare name finds another type when
// it is read in currentType.
func semaTypeReadElsewhere(names map[string]bool, model *semaTypeMemberView, typeName, currentType string) bool {
	for _, name := range semaTypeNames(typeName) {
		if _, ambiguous := names[normalizeName(name)]; ambiguous && !strings.EqualFold(resolveNestedTypeReference(model, currentType, name), name) {
			return true
		}
	}
	return false
}

// semaTypeUsesSObjectName reports a type such as Map<Id, Account> with a name
// that a class shares with an SObject.
func semaTypeUsesSObjectName(names map[string]bool, typeName string) bool {
	return slices.ContainsFunc(semaTypeNames(typeName), func(name string) bool { return names[semaShortTypeKey(name)] })
}

func semaTypeNames(typeName string) []string {
	return strings.FieldsFunc(typeName, func(r rune) bool { return strings.ContainsRune("<>[], ", r) })
}

// semaAmbiguousTypeNames gives the short names of the project's classes,
// interfaces and enums that mean more than one type: true for a name that a
// top-level or inner one shares with an SObject, false for a name that an inner
// one shares with a top-level one.
func semaAmbiguousTypeNames(model *semaTypeMemberView) map[string]bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return nil
	}
	names := model.state.base.ambiguousTypeNames()
	if !model.anonymous {
		return names
	}
	// The classes of an anonymous block are in its own view only.
	local := maps.Clone(names)
	for key, members := range model.current {
		if short := semaShortTypeKeyFromNormalizedKey(key); !members.sobject && !members.platform && model.state.base.namesSObject(short) {
			if local == nil {
				local = make(map[string]bool)
			}
			local[short] = true
		}
	}
	return local
}

func (m *semaTypeMemberModel) ambiguousTypeNames() map[string]bool {
	m.ambiguousNamesOnce.Do(func() {
		names := make(map[string]bool)
		for key, members := range m.members {
			if members.sobject || members.platform {
				continue
			}
			short := semaShortTypeKeyFromNormalizedKey(key)
			if m.namesSObject(short) {
				names[short] = true
			} else if top, ok := m.members[short]; ok && short != key && members.nestingDepth > 0 && !top.sobject && !top.platform && top.nestingDepth == 0 {
				names[short] = false
			}
		}
		m.ambiguousNames = names
	})
	return m.ambiguousNames
}

// namesSObject reports the name of a standard object or an object of the project.
func (m *semaTypeMemberModel) namesSObject(short string) bool {
	if _, standard := semaStandardSObjectNameForKey(short); standard {
		return true
	}
	return m.members[short].sobject || m.members["schema."+short].sobject
}
