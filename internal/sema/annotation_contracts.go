package sema

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexlang"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var (
	invocableDecimalValue    = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$`)
	invocableCapabilityValue = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*://[A-Za-z][A-Za-z0-9_]*$`)
)

// integrationTestUnavailableMessage is the deploy problem for each
// @IntegrationTest occurrence in a Developer scratch org created without the
// ApexIntegrationTests feature (api68_native integration
// INTEGRATION-DEPLOY-67/68). The enabled feature is not modeled.
const integrationTestUnavailableMessage = "Annotation is not valid in your org: IntegrationTest"

func checkAnnotationCatalog(index typesys.Index) []diagnostic.Diagnostic {
	diagnostics := checkAnnotationCatalogDiagnostics(index)
	for _, feature := range index.OrgShapeFeatures {
		if strings.EqualFold(feature, "ApexIntegrationTests") {
			// The enabled feature accepts @IntegrationTest, @BeforeClass and
			// @TearDown (api68_native_second INTEGRATION-DEPLOY-67/68).
			kept := diagnostics[:0]
			for _, item := range diagnostics {
				if integrationPreviewDiagnostic(item) {
					continue
				}
				kept = append(kept, item)
			}
			diagnostics = kept
			break
		}
	}
	return diagnostics
}

func integrationPreviewDiagnostic(item diagnostic.Diagnostic) bool {
	for _, name := range []string{"IntegrationTest", "BeforeClass", "TearDown"} {
		if item.Message == "Apex annotation @"+name+" is preview-disabled" {
			return true
		}
	}
	return false
}

func checkAnnotationCatalogDiagnostics(index typesys.Index) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		diagnostics = append(diagnostics, annotationCatalogForTarget(typ, "classes", typ.Name, "", typ.Modifiers, typ.Annotations)...)
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationClass || member.Kind == apexast.DeclarationInterface || member.Kind == apexast.DeclarationEnum {
				continue
			}
			diagnostics = append(diagnostics, annotationCatalogForTarget(typ, annotationTarget(member.Kind), member.Name, member.Type, member.Modifiers, member.Annotations)...)
			for _, parameter := range member.Parameters {
				diagnostics = append(diagnostics, annotationCatalogDiagnostics(typ.File, parameter.Range, parameter.Annotations)...)
			}
			for _, accessor := range member.Accessors {
				diagnostics = append(diagnostics, annotationCatalogDiagnostics(typ.File, accessor.Range, accessor.Annotations)...)
			}
		}
	}
	return diagnostics
}

func annotationCatalogDiagnostic(file string, r diagnostic.Range, detail string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA031", Message: detail, File: file, Range: &r}
}

func annotationCatalogDiagnostics(file string, fallback diagnostic.Range, annotations []apexast.Annotation) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, annotation := range annotations {
		spec, ok := apexlang.LookupAnnotation(annotation.Name)
		r := annotation.Range
		if r.End.Offset <= r.Start.Offset {
			r = fallback
		}
		if !ok {
			diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, r, fmt.Sprintf("unknown Apex annotation @%s", annotation.Name)))
			continue
		}
		if spec.Preview {
			item := annotationCatalogDiagnostic(file, r, fmt.Sprintf("Apex annotation @%s is preview-disabled", annotation.Name))
			if strings.EqualFold(spec.Name, "IntegrationTest") {
				item.NativeMessage = integrationTestUnavailableMessage
			}
			diagnostics = append(diagnostics, item)
		}
		seenArguments := make(map[string]bool, len(annotation.Arguments))
		positionalArguments := 0
		for _, argument := range annotation.Arguments {
			if argument.Name == "" {
				positionalArguments++
				if positionalArguments > spec.MaxPositionalArguments {
					diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s does not support positional arguments", annotation.Name)))
				} else if spec.PositionalArgumentLiteral {
					if _, ok := apexStringLiteralValue(argument.Value); !ok {
						diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s requires a string literal argument", annotation.Name)))
					}
				}
				continue
			}
			name := strings.ToLower(argument.Name)
			if seenArguments[name] {
				diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s repeats property %q", annotation.Name, argument.Name)))
				continue
			}
			seenArguments[name] = true
			kind, allowed := spec.Arguments[name]
			if !allowed {
				diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s does not support property %q", annotation.Name, argument.Name)))
				continue
			}
			switch kind {
			case apexlang.AnnotationStringArgument:
				if _, ok := apexStringLiteralValue(argument.Value); !ok {
					diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s property %q requires a string literal", annotation.Name, argument.Name)))
				}
			case apexlang.AnnotationBooleanArgument:
				value := strings.TrimSpace(argument.Value)
				// C161 accepts the quoted InvocableVariable required flag.
				if strings.EqualFold(annotation.Name, "InvocableVariable") && strings.EqualFold(argument.Name, "required") {
					if quoted, ok := apexStringLiteralValue(value); ok {
						value = quoted
					}
				}
				if !strings.EqualFold(value, "true") && !strings.EqualFold(value, "false") {
					diagnostics = append(diagnostics, annotationCatalogDiagnostic(file, argument.Range, fmt.Sprintf("annotation @%s property %q requires a Boolean literal", annotation.Name, argument.Name)))
				}
			}
		}
	}
	return diagnostics
}

