package sema

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var (
	typeContractRawCollectionConstructor = regexp.MustCompile(`(?i)\bnew\s+(list|map|set)\s*\(\s*\)`)
	typeContractScientificLiteral        = regexp.MustCompile(`\b\d+(?:\.\d+)?[eE][+-]?\d+\b`)
	typeContractIntegerLiteral           = regexp.MustCompile(`\b\d{10,}\b`)
	typeContractSafeAssignment           = regexp.MustCompile(`\?\.\s*[A-Za-z_][A-Za-z0-9_]*\s*=(?:[^=>]|$)`)
	typeContractIterableBooleanLocal     = regexp.MustCompile(`(?i)^\s*boolean\s+[a-z_][a-z0-9_]*\s*=\s*`)
)

func (a *Analyzer) checkSourceTypeContracts(index typesys.Index) []diagnostic.Diagnostic {
	// The types come in order, and with the first type of a source what its
	// text shows. The texts are read on all processors.
	type source struct {
		owner int
		facts *sourceFacts
	}
	var read []source
	if a.sources != nil {
		seenSources := make(map[string]bool)
		for i, typ := range index.Types {
			if skipProjectDiagnosticType(typ) {
				continue
			}
			sourceKey := semaSourceCacheKey(typ.File, typ.Namespace, typ.SourceNamespaceRemaps)
			if seenSources[sourceKey] {
				continue
			}
			if facts, ok := a.sources.factsForType(typ); ok {
				seenSources[sourceKey] = true
				read = append(read, source{i, facts})
			}
		}
	}
	bySource := make([][]diagnostic.Diagnostic, len(read))
	semaOnAllProcessors(len(read), func(i int) {
		bySource[i] = typeContractSourceDiagnostics(index.Types[read[i].owner], read[i].facts)
	})
	var diagnostics []diagnostic.Diagnostic
	for i, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		for _, member := range typ.Members {
			diagnostics = append(diagnostics, typeContractTypeDiagnostics(typ, member, member.Type)...)
			for _, parameter := range member.Parameters {
				diagnostics = append(diagnostics, typeContractTypeDiagnostics(typ, member, parameter.Type)...)
			}
		}
		if len(read) > 0 && read[0].owner == i {
			diagnostics = append(diagnostics, bySource[0]...)
			read, bySource = read[1:], bySource[1:]
		}
	}
	return diagnostics
}

func typeContractSourceDiagnostics(typ typesys.TypeSymbol, facts *sourceFacts) (diagnostics []diagnostic.Diagnostic) {
	source := facts.sourceText()
	spans := facts.codeSpans()
	for _, match := range typeContractRawCollectionConstructorMatches(source) {
		if !spans.contains(match[0]) {
			continue
		}
		diagnostics = append(diagnostics, typeContractDiagnostic(typ, typesys.MemberSymbol{}, "raw collection construction requires type arguments", match[0], match[1], source))
	}
	for _, match := range typeContractScientificLiteralMatches(source) {
		if !spans.contains(match[0]) {
			continue
		}
		diagnostics = append(diagnostics, typeContractDiagnostic(typ, typesys.MemberSymbol{}, "scientific notation is not valid Apex numeric literal syntax", match[0], match[1], source))
	}
	for _, match := range typeContractIntegerLiteralMatches(source) {
		if !spans.contains(match[0]) {
			continue
		}
		if match[0] > 0 && source[match[0]-1] == '.' || match[1] < len(source) && source[match[1]] == '.' {
			continue
		}
		literal := source[match[0]:match[1]]
		value, err := strconv.ParseInt(literal, 10, 64)
		if err != nil || value > 2147483647 {
			diagnostics = append(diagnostics, typeContractDiagnostic(typ, typesys.MemberSymbol{}, "unsuffixed integer literal exceeds the Integer range", match[0], match[1], source))
		}
	}
	return diagnostics
}

func typeContractTypeDiagnostics(typ typesys.TypeSymbol, member typesys.MemberSymbol, typeName string) []diagnostic.Diagnostic {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.EqualFold(typeName, "void") {
		return nil
	}
	base, args := semaGenericBaseAndArgs(typeName)
	var diagnostics []diagnostic.Diagnostic
	appendDiagnostic := func(detail string) {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA019",
			Message:  fmt.Sprintf("%s", detail),
			File:     typ.File,
			Range:    &member.Range,
		})
	}
	if strings.EqualFold(base, "Currency") {
		appendDiagnostic("Currency is not a source-level Apex type")
	}
	expectedArgs := 0
	switch strings.ToLower(base) {
	case "list", "set", "iterable", "iterator":
		expectedArgs = 1
	case "map":
		expectedArgs = 2
	}
	if expectedArgs != 0 {
		if len(args) == 0 {
			appendDiagnostic(fmt.Sprintf("raw %s type requires type arguments", base))
		} else if len(args) != expectedArgs {
			appendDiagnostic(fmt.Sprintf("%s requires %d type argument(s)", base, expectedArgs))
		}
	}
	if typeContractCollectionDepth(typeName) > 8 {
		appendDiagnostic("collection type nesting exceeds the supported Apex limit")
	}
	return diagnostics
}

func typeContractCollectionDepth(typeName string) int {
	base, args := semaGenericBaseAndArgs(typeName)
	depth := 0
	switch strings.ToLower(base) {
	case "list", "set", "map":
		depth = 1
	}
	for _, argument := range args {
		if nested := typeContractCollectionDepth(argument) + depth; nested > depth {
			depth = nested
		}
	}
	return depth
}

func typeContractDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, detail string, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA019",
		Message:  fmt.Sprintf("%s has invalid source contract: %s", typ.Name, detail),
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

