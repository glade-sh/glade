package vm

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/trace"
)

type UIInvocationResult struct {
	Framework    string         `json:"framework"`
	ClassName    string         `json:"className"`
	MethodName   string         `json:"methodName"`
	Success      bool           `json:"success"`
	ReturnValue  any            `json:"returnValue,omitempty"`
	PageMessages []any          `json:"pageMessages,omitempty"`
	Error        *UIActionError `json:"error,omitempty"`
	Trace        []trace.Event  `json:"trace,omitempty"`
}

type UIActionError struct {
	Code    string `json:"code,omitempty"`
	Type    string `json:"type,omitempty"`
	Message string `json:"message"`
	cause   error
}

// ExceptionTypeName qualifies known platform exceptions while preserving the
// declared names of custom exceptions, whether top-level or nested.
func (err *UIActionError) ExceptionTypeName() string {
	if err == nil {
		return ""
	}
	return exceptionQualifiedTypeName(err.Type)
}

func (vm *VM) InvokeAuraAction(className, methodName string, params map[string]any) (UIInvocationResult, error) {
	return vm.invokeUIAction("aura", className, methodName, params, true)
}

func (vm *VM) InvokeLWCMethod(className, methodName string, params map[string]any) (UIInvocationResult, error) {
	return vm.invokeUIAction("lwc", className, methodName, params, true)
}

// ValidateLWCMethod resolves the target and converts its parameters without
// initializing the class or executing the action.
func (vm *VM) ValidateLWCMethod(className, methodName string, params map[string]any) (UIInvocationResult, error) {
	return vm.invokeUIAction("lwc", className, methodName, params, false)
}

func (vm *VM) InvokeVisualforceAction(className, methodName, pageURL string, params map[string]string) (out UIInvocationResult, err error) {
	defer vm.BeginReportTransaction()()
	defer recoverJSONConversionUIResult(&out, &err)
	out = UIInvocationResult{Framework: "visualforce", ClassName: className, MethodName: methodName}
	if strings.TrimSpace(className) == "" || strings.TrimSpace(methodName) == "" {
		out.Success = false
		out.Error = &UIActionError{Type: "UnsupportedFeature", Message: "Visualforce action requires controller class and method"}
		return out, nil
	}
	method, ok := vm.resolveInstanceMethod(className, methodName)
	if !ok || method.IsStatic || len(method.Params) != 0 {
		out.Success = false
		out.Error = &UIActionError{Type: "UnsupportedFeature", Message: fmt.Sprintf("no instance Visualforce action %s.%s accepts zero arguments", className, methodName)}
		return out, nil
	}
	if strings.TrimSpace(pageURL) == "" {
		pageURL = "/apex/current"
	}
	vm.pageMessages = nil
	vm.currentPage = vm.newPageReference(pageURL)
	if len(params) > 0 {
		mergeCurrentPageStringParams(vm.currentPage, params)
	}
	result := &Result{TraceFormat: trace.FormatChromeTraceEvent, traceEnabled: true}
	appendVisualforceTrace(result, "current_page", map[string]any{
		"className":  className,
		"methodName": methodName,
		"page":       tracePageReference(vm.currentPage),
	})
	constructStart, constructStartedAt := traceSpanStart(result)
	appendVisualforceTrace(result, "controller.construct.start", map[string]any{
		"className": className,
	})
	controller, err := vm.constructValue(className, nil, nil, result)
	if err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		appendVisualforceTrace(result, "controller.construct.error", map[string]any{
			"className": className,
			"error":     out.Error.Message,
			"errorType": out.Error.Type,
		})
		appendDurationTrace(result, "apex.visualforce.controller.construct", "apex.visualforce", constructStart, traceDurationSince(constructStartedAt), map[string]any{
			"className": className,
			"error":     out.Error.Message,
			"errorType": out.Error.Type,
		})
		out.Trace = result.Trace
		return out, nil
	}
	appendVisualforceTrace(result, "controller.construct.complete", map[string]any{
		"className": className,
	})
	appendDurationTrace(result, "apex.visualforce.controller.construct", "apex.visualforce", constructStart, traceDurationSince(constructStartedAt), map[string]any{
		"className": className,
	})
	actionStart, actionStartedAt := traceSpanStart(result)
	appendVisualforceTrace(result, "action.invoke", map[string]any{
		"className":  className,
		"methodName": methodName,
		"page":       tracePageReference(vm.currentPage),
	})
	value, err := vm.callMethodWithReceiver(method, controller, nil, result)
	out.PageMessages = jsonListFromValues(vm.pageMessages)
	if err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		appendVisualforceTrace(result, "action.error", map[string]any{
			"className":         className,
			"methodName":        methodName,
			"error":             out.Error.Message,
			"errorType":         out.Error.Type,
			"pageMessageCount":  len(out.PageMessages),
			"pageMessages":      out.PageMessages,
			"currentPage":       tracePageReference(vm.currentPage),
			"controllerCreated": true,
		})
		appendDurationTrace(result, "apex.visualforce.action", "apex.visualforce", actionStart, traceDurationSince(actionStartedAt), map[string]any{
			"className":        className,
			"methodName":       methodName,
			"error":            out.Error.Message,
			"errorType":        out.Error.Type,
			"pageMessageCount": len(out.PageMessages),
		})
		out.Trace = result.Trace
		return out, nil
	}
	out.Success = true
	out.ReturnValue = plainUIJSON(jsonFromValue(value, false))
	completeArgs := map[string]any{
		"className":        className,
		"methodName":       methodName,
		"returnValue":      out.ReturnValue,
		"pageMessageCount": len(out.PageMessages),
		"currentPage":      tracePageReference(vm.currentPage),
	}
	if value.Kind == ValueObject && value.Type == "PageReference" {
		completeArgs["pageReference"] = tracePageReference(value)
	}
	if len(out.PageMessages) > 0 {
		completeArgs["pageMessages"] = out.PageMessages
	}
	appendVisualforceTrace(result, "action.complete", completeArgs)
	appendDurationTrace(result, "apex.visualforce.action", "apex.visualforce", actionStart, traceDurationSince(actionStartedAt), completeArgs)
	out.Trace = result.Trace
	return out, nil
}