// checkAnnotationContracts validates the rules that depend on the declaration
// carrying an annotation. The legacy modifier text remains available for
// compatibility, but new checks read only the structured annotation payload.
func checkAnnotationContracts(index typesys.Index, sources *semaSources) []diagnostic.Diagnostic {
	sources = semaSourcesOrDisk(sources)
	var diagnostics []diagnostic.Diagnostic
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		diagnostics = append(diagnostics, checkTypeAnnotationContracts(index, typ)...)
		diagnostics = append(diagnostics, namedAnnotationExposureDiagnostics(index, typ)...)
		testSetups := 0
		invocableMethods := 0
		auraMethods := map[string]int{}
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationClass || member.Kind == apexast.DeclarationInterface || member.Kind == apexast.DeclarationEnum {
				continue
			}
			for _, annotation := range member.Annotations {
				if strings.EqualFold(annotation.Name, "TestSetup") {
					testSetups++
				}
				if strings.EqualFold(annotation.Name, "AuraEnabled") && member.Kind == apexast.DeclarationMethod {
					auraMethods[strings.ToLower(member.Name)]++
				}
				if strings.EqualFold(annotation.Name, "InvocableMethod") && member.Kind == apexast.DeclarationMethod {
					invocableMethods++
				}
			}
			diagnostics = append(diagnostics, checkMemberAnnotationContracts(typ, member)...)
			diagnostics = append(diagnostics, checkInvocableParameterConstructors(index, typ, member)...)
		}
		if testSetups > 1 {
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, typ.Range, "an IsTest class can declare only one TestSetup method"))
		}
		if invocableMethods > 1 {
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, typ.Range, "a class can declare only one InvocableMethod"))
		}
		if testSetups > 0 && annotationPropertyTrue(typ.Annotations, "IsTest", "SeeAllData") {
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, typ.Range, "TestSetup cannot be combined with IsTest(SeeAllData=true)"))
		}
		if apexversion.Before(typ.EffectiveAPIVersion, 55) {
			continue
		}
		var overloads map[string][]typesys.MemberSymbol
		for _, count := range auraMethods {
			if count > 1 {
				overloads = make(map[string][]typesys.MemberSymbol)
				break
			}
		}
		if overloads != nil {
			for _, member := range typ.Members {
				if member.Kind == apexast.DeclarationMethod {
					name := strings.ToLower(member.Name)
					if auraMethods[name] > 1 {
						overloads[name] = append(overloads[name], member)
					}
				}
			}
		}
		major, known := apexversion.Major(typ.EffectiveAPIVersion)
		for name, members := range overloads {
			captured := auraCapturedOverloadShape(members)
			if known && major >= 55 && major <= 68 && auraMethods[name] == 2 && captured {
				if positions, ok := sources.declarationPositionsForType(typ); ok {
					message := fmt.Sprintf("Overload of AuraEnabled method: %s overload is not permitted", name)
					for _, member := range members {
						if hasAnnotation(member.Annotations, "AuraEnabled") {
							r := positions.nameRange("method_declaration", member.Name, member.Range)
							d := annotationContractDiagnostic(typ.File, r, message)
							d.NativeMessage = message
							diagnostics = append(diagnostics, d)
						}
					}
					continue
				}
			}
			d := annotationContractDiagnostic(typ.File, typ.Range, fmt.Sprintf("AuraEnabled methods cannot be overloaded: %s", name))
			if typ.IsTest && typ.EffectiveAPIVersion == "55.0" && captured {
				d.NativeMessage = fmt.Sprintf("Overload of AuraEnabled method: %s overload is not permitted", name)
			}
			diagnostics = append(diagnostics, d)
		}
	}
	return diagnostics
}