func typeContractNativeDiagnostic(typ typesys.TypeSymbol, message string, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA019",
		Message:  message,
		File:     typ.File,
		Range:    semaRange(source, start, end),
	}
}

// Async marker-interface and Object/same-type controls reject these
// statically certain tests, including the captured async marker interfaces.
func semaInstanceofAlwaysTrueMessage(left, target string, model *semaTypeMemberView) string {
	if left == "" {
		return ""
	}
	always := strings.EqualFold(left, target) || strings.EqualFold(semaCanonicalPlatformAlias(target), "Object")
	// Platform event records are statically SObjects.
	if strings.EqualFold(target, "SObject") && semaPlatformEventType(left, model) {
		always = true
	}
	marker := strings.EqualFold(target, "Database.Stateful") || strings.EqualFold(target, "Database.AllowsCallouts")
	if !always && marker && !semaProjectTypeShadowsPlatform(model, target) {
		always = semaTypeMatches(model, left, target, make(map[string]bool))
	}
	if !always {
		return ""
	}
	return fmt.Sprintf("Operation instanceof is always true since an instance of %s is always an instance of %s", left, target)
}

// Salesforce reports an own static getter write introduced after API 41 as a
// visibility failure, even though the underlying contract is a read-only
// property. Keep the structured local contract code while preserving that
// source-compatible diagnostic wording for the exact boundary.
func typeContractPropertyAssignmentDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, target resolvedMember, unqualified bool, start, end int, source string) diagnostic.Diagnostic {
	if unqualified && !apexversion.Before(typ.EffectiveAPIVersion, 42) &&
		strings.EqualFold(target.owner, typ.Name) &&
		strings.EqualFold(member.Name, target.member.Name+".get") &&
		hasModifier(member.Modifiers, "static") && hasModifier(target.member.Modifiers, "static") {
		return diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA019",
			Message:  fmt.Sprintf("Variable is not visible: %s.%s", target.owner, target.member.Name),
			File:     typ.File,
			Range:    semaRange(source, start, end),
		}
	}
	d := typeContractDiagnostic(typ, member, "property has no setter", start, end, source)
	d.NativeMessage = "Variable is not visible: " + target.owner + "." + target.member.Name
	if typeContractPropertyHasAccessor(target.member, "set") {
		d.Message = d.NativeMessage
	}
	return d
}

const nativeCoalescePrefix = "Incompatible types in null coalescing operator: "

// CoalesceTypeRefusal reports that a native message is the one for two operands
// of ?? that have no common type.
func CoalesceTypeRefusal(message string) bool {
	return strings.HasPrefix(message, nativeCoalescePrefix)
}

