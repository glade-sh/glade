package sema

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

type irStatementContext struct {
	loopDepth   int
	switchDepth int
	blockDepth  int
}

func checkCustomExceptionNames(index typesys.Index, model *semaTypeMemberView) []diagnostic.Diagnostic {
	return checkExceptionDeclarationsWithView(index, model)
}

func (a *Analyzer) checkIRStatementContracts(typ typesys.TypeSymbol, member typesys.MemberSymbol, instructions []ir.Instruction, scope irSemaScope, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	nativeReturnReachability := typeUsesAPIVersionAtLeast(typ, 50)
	anonymous := scope.anonymous
	// Saved classes and anonymous Apex use the native throw and try exit rules at
	// API 50. See testdata/throw_successor/org.tsv, and in internal/apextest
	// testdata/conformance/unreachable_statement/deploy.tsv and
	// testdata/conformance/throw_reachability/org.tsv.
	nativeReachability := typeUsesAPIVersionAtLeast(typ, 62) ||
		nativeReturnReachability && (anonymous || typ.Kind == apexast.DeclarationClass &&
			(member.Kind == apexast.DeclarationMethod || member.Kind == apexast.DeclarationConstructor || hasModifier(member.Modifiers, semaTriggerMethodModifier)))
	// The API 40 and 41 scratch controls accept a direct throw successor.
	nativeThrowReachability := nativeReachability && apexversion.AtLeast(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion), 50)
	var getterAPI int
	if !anonymous {
		getterAPI = semaGetterSourceAPI(typ, member)
	}
	scope = cloneIRStatementScope(scope)
	var diagnostics []diagnostic.Diagnostic
	var walk func([]ir.Instruction, irStatementContext, *irSemaScope)
	walk = func(items []ir.Instruction, context irStatementContext, currentScope *irSemaScope) {
		context.blockDepth++
		terminated, nativeExit, reported := false, false, false
		for i, inst := range items {
			// Anonymous top-level successors are accepted. A direct throw
			// inside a nested block still makes its successor unreachable.
			unreachable := terminated
			getterReturn := inst.Op == ir.OpReturn && i > 0 && getterAPI >= 20 && getterAPI < 62
			if getterReturn {
				// Source APIs 20–41 accept the trailing return. From 42 on,
				// a direct throw also makes the following return unreachable.
				switch items[i-1].Op {
				case ir.OpIf, ir.OpReturn:
					unreachable = terminated && !semaLegacyGetterReturnAPI(getterAPI)
				case ir.OpThrow:
					unreachable = !semaLegacyGetterReturnAPI(getterAPI)
				}
			}
			if inst.Op == ir.OpBreak && context.loopDepth == 0 && context.switchDepth == 0 && (!unreachable || nativeReturnReachability) {
				d := statementContractDiagnostic(typ, member, "break is only valid inside a loop or switch", bodyOffset+inst.Pos, source)
				if nativeReturnReachability {
					d.NativeMessage = "Break statement must be in loop"
				}
				diagnostics = append(diagnostics, d)
			}
			if unreachable {
				native := nativeExit || getterReturn
				if !native || !reported {
					d := statementContractDiagnostic(typ, member, "instruction is unreachable", bodyOffset+inst.Pos, source)
					if native {
						d.NativeMessage = "Unreachable statement"
					}
					diagnostics = append(diagnostics, d)
				}
				reported = true
				if !native {
					continue
				}
				// Native names the first unreachable statement of a list once
				// and still checks what the unreachable statements hold.
				// NATIVE unreachable_statement/deploy.tsv HgR04, HgR09, HgR10, HgR11.
			}
			switch inst.Op {
			case ir.OpContinue:
				if context.loopDepth == 0 {
					diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "continue is only valid inside a loop", bodyOffset+inst.Pos, source))
				}
			case ir.OpThrow:
				thrownType := a.inferIRExprType(inst.Expr, *currentScope, model, typ.Name)
				if thrownType != "" && !semaAssignableToType("Exception", thrownType, model) {
					d := statementContractDiagnostic(typ, member, "throw requires an Exception value", bodyOffset+inst.Pos, source)
					d.NativeMessage = "Throw expression must be of type exception: " + thrownType
					diagnostics = append(diagnostics, d)
				}
			case ir.OpSwitch:
				if a.hiddenValue(inst.Expr, *currentScope, model) {
					break // Only the selector is reported.
				}
				selectorType := a.inferIRExprType(inst.Expr, *currentScope, model, typ.Name)
				selectorType = semaResolveSwitchSelectorType(selectorType, typ.Name, model)
				if selectorType != "" && !semaSupportedSwitchSelector(selectorType, model) {
					diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, fmt.Sprintf("switch does not support %s selectors", selectorType), bodyOffset+inst.Pos, source))
				}
				seenCaseValues := make(map[string]bool)
				seenElse := false
				for _, switchCase := range inst.Cases {
					if seenElse {
						diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "when else must be the final switch branch", bodyOffset+switchCase.Pos, source))
					}
					if switchCase.Else {
						seenElse = true
					}
					for _, caseExpr := range switchCase.Exprs {
						if caseType, _, typeCase := irSwitchTypeCase(caseExpr); typeCase {
							key := "__typecase:" + normalizeName(caseType)
							if seenCaseValues[key] {
								diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "duplicate switch branch type", bodyOffset+switchCase.Pos, source))
							}
							seenCaseValues[key] = true
							if selectorType != "" && !semaSwitchTypeCaseCompatible(selectorType, caseType, model) {
								diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, fmt.Sprintf("switch type branch %s is incompatible with selector type %s", caseType, selectorType), bodyOffset+switchCase.Pos, source))
							}
							continue
						}
						if !semaSwitchValueCaseAllowed(selectorType, caseExpr, model) {
							diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "switch branch must be a literal or enum constant", bodyOffset+switchCase.Pos, source))
							continue
						}
						caseType := semaSwitchSelectorEnumCaseType(selectorType, caseExpr, model)
						if caseType == "" {
							caseType = a.inferIRExprType(caseExpr, *currentScope, model, typ.Name)
						}
						if selectorType != "" && caseType != "" && !semaSwitchCaseTypeCompatible(selectorType, caseType, model) {
							diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, fmt.Sprintf("switch branch type %s is incompatible with selector type %s", caseType, selectorType), bodyOffset+switchCase.Pos, source))
						}
						key := semaSwitchCaseValueKey(selectorType, caseExpr)
						if key != "::" && seenCaseValues[key] {
							diagnostics = append(diagnostics, statementContractDiagnostic(typ, member, "duplicate switch branch value", bodyOffset+switchCase.Pos, source))
						}
						seenCaseValues[key] = true
					}
					caseScope := *currentScope
					caseScope.push()
					for _, caseExpr := range switchCase.Exprs {
						if caseType, binding, ok := irSwitchTypeCase(caseExpr); ok {
							caseScope.declare(binding, resolveNestedTypeReference(model, typ.Name, caseType))
						}
					}
					walk(switchCase.Body, irStatementContext{loopDepth: context.loopDepth, switchDepth: context.switchDepth + 1, blockDepth: context.blockDepth}, &caseScope)
				}
			case ir.OpWhile, ir.OpDoWhile, ir.OpFor, ir.OpForEach:
				loopScope := *currentScope
				loopScope.push()
				if inst.Op == ir.OpFor {
					inits := inst.Inits
					if len(inits) == 0 && inst.Init != nil {
						inits = []ir.Instruction{*inst.Init}
					}
					walk(inits, context, &loopScope)
				} else if inst.Op == ir.OpForEach {
					a.declareHiddenVariable(typ, &loopScope, inst.Name, inst.Type, model)
				}
				walk(inst.Then, irStatementContext{loopDepth: context.loopDepth + 1, switchDepth: context.switchDepth, blockDepth: context.blockDepth}, &loopScope)
			case ir.OpIf:
				thenScope := *currentScope
				thenScope.push()
				walk(inst.Then, context, &thenScope)
				elseScope := *currentScope
				elseScope.push()
				walk(inst.Else, context, &elseScope)
			case ir.OpTry:
				tryScope := *currentScope
				tryScope.push()
				if !nativeReachability {
					diagnostics = append(diagnostics, a.capturedTryThrowSuccessor(typ, member, inst.Then, tryScope, bodyOffset, source, model)...)
				}
				walk(inst.Then, context, &tryScope)
				seenCatchTypes := make(map[string]bool)
				var priorCatchTypes []string
				for _, catchClause := range catchClauses(inst) {
					var block *diagnostic.Position
					if !currentScope.anonymous {
						block = catchBlockPosition(source, bodyOffset+catchClause.Pos)
					}
					for _, catchType := range catchClause.Types {
						key := normalizeName(catchType)
						if seenCatchTypes[key] {
							d := statementContractDiagnostic(typ, member, "duplicate catch type", bodyOffset+catchClause.Pos, source)
							d.NativeMessage = "Exception type already caught: " + exceptionDiagnosticType(resolveNestedTypeReference(model, typ.Name, catchType), model)
							d.NativePosition = block
							diagnostics = append(diagnostics, d)
						}
						seenCatchTypes[key] = true
						resolvedCatch := resolveNestedTypeReference(model, typ.Name, catchType)
						if semaCrossNamespaceSourceMismatch(a, model, typ.Name, catchType) {
							message := "Invalid type: " + catchType
							d := statementContractDiagnostic(typ, member, message, bodyOffset+catchClause.Pos, source)
							d.Code = "GLADESEMA006"
							d.NativeMessage = message
							d.NativePosition = block
							diagnostics = append(diagnostics, d)
							continue
						}
						deferredCatch := semaUnknownExternalType(model, resolvedCatch) &&
							semaTypeReferenceKnownAtVersion(a, model, typ.Name, catchType, typ.EffectiveAPIVersion)
						if !deferredCatch && !semaAssignableToType("Exception", catchType, model) {
							d := statementContractDiagnostic(typ, member, "catch requires an Exception type", bodyOffset+catchClause.Pos, source)
							d.NativeMessage = "Catch block variable must be of type exception: " + catchType
							if message, hidden := a.hiddenVariableType(model, typ, catchType); hidden {
								d.NativeMessage = "Catch block variable must be of type exception: " + hiddenTypeName(message)
							}
							d.NativePosition = block
							diagnostics = append(diagnostics, d)
						}
						for _, prior := range priorCatchTypes {
							if semaAssignableToType(prior, catchType, model) {
								d := statementContractDiagnostic(typ, member, "catch type is already covered by an earlier catch", bodyOffset+catchClause.Pos, source)
								d.NativeMessage = "Exception type already caught: " + exceptionDiagnosticType(resolveNestedTypeReference(model, typ.Name, catchType), model)
								d.NativePosition = block
								diagnostics = append(diagnostics, d)
								break
							}
						}
						priorCatchTypes = append(priorCatchTypes, catchType)
					}
					catchScope := *currentScope
					catchScope.push()
					if catchClause.Name != "" {
						catchType := "Exception"
						if len(catchClause.Types) > 0 {
							catchType = catchClause.Types[0]
						}
						a.declareHiddenVariable(typ, &catchScope, catchClause.Name, catchType, model)
					}
					walk(catchClause.Body, context, &catchScope)
				}
				finallyScope := *currentScope
				finallyScope.push()
				walk(inst.Finally, context, &finallyScope)
			case ir.OpBlock, ir.OpRunAs:
				blockScope := *currentScope
				blockScope.push()
				walk(inst.Then, context, &blockScope)
			case ir.OpDeclGroup:
				walk(inst.Then, context, currentScope)
			}
			if inst.Op == ir.OpDeclare {
				a.declareHiddenVariable(typ, currentScope, inst.Name, inst.Type, model)
			}
			terminates := irInstructionTerminates(inst)
			if inst.Op == ir.OpTry && !nativeReachability {
				terminates = len(inst.Finally) > 0 && (terminates || irInstructionsTerminate(inst.Finally))
			}
			if terminates && (inst.Op != ir.OpThrow || nativeThrowReachability) {
				// The return and conditional-return controls cover API 50 onward.
				nativeExit = nativeReachability || nativeReturnReachability && (inst.Op == ir.OpReturn || inst.Op == ir.OpIf)
				terminated = !anonymous || !nativeExit || (inst.Op == ir.OpThrow && context.blockDepth > 1)
				if semaTriggerStatements(member) && context.blockDepth == 1 && (inst.Op == ir.OpReturn || inst.Op == ir.OpThrow) {
					// NATIVE returnThen, throwThen internal/apextest/testdata/conformance/trigger-methods/compile.tsv deploy 50.0, 62.0, 67.0, 68.0
					terminated = false
				}
			}
		}
	}
	walk(instructions, irStatementContext{}, &scope)
	return diagnostics
}

