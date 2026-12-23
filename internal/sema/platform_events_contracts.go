package sema

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	reportEventPublishError = "DML operation Insert not allowed on ReportEvent"
	loginEventPublishError  = "DML operation Insert not allowed on LoginEvent"
)

func semaUnavailableFileEventType(typ typesys.TypeSymbol, name string, model *semaTypeMemberView) bool {
	objectName := name
	if qualifiedName, ok := semaSchemaQualifiedTypeName(name); ok {
		objectName = qualifiedName
	}
	if !strings.EqualFold(objectName, "FileEvent") && !strings.EqualFold(objectName, "FileEventStore") ||
		!(apexversion.Range{Since: 50, Until: 57}).Allows(typ.EffectiveAPIVersion) {
		return false
	}
	resolved := resolveNestedTypeReference(model, typ.Name, name)
	if members, known := model.lookupName(resolved); known {
		return members.sobject
	}
	members, _, known := semaLookupTypeMembers(model, resolved)
	return known && members.sobject
}

func semaUnavailableFileEventConstructor(typ typesys.TypeSymbol, expr ir.Expr, model *semaTypeMemberView) string {
	name, constructor := strings.CutPrefix(expr.Callee, "new:")
	if !constructor || len(expr.Args)+len(expr.NamedArgs) != 0 || !semaUnavailableFileEventType(typ, name, model) {
		return ""
	}
	return name
}

func semaUnavailableFileEventPublishDiagnostics(typ typesys.TypeSymbol, args []ir.Expr, bodyOffset int, source string, model *semaTypeMemberView) []diagnostic.Diagnostic {
	if len(args) == 0 || len(args) > 2 {
		return nil
	}
	invalidType := func(expr ir.Expr, name string) diagnostic.Diagnostic {
		start := bodyOffset + expr.Pos
		item := semaPlatformEventDiagnostic(typ, "Invalid type: "+name, start, start+len("new"), source)
		item.HasNativeTokenRange = true
		return item
	}
	arg := args[0]
	if len(args) == 1 || typ.File != "" && args[1].Kind == ir.ExprLiteral && strings.EqualFold(args[1].Value, "null") {
		if name := semaUnavailableFileEventConstructor(typ, arg, model); strings.EqualFold(name, "FileEvent") ||
			typ.File != "" && strings.EqualFold(name, "Schema.FileEvent") {
			return []diagnostic.Diagnostic{invalidType(arg, name)}
		}
	}

	// A saved inline list reports its unavailable type before overload
	// resolution, including empty lists and calls with callbacks.
	listType, inline := strings.CutPrefix(arg.Callee, "newlit:")
	if !inline {
		listType, inline = strings.CutPrefix(arg.Callee, "new:")
	}
	if typ.File == "" || !inline {
		return nil
	}
	base, elements := semaGenericBaseAndArgs(listType)
	if !strings.EqualFold(base, "List") || len(elements) != 1 || !strings.EqualFold(elements[0], "FileEvent") ||
		!semaUnavailableFileEventType(typ, elements[0], model) {
		return nil
	}
	items := []diagnostic.Diagnostic{invalidType(arg, elements[0])}
	for _, element := range arg.Args {
		if name := semaUnavailableFileEventConstructor(typ, element, model); strings.EqualFold(name, "FileEvent") || strings.EqualFold(name, "Schema.FileEvent") {
			items = append(items, invalidType(element, name))
		}
	}
	return items
}

// Captured contracts apply only to the resolved platform event surface.
func semaPlatformEventType(name string, model *semaTypeMemberView) bool {
	members, _, ok := semaLookupTypeMembers(model, name)
	return ok && members.sobject && members.platformEvent
}

func semaPlatformEventConstructorMessage(name string, args []string, namedCount int, model *semaTypeMemberView) string {
	if namedCount != 0 || !semaDMLPlatformType(model, name) {
		return ""
	}
	canonical := strings.ToLower(name)
	if canonical == "eventbus.retryableexception" || canonical == "eventbus.invalidreplayidexception" {
		// K017/K022 use a literal null, unlike the typed String null in R203.
		if len(args) == 1 && strings.EqualFold(args[0], "null") {
			return "Ambiguous method signature: void <init>(NULL)"
		}
		if canonical == "eventbus.retryableexception" && len(args) == 1 && strings.EqualFold(args[0], "Integer") {
			return "Constructor not defined: [eventbus.RetryableException].<Constructor>(Integer)"
		}
	}
	if len(args) != 0 {
		return ""
	}
	switch canonical {
	case "eventbus.triggercontext":
		return "Constructor not defined: [eventbus.TriggerContext].<Constructor>()"
	case "eventbus.successresult":
		return "Type cannot be constructed: eventbus.SuccessResult"
	case "eventbus.failureresult":
		return "Type cannot be constructed: eventbus.FailureResult"
	}
	return ""
}