func (vm *VM) InvokeVisualforceActionOnController(controller Value, className, methodName, pageURL string, params map[string]string) (_ Value, _ Value, out UIInvocationResult, err error) {
	defer vm.BeginReportTransaction()()
	defer recoverJSONConversionUIResult(&out, &err)
	vm.registerSObjectAliasRecord(controller)
	out = UIInvocationResult{Framework: "visualforce", ClassName: className, MethodName: methodName}
	if strings.TrimSpace(className) == "" || strings.TrimSpace(methodName) == "" {
		out.Success = false
		out.Error = &UIActionError{Type: "UnsupportedFeature", Message: "Visualforce action requires controller class and method"}
		return Null, controller, out, nil
	}
	if strings.TrimSpace(pageURL) == "" {
		pageURL = "/apex/current"
	}
	// A bound action shares its request's messages with constructors and setters.
	headers := vm.currentPage.Fields["headers"]
	vm.currentPage = vm.newPageReference(pageURL)
	// Invoking a bound action stays in the same HTTP request. Retain its
	// header map identity, including explicit response writes made earlier.
	if headers.Kind == ValueMap && headers.Runtime == "pagereference-headers" {
		vm.currentPage.Fields["headers"] = headers
	}
	if len(params) > 0 {
		mergeCurrentPageStringParams(vm.currentPage, params)
	}
	result := &Result{TraceFormat: trace.FormatChromeTraceEvent, traceEnabled: true}
	if strings.EqualFold(className, "ApexPages.StandardController") || strings.EqualFold(className, "ApexPages.StandardSetController") {
		appendVisualforceTrace(result, "action.invoke", map[string]any{
			"className":  className,
			"methodName": methodName,
			"page":       tracePageReference(vm.currentPage),
			"bound":      true,
		})
		var value Value
		var updated Value
		var handled bool
		var err error
		if strings.EqualFold(className, "ApexPages.StandardSetController") {
			value, updated, _, handled, err = vm.callStandardSetControllerMember(controller, methodName, nil, result)
		} else {
			value, updated, _, handled, err = vm.callStandardControllerMember(controller, methodName, nil, result)
		}
		out.PageMessages = jsonListFromValues(vm.pageMessages)
		if err != nil {
			out.Success = false
			out.Error = uiInvocationError(err)
			out.Trace = result.Trace
			return value, updated, out, nil
		}
		if !handled {
			out.Success = false
			out.Error = &UIActionError{Type: "UnsupportedFeature", Message: fmt.Sprintf("no standard Visualforce action %s accepts zero arguments", methodName)}
			out.Trace = result.Trace
			return Null, controller, out, nil
		}
		out.Success = true
		out.ReturnValue = plainUIJSON(jsonFromValue(value, false))
		appendVisualforceTrace(result, "action.complete", map[string]any{
			"className":        className,
			"methodName":       methodName,
			"returnValue":      out.ReturnValue,
			"pageMessageCount": len(out.PageMessages),
			"pageMessages":     out.PageMessages,
			"currentPage":      tracePageReference(vm.currentPage),
			"bound":            true,
		})
		out.Trace = result.Trace
		return value, updated, out, nil
	}
	method, ok := vm.resolveInstanceMethod(className, methodName)
	if !ok || method.IsStatic || len(method.Params) != 0 {
		out.Success = false
		out.Error = &UIActionError{Type: "UnsupportedFeature", Message: fmt.Sprintf("no instance Visualforce action %s.%s accepts zero arguments", className, methodName)}
		return Null, controller, out, nil
	}
	if err := vm.checkMemberAccess(method.ClassName, method.Access, method.Name, method.Modifiers); err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		return Null, controller, out, nil
	}
	appendVisualforceTrace(result, "action.invoke", map[string]any{
		"className":  className,
		"methodName": methodName,
		"page":       tracePageReference(vm.currentPage),
		"bound":      true,
	})
	value, err := vm.callMethodWithReceiver(method, controller, nil, result)
	out.PageMessages = jsonListFromValues(vm.pageMessages)
	if err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		appendVisualforceTrace(result, "action.error", map[string]any{
			"className":        className,
			"methodName":       methodName,
			"error":            out.Error.Message,
			"errorType":        out.Error.Type,
			"pageMessageCount": len(out.PageMessages),
			"pageMessages":     out.PageMessages,
			"currentPage":      tracePageReference(vm.currentPage),
			"bound":            true,
		})
		out.Trace = result.Trace
		return value, controller, out, nil
	}
	out.Success = true
	out.ReturnValue = plainUIJSON(jsonFromValue(value, false))
	appendVisualforceTrace(result, "action.complete", map[string]any{
		"className":        className,
		"methodName":       methodName,
		"returnValue":      out.ReturnValue,
		"pageMessageCount": len(out.PageMessages),
		"pageMessages":     out.PageMessages,
		"currentPage":      tracePageReference(vm.currentPage),
		"bound":            true,
	})
	out.Trace = result.Trace
	return value, controller, out, nil
}