// Accessors are analyzed as methods named <property>.get or <property>.set.
func semaGetterSourceAPI(typ typesys.TypeSymbol, member typesys.MemberSymbol) int {
	if len(member.Accessors) == 0 || !strings.HasSuffix(member.Name, ".get") {
		return 0
	}
	api, _ := apexversion.Major(cmp.Or(typ.RequestedAPIVersion, typ.EffectiveAPIVersion))
	return api
}

func semaLegacyGetterReturnAPI(api int) bool {
	return api >= 20 && api < 42
}

func cloneIRStatementScope(scope irSemaScope) irSemaScope {
	clone := irSemaScope{frames: make([]map[string]irSemaBinding, len(scope.frames)), flatMemo: &irSemaScopeFlatMemo{}, flatVersion: new(uint64)}
	for index, frame := range scope.frames {
		clone.frames[index] = make(map[string]irSemaBinding, len(frame))
		for name, binding := range frame {
			clone.frames[index][name] = binding
		}
	}
	return clone
}

func semaResolveSwitchSelectorType(typeName, owner string, model *semaTypeMemberView) string {
	if typeName == "" {
		return typeName
	}
	resolved := resolveNestedTypeName(model, owner, typeName)
	if model.has(normalizeName(resolved)) {
		return resolved
	}
	if model.has(normalizeName(typeName)) {
		return typeName
	}
	return typeName
}