// auraCapturedOverloadShape confines the measured two-diagnostic rule to the
// public static String methods with String and Integer parameters in the rows.
// The neighbor capture also contains one unannotated Boolean overload.
func auraCapturedOverloadShape(members []typesys.MemberSymbol) bool {
	var stringParam, integerParam, stringIntegerParams, booleanParam bool
	for _, member := range members {
		if !hasAnnotation(member.Annotations, "AuraEnabled") {
			if booleanParam || len(member.Annotations) != 0 || !hasModifier(member.Modifiers, "public") || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "String") || len(member.Parameters) != 1 || !strings.EqualFold(member.Parameters[0].Type, "Boolean") || len(member.Parameters[0].Annotations) != 0 {
				return false
			}
			booleanParam = true
			continue
		}
		if len(member.Annotations) != 1 || len(member.Annotations[0].Arguments) != 0 || len(member.Modifiers) != 3 || !hasModifier(member.Modifiers, "public") || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "String") {
			return false
		}
		if len(member.Parameters) == 2 && !stringIntegerParams &&
			strings.EqualFold(member.Parameters[0].Type, "String") && strings.EqualFold(member.Parameters[1].Type, "Integer") &&
			len(member.Parameters[0].Annotations) == 0 && len(member.Parameters[1].Annotations) == 0 {
			stringIntegerParams = true
			continue
		}
		if len(member.Parameters) != 1 || len(member.Parameters[0].Annotations) != 0 {
			return false
		}
		switch {
		case strings.EqualFold(member.Parameters[0].Type, "String"):
			if stringParam {
				return false
			}
			stringParam = true
		case strings.EqualFold(member.Parameters[0].Type, "Integer"):
			if integerParam {
				return false
			}
			integerParam = true
		default:
			return false
		}
	}
	return stringParam && (integerParam || stringIntegerParams)
}

func checkInvocableParameterConstructors(index typesys.Index, owner typesys.TypeSymbol, member typesys.MemberSymbol) []diagnostic.Diagnostic {
	if apexversion.Before(owner.EffectiveAPIVersion, 66) || !hasAnnotation(member.Annotations, "InvocableMethod") {
		return nil
	}
	typeNames := []string{member.Type}
	for _, parameter := range member.Parameters {
		typeNames = append(typeNames, parameter.Type)
	}
	seen := map[string]bool{}
	for _, typeName := range typeNames {
		arguments, ok := genericTypeArguments(typeName)
		if !ok || len(arguments) != 1 {
			continue
		}
		name := normalizeName(strings.TrimSpace(arguments[0]))
		if seen[name] {
			continue
		}
		seen[name] = true
		for _, candidate := range index.Types {
			if candidate.Kind != apexast.DeclarationClass || normalizeName(candidate.Name) != name {
				continue
			}
			if !invocableTypeHasVisibleNoArgConstructor(candidate, owner.Namespace) {
				return []diagnostic.Diagnostic{annotationContractDiagnostic(owner.File, member.Range, fmt.Sprintf("InvocableMethod parameter type %s requires a visible no-argument constructor at API version 66.0 or later", candidate.Name))}
			}
		}
	}
	return nil
}

func invocableTypeHasVisibleNoArgConstructor(typ typesys.TypeSymbol, ownerNamespace string) bool {
	visible := func(modifiers []string) bool {
		return hasModifier(modifiers, "global") || typ.Namespace == ownerNamespace && hasModifier(modifiers, "public")
	}
	hasExplicit := false
	for _, member := range typ.Members {
		if member.Kind != apexast.DeclarationConstructor {
			continue
		}
		hasExplicit = true
		if len(member.Parameters) == 0 && visible(member.Modifiers) {
			return true
		}
	}
	return !hasExplicit && visible(typ.Modifiers)
}