func (a *Analyzer) checkIRExpressionContract(typ typesys.TypeSymbol, member typesys.MemberSymbol, inst ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	expr, pos := inst.Expr, inst.Pos
	var diagnostics []diagnostic.Diagnostic
	var reportedAnonymousIterable bool
	var walk func(ir.Expr)
	appendDiagnostic := func(detail string) {
		diagnostics = append(diagnostics, diagnostic.Diagnostic{
			Severity: diagnostic.Error,
			Code:     "GLADESEMA019",
			Message:  fmt.Sprintf("%s %q has invalid expression: %s", member.Kind, member.Name, detail),
			File:     typ.File,
			Range:    semaRange(source, bodyOffset+pos, bodyOffset+pos+1),
		})
	}
	// C037/P001/P004: a setter-only property has no readable value, even
	// within its declaring type. Preserve the local detail and native text.
	appendPropertyReadDiagnostic := func(target resolvedMember) {
		appendDiagnostic("property has no getter")
		diagnostics[len(diagnostics)-1].NativeMessage = "Variable is not visible: " + target.owner + "." + target.member.Name
	}
	compatible := func(left, right string) bool {
		return left == "" || right == "" || strings.EqualFold(left, "null") || strings.EqualFold(right, "null") ||
			semaAssignableToType(left, right, model) || semaAssignableToType(right, left, model) ||
			(ir.IsNumericType(left) && ir.IsNumericType(right))
	}
	runtimeCompatible := func(left, right string) bool {
		return compatible(left, right) || semaRuntimeTypeTestCompatible(typ.Name, left, right, model)
	}
	walk = func(current ir.Expr) {
		if current.Left != nil {
			walk(*current.Left)
		}
		if current.Right != nil && !strings.EqualFold(current.Operator, "instanceof") {
			walk(*current.Right)
		}
		for _, arg := range current.Args {
			walk(arg)
		}
		for _, arg := range current.NamedArgs {
			walk(arg.Expr)
		}
		switch current.Kind {
		case ir.ExprUnary:
			if current.Left == nil {
				return
			}
			operand := a.inferIRExprType(*current.Left, scope, model, typ.Name)
			switch current.Operator {
			case "~":
				if operand != "" && !strings.EqualFold(operand, "Integer") && !strings.EqualFold(operand, "Long") {
					appendDiagnostic("operator ~ requires an Integer or Long operand")
				}
			case "!":
				if operand != "" && !strings.EqualFold(operand, "Boolean") {
					appendDiagnostic("operator ! requires a Boolean operand")
				}
			case "+", "-":
				if operand != "" && !ir.IsNumericType(operand) && !(current.Operator == "+" && (strings.EqualFold(operand, "String") || strings.EqualFold(operand, "Id"))) {
					appendDiagnostic("unary numeric operator requires a numeric operand")
				}
			}
		case ir.ExprBinary:
			if current.Left == nil || current.Right == nil {
				return
			}
			left, right := "", ""
			if !savedHiddenFieldRead(typ, *current.Left, scope, model) {
				left = a.inferIRExprType(*current.Left, scope, model, typ.Name)
			}
			if !savedHiddenFieldRead(typ, *current.Right, scope, model) {
				right = a.inferIRExprType(*current.Right, scope, model, typ.Name)
			}
			switch current.Operator {
			case "*", "/", "%", "-":
				if left != "" && right != "" && !semaDateDayArithmetic(current.Operator, left, right) && (!ir.IsNumericType(left) || !ir.IsNumericType(right)) {
					appendDiagnostic("arithmetic operator requires numeric operands")
					if current.Operator == "-" {
						diagnostics[len(diagnostics)-1].NativeMessage = dateOperandDiagnosticMessage(left)
					}
				}
			case "+":
				if left != "" && right != "" && !semaDateDayArithmetic(current.Operator, left, right) && !ir.IsNumericType(left) && !ir.IsNumericType(right) && !strings.EqualFold(left, "String") && !strings.EqualFold(right, "String") {
					appendDiagnostic("operator + requires numeric or String operands")
					diagnostics[len(diagnostics)-1].NativeMessage = dateOperandDiagnosticMessage(left)
				}
			case "&", "|", "^":
				booleanPair := strings.EqualFold(left, "Boolean") && strings.EqualFold(right, "Boolean")
				if left != "" && right != "" && !booleanPair && (!ir.IsIntegralType(left) || !ir.IsIntegralType(right)) {
					appendDiagnostic("bitwise operator requires Integer or Long operands")
					if current.Operator == "&" {
						diagnostics[len(diagnostics)-1].NativeMessage = "& operator can only be applied to Boolean expressions or to Integer or Long expressions"
					}
				}
			case "<", "<=", ">", ">=":
				if left != "" && right != "" && !semaOrderablePrimitivePair(left, right) && (!ir.IsNumericType(left) || !ir.IsNumericType(right)) {
					appendDiagnostic("ordering operator requires numeric operands")
					// NATIVE g2p_address/org.tsv:648 cmp_toStringCall_anon 50.0 (all APIs 50-68):
					// a String ordered against a numeric operand.
					if strings.EqualFold(left, "String") && ir.IsNumericType(right) || strings.EqualFold(right, "String") && ir.IsNumericType(left) {
						diagnostics[len(diagnostics)-1].NativeMessage = "Comparison arguments must be compatible types: " + left + ", " + right
					}
				}
			case "instanceof":
				target := strings.TrimSpace(current.Right.Name)
				if nested := semaLexicalShadowingInner(model, typ.Name, target); nested != "" {
					target = nested
				}
				if semaRawPlatformIterable(target, typ.Name, model) && strings.EqualFold(left, "Object") &&
					(apexversion.Range{Since: 50, Until: 69}).Allows(typ.EffectiveAPIVersion) {
					appendDiagnostic("instanceof target requires a type argument")
					d := &diagnostics[len(diagnostics)-1]
					d.NativeMessage = "No type arguments provided for a parameterized type: System.Iterable"
					if typeUsesAPIVersionAtLeast(typ, 60) {
						start := bodyOffset + current.InstanceofOperandPos
						d.Range = semaRange(source, start, start+max(1, len(current.Left.Name)))
						d.HasNativeTokenRange = true
					}
				} else if strings.EqualFold(left, "null") {
					// C006: a null literal is rejected at compile time; typed null
					// variables remain valid runtime tests.
					appendDiagnostic("instanceof comparison is always true for null literal")
				} else if (scope.anonymous || member.IsTest) && strings.EqualFold(target, "commercepayments.GatewayResponse") && semaPaymentFlowInterfaceAssignment(typ, member, model, target, left) {
					// A concrete gateway response already implements the interface.
					// Widening it to Object still leaves a runtime type test.
					value, _ := model.lookup(normalizeName(left))
					message := fmt.Sprintf("Operation instanceof is always true since an instance of commercepayments.%s is always an instance of %s", value.name, typesys.PaymentAdapterInterface(left))
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, message, bodyOffset+pos, bodyOffset+pos+1, source))
				} else if message := semaProjectClassIterableAlwaysTrueMessage(left, target, typ.Name, model); message != "" && typeUsesAPIVersionAtLeast(typ, 60) && !typeUsesAPIVersionAtLeast(typ, 69) {
					// NATIVE instanceof_iterable_erasure/org.tsv iter_typed_strings
					// (60.0 through 68.0): a variable of a class that implements
					// Iterable<T> tested against Iterable<T> does not compile.
					appendDiagnostic("instanceof comparison is always true")
					d := &diagnostics[len(diagnostics)-1]
					d.NativeMessage = message
					start := bodyOffset + current.InstanceofOperandPos
					d.Range = semaRange(source, start, start+max(1, len(current.Left.Name)))
					d.HasNativeTokenRange = true
				} else if typeUsesAPIVersionAtLeast(typ, 60) && !typeUsesAPIVersionAtLeast(typ, 69) && semaProjectClassAgainstIterable(left, target, typ.Name, model) {
					// NATIVE instanceof_iterable_erasure/org.tsv iter_typed_plain
					// (60.0 through 68.0): a variable of a class that does not
					// implement Iterable compiles and answers false at run time.
				} else if left != "" && target != "" && !runtimeCompatible(left, target) && !semaPaymentAdapterInterface(left, target, model) {
					appendDiagnostic("instanceof comparison is impossible")
				} else if (scope.anonymous || member.IsTest) && typeUsesAPIVersionAtLeast(typ, 50) && !typeUsesAPIVersionAtLeast(typ, 69) {
					message := iterableInstanceofAlwaysTrueMessage(left, target, typ, model)
					if message == "" || reportedAnonymousIterable {
						return
					}
					appendDiagnostic("instanceof comparison is always true")
					d := &diagnostics[len(diagnostics)-1]
					d.NativeMessage = message
					start := bodyOffset + current.InstanceofOperandPos
					d.Range = semaRange(source, start, start+max(1, len(current.Left.Name)))
					d.HasNativeTokenRange = true
					if scope.anonymous {
						if inst.Op == ir.OpDeclare {
							d.Message = message
						} else {
							line := d.Range.Start.Line
							d.NativeLine = &line
						}
						reportedAnonymousIterable = true
					}
				} else if typeUsesAPIVersionAtLeast(typ, 60) && semaIterableInstanceofAlwaysTrue(left, target, typ.Name, model,
					scope.anonymous && expr.Operator == "instanceof" && !typeUsesAPIVersionAtLeast(typ, 69)) {
					// Execute anonymous reports only the first error for the captured
					// pair of identical instanceof operands in one initializer.
					if scope.anonymous && expr.Operator == "&&" && expr.Right != nil && expr.Right.Operator == "instanceof" && capturedIterableInitializer(typ, expr, left, target, model) && len(diagnostics) > 0 && diagnostics[len(diagnostics)-1].Message == nativeIterableInstanceofText(model, typ.Name, left, target) {
						return
					}
					appendDiagnostic("instanceof comparison is always true")

					if scope.anonymous || member.Kind == apexast.DeclarationTrigger {
						item := &diagnostics[len(diagnostics)-1]
						item.NativeMessage = nativeIterableInstanceofText(model, typ.Name, left, target)
						start := bodyOffset + current.InstanceofOperandPos
						item.Range = semaRange(source, start, start+1)
						if scope.anonymous {
							line := item.Range.Start.Line
							item.NativeLine = &line
						}
					}
					// NATIVE api59_60_gates/org.tsv iterable_list rows
					// (saved-class 59.0 and 60.0): the platform's own
					// always-true rejection text at B=60.0.
					d := &diagnostics[len(diagnostics)-1]
					if typ.IsTest && typ.EffectiveAPIVersion == "60.0" && member.IsTest && hasModifier(member.Modifiers, "static") {
						d.NativeMessage = nativeIterableInstanceofText(model, typ.Name, left, target)
					}
					// The captured initializer diagnostics from API 60 through 68
					// point at the tested variable and expose the native text.
					if capturedIterableInitializer(typ, expr, left, target, model) && current.Left.Kind == ir.ExprVariable && current.Left.Name != "" {
						start := bodyOffset + pos
						if start >= 0 && start < len(source) {
							end := strings.IndexByte(source[start:], ';')
							if end >= 0 {
								statement := source[start : start+end]
								if prefix := typeContractIterableBooleanLocal.FindStringIndex(statement); prefix != nil {
									at := bodyOffset + current.InstanceofOperandPos
									if at >= start+prefix[1] && at+len(current.Left.Name) <= start+end && source[at:at+len(current.Left.Name)] == current.Left.Name {
										d.NativeMessage = nativeIterableInstanceofText(model, typ.Name, left, target)
										d.Range = semaRange(source, at, at+len(current.Left.Name))
										d.HasNativeTokenRange = true
										if scope.anonymous {
											d.Message = d.NativeMessage
										}
									}
								}
							}
						}
					}
				}
			}
		case ir.ExprCall:
			// Native Map bracket reads are invalid; Map.get remains a method call.
			if current.Operator == "[]" && current.Left != nil {
				receiverType := a.inferIRExprType(*current.Left, scope, model, typ.Name)
				base, _ := semaGenericBaseAndArgs(receiverType)
				if strings.EqualFold(base, "Map") {
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Expression must be a list type: "+receiverType, bodyOffset+pos, bodyOffset+pos+1, source))
				} else if current.Left.Kind == ir.ExprSOQL && semaSOQLLiteralType(current.Left.Value) == "Integer" {
					// Native count_query_shapes rows (62.0, 67.0): a scalar COUNT() query is an
					// Integer, so [SELECT COUNT() FROM Account][0] cannot be indexed.
					diagnostics = append(diagnostics, typeContractNativeDiagnostic(typ, "Expression must be a list type: Integer", bodyOffset+pos, bodyOffset+pos+1, source))
				}
			}
			if (strings.HasPrefix(current.Callee, "__safe_field:") || strings.HasPrefix(current.Callee, "__safe_call:")) && current.Left != nil {
				if semaIRExprLooksLikeTypeReceiver(*current.Left, scope, model) {
					appendDiagnostic("safe navigation cannot use a static receiver")
				}
			}
			if strings.HasPrefix(current.Callee, "__assignField:") && current.Left != nil {
				receiverType := a.inferIRExprType(*current.Left, scope, model, typ.Name)
				field := strings.TrimPrefix(current.Callee, "__assignField:")
				if target, ok := semaResolveFieldPath(model, receiverType, field); ok && target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyAssignmentAllowed(typ, member, target, false, semaIRExprLooksLikeTypeReceiver(*current.Left, scope, model), model) &&
					// A record of a standard object can share its name with a class.
					!a.semaMayReadSObject(*current.Left, scope, model, typ.Name) {
					diagnostics = append(diagnostics, typeContractPropertyAssignmentDiagnostic(typ, member, target, false, bodyOffset+pos, bodyOffset+pos+len(field), source))
				}
			}
			if strings.HasPrefix(current.Callee, "__field:") && current.Left != nil {
				receiverType := a.inferIRExprType(*current.Left, scope, model, typ.Name)
				field := strings.TrimPrefix(current.Callee, "__field:")
				if target, ok := semaResolveFieldPath(model, receiverType, field); ok && target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyHasAccessor(target.member, "get") {
					appendPropertyReadDiagnostic(target)
				}
			}
			if strings.HasPrefix(current.Callee, "__cast:") && len(current.Args) == 1 {
				target := strings.TrimPrefix(current.Callee, "__cast:")
				if nested := semaLexicalShadowingInner(model, typ.Name, target); nested != "" {
					target = nested
				}
				if detail := semaGenericInterfaceCastTypeError(target, model); detail != "" {
					appendDiagnostic(detail)
				}
				value := a.inferIRExprType(current.Args[0], scope, model, typ.Name)
				responseUpcast := strings.EqualFold(target, "commercepayments.GatewayResponse") && strings.EqualFold(value, "commercepayments.SaleResponse") &&
					typ.IsTest && member.IsTest && semaPaymentFlowInterfaceAssignment(typ, member, model, target, value)
				allowed, checked := semaCollectionCast(target, value, model)
				if checked && !allowed {
					appendDiagnostic("cast is incompatible with its operand")
					diagnostics[len(diagnostics)-1].NativeMessage = "Incompatible types since an instance of " + semaCanonicalAssignableType(value) + " is never an instance of " + semaCanonicalAssignableType(target)
				} else if value != "" && !allowed && !runtimeCompatible(target, value) && !semaPaymentAdapterInterface(value, target, model) && !responseUpcast && !semaParameterizedInterfaceCastCompatible(typ.Name, target, value, model) && !semaIteratorCastCompatible(target, value) && !semaListSObjectDirectQueryCast(target, value, current, scope, model) {
					if message, reports := semaReportsCastMessage(target, value, model); reports {
						diagnostics = append(diagnostics, semaReportsDiagnostic(typ, "GLADESEMA019", message, bodyOffset+pos, bodyOffset+pos+1, source))
					} else if message := semaListSObjectCastMessage(target, value, model); message != "" {
						appendDiagnostic("cast is incompatible with its operand")
						d := &diagnostics[len(diagnostics)-1]
						d.NativeMessage = message
						if scope.anonymous && inst.Op == ir.OpDeclare && current.Callee == expr.Callee {
							// The direct typed casts point to the opening parenthesis.
							if _, equals, ok := localInitializerTokens(source, bodyOffset+pos, inst.Type, inst.Name); ok {
								start := semaQueryStart(source, equals+1)
								if start < len(source) && source[start] == '(' {
									position := semaPosition(source, start)
									d.NativePosition = &position
								}
							}
						}
					} else {
						appendDiagnostic("cast is incompatible with its operand")
						if strings.EqualFold(target, "Integer") && strings.EqualFold(value, "String") && !semaProjectTypeShadowsPlatform(model, target) && !semaProjectTypeShadowsPlatform(model, value) {
							diagnostics[len(diagnostics)-1].NativeMessage = "Incompatible types since an instance of String is never an instance of Integer"
							if receiverDependencyLiteralCastControl(typ, current.Args[0], model) {
								diagnostics[len(diagnostics)-1].Code = "receiver_expression_literal_cast"
							}
						}
					}
				}
			}
			if strings.EqualFold(current.Callee, "__coalesce") && len(current.Args) == 2 {
				left := a.inferIRExprType(current.Args[0], scope, model, typ.Name)
				right := a.inferIRExprType(current.Args[1], scope, model, typ.Name)
				if !compatible(left, right) && !semaCoalesceSOQLSingletonAssignable(current.Args[0], left, right, model) {
					appendDiagnostic("coalesce operands do not share a compatible type")
					if left != "" && right != "" {
						d := &diagnostics[len(diagnostics)-1]
						d.NativeMessage = nativeCoalescePrefix + qualifiedDiagnosticType(model, typ.Name, left) + ", " + qualifiedDiagnosticType(model, typ.Name, right)
						// Salesforce points to the left operand.
						// NATIVE member_receiver_ternary/positions.tsv WishCoalesce_integerText.
						if at := int(current.Args[0].TokenPos); at > 0 {
							position := semaPosition(source, bodyOffset+at)
							d.NativePosition = &position
						}
					}
				}
			}
		case ir.ExprVariable:
			if target, ok := semaResolveFieldPathFor(model, typ.Name, current.Name, semaBareName); ok && target.member.Kind == apexast.DeclarationProperty && !typeContractPropertyHasAccessor(target.member, "get") {
				appendPropertyReadDiagnostic(target)
			}
		}
	}
	walk(expr)
	return diagnostics
}