func mergeCurrentPageStringParams(page Value, params map[string]string) {
	if len(params) == 0 || page.Kind != ValueObject {
		return
	}
	pageParams, ok := page.Fields["parameters"]
	if !ok || pageParams.Kind != ValueMap {
		pageParams = typedMap("Map<String,String>")
		page.Fields["parameters"] = pageParams
	}
	names := make([]string, 0, len(params))
	for name := range params {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		pageParams.Coll.GetMap()[mapKey(String(name))] = String(params[name])
		if pageParams.Coll.GetMapKeys() != nil {
			pageParams.Coll.GetMapKeys()[mapKey(String(name))] = String(name)
		}
	}
	page.Fields["parameters"] = pageParams
}

func (vm *VM) invokeUIAction(framework, className, methodName string, params map[string]any, execute bool) (out UIInvocationResult, err error) {
	previousExceptionContext := vm.uiExceptionContext
	vm.uiExceptionContext = true
	defer func() { vm.uiExceptionContext = previousExceptionContext }()
	defer vm.BeginReportTransaction()()
	defer recoverJSONConversionUIResult(&out, &err)
	out = UIInvocationResult{Framework: framework, ClassName: className, MethodName: methodName}
	callerEntrySharing := vm.entrySharingMode
	vm.entrySharingMode = "with sharing"
	defer func() { vm.entrySharingMode = callerEntrySharing }()
	lwc := framework == "lwc"
	method, args, err := vm.resolveUIAction(className, methodName, params, lwc)
	if err != nil {
		var diagnostic *UIActionDiagnosticError
		if errors.As(err, &diagnostic) {
			out.Success = false
			out.Error = &UIActionError{Code: diagnostic.Code, Type: diagnostic.Type, Message: diagnostic.Message}
			return out, nil
		}
		out.Success = false
		out.Error = &UIActionError{Type: "UnsupportedFeature", Message: err.Error()}
		return out, nil
	}
	if !execute {
		out.Success = true
		return out, nil
	}
	if err := vm.ensureClassInitialized(method.ClassName); err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		return out, nil
	}
	result := &Result{TraceFormat: trace.FormatChromeTraceEvent, traceEnabled: true}
	value, err := vm.callMethod(method, args, result)
	out.Trace = result.Trace
	if err != nil {
		out.Success = false
		out.Error = uiInvocationError(err)
		return out, nil
	}
	out.Success = true
	if lwc {
		defer recoverLWCGetterStackFailure(&out, &err)
		out.ReturnValue = vm.lwcJSONFromValue(value)
	} else {
		out.ReturnValue = auraActionReturnValue(value, method.APIVersion)
	}
	return out, nil
}