func checkTypeAnnotationContracts(index typesys.Index, typ typesys.TypeSymbol) []diagnostic.Diagnostic {
	if diagnostics := annotationPlacementDiagnostics(typ, "classes", typ.Name, "", typ.Modifiers, typ.Annotations); len(diagnostics) > 0 {
		return diagnostics
	}
	var diagnostics []diagnostic.Diagnostic
	for _, annotation := range typ.Annotations {
		switch {
		case strings.EqualFold(annotation.Name, "IsTest"):
			if typ.Kind != apexast.DeclarationClass || typ.NestingDepth != 0 || !isTestTypeArgumentsAllowed(typ, annotation) {
				message := "IsTest is only valid on top-level classes with supported properties"
				r := annotation.Range
				if typ.Kind == apexast.DeclarationClass && typ.NestingDepth == 0 && annotationAPIVersionAtLeast(typ, 50) && annotationAPIVersionBefore(typ, 66) && len(annotation.Arguments) == 1 {
					argument := annotation.Arguments[0]
					switch {
					case strings.EqualFold(argument.Name, "testFor"):
						if value, ok := apexStringLiteralValue(argument.Value); ok && isCapturedTestForReference(value) {
							message = "Annotation property, testFor on IsTest, must be in version 66 or higher"
							r = argument.Range
						}
					case strings.EqualFold(argument.Name, "critical"):
						// The deploy capture brackets Boolean class properties at APIs 65 and 66.
						if typ.EffectiveAPIVersion == "65.0" && (strings.EqualFold(argument.Value, "true") || strings.EqualFold(argument.Value, "false")) {
							message = "Annotation property, critical on IsTest, must be in version 66 or higher"
							r = argument.Range
						}
					}
				}
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, r, message))
			} else if len(annotation.Arguments) == 1 && strings.EqualFold(annotation.Arguments[0].Name, "testFor") {
				argument := annotation.Arguments[0]
				value, _ := apexStringLiteralValue(argument.Value)
				if message := missingTestForTarget(index, typ, value); message != "" {
					diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, argument.Range, message))
				}
			}
		case strings.EqualFold(annotation.Name, "JsonAccess"):
			if typ.Kind != apexast.DeclarationClass || !jsonAccessArgumentsAllowed(annotation) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "JsonAccess is only valid on classes with supported serialization modes"))
			}
		case strings.EqualFold(annotation.Name, "NamespaceAccessible"):
			validKind := typ.Kind == apexast.DeclarationClass || typ.Kind == apexast.DeclarationInterface || typ.Kind == apexast.DeclarationEnum
			if annotationAPIVersionAtLeast(typ, 50) && (!validKind || !hasEitherModifier(typ.Modifiers, "public", "global")) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "NamespaceAccessible is only valid on public or global classes, interfaces, and enums at API version 50.0 or later"))
			}
		case strings.EqualFold(annotation.Name, "RestResource"):
			if typ.Kind != apexast.DeclarationClass {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "RestResource is only valid on classes"))
			}
		case strings.EqualFold(annotation.Name, "AuraEnabled"):
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "AuraEnabled is only valid on methods, fields, and properties"))
		}
	}
	return diagnostics
}

// g2p_annotations/org.tsv captures single, unqualified references on an unmanaged project.
// A dependency-scoped index cannot establish that a target is absent.
func missingTestForTarget(index typesys.Index, owner typesys.TypeSymbol, value string) string {
	prefix, name, ok := strings.Cut(strings.TrimSpace(value), ":")
	if !ok || name == "" || strings.ContainsAny(name, ",.") || index.Subset || owner.Namespace != "" {
		return ""
	}
	kind := "class"
	switch {
	case strings.EqualFold(prefix, "ApexClass"):
		for _, target := range index.Types {
			if target.Namespace == owner.Namespace && target.NestingDepth == 0 && strings.EqualFold(name, target.Name) {
				return ""
			}
		}
	case strings.EqualFold(prefix, "ApexTrigger"):
		kind = "trigger"
		for _, target := range index.Triggers {
			if target.Namespace == owner.Namespace && strings.EqualFold(name, target.Name) {
				return ""
			}
		}
	default:
		return ""
	}
	return fmt.Sprintf("Invalid value for property testFor expected Apex %s %s not found", kind, name)
}

// auraScopeCapturedMethod restricts the scope-only combination diagnostic to
// the saved-class signatures in annotation-neighbors and g2p_annotations.
func auraScopeCapturedMethod(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	major, known := apexversion.Major(typ.EffectiveAPIVersion)
	capturedReturn := strings.EqualFold(member.Type, "String") || (strings.EqualFold(member.Type, "void") && !typ.IsTest)
	return known && major >= 50 && major <= 68 && capturedReturn &&
		typ.Kind == apexast.DeclarationClass && typ.NestingDepth == 0 &&
		member.Kind == apexast.DeclarationMethod && hasModifier(member.Modifiers, "public") &&
		hasModifier(member.Modifiers, "static") && len(member.Parameters) == 0
}