func semaOrderablePrimitivePair(left, right string) bool {
	left = strings.ToLower(strings.TrimSpace(left))
	right = strings.ToLower(strings.TrimSpace(right))
	if (left == "date" || left == "datetime") && (right == "date" || right == "datetime") {
		return true
	}
	if left != right {
		return false
	}
	switch left {
	case "time", "string", "id":
		return true
	default:
		return false
	}
}

func semaDateDayArithmetic(operator, left, right string) bool {
	if operator != "+" && operator != "-" {
		return false
	}
	// Fractional-day captures at API 62/66/67/68, both routes, accept Datetime
	// +/- Decimal (including literals) and Double. Date fractional operands and
	// Long operands retain their existing boundary.
	if strings.EqualFold(left, "Datetime") &&
		(strings.EqualFold(right, "Double") || strings.EqualFold(right, "Decimal")) {
		return true
	}
	return (strings.EqualFold(left, "Date") || strings.EqualFold(left, "Datetime")) &&
		strings.EqualFold(right, "Integer")
}

func semaRuntimeTypeTestCompatible(owner, left, right string, model *semaTypeMemberView) bool {
	left = semaCanonicalAssignableType(resolveNestedTypeReference(model, owner, left))
	right = semaCanonicalAssignableType(resolveNestedTypeReference(model, owner, right))
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	rightBase, rightArgs := semaGenericBaseAndArgs(right)
	leftIterable := strings.EqualFold(leftBase, "Iterable") && len(leftArgs) == 1
	rightIterable := strings.EqualFold(rightBase, "Iterable") && len(rightArgs) == 1
	leftQueryLocator := strings.EqualFold(leftBase, "Database.QueryLocator") && len(leftArgs) == 0
	rightQueryLocator := strings.EqualFold(rightBase, "Database.QueryLocator") && len(rightArgs) == 0
	if (leftIterable && rightQueryLocator) || (leftQueryLocator && rightIterable) {
		return true
	}
	if len(leftArgs) > 0 || len(rightArgs) > 0 {
		if len(leftArgs) == 0 || len(leftArgs) != len(rightArgs) || !strings.EqualFold(leftBase, rightBase) {
			return false
		}
		for i := range leftArgs {
			if strings.EqualFold(leftArgs[i], rightArgs[i]) ||
				semaAssignableToType(leftArgs[i], rightArgs[i], model) ||
				semaAssignableToType(rightArgs[i], leftArgs[i], model) {
				continue
			}
			if !semaRuntimeTypeTestCompatible(owner, leftArgs[i], rightArgs[i], model) {
				return false
			}
		}
		return true
	}
	leftMembers, leftOK := model.lookup(normalizeName(left))
	rightMembers, rightOK := model.lookup(normalizeName(right))
	if !leftOK || !rightOK {
		return true
	}
	// An Apex class need not implement these platform
	// marker interfaces for the runtime test to compile and return false.
	if !leftMembers.platform && !leftMembers.sobject && leftMembers.kind == apexast.DeclarationClass &&
		rightMembers.platform && rightMembers.kind == apexast.DeclarationInterface &&
		(strings.EqualFold(right, "Database.Stateful") || strings.EqualFold(right, "Database.AllowsCallouts")) {
		return true
	}
	if leftMembers.kind == apexast.DeclarationInterface {
		return rightMembers.kind == apexast.DeclarationInterface ||
			hasModifier(rightMembers.modifiers, "abstract") ||
			hasModifier(rightMembers.modifiers, "virtual") ||
			semaAssignableToType(left, right, model) ||
			semaRuntimeTypesShareImplementation(left, right, model)
	}
	if rightMembers.kind == apexast.DeclarationInterface {
		return leftMembers.kind == apexast.DeclarationInterface ||
			hasModifier(leftMembers.modifiers, "abstract") ||
			hasModifier(leftMembers.modifiers, "virtual") ||
			semaAssignableToType(right, left, model) ||
			semaRuntimeTypesShareImplementation(left, right, model)
	}
	return false
}