func semaSupportedSwitchSelector(typeName string, model *semaTypeMemberView) bool {
	if semaExplicitPlatformEnumType(typeName) {
		return true
	}
	typeName = semaCanonicalPlatformAlias(typeName)
	switch strings.ToLower(strings.TrimSpace(typeName)) {
	case "integer", "int", "long", "string":
		return true
	}
	if isSemaSObjectLike(typeName, model) {
		return true
	}
	if members, ok := model.lookup(normalizeName(typeName)); ok {
		return members.kind == apexast.DeclarationEnum
	}
	return false
}

func semaSwitchCaseTypeCompatible(selectorType, caseType string, model *semaTypeMemberView) bool {
	if strings.EqualFold(strings.TrimSpace(caseType), "null") {
		return true
	}
	selector := strings.ToLower(strings.TrimSpace(selectorType))
	branch := strings.ToLower(strings.TrimSpace(caseType))
	switch selector {
	case "integer", "int":
		return branch == "integer" || branch == "int"
	case "long":
		return branch == "integer" || branch == "int" || branch == "long"
	}
	return semaAssignableToType(selectorType, caseType, model)
}

func semaSwitchTypeCaseCompatible(selectorType, caseType string, model *semaTypeMemberView) bool {
	if !isSemaSObjectLike(selectorType, model) || !isSemaSObjectLike(caseType, model) {
		return false
	}
	return semaAssignableToType(selectorType, caseType, model) || semaAssignableToType(caseType, selectorType, model)
}