func auraActionReturnValue(value Value, api string) any {
	if value.Kind == ValueObject && value.Type == "Database.PaginationCursor" && value.nativePaginationCursor &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(api) {
		// A 12-character base-62 suffix fits the full cursor reference.
		suffix := new(big.Int).SetUint64(value.Ref).Text(62)
		return map[string]any{"queryId": fmt.Sprintf("%s%012s", cursorQueryIDPrefix, suffix)}
	}
	return plainUIJSON(jsonFromValue(value, false))
}

func (vm *VM) resolveUIAction(className, methodName string, params map[string]any, lwc bool) (Method, []Value, error) {
	if strings.TrimSpace(className) == "" || strings.TrimSpace(methodName) == "" {
		return Method{}, nil, fmt.Errorf("UI action requires class and method")
	}
	candidates := append([]Method(nil), vm.registeredOverloads(className+"."+methodName)...)
	if len(candidates) == 0 {
		candidates = append(candidates, vm.registeredFolded(strings.ToLower(className+"."+methodName))...)
	}
	sort.SliceStable(candidates, func(i, j int) bool { return uiMethodSignature(candidates[i]) < uiMethodSignature(candidates[j]) })
	// Project runtimes can register the same declaration through both the
	// class and the method table. Check the distinct signatures in sorted order.
	singleParamAction := len(candidates) > 0 && len(candidates[0].Params) == 1 &&
		uiMethodSignature(candidates[0]) == uiMethodSignature(candidates[len(candidates)-1])
	rankedParamAction := false
	if lwc {
		candidates = historicalLightningCandidates(candidates)
		ranked := historicalLightningRankedCandidates(candidates)
		rankedParamAction = len(ranked) < len(candidates)
		candidates = ranked
	}
	var matchedMethod Method
	var matchedArgs []Value
	matched := 0
	matchedSignatures := map[string]bool{}
	var parameterErr error
	for _, method := range candidates {
		if !method.IsStatic || !methodHasAuraEnabled(method.Modifiers) {
			continue
		}
		// In lwc_param_conversion, omitting the sole argument of an Aura
		// action runs the same conversion as supplying null.
		allowMissing := lwc || (singleParamAction && len(params) == 0)
		if !allowMissing && len(method.Params) != len(params) {
			continue
		}
		args := make([]Value, 0, len(method.Params))
		ok := true
		for _, param := range method.Params {
			raw, exists := params[param.Name]
			if !exists && !allowMissing {
				ok = false
				break
			}
			typeName := vm.resolveTypeNameInClass(method.ClassName, param.Type)
			value, err := vm.lightningParameterValue(typeName, raw, method, singleParamAction, rankedParamAction, lwc)
			if err != nil {
				parameterErr = &UIActionDiagnosticError{Type: "InvalidActionParameter", Message: fmt.Sprintf("Value provided is invalid for action parameter '%s' of type '%s'", param.Name, param.Type)}
				var actionErr *UIActionDiagnosticError
				if errors.As(err, &actionErr) {
					parameterErr = actionErr
				}
				ok = false
				break
			}
			args = append(args, value)
		}
		if ok {
			signature := uiMethodSignature(method)
			if matchedSignatures[signature] {
				continue
			}
			matchedSignatures[signature] = true
			matched++
			if matched > 1 {
				return Method{}, nil, &UIActionDiagnosticError{
					Code:    "GLADELWC013",
					Type:    "UnsupportedFeature",
					Message: "overloaded AuraEnabled method unsupported",
				}
			}
			matchedMethod = method
			matchedArgs = args
		}
	}
	if matched == 1 {
		return matchedMethod, matchedArgs, nil
	}
	if parameterErr != nil {
		return Method{}, nil, parameterErr
	}
	return Method{}, nil, fmt.Errorf("no static @AuraEnabled method %s.%s accepts parameters %s", className, methodName, sortedParamNames(params))
}