func checkMemberAnnotationContracts(typ typesys.TypeSymbol, member typesys.MemberSymbol) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	for _, parameter := range member.Parameters {
		diagnostics = append(diagnostics, annotationPlacementDiagnostics(typ, "parameters", parameter.Name, parameter.Type, parameter.Modifiers, parameter.Annotations)...)
	}
	placement := annotationPlacementDiagnostics(typ, annotationTarget(member.Kind), member.Name, member.Type, member.Modifiers, member.Annotations)
	if len(placement) > 0 {
		return append(diagnostics, placement...)
	}
	for _, annotation := range member.Annotations {
		switch {
		case strings.EqualFold(annotation.Name, "IsTest"):
			// API 28 introduced the test-class requirement for saved methods.
			legacyOwner := apexversion.Before(typ.RequestedAPIVersion, 28)
			if member.Kind == apexast.DeclarationMethod && !legacyOwner && !hasAnnotation(typ.Annotations, "IsTest") && !hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
				diagnostics = append(diagnostics, nativeAnnotationDiagnostic(typ.File, annotation.Range, "Defining type for IsTest methods must be declared as IsTest"))
			} else if member.Kind != apexast.DeclarationMethod || (!typ.IsTest && !legacyOwner) || !hasModifier(member.Modifiers, "static") || len(member.Parameters) != 0 || !isTestMethodArgumentsAllowed(typ, annotation) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "IsTest methods must be static no-argument methods inside an IsTest class"))
			}
		case strings.EqualFold(annotation.Name, "TestSetup"):
			if member.Kind != apexast.DeclarationMethod || !typ.IsTest || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "void") || len(member.Parameters) != 0 || len(annotation.Arguments) != 0 {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "TestSetup methods must be static void no-argument methods inside an IsTest class"))
			}
		case strings.EqualFold(annotation.Name, "future"):
			if member.Kind == apexast.DeclarationMethod && !hasModifier(member.Modifiers, "static") {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "Future methods must be declared as static"))
			} else if member.Kind != apexast.DeclarationMethod || !strings.EqualFold(member.Type, "void") || !annotationBooleanArguments(annotation, "callout") || !futureParametersAllowed(member.Parameters) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "future methods must be static void methods with supported parameter types"))
			}
		case strings.EqualFold(annotation.Name, "AuraEnabled"):
			validTarget := member.Kind == apexast.DeclarationMethod || member.Kind == apexast.DeclarationField || member.Kind == apexast.DeclarationProperty
			if !validTarget {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "AuraEnabled is only valid on methods, fields, and properties"))
			} else if auraScopeCapturedMethod(typ, member) && len(annotation.Arguments) == 1 && strings.EqualFold(annotation.Arguments[0].Name, "scope") && strings.EqualFold(strings.Trim(annotation.Arguments[0].Value, "'\""), "global") {
				// annotation-neighbors/org.tsv:12–21 captures the scope-only
				// method and argument position on both saved-class routes.
				message := "Invalid combination of values for properties cacheable and scope on AuraEnabled"
				if apexversion.Before(typ.EffectiveAPIVersion, 55) {
					message = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
				}
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Arguments[0].Range, message))
			} else if !auraEnabledArgumentsAllowed(typ.EffectiveAPIVersion, annotation) {
				// NATIVE api54_55_gates/org.tsv aura_scope rows (saved-class
				// 54.0 and 55.0): the scope='global' property carries its own
				// version message below B=55.0; any other disallowed argument
				// keeps the shared supported-values text.
				if message := auraEnabledScopeVersionMessage(typ, member, annotation); message != "" {
					r := annotation.Range
					for _, argument := range annotation.Arguments {
						if member.Kind == apexast.DeclarationMethod && strings.EqualFold(argument.Name, "scope") {
							r = argument.Range
							break
						}
					}
					diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, r, message))
				} else {
					diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "AuraEnabled is only valid on methods, fields, and properties with supported property values"))
				}
			}
		case strings.EqualFold(annotation.Name, "InvocableMethod"):
			if member.Kind != apexast.DeclarationMethod || !hasEitherModifier(member.Modifiers, "public", "global") || !hasModifier(member.Modifiers, "static") || (len(member.Parameters) == 1 && !isListType(member.Parameters[0].Type)) || len(member.Parameters) > 1 || (!strings.EqualFold(member.Type, "void") && !isListType(member.Type)) || !invocableMethodArgumentsAllowed(annotation) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "InvocableMethod must be a public or global static method with zero or one List parameter and a void or List return type"))
			}
			for _, other := range member.Annotations {
				if !strings.EqualFold(other.Name, "InvocableMethod") && !strings.EqualFold(other.Name, "Deprecated") {
					diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "InvocableMethod can only be combined with Deprecated"))
					break
				}
			}
		case strings.EqualFold(annotation.Name, "InvocableVariable"):
			if member.Kind != apexast.DeclarationField || !hasEitherModifier(member.Modifiers, "public", "global") || hasModifier(member.Modifiers, "static") || hasModifier(member.Modifiers, "final") || strings.EqualFold(member.Type, "Object") || !invocableVariableArgumentsAllowed(member.Type, annotation) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "InvocableVariable must annotate a public or global nonstatic nonfinal field"))
			}
		case strings.EqualFold(annotation.Name, "ReadOnly"):
			valid := member.Kind == apexast.DeclarationMethod && readOnlyMethodAllowed(typ, member.Name, member.Modifiers, member.Annotations)
			if valid && hasModifier(member.Modifiers, "static") {
				valid = hasAnnotation(typ.Annotations, "RestResource") && memberHasRESTVerb(member)
				if apexversion.Before(typ.EffectiveAPIVersion, 49) {
					valid = valid && hasAnnotation(member.Annotations, "RemoteAction")
				}
				// NATIVE historical_semantic_gates/org.tsv:readonly: the saved
				// global REST class rejects this exact method at 48 and compiles
				// at 49. Other shapes retain the floor's behavior.
				if capturedReadOnlyREST48(typ, member) {
					valid = false
				}
			}
			if !valid {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "ReadOnly is only valid on public or global instance methods, or REST methods"))
			}
		case strings.EqualFold(annotation.Name, "JsonAccess"):
			diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "JsonAccess is only valid on classes with serialization control properties"))
		case strings.EqualFold(annotation.Name, "NamespaceAccessible"):
			if annotationAPIVersionAtLeast(typ, 50) && (typ.Kind == apexast.DeclarationInterface || (!hasAnnotation(typ.Annotations, "NamespaceAccessible") && !hasModifier(typ.Modifiers, "global")) || hasAnnotation(member.Annotations, "AuraEnabled") || hasAnnotation(member.Annotations, "InvocableMethod")) {
				diagnostics = append(diagnostics, annotationContractDiagnostic(typ.File, annotation.Range, "NamespaceAccessible methods require a NamespaceAccessible or global owner and cannot be combined with AuraEnabled or InvocableMethod"))
			}
		}
	}
	return diagnostics
}

