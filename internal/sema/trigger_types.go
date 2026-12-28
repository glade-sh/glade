package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// Keep the nested class as the lexical owner. The enclosing symbol supplies
// the static methods and outer variables of this trigger alone.
func triggerMemberBodies(local []typesys.TypeSymbol, source string) []semaTriggerUnit {
	var units []semaTriggerUnit
	index := typesys.Index{Types: local}
	for i, typ := range local {
		for j, member := range typ.Members {
			add := func(accessor int, r *diagnostic.Range) {
				body, offset, ok := semaBodyFromRange(source, r)
				if !ok {
					return
				}
				item := semaMethodBodyWorkItem{typeIndex: i, memberIndex: j, accessorIndex: accessor}
				owner, sym, ok := resolveSemaMethodBodyWorkItem(index, item)
				if !ok {
					return
				}
				sym.BodyRange = r
				units = append(units, semaTriggerUnit{typ: owner, member: sym, body: body, bodyOffset: offset})
			}
			if member.Kind == apexast.DeclarationProperty {
				for k, accessor := range member.Accessors {
					add(k, accessor.BodyRange)
				}
			} else {
				add(semaMethodBodyNoAccessor, member.BodyRange)
			}
		}
	}
	return units
}

// NATIVE types_in_trigger/org.tsv tooling
// NATIVE TmcClass*, TmcInner*, TmcProp* trigger-methods/compile.tsv deploy
func triggerDeclarationDiagnostics(trigger typesys.TriggerSymbol, local []typesys.TypeSymbol, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	report := func(r diagnostic.Range, name, message string) {
		if message == "" {
			return
		}
		message = strings.ReplaceAll(message, local[0].Name, trigger.Name)
		start := anonymousWordOffset(source, r.Start.Offset, name)
		if start < 0 {
			start = r.Start.Offset
		}
		out = append(out, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA032", Message: message, NativeMessage: message, File: trigger.File, Range: semaRange(source, start, start+len(name)), HasNativeTokenRange: true})
	}
	seen := map[string]bool{}
	for _, typ := range local {
		if typ.NestingDepth > 0 {
			key := normalizeName(typ.Name)
			var problem string
			switch {
			case typ.NestingDepth > 1:
				report(typ.Range, string(typ.Kind), "Inner types are not allowed to have inner types")
				continue
			case seen[key]:
				problem = "Type name already in use: " + typ.Name
			case typ.Kind == apexast.DeclarationEnum:
				switch {
				case hasModifier(typ.Modifiers, "static"):
					problem = "Duplicate modifier: static"
				case hasAnnotation(typ.Annotations, "IsTest"):
					problem = "IsTest is not allowed on fields"
				}
			case typ.Kind == apexast.DeclarationInterface && hasModifier(typ.Modifiers, "static"):
				problem = "static is not allowed on interfaces"
			case typ.Kind == apexast.DeclarationClass:
				switch {
				case hasAnnotation(typ.Annotations, "AuraEnabled"):
					problem = "AuraEnabled is not allowed on classes"
				case hasModifier(typ.Modifiers, "static"):
					problem = "static is not allowed on classes"
				case hasModifier(typ.Modifiers, "protected"):
					problem = "protected is not allowed on classes"
				case hasModifier(typ.Modifiers, "final"):
					problem = "classes are by default final"
				case hasAnnotation(typ.Annotations, "IsTest"):
					problem = "IsTest can only be used on a top level type"
				case strings.EqualFold(typ.SuperClass, "Exception") && !strings.HasSuffix(key, "exception"):
					problem = "Classes extending Exception must have a name ending in Exception: " + typ.Name
				}
			}
			seen[key] = true
			report(typ.Range, typ.LocalName, problem)
			if d, ok := semaInnerDatabaseBatchableDiagnostic(model, typ); ok {
				report(typ.Range, typ.LocalName, d.Message)
			}
			if typ.Kind == apexast.DeclarationClass && !hasModifier(typ.Modifiers, "abstract") {
				for _, requirement := range requiredMethodSignatures(model, typ) {
					if requirement.sourceKind != "interface" || hasConcreteMethodSignature(model, typ.Name, requirement.member, true) {
						continue
					}
					message := nativeLifecycleMissingMethodMessage(model, typ, requirement)
					qualified := typ
					qualified.LocalName = typ.Name
					if async := semaAsyncRequirementMessage(qualified, requirement); async != "" && !hasConcreteMethodSignature(model, typ.Name, requirement.member, false) && !semaProjectTypeShadowsPlatform(model, requirement.owner) {
						message = async
					}
					report(typ.Range, typ.LocalName, message)
				}
			}
		}
		for _, member := range typ.Members {
			if typ.NestingDepth == 0 && member.Kind == apexast.DeclarationProperty {
				switch {
				case hasModifier(member.Modifiers, "protected"):
					report(member.Range, member.Name, "protected is not allowed in triggers")
				case hasAnnotation(member.Annotations, "IsTest"):
					report(member.Range, member.Name, "IsTest is not allowed on properties")
				case hasAnnotation(member.Annotations, "AuraEnabled") && !hasModifier(member.Modifiers, "public") && !hasModifier(member.Modifiers, "global"):
					report(member.Range, member.Name, "AuraEnabled properties require at least one of the following global, public")
				}
			}
			if typ.NestingDepth == 0 || typ.Kind != apexast.DeclarationClass {
				continue
			}
			switch member.Kind {
			case apexast.DeclarationMethod:
				if hasModifier(member.Modifiers, "static") {
					report(member.Range, member.Name, "static can only be used on methods of a top level type")
				} else if hasModifier(member.Modifiers, "abstract") && !hasAnyAccessModifier(member.Modifiers) && apexversion.AtLeast(trigger.EffectiveAPIVersion, 67) {
					report(member.Range, member.Name, "abstract methods require at least one of the following global, public, protected")
				}
			case apexast.DeclarationField, apexast.DeclarationProperty:
				if hasModifier(member.Modifiers, "static") {
					report(member.Range, member.Name, "static can only be used on fields of a top level type")
				}
			}
		}
	}
	return out
}

// A setter alone provides no read access. Parameters and block variables
// with the same spelling still name their own storage.
// NATIVE TmcPropSetOnly, TmcPropDupMethodVar trigger-methods/compile.tsv deploy
func triggerPropertyRead(typ typesys.TypeSymbol, member typesys.MemberSymbol, path string, scope irSemaScope, model *semaTypeMemberView, at int, source string) (diagnostic.Diagnostic, bool) {
	name, _, _ := strings.Cut(path, ".")
	key := normalizeName(name)
	owner, _, _ := strings.Cut(typ.Name, ".")
	var field typesys.MemberSymbol
	if semaTriggerStatements(member) {
		for _, frame := range scope.frames[1:] {
			if _, local := frame[key]; local {
				return diagnostic.Diagnostic{}, false
			}
		}
		for _, decl := range typ.Members {
			if decl.Kind == apexast.DeclarationProperty && strings.EqualFold(name, decl.Name) && decl.Range.Start.Offset < at {
				field = decl
				break
			}
		}
	} else {
		if scope.hasNonFieldBinding(name) || strings.EqualFold(member.Name, name+".set") {
			return diagnostic.Diagnostic{}, false
		}
		if owner != typ.Name {
			if _, local := semaResolveFieldFor(model, typ.Name, name, semaBareName); local {
				return diagnostic.Diagnostic{}, false
			}
		}
		if outer, ok := model.lookupName(owner); ok {
			field = outer.fields[key]
		}
	}
	if field.Kind != apexast.DeclarationProperty || typeContractPropertyHasAccessor(field, "get") {
		return diagnostic.Diagnostic{}, false
	}
	message := "Variable is not visible: " + owner + "." + field.Name
	return typeContractNativeDiagnostic(typ, message, at, at+len(name), source), true
}