// R137: a known subclass can implement an interface even when its base does
// not. That concrete implementation witnesses a possible runtime comparison.
func semaRuntimeTypesShareImplementation(left, right string, model *semaTypeMemberView) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	for _, members := range []map[string]typeMembers{model.current, model.state.base.members} {
		for key := range members {
			candidate, ok := model.lookup(key)
			// Sema takes the destination first, unlike VM assignability.
			if ok && !candidate.platform && candidate.kind == apexast.DeclarationClass &&
				semaAssignableToType(left, candidate.name, model) && semaAssignableToType(right, candidate.name, model) {
				return true
			}
		}
	}
	return false
}

func semaInstanceofPlatformIterable(base, owner string, model *semaTypeMemberView) bool {
	if strings.EqualFold(base, "Iterable") {
		base = resolveNestedTypeName(model, owner, base)
	}
	if !strings.EqualFold(semaCanonicalPlatformAlias(base), "Iterable") {
		return false
	}
	members, _, ok := semaLookupTypeMembers(model, base)
	return ok && members.platform
}

// semaPlatformIterableTarget reports the type argument of an instanceof
// target that names the platform Iterable, and whether target is that type.
func semaPlatformIterableTarget(target, owner string, model *semaTypeMemberView) (args []string, ok bool) {
	base, args := semaGenericBaseAndArgs(target)
	if !semaInstanceofPlatformIterable(base, owner, model) {
		return nil, false
	}
	return args, true
}