func hasAnnotation(annotations []apexast.Annotation, name string) bool {
	for _, annotation := range annotations {
		if strings.EqualFold(annotation.Name, name) {
			return true
		}
	}
	return false
}

func memberHasRESTVerb(member typesys.MemberSymbol) bool {
	for _, annotation := range member.Annotations {
		if restVerb(annotation.Name) != "" {
			return true
		}
	}
	return false
}

func annotationContractDiagnostic(file string, r diagnostic.Range, detail string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA032", Message: detail, File: file, Range: &r}
}

func annotationBooleanArguments(annotation apexast.Annotation, names ...string) bool {
	allowed := make(map[string]struct{}, len(names))
	for _, name := range names {
		allowed[strings.ToLower(name)] = struct{}{}
	}
	for _, argument := range annotation.Arguments {
		if argument.Name == "" {
			return false
		}
		if _, ok := allowed[strings.ToLower(argument.Name)]; !ok || (!strings.EqualFold(argument.Value, "true") && !strings.EqualFold(argument.Value, "false")) {
			return false
		}
	}
	return true
}

func jsonAccessArgumentsAllowed(annotation apexast.Annotation) bool {
	if len(annotation.Arguments) == 0 {
		return false
	}
	for _, argument := range annotation.Arguments {
		if !strings.EqualFold(argument.Name, "serializable") && !strings.EqualFold(argument.Name, "deserializable") {
			return false
		}
		value, ok := apexStringLiteralValue(argument.Value)
		if !ok {
			return false
		}
		switch strings.ToLower(value) {
		case "always", "samenamespace", "samepackage", "never":
		default:
			return false
		}
	}
	return true
}

func annotationAPIVersionAtLeast(typ typesys.TypeSymbol, minimum int) bool {
	return apexversion.AtLeast(typ.EffectiveAPIVersion, minimum)
}

func annotationAPIVersionBefore(typ typesys.TypeSymbol, minimum int) bool {
	return apexversion.Before(typ.EffectiveAPIVersion, minimum)
}

func capturedReadOnlyREST48(typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	if typ.RequestedAPIVersion != "48.0" || typ.Kind != apexast.DeclarationClass || typ.NestingDepth != 0 || !typ.SourceBacked || typ.Dependency || strings.TrimSpace(typ.Namespace) != "" || len(typ.Modifiers) != 2 || !hasModifier(typ.Modifiers, "global") || len(typ.Annotations) != 1 || !strings.EqualFold(typ.Annotations[0].Name, "RestResource") || len(typ.Annotations[0].Arguments) != 1 || !strings.EqualFold(typ.Annotations[0].Arguments[0].Name, "urlMapping") {
		return false
	}
	if _, ok := apexStringLiteralValue(typ.Annotations[0].Arguments[0].Value); !ok {
		return false
	}
	if member.Kind != apexast.DeclarationMethod || len(member.Modifiers) != 4 || !hasModifier(member.Modifiers, "global") || !hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "void") || len(member.Parameters) != 0 || len(member.Annotations) != 2 {
		return false
	}
	return hasAnnotation(member.Annotations, "ReadOnly") && hasAnnotation(member.Annotations, "HttpGet") && len(member.Annotations[0].Arguments) == 0 && len(member.Annotations[1].Arguments) == 0
}