func semaPlatformEventWriteMessage(receiver, field string, model *semaTypeMemberView) string {
	if strings.EqualFold(receiver, "eventbus.TriggerContext") && strings.EqualFold(field, "retries") && semaDMLPlatformType(model, receiver) {
		return "Variable is not visible: eventbus.TriggerContext.retries"
	}
	if semaPlatformEventType(receiver, model) {
		for _, name := range []string{"EventUuid", "ReplayId", "CreatedDate"} {
			if strings.EqualFold(field, name) {
				return "Field is not writeable: " + receiver + "." + name
			}
		}
	}
	return ""
}

func semaPlatformEventCallMessage(receiver, method, mode string, args []string, model *semaTypeMemberView, typ typesys.TypeSymbol) string {
	namedSource := typ.File != ""
	if !semaDMLPlatformType(model, receiver) {
		return ""
	}
	rejected := false
	display := receiver
	switch strings.ToLower(semaCanonicalPlatformAlias(receiver)) {
	case "eventbus":
		if !strings.EqualFold(method, "publish") {
			return ""
		}
		display = "EventBus"
		rejected = len(args) < 1 || len(args) > 2
		if !rejected {
			arg := args[0]
			base, elements := semaGenericBaseAndArgs(arg)
			recordType := arg
			if strings.EqualFold(base, "List") && len(elements) == 1 {
				recordType = elements[0]
			}
			if strings.HasSuffix(strings.ToLower(recordType), "__e") {
				if members, _, known := semaLookupTypeMembers(model, recordType); !known || members.partialSObject {
					return "Invalid type: " + recordType
				}
			}
			// P001-P003: the standard event is not directly publishable.
			if strings.EqualFold(recordType, "BatchApexErrorEvent") && semaDMLRecordType(recordType, model) {
				// Named methods accept scalars. Saved tests can also publish a
				// concrete list and observe the individual SaveResults.
				if namedSource && len(args) == 1 && (!strings.EqualFold(base, "List") || typ.IsTest && apexversion.AtLeast(typ.EffectiveAPIVersion, 50)) {
					return ""
				}
				return "DML operation Insert not allowed on BatchApexErrorEvent"
			}
			name := recordType
			if schemaName, ok := semaSchemaQualifiedTypeName(recordType); ok {
				name = schemaName
			}
			if len(args) == 1 && !strings.EqualFold(base, "List") && !semaProjectTypeShadowsPlatform(model, recordType) {
				if strings.EqualFold(name, "ReportEvent") {
					return reportEventPublishError
				}
				if namedSource && strings.EqualFold(recordType, "LoginEvent") {
					if members, known := model.lookupName(recordType); known && members.sobject {
						return loginEventPublishError
					}
				}
			}
			if (!namedSource || strings.EqualFold(base, "List")) && strings.EqualFold(name, "FileEvent") && !semaProjectTypeShadowsPlatform(model, recordType) {
				beforeFileEvent := apexversion.Before(typ.EffectiveAPIVersion, 57)
				if !namedSource {
					if beforeFileEvent {
						return "Invalid type: FileEvent"
					}
					return "DML operation Insert not allowed on FileEvent"
				}
				if beforeFileEvent {
					signature := "List<FileEvent>"
					if len(args) == 2 {
						signature += ", " + resolveNestedTypeReference(model, typ.Name, args[1])
					}
					return "Method does not exist or incorrect signature: void publish(" + signature + ") from the type EventBus"
				}
				return ""
			}
			if strings.EqualFold(base, "List") && len(elements) == 1 && semaDMLConcreteRecordType(recordType, model) {
				standardName := name
				if members, _, known := semaLookupTypeMembers(model, recordType); known && members.sobject {
					standardName = members.name
				}
				if _, changeEvent := semaChangeEventBaseObjectName(standardName); changeEvent {
					if !namedSource {
						return "DML operation Insert not allowed on " + standardName
					}
					return ""
				}
				if !strings.EqualFold(standardName, "FlowOrchestrationEvent") && !semaPlatformEventType(recordType, model) {
					return "Argument must be a Platform Event sObject type."
				}
			}
			if semaDMLRecordType(recordType, model) {
				standardName := recordType
				if schemaName, ok := semaSchemaQualifiedTypeName(recordType); ok {
					standardName = schemaName
				}
				// Named Apex accepts FileEvent publication with one argument
				// or a null callback. Anonymous and other event types differ.
				if namedSource && strings.EqualFold(standardName, "FileEvent") &&
					(len(args) == 1 || len(args) == 2 && strings.EqualFold(args[1], "null")) {
					if apexversion.Before(typ.EffectiveAPIVersion, 57) {
						return "Invalid type: " + recordType
					}
					return ""
				}
				// This standard event is publishable without the custom platform-event marker.
				standardEvent := strings.EqualFold(standardName, "FlowOrchestrationEvent")
				if !strings.EqualFold(standardName, "SObject") && !semaPlatformEventType(recordType, model) && !standardEvent {
					return "Argument must be a Platform Event sObject type."
				}
			} else if !strings.EqualFold(arg, "null") {
				rejected = true
			}
		}
	case "eventbus.triggercontext":
		display = "eventbus.TriggerContext"
		// R198-R202: preserve the native type-specific signature diagnostic.
		rejected = strings.EqualFold(method, "setResumeCheckpoint") && !semaArgsMatchAny([][]string{{"String"}}, args, model)
	case "eventbus.testbroker":
		display = "eventbus.TestBroker"
		if strings.EqualFold(method, "deliver") && mode == "class" && len(args) == 0 {
			return "Non static method cannot be referenced from a static context: void eventbus.TestBroker.deliver()"
		}
		rejected = strings.EqualFold(method, "deliver") && len(args) != 0
	case "eventbus.failureresult":
		display = "eventbus.FailureResult"
		rejected = strings.EqualFold(method, "isSuccess")
	}
	if !rejected {
		return ""
	}
	return fmt.Sprintf("Method does not exist or incorrect signature: void %s(%s) from the type %s", method, semaVisualforceArgumentTypes(args), display)
}