// Historical Lightning actions select a unique highest-arity overload before
// binding parameters. Unknown or mixed source versions retain normal handling.
func historicalLightningCandidates(candidates []Method) []Method {
	version := ""
	maxArity := -1
	maxSignature := ""
	maxIndex := -1
	uniqueMax := false
	signatures := make(map[string]bool)
	for i, method := range candidates {
		if !method.IsStatic || !methodHasAuraEnabled(method.Modifiers) {
			continue
		}
		if strings.TrimSpace(method.APIVersion) == "" {
			return candidates
		}
		current, err := apexversion.PreserveSource(method.APIVersion)
		if err != nil || !apexversion.Before(current, 55) || (version != "" && current != version) {
			return candidates
		}
		version = current
		signature := uiMethodSignature(method)
		signatures[signature] = true
		if len(method.Params) > maxArity {
			maxArity, maxSignature, maxIndex, uniqueMax = len(method.Params), signature, i, true
		} else if len(method.Params) == maxArity && signature != maxSignature {
			uniqueMax = false
		}
	}
	if len(signatures) < 2 || !uniqueMax {
		return candidates
	}
	return []Method{candidates[maxIndex]}
}

// Apply the captured single-action conversions without using them to choose
// overloads. A historical rank winner can report record parser diagnostics
// because ranking has already selected the method before argument conversion.
func (vm *VM) lightningParameterValue(typeName string, raw any, method Method, singleParamAction, rankedParamAction, lwc bool) (Value, error) {
	api, _ := apexversion.Major(savedSourceAPIVersion(method.SavedAPIVersion, method.APIVersion))
	if text, ok := raw.(string); ok && api >= 50 && api <= 68 {
		switch strings.ToLower(typeName) {
		case "date", "system.date":
			if !singleParamAction {
				break
			}
			if strings.HasSuffix(text, "Z") {
				if instant, err := time.Parse(time.RFC3339Nano, text); err == nil {
					value := platformScalar("Date", dateLabelFromGregorian(instant))
					value.Fields[dateActionTimeField] = String(instant.Format("15:04:05"))
					return value, nil
				}
			}
			if strings.EqualFold(typeName, "System.Date") && lwcDateOnlyText(text) {
				typeName = "Date"
			}
		case "account", "schema.account":
			if !strings.EqualFold(vm.typeTokenName(typeName), "Schema.Account") {
				break
			}
			fallthrough
		case "sobject":
			if !(singleParamAction || rankedParamAction) || !lightningRecordRoute(api, method, lwc) {
				break
			}
			if text == "" && strings.EqualFold(typeName, "SObject") {
				return Null, nil
			}
			if err := lightningRecordScalarError(text); err != nil {
				return Null, err
			}
		}
	}
	// Native null List<String> parameters arrive as an empty collection; the
	// captured null List<Account> and Map<String,String> parameters stay null.
	if raw == nil && strings.EqualFold(strings.Join(strings.Fields(typeName), ""), "List<String>") {
		return typedList(typeName), nil
	}
	if value, handled, err := vm.lwcCoercedParameter(typeName, raw); handled {
		return value, err
	}
	if strings.EqualFold(typeName, "Datetime") {
		if text, ok := raw.(string); ok && !strings.HasSuffix(text, "Z") && !lwcDateOnlyText(text) {
			return Null, fmt.Errorf("LWC Datetime parameter requires UTC JSON")
		}
	}
	if fields, ok := raw.(map[string]any); ok && !strings.EqualFold(typeName, "SObject") {
		recordType, qualified := vm.explicitSchemaRecordType(typeName)
		if actual, ok := fields["sobjectType"].(string); ok && (qualified || vm.isSObjectLikeType(typeName)) {
			if !strings.EqualFold(typeName, actual) && !(qualified && strings.EqualFold(recordType, actual)) {
				// Preserve the entity mismatch as an explicit local boundary. The
				// native U# identifiers in r_serial_account_wrong_type are hosted
				// identities, not local schema identifiers.
				return Null, &UIActionDiagnosticError{Type: "InvalidActionParameter", Message: fmt.Sprintf("Mismatched entity type. Expected %s but received %s", typeName, actual)}
			}
			// The entity marker names the type; it is not a record field
			// (lwc_param_conversion Account/obj_sobj).
			raw = lwcWithoutSObjectType(fields)
		}
	}
	return vm.typedValueFromJSON(typeName, raw, false)
}