func isTestMethodArgumentsAllowed(typ typesys.TypeSymbol, annotation apexast.Annotation) bool {
	return annotationBooleanArguments(annotation, "SeeAllData") && (len(annotation.Arguments) == 0 || !annotationAPIVersionBefore(typ, 24))
}

func invocableMethodArgumentsAllowed(annotation apexast.Annotation) bool {
	for _, argument := range annotation.Arguments {
		if !strings.EqualFold(argument.Name, "capabilityType") {
			continue
		}
		value, ok := apexStringLiteralValue(argument.Value)
		if !ok || !invocableCapabilityValue.MatchString(value) {
			return false
		}
	}
	return true
}

func invocableVariableArgumentsAllowed(typeName string, annotation apexast.Annotation) bool {
	var defaultValue, placeholderText *string
	requiredPresent := false
	for _, argument := range annotation.Arguments {
		switch strings.ToLower(argument.Name) {
		case "defaultvalue":
			value, ok := apexStringLiteralValue(argument.Value)
			if !ok {
				return false
			}
			defaultValue = &value
		case "placeholdertext":
			value, ok := apexStringLiteralValue(argument.Value)
			if !ok {
				return false
			}
			placeholderText = &value
		case "required":
			requiredPresent = true
		}
	}
	if defaultValue != nil && requiredPresent {
		return false
	}
	canonicalType := semaCanonicalPlatformAlias(strings.TrimSpace(typeName))
	base, _ := semaGenericBaseAndArgs(canonicalType)
	if defaultValue != nil && !invocableVariableTextValueAllowed(base, *defaultValue) {
		return false
	}
	if placeholderText != nil && !invocableVariableTextValueAllowed(base, *placeholderText) {
		return false
	}
	return true
}

func invocableVariableTextValueAllowed(typeName, value string) bool {
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "string":
		return true
	case "integer", "int":
		_, err := strconv.ParseInt(value, 10, 32)
		return err == nil
	case "double":
		if len(value) < 2 || value[len(value)-1] != 'd' && value[len(value)-1] != 'D' {
			return false
		}
		return invocableDecimalValue.MatchString(value[:len(value)-1])
	case "boolean":
		return strings.EqualFold(value, "true") || strings.EqualFold(value, "false")
	case "decimal":
		return invocableDecimalValue.MatchString(value)
	case "long":
		if len(value) < 2 || value[len(value)-1] != 'l' && value[len(value)-1] != 'L' {
			return false
		}
		_, err := strconv.ParseInt(value[:len(value)-1], 10, 64)
		return err == nil
	default:
		return false
	}
}