func semaPlatformEventCallDiagnostics(typ typesys.TypeSymbol, message string, expr ir.Expr, start, bodyOffset int, source string) []diagnostic.Diagnostic {
	end := start + max(1, len(expr.Callee))
	item := semaPlatformEventDiagnostic(typ, message, start, end, source)
	scalarFileEvent := message == "DML operation Insert not allowed on FileEvent" && strings.EqualFold(expr.Callee, "EventBus.publish") &&
		len(expr.Args) == 1 && strings.EqualFold(expr.Args[0].Callee, "new:FileEvent") &&
		len(expr.Args[0].Args)+len(expr.Args[0].NamedArgs) == 0
	if message != reportEventPublishError && message != loginEventPublishError && !scalarFileEvent {
		// savedCallDiagnostics places a missing method. A receiver with a space
		// or a line break in it is another error, without a capture here.
		if name := bodyOffset + expr.Pos; !strings.HasPrefix(message, missingMethodPrefix) && name <= len(source) &&
			strings.HasSuffix(source[:name], expr.Callee[:strings.LastIndexByte(expr.Callee, '.')+1]) {
			item = atExpressionToken(typ, item, source, bodyOffset, expr.Pos)
		}
		return []diagnostic.Diagnostic{item}
	}
	if tokenEnd := semaCallTokenEnd(source, bodyOffset+expr.Pos, "publish"); tokenEnd != 0 {
		item.Range = semaRange(source, tokenEnd-len("publish"), tokenEnd)
		item.HasNativeTokenRange = true
	}
	items := []diagnostic.Diagnostic{item}
	if typ.File != "" {
		argument := semaPlatformEventDiagnostic(typ, "Argument must be a Platform Event sObject type.", start, end, source)
		items = append(items, atExpressionToken(typ, argument, source, bodyOffset, expr.Pos))
	}
	return items
}

func semaPlatformEventDiagnostic(typ typesys.TypeSymbol, message string, start, end int, source string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA028", Message: message, NativeMessage: message, File: typ.File, Range: semaRange(source, start, end)}
}

// C024/C032: a rejected EventBus call precedes a derivative void-assignment error.
func semaPlatformEventPrioritizeCallDiagnostics(items, irItems []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	for _, call := range irItems {
		if call.Code != "GLADESEMA028" || call.Range == nil {
			continue
		}
		// GLADESEMA028 is shared with async and HTTP. Only the captured
		// EventBus calls take precedence over a derivative void assignment.
		ownedCall := call.NativeMessage == "Non static method cannot be referenced from a static context: void eventbus.TestBroker.deliver()"
		if strings.HasPrefix(call.NativeMessage, "Method does not exist or incorrect signature: void isSuccess(") {
			_, receiver, qualified := strings.Cut(call.NativeMessage, " from the type ")
			ownedCall = qualified && receiver == "eventbus.FailureResult"
		}
		if !ownedCall {
			continue
		}
		for i, item := range items {
			if item.Code == "GLADESEMA018" && strings.HasSuffix(item.Message, "with void") && item.File == call.File && item.Range != nil &&
				item.Range.Start.Offset < call.Range.End.Offset && call.Range.Start.Offset < item.Range.End.Offset {
				items[i] = call
			}
		}
	}
	return items
}