func semaRawPlatformIterable(target, owner string, model *semaTypeMemberView) bool {
	args, ok := semaPlatformIterableTarget(target, owner, model)
	return ok && len(args) == 0
}

// semaProjectClassAgainstIterable reports a project class on the left of an
// instanceof whose target is the platform Iterable<T>.
func semaProjectClassAgainstIterable(left, target, owner string, model *semaTypeMemberView) bool {
	args, ok := semaPlatformIterableTarget(target, owner, model)
	if !ok || len(args) != 1 || left == "" {
		return false
	}
	members, found := model.lookupName(resolveNestedTypeName(model, owner, left))
	return found && !members.platform && members.kind == apexast.DeclarationClass
}

func semaProjectClassIterableAlwaysTrueMessage(left, target, owner string, model *semaTypeMemberView) string {
	if !semaProjectClassAgainstIterable(left, target, owner, model) {
		return ""
	}
	args, _ := semaPlatformIterableTarget(target, owner, model)
	element := resolveNestedTypeName(model, owner, args[0])
	if !semaTypeMatches(model, resolveNestedTypeName(model, owner, left), "Iterable<"+element+">", make(map[string]bool)) {
		return ""
	}
	return fmt.Sprintf("Operation instanceof is always true since an instance of %s is always an instance of System.Iterable<%s>", left, element)
}