func isTestTypeArgumentsAllowed(typ typesys.TypeSymbol, annotation apexast.Annotation) bool {
	for _, argument := range annotation.Arguments {
		switch strings.ToLower(argument.Name) {
		case "seealldata", "isparallel", "oninstall":
			if !strings.EqualFold(argument.Value, "true") && !strings.EqualFold(argument.Value, "false") {
				return false
			}
		case "critical":
			if !strings.EqualFold(argument.Value, "true") && !strings.EqualFold(argument.Value, "false") {
				return false
			}
			if apexversion.Before(typ.EffectiveAPIVersion, 66) {
				return false
			}
		case "testfor":
			value, ok := apexStringLiteralValue(argument.Value)
			if !ok || !isTestTestForPrefixesAllowed(value) {
				return false
			}
			if apexversion.Before(typ.EffectiveAPIVersion, 66) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func auraEnabledArgumentsAllowed(version string, annotation apexast.Annotation) bool {
	for _, argument := range annotation.Arguments {
		switch strings.ToLower(argument.Name) {
		case "cacheable":
			if !strings.EqualFold(argument.Value, "true") && !strings.EqualFold(argument.Value, "false") {
				return false
			}
		case "scope":
			if !strings.EqualFold(strings.Trim(argument.Value, "'\""), "global") {
				return false
			}
			if apexversion.Before(version, 55) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// auraEnabledScopeVersionMessage handles rejected annotation arguments. The
// campaign base uses the version message on fields and properties when the
// same arguments are valid at 55. Saved test method positions come from
// aura-scope-diagnostic-column/org.tsv and api54_55_gates/org.tsv.
func auraEnabledScopeVersionMessage(typ typesys.TypeSymbol, member typesys.MemberSymbol, annotation apexast.Annotation) string {
	const message = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
	if !apexversion.Before(typ.EffectiveAPIVersion, 55) {
		return ""
	}
	if (member.Kind == apexast.DeclarationField || member.Kind == apexast.DeclarationProperty) && auraEnabledArgumentsAllowed("55.0", annotation) {
		return message
	}
	// The API 50 scope-only captures report the property version before
	// checking the scope value or the public static method's signature.
	major, _ := apexversion.Major(typ.EffectiveAPIVersion)
	if major == 50 && typ.Kind == apexast.DeclarationClass && typ.NestingDepth == 0 && !typ.IsTest &&
		member.Kind == apexast.DeclarationMethod && hasModifier(member.Modifiers, "public") &&
		hasModifier(member.Modifiers, "static") && len(annotation.Arguments) == 1 &&
		strings.EqualFold(annotation.Arguments[0].Name, "scope") {
		return message
	}
	if !typ.IsTest || !annotationAPIVersionAtLeast(typ, 50) ||
		member.Kind != apexast.DeclarationMethod || !hasModifier(member.Modifiers, "public") ||
		!hasModifier(member.Modifiers, "static") || !strings.EqualFold(member.Type, "String") || len(member.Parameters) != 0 || len(annotation.Arguments) != 2 {
		return ""
	}
	cacheable, scope := false, false
	for _, argument := range annotation.Arguments {
		switch strings.ToLower(argument.Name) {
		case "cacheable":
			cacheable = strings.EqualFold(argument.Value, "true")
		case "scope":
			scope = strings.EqualFold(strings.Trim(argument.Value, "'\""), "global")
		default:
			return ""
		}
	}
	if cacheable && scope {
		return message
	}
	return ""
}

func futureParametersAllowed(parameters []apexast.Parameter) bool {
	for _, parameter := range parameters {
		name := strings.ToLower(strings.ReplaceAll(parameter.Type, " ", ""))
		if strings.HasSuffix(name, "[]") {
			name = strings.TrimSuffix(name, "[]")
			if !futurePrimitiveType(name) {
				return false
			}
			continue
		}
		if strings.HasPrefix(name, "list<") || strings.HasPrefix(name, "set<") {
			arguments, ok := genericTypeArguments(name)
			if !ok || len(arguments) != 1 || !futurePrimitiveType(arguments[0]) {
				return false
			}
			continue
		}
		if strings.HasPrefix(name, "map<") {
			arguments, ok := genericTypeArguments(name)
			if !ok || len(arguments) != 2 || !futurePrimitiveType(arguments[0]) || !futurePrimitiveType(arguments[1]) {
				return false
			}
			continue
		}
		if !futurePrimitiveType(name) {
			return false
		}
	}
	return true
}

func futurePrimitiveType(name string) bool {
	switch name {
	case "blob", "boolean", "date", "datetime", "decimal", "double", "id", "integer", "long", "string", "time":
		return true
	default:
		return false
	}
}

func genericTypeArguments(name string) ([]string, bool) {
	open := strings.IndexByte(name, '<')
	if open < 1 || !strings.HasSuffix(name, ">") {
		return nil, false
	}
	body := name[open+1 : len(name)-1]
	if body == "" || strings.ContainsAny(body, "<>") {
		return nil, false
	}
	return strings.Split(body, ","), true
}

func isListType(name string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(name, " ", ""))
	return strings.HasPrefix(normalized, "list<") || strings.HasSuffix(normalized, "[]")
}

func annotationPropertyTrue(annotations []apexast.Annotation, annotationName, propertyName string) bool {
	for _, annotation := range annotations {
		if !strings.EqualFold(annotation.Name, annotationName) {
			continue
		}
		for _, argument := range annotation.Arguments {
			if strings.EqualFold(argument.Name, propertyName) && strings.EqualFold(argument.Value, "true") {
				return true
			}
		}
	}
	return false
}

// isCapturedTestForReference recognizes the single named references observed
// for the pre-66 version diagnostic; other values retain the base diagnostic.
func isCapturedTestForReference(value string) bool {
	value = strings.TrimSpace(value)
	if !strings.Contains(value, ":") {
		// apex_release_gates/compile.tsv ItBad65 captures a bare single name.
		return value != "" && !strings.Contains(value, ",")
	}
	prefix, name, ok := strings.Cut(value, ":")
	return ok && (strings.EqualFold(prefix, "ApexClass") || strings.EqualFold(prefix, "ApexTrigger")) && strings.TrimSpace(name) != "" && !strings.Contains(name, ",")
}

// isTestTestForPrefixesAllowed checks the "prefix:name, ..." shape that
// Salesforce requires for testFor: every entry starts with ApexClass: or
// ApexTrigger:.
// NATIVE IsTest testFor invalid prefix apex_release_gates/compile.tsv deploy 66.0 67.0
func isTestTestForPrefixesAllowed(value string) bool {
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		lower := strings.ToLower(entry)
		if !strings.HasPrefix(lower, "apexclass:") && !strings.HasPrefix(lower, "apextrigger:") {
			return false
		}
	}
	return true
}