func semaSwitchValueCaseAllowed(selectorType string, expr ir.Expr, model *semaTypeMemberView) bool {
	if expr.Kind == ir.ExprLiteral {
		return true
	}
	// Apex represents a negative integer case (for example, -1) as a unary
	// expression over an integer literal. Salesforce treats that as a literal
	// case value, too.
	if expr.Kind == ir.ExprUnary && expr.Operator == "-" && expr.Left != nil && expr.Left.Kind == ir.ExprLiteral {
		return strings.EqualFold(strings.TrimSpace(selectorType), "Integer") || strings.EqualFold(strings.TrimSpace(selectorType), "Long")
	}
	if expr.Kind != ir.ExprVariable || selectorType == "" {
		return false
	}
	if semaExplicitPlatformEnumType(selectorType) {
		return semaStandardPlatformEnumValue(semaCanonicalPlatformAlias(selectorType), expr.Name)
	}
	selectorType = semaCanonicalPlatformAlias(selectorType)
	if enumType := semaEnumValuePathType(model, expr.Name); enumType != "" {
		return sameSemaSignatureType(selectorType, enumType)
	}
	members, ok := model.lookup(normalizeName(selectorType))
	if !ok || members.kind != apexast.DeclarationEnum {
		return false
	}
	if members.enumValuesUnknown {
		return true
	}
	field, ok := semaResolveField(model, selectorType, expr.Name, make(map[string]bool))
	return ok &&
		(field.member.Kind == apexast.DeclarationField || field.member.Kind == apexast.DeclarationProperty) &&
		hasModifier(field.member.Modifiers, "static")
}