// At Apex 54 and 62 the capture exercised only non-cacheable LWC actions.
func lightningRecordRoute(api int, method Method, lwc bool) bool {
	if api != 54 && api != 62 {
		return true
	}
	for _, modifier := range method.Modifiers {
		if strings.EqualFold(baseModifierName(modifier), "AuraEnabled") {
			settings := strings.ToLower(strings.Join(strings.Fields(modifier), ""))
			return lwc && !strings.Contains(settings, "cacheable=true")
		}
	}
	return false
}

// The record parser reports the first token of a malformed word, date,
// timestamp or numeric-leading record ID (lwc_param_conversion/org.tsv).
var lightningLiteralWord = regexp.MustCompile(`^[a-zA-Z]+$`)

func lightningRecordScalarError(text string) error {
	if text == "" || json.Valid([]byte(text)) {
		return nil
	}
	label := "Invalid literal value"
	if text[0] >= '0' && text[0] <= '9' {
		_, stampErr := parseDatetimeText(text)
		if !lwcDateOnlyText(text) && !(strings.Contains(text, "T") && stampErr == nil) && !(looksLikeID(text) && !allASCIIDigits(text)) {
			return nil
		}
		label = "Could not parse a number"
		text, _, _ = strings.Cut(text, ":")
	} else if !lightningLiteralWord.MatchString(text) {
		return nil
	}
	return &UIActionDiagnosticError{Type: "InvalidActionParameter", Message: fmt.Sprintf("%s [1, 1]: '%s'", label, text)}
}

// lwcCoercedParameter applies the conversions Lightning makes before an
// @AuraEnabled method runs, where they differ from JSON.deserialize
// (lwc_param_conversion/org.tsv). Types and argument shapes the rows do not
// cover are not handled here and keep the JSON mapping.
func (vm *VM) lwcCoercedParameter(typeName string, raw any) (Value, bool, error) {
	compact := strings.ToLower(strings.Join(strings.Fields(typeName), ""))
	switch compact {
	case "boolean":
		// Every string converts; only "true" in any case is true.
		if text, ok := raw.(string); ok {
			return Bool(strings.EqualFold(text, "true")), true, nil
		}
	case "integer":
		// A string that parses but does not fit 32 bits is rejected.
		if text, ok := raw.(string); ok {
			if parsed, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64); err == nil && (parsed < -2147483648 || parsed > 2147483647) {
				return Null, true, fmt.Errorf("LWC Integer parameter out of range")
			}
		}
	case "decimal", "double":
		if text, ok := raw.(string); ok && text == "" {
			return Null, true, fmt.Errorf("LWC %s parameter requires a number", typeName)
		}
	case "list<string>":
		switch typed := raw.(type) {
		case string:
			// A JSON array text is that array; any other string is one element.
			if strings.HasPrefix(typed, "[") {
				var items []any
				if err := json.Unmarshal([]byte(typed), &items); err != nil {
					return Null, false, nil
				}
				value, err := vm.typedValueFromJSON(typeName, items, false)
				return value, true, err
			}
			value, err := vm.typedValueFromJSON(typeName, []any{typed}, false)
			return value, true, err
		case float64, json.Number, bool, map[string]any:
			return typedList(typeName), true, nil
		}
	case "object":
		switch typed := raw.(type) {
		case float64:
			return Decimal(typed), true, nil
		case json.Number:
			value, err := decimalFromText(typed.String())
			return value, err == nil, err
		case []any:
			value := valueFromJSON(typed)
			value.Type = "List<Object>"
			return value, true, nil
		}
	case "sobject":
		if fields, ok := raw.(map[string]any); ok {
			actual, _ := fields["sobjectType"].(string)
			if strings.TrimSpace(actual) == "" {
				// A record that names its type through attributes is not covered
				// by the rows and keeps the JSON mapping.
				if _, hasAttributes := fields["attributes"]; hasAttributes {
					return Null, false, nil
				}
				return Null, true, &UIActionDiagnosticError{Type: "InvalidActionParameter", Message: "Unable to read SObject"}
			}
			record := lwcWithoutSObjectType(fields)
			record["attributes"] = map[string]any{"type": actual}
			value, err := vm.sObjectValueFromJSON(record, false)
			return value, true, err
		}
	default:
		// An empty string is a null record for a concrete SObject parameter.
		if text, ok := raw.(string); ok && text == "" && vm.isSObjectLikeType(typeName) {
			return Null, true, nil
		}
	}
	return Null, false, nil
}