func iterableInstanceofAlwaysTrueMessage(left, target string, typ typesys.TypeSymbol, model *semaTypeMemberView) string {
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	if len(leftArgs) != 1 || len(targetArgs) != 1 || !strings.EqualFold(leftBase, "List") ||
		!semaInstanceofPlatformIterable(targetBase, typ.Name, model) {
		return ""
	}
	element := resolveNestedTypeReference(model, typ.Name, leftArgs[0])
	targetElement := resolveNestedTypeReference(model, typ.Name, targetArgs[0])
	if isSemaSObjectLike(element, model) || isSemaSObjectLike(targetElement, model) {
		return ""
	}
	if !strings.EqualFold(semaCanonicalAssignableType(element), semaCanonicalAssignableType(targetElement)) &&
		(!typeUsesAPIVersionAtLeast(typ, 60) || !semaAssignableToType(targetElement, element, model)) {
		return ""
	}
	return fmt.Sprintf("Operation instanceof is always true since an instance of List<%s> is always an instance of System.Iterable<%s>",
		iterableInstanceofElementDisplay(element, model), iterableInstanceofElementDisplay(targetElement, model))
}

func iterableInstanceofElementDisplay(element string, model *semaTypeMemberView) string {
	if strings.EqualFold(semaCanonicalPlatformAlias(element), "Exception") {
		return "Exception"
	}
	if _, platformException := typesys.StandardExceptionParent(element); platformException &&
		!strings.Contains(element, ".") && !semaProjectTypeShadowsPlatform(model, element) {
		return "System." + element
	}
	return element
}

// Captured initializer forms beyond the simple subtype check are restricted
// to the API versions for which native compiler observations are available.
func capturedIterableInitializer(typ typesys.TypeSymbol, expr ir.Expr, left, target string, model *semaTypeMemberView) bool {
	if !typeUsesAPIVersionAtLeast(typ, 60) || typeUsesAPIVersionAtLeast(typ, 69) {
		return false
	}
	_, la := semaGenericBaseAndArgs(left)
	_, ta := semaGenericBaseAndArgs(target)
	if len(la) != 1 || len(ta) != 1 {
		return false
	}
	same := strings.EqualFold(resolveNestedTypeName(model, typ.Name, la[0]), resolveNestedTypeName(model, typ.Name, ta[0]))
	direct := expr.Kind == ir.ExprBinary && expr.Operator == "instanceof"
	if direct && !same {
		return true
	}
	isAPI := func(n int) bool { return typeUsesAPIVersionAtLeast(typ, n) && !typeUsesAPIVersionAtLeast(typ, n+1) }
	if direct {
		return same && (isAPI(60) || isAPI(62) || isAPI(68))
	}
	if same || expr.Kind != ir.ExprBinary || expr.Left == nil || expr.Right == nil {
		return false
	}
	if expr.Operator == "&&" && expr.Left.Operator == "instanceof" && expr.Right.Kind == ir.ExprLiteral && expr.Right.Value == "true" {
		return isAPI(60) || isAPI(61) || isAPI(62) || isAPI(68)
	}
	if expr.Operator == "||" && expr.Left.Operator == "instanceof" && expr.Right.Kind == ir.ExprLiteral && expr.Right.Value == "false" {
		return isAPI(60)
	}
	if expr.Operator == "&&" && expr.Left.Operator == "instanceof" && expr.Right.Operator == "instanceof" {
		first, second := expr.Left, expr.Right
		return isAPI(60) && first.Left != nil && second.Left != nil && first.Right != nil && second.Right != nil &&
			first.Left.Kind == ir.ExprVariable && second.Left.Kind == ir.ExprVariable &&
			strings.EqualFold(first.Left.Name, second.Left.Name) && strings.EqualFold(first.Right.Name, second.Right.Name)
	}
	return false
}

func semaIterableInstanceofAlwaysTrue(left, target, owner string, model *semaTypeMemberView, allowTransient bool) bool {
	leftBase, leftArgs := semaGenericBaseAndArgs(left)
	targetBase, targetArgs := semaGenericBaseAndArgs(target)
	if len(leftArgs) != 1 || len(targetArgs) != 1 || !strings.EqualFold(leftBase, "List") || !semaInstanceofPlatformIterable(targetBase, owner, model) {
		return false
	}
	if strings.EqualFold(strings.TrimSpace(targetArgs[0]), "SObject") {
		return false
	}
	targetArgument := resolveNestedTypeName(model, owner, targetArgs[0])
	targetMembers, ok := model.lookup(normalizeName(targetArgument))
	if !ok || targetMembers.dependency {
		return false
	}
	// Anonymous declarations appear as top-level types in the member index.
	// The direct anonymous initializer has the same diagnostic as a nested type.
	if targetMembers.nestingDepth == 0 {
		if !allowTransient || !hasModifier(targetMembers.modifiers, vm.AnonymousClassModifier) ||
			strings.EqualFold(targetArgument, resolveNestedTypeName(model, owner, leftArgs[0])) {
			return false
		}
	}
	return semaAssignableToType(targetArgument, leftArgs[0], model)
}

// nativeIterableInstanceofText renders the platform's own always-true
// rejection for a List-to-Iterable instanceof (NATIVE
// api59_60_gates/org.tsv iterable_list rows): the nested element types
// are qualified to their declaring type and the Iterable target keeps
// its System prefix.
func nativeIterableInstanceofText(model *semaTypeMemberView, owner, left, target string) string {
	_, leftArgs := semaGenericBaseAndArgs(left)
	_, targetArgs := semaGenericBaseAndArgs(target)
	leftElement := resolveNestedTypeName(model, owner, leftArgs[0])
	targetElement := resolveNestedTypeName(model, owner, targetArgs[0])
	return fmt.Sprintf("Operation instanceof is always true since an instance of List<%s> is always an instance of System.Iterable<%s>", leftElement, targetElement)
}