func semaSwitchCaseValueKey(selectorType string, expr ir.Expr) string {
	if expr.Kind == ir.ExprUnary {
		operand := ""
		if expr.Left != nil {
			operand = semaSwitchCaseValueKey(selectorType, *expr.Left)
		}
		return normalizeName(strings.TrimSpace(string(expr.Kind) + ":" + expr.Operator + ":" + operand))
	}
	if expr.Kind == ir.ExprLiteral && strings.EqualFold(strings.TrimSpace(selectorType), "String") {
		return string(expr.Kind) + ":" + strings.TrimSpace(expr.Value) + ":" + expr.Name
	}
	return normalizeName(strings.TrimSpace(string(expr.Kind) + ":" + expr.Value + ":" + expr.Name))
}

func semaSwitchSelectorEnumCaseType(selectorType string, expr ir.Expr, model *semaTypeMemberView) string {
	if expr.Kind != ir.ExprVariable {
		return ""
	}
	if semaExplicitPlatformEnumType(selectorType) {
		if semaStandardPlatformEnumValue(semaCanonicalPlatformAlias(selectorType), expr.Name) {
			return selectorType
		}
		return ""
	}
	selectorType = semaCanonicalPlatformAlias(selectorType)
	members, ok := model.lookup(normalizeName(selectorType))
	if !ok || members.kind != apexast.DeclarationEnum {
		return ""
	}
	if members.enumValuesUnknown {
		return selectorType
	}
	field, ok := semaResolveField(model, selectorType, expr.Name, make(map[string]bool))
	if !ok || !hasModifier(field.member.Modifiers, "static") {
		return ""
	}
	return selectorType
}

func statementContractDiagnostic(typ typesys.TypeSymbol, member typesys.MemberSymbol, detail string, start int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{
		Severity: diagnostic.Error,
		Code:     "GLADESEMA030",
		Message:  fmt.Sprintf("%s %q has invalid statement: %s", member.Kind, member.Name, detail),
		File:     typ.File,
		Range:    semaRange(source, start, start+1),
	}
}