func lwcWithoutSObjectType(fields map[string]any) map[string]any {
	out := make(map[string]any, len(fields))
	for key, item := range fields {
		if key != "sobjectType" {
			out[key] = item
		}
	}
	return out
}

func lwcDateOnlyText(text string) bool {
	if len(text) != len("2006-01-02") {
		return false
	}
	_, err := time.Parse("2006-01-02", text)
	return err == nil
}

// The Apex action transport has its own serializer. JSON.serialize and the
// Aura/Visualforce paths retain their existing representation. Native action rows
// omit null collection entries and fields, expose only @AuraEnabled DTO members,
// emit millisecond UTC Datetimes, and retain high-precision Decimals as strings.
func (vm *VM) lwcJSONFromValue(value Value) any {
	switch value.Kind {
	case ValueDecimal:
		if !isFloatBackedDecimal(value) {
			text := decimalDisplayText(value)
			digits := strings.TrimLeft(strings.ReplaceAll(strings.TrimPrefix(text, "-"), ".", ""), "0")
			if len(digits) > 15 {
				return text
			}
		}
		return jsonFromValue(value, false)
	case ValueList, ValueSet:
		items := value.Coll.GetList()
		if value.Kind == ValueSet {
			items = value.Coll.GetSet()
		}
		out := make([]any, 0, len(items))
		for _, item := range items {
			if item.Kind != ValueNull {
				out = append(out, vm.lwcJSONFromValue(item))
			}
		}
		return out
	case ValueMap:
		out := make(map[string]any, len(value.Coll.GetMap()))
		for key, item := range value.Coll.GetMap() {
			if item.Kind != ValueNull {
				out[mapStoredKey(value, key).String()] = vm.lwcJSONFromValue(item)
			}
		}
		return out
	case ValueObject:
		if strings.EqualFold(value.Type, "Datetime") {
			if timestamp, err := parsePlatformDatetime(value); err == nil {
				return timestamp.UTC().Format("2006-01-02T15:04:05.000Z")
			}
		}
		if scalar, ok := jsonPlatformScalarFromValue(value); ok {
			return scalar
		}
		out := make(map[string]any)
		if _, ok := vm.lookupClass(value.Type); ok && !value.cmsTopicFixtureObject {
			names := vm.jsonSerializableFieldNames(value.Type)
			deferScalars := false
			if value.classInstance && value.projectClass {
				for _, name := range names {
					field, _, ok := vm.lookupField(value.Type, name)
					if ok && !field.Static && field.Getter != nil && field.Getter.File != "" && methodHasAuraEnabled(field.Modifiers) {
						deferScalars = true
						break
					}
				}
			}
			var deferred []string
			for _, name := range names {
				field, owner, ok := vm.lookupField(value.Type, name)
				if !ok || field.Static || !methodHasAuraEnabled(field.Modifiers) {
					continue
				}
				_, item, present := declaredFieldValue(value, owner, field, name)
				if field.Getter != nil {
					getterValue, err := vm.callGetter(vm.getterOwner(owner, field), field, value)
					if err != nil {
						var fault *RuntimeError
						if deferScalars && field.Getter.File != "" && errors.As(err, &fault) && fault.callStackLimit && strings.EqualFold(fault.Type, "System.LimitException") {
							panic(lwcGetterStackFailure{err: err})
						}
						continue
					}
					item, present = getterValue, true
				} else if deferScalars && present && item.Kind != ValueNull && jsonScalarFieldValue(item) {
					deferred = append(deferred, name)
					continue
				}
				if present && item.Kind != ValueNull {
					out[name] = vm.lwcJSONFromValue(item)
				}
			}
			for _, name := range deferred {
				field, owner, _ := vm.lookupField(value.Type, name)
				_, item, present := declaredFieldValue(value, owner, field, name)
				if present && item.Kind != ValueNull {
					out[name] = vm.lwcJSONFromValue(item)
				}
			}
			return out
		}
		sobject := vm.isSObjectLikeType(value.Type)
		for name, item := range value.Fields {
			if item.Kind == ValueNull {
				continue
			}
			// Native r_return_account/r_return_accounts omit constructor
			// defaults. Explicit assignments clear this marker, retaining zero
			// and false values without changing DTO or map serialization.
			if sobject && (isInternalSObjectField(name) || isDefaultedSObjectField(value, name) || name == "attributes" || name == "sobjectType") {
				continue
			}
			out[name] = vm.lwcJSONFromValue(item)
		}
		return out
	default:
		return jsonFromValue(value, false)
	}
}