func typeContractPropertyAssignmentAllowed(typ typesys.TypeSymbol, member typesys.MemberSymbol, target resolvedMember, unqualified, typeReceiver bool, model *semaTypeMemberView) bool {
	if typeContractPropertyHasAccessor(target.member, "set") {
		for _, accessor := range target.member.Accessors {
			if strings.EqualFold(accessor.Kind, "set") && accessModifier(accessor.Modifiers) != "" && restrictedSetterChecked(typ, model, target) {
				if typ.IsTest && hasModifier(target.member.Modifiers, "testvisible") {
					return true
				}
				target.member.Modifiers = accessor.Modifiers
				_, blocked := checkSemaMemberAccess(typ, member, target.member.Name, target, 0, 0, "", model)
				return !blocked
			}
		}
		return true
	}
	if !hasModifier(target.member.Modifiers, "static") ||
		!apexversion.Before(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion), 42) {
		return false
	}
	// Class-qualified writes use the declaring component's API as well as the
	// caller's. The resolved owner may differ from the receiver through inheritance.
	if typeReceiver && !strings.EqualFold(target.owner, typ.Name) {
		owner, ok := model.lookupName(target.owner)
		return ok && apexversion.Before(cmp.Or(owner.requestedAPIVersion, owner.effectiveAPIVersion), 42)
	}
	// Before API 42, a static getter can initialize its own backing value through
	// an unqualified assignment. The existing accessor body context retains the
	// property name as "property.get" and its declaring component API version.
	return unqualified && strings.EqualFold(target.owner, typ.Name) &&
		strings.EqualFold(member.Name, target.member.Name+".get") && hasModifier(member.Modifiers, "static")
}

func typeContractPropertyHasAccessor(member typesys.MemberSymbol, kind string) bool {
	if len(member.Accessors) == 0 {
		return true
	}
	for _, accessor := range member.Accessors {
		if strings.EqualFold(accessor.Kind, kind) {
			return true
		}
	}
	return false
}

// semaIteratorCastCompatible reports whether a cast between two typed
// Iterators compiles. Native H1XC9-A@62.0/67.0: (Iterator<Integer>) of an
// Iterator<String> local compiles and runs; the run-time check names only
// System.Iterator (H1XC8-A). Assignment between them stays rejected (M1 I101).
func semaIteratorCastCompatible(target, value string) bool {
	targetBase, targetArgs := semaGenericBaseAndArgs(semaCanonicalPlatformAlias(target))
	valueBase, valueArgs := semaGenericBaseAndArgs(semaCanonicalPlatformAlias(value))
	return len(targetArgs) == 1 && len(valueArgs) == 1 && sameSemaSignatureType(targetBase, "Iterator") && sameSemaSignatureType(valueBase, "Iterator")
}

func dateOperandDiagnosticMessage(left string) string {
	switch {
	case strings.EqualFold(left, "Date"):
		return "Date expressions must use Integer or Long"
	case strings.EqualFold(left, "Datetime"):
		return "Date/time expressions must use Integer or Double or Decimal"
	default:
		return ""
	}
}

// The source contract scans can reject most files before matching. Each
// match function first checks a necessary condition that a byte scan can
// establish and only then runs the pattern, so the result is the pattern's.

func typeContractSafeAssignmentMatches(source string) [][]int {
	if !strings.Contains(source, "?.") {
		return nil
	}
	return typeContractSafeAssignment.FindAllStringIndex(source, -1)
}

func typeContractIntegerLiteralMatches(source string) [][]int {
	run := 0
	for i := 0; i < len(source); i++ {
		if source[i] >= '0' && source[i] <= '9' {
			run++
			if run >= 10 {
				return typeContractIntegerLiteral.FindAllStringIndex(source, -1)
			}
			continue
		}
		run = 0
	}
	return nil
}

func typeContractScientificLiteralMatches(source string) [][]int {
	for i := 1; i+1 < len(source); i++ {
		if source[i] != 'e' && source[i] != 'E' || !typeContractDigit(source[i-1]) {
			continue
		}
		next := source[i+1]
		if typeContractDigit(next) || (next == '+' || next == '-') && i+2 < len(source) && typeContractDigit(source[i+2]) {
			return typeContractScientificLiteral.FindAllStringIndex(source, -1)
		}
	}
	return nil
}

func typeContractDigit(value byte) bool {
	return value >= '0' && value <= '9'
}

func typeContractRawCollectionConstructorMatches(source string) [][]int {
	for from := 0; ; {
		at := strings.IndexByte(source[from:], '(')
		if at < 0 {
			return nil
		}
		at += from
		from = at + 1
		close := at + 1
		for close < len(source) && typeContractSpace(source[close]) {
			close++
		}
		if close == len(source) || source[close] != ')' {
			continue
		}
		end := at
		for end > 0 && typeContractSpace(source[end-1]) {
			end--
		}
		for _, word := range [...]string{"map", "set", "list"} {
			if typeContractFoldSuffix(source[:end], word) && typeContractFollowsNew(source[:end], word) {
				return typeContractRawCollectionConstructor.FindAllStringIndex(source, -1)
			}
		}
	}
}

// typeContractFollowsNew reports whether the word that ends text comes after
// "new" and a space, as the pattern asks. getList() does not.
func typeContractFollowsNew(text, word string) bool {
	start := len(text)
	for range word {
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	spaces := start
	for spaces > 0 && typeContractSpace(text[spaces-1]) {
		spaces--
	}
	return spaces < start && typeContractFoldSuffix(text[:spaces], "new")
}

// typeContractFoldSuffix reports whether text ends with word under the same
// simple case folding the (?i) pattern applies, counted in characters.
func typeContractFoldSuffix(text, word string) bool {
	start := len(text)
	for range word {
		if start == 0 {
			return false
		}
		_, size := utf8.DecodeLastRuneInString(text[:start])
		start -= size
	}
	return strings.EqualFold(text[start:], word)
}

// typeContractSpace matches the patterns' \s class: RE2 Perl whitespace.
func typeContractSpace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\f' || value == '\r'
}