// The action transport exposes a stable generic message for captured getter
// stack exhaustion. Salesforce's accompanying error identifier varies.
type lwcGetterStackFailure struct{ err error }

func recoverLWCGetterStackFailure(out *UIInvocationResult, err *error) {
	if recovered := recover(); recovered != nil {
		failure, ok := recovered.(lwcGetterStackFailure)
		if !ok {
			panic(recovered)
		}
		out.Success = false
		out.ReturnValue = nil
		out.Error = uiInvocationError(failure.err)
		out.Error.Message = "An internal server error has occurred"
		*err = nil
	}
}

type UIActionDiagnosticError struct {
	Code    string
	Type    string
	Message string
}

func (err *UIActionDiagnosticError) Error() string {
	if err == nil {
		return ""
	}
	if err.Code == "" {
		return err.Message
	}
	return err.Code + " " + err.Message
}

func methodHasAuraEnabled(modifiers []string) bool {
	for _, modifier := range modifiers {
		normalized := strings.TrimPrefix(strings.TrimSpace(modifier), "@")
		if strings.EqualFold(normalized, "AuraEnabled") || strings.HasPrefix(strings.ToLower(normalized), "auraenabled(") {
			return true
		}
	}
	return false
}

// UI actions convert return values and trace fields outside executeProgram.
// Surface the same raw-conversion exception in their existing failure result.
func recoverJSONConversionUIResult(out *UIInvocationResult, err *error) {
	if recovered := recover(); recovered != nil {
		failure, ok := recovered.(jsonConversionFailure)
		if !ok {
			panic(recovered)
		}
		out.Success = false
		out.ReturnValue = nil
		out.Error = uiInvocationError(failure.err)
		*err = nil
	}
}

func uiInvocationError(err error) *UIActionError {
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		runtime := runtimeError(thrown.value, thrown.stack)
		if runtimeErr, ok := runtime.(*RuntimeError); ok {
			return &UIActionError{Type: runtimeErr.Type, Message: runtimeErr.Message, cause: runtimeErr}
		}
	}
	var runtimeErr *RuntimeError
	if errors.As(err, &runtimeErr) {
		return &UIActionError{Type: runtimeErr.Type, Message: runtimeErr.Message, cause: runtimeErr}
	}
	return &UIActionError{Type: "RuntimeError", Message: err.Error(), cause: err}
}

func sortedParamNames(params map[string]any) []string {
	names := make([]string, 0, len(params))
	for name := range params {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func jsonListFromValues(values []Value) []any {
	if len(values) == 0 {
		return nil
	}
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, plainUIJSON(jsonFromValue(value, false)))
	}
	return out
}

func plainUIJSON(value any) any {
	switch typed := value.(type) {
	case orderedJSONObject:
		out := make(map[string]any, len(typed))
		for _, field := range typed {
			if field.name == "attributes" {
				continue
			}
			out[field.name] = plainUIJSON(field.value)
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = plainUIJSON(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(typed))
		for key, item := range typed {
			if key == "attributes" {
				continue
			}
			out[key] = plainUIJSON(item)
		}
		return out
	default:
		return value
	}
}

func uiMethodSignature(method Method) string {
	parts := make([]string, 0, len(method.Params))
	for _, param := range method.Params {
		parts = append(parts, param.Name+":"+param.Type)
	}
	return method.Name + "(" + strings.Join(parts, ",") + ")"
}

func appendVisualforceTrace(result *Result, name string, args map[string]any) {
	appendTrace(result, "apex.visualforce."+name, "apex.visualforce", args)
}

func tracePageReference(value Value) map[string]any {
	out := map[string]any{}
	if value.Kind != ValueObject || value.Type != "PageReference" {
		return out
	}
	if url, ok := value.Fields["url"]; ok && url.Kind == ValueString {
		out["url"] = url.Text
	}
	if redirect, ok := value.Fields["redirect"]; ok && redirect.Kind == ValueBool {
		out["redirect"] = redirect.Bool
	}
	if params, ok := value.Fields["parameters"]; ok && params.Kind == ValueMap {
		out["parameters"] = jsonFromValue(params, false)
	}
	if headers, ok := value.Fields["headers"]; ok && headers.Kind == ValueMap && len(headers.Coll.GetMap()) > 0 {
		out["headers"] = jsonFromValue(headers, false)
	}
	return out
}

func (r UIInvocationResult) JSON() ([]byte, error) {
	return json.Marshal(r)
}
