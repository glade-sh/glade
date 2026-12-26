package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
)

// Approval validates its overloads before entering the shared DML path. These
// contracts differ from Database.lock at API 62 and 67.
func (vm *VM) approvalLockInput(value Value, omitNullIDs bool) (Value, error) {
	if value.Kind == ValueNull {
		if strings.HasPrefix(strings.ToLower(value.Type), "list<") {
			return Null, newExceptionError("System.TypeException", "List is null")
		}
		return Null, newExceptionError("System.NullPointerException", "Argument 1 cannot be null")
	}
	if value.Kind == ValueList {
		filtered := typedList(value.Type)
		for i, item := range value.Coll.GetList() {
			if item.Kind == ValueNull && omitNullIDs {
				continue
			}
			if item.Kind == ValueObject && !isApexIDLikeValue(item) {
				_, id, exists := objectFieldValue(item, "Id")
				if !exists || id.Kind == ValueNull {
					return Null, newExceptionError("System.StringException", fmt.Sprintf("Invalid id at index %d: null", i))
				}
			}
			filtered.SetList(append(filtered.Coll.GetList(), item))
		}
		return filtered, nil
	}
	if value.Kind == ValueObject && !isApexIDLikeValue(value) {
		_, id, exists := objectFieldValue(value, "Id")
		if !exists || id.Kind == ValueNull {
			return Null, newExceptionError("System.StringException", "Invalid id at index 0: null")
		}
	}
	return value, nil
}

func approvalGenericSObjectList(value Value) bool {
	if value.Kind != ValueList {
		return false
	}
	element, ok := collectionElementType(value.Type)
	return ok && strings.EqualFold(element, "SObject")
}

const approvalLockPreferenceDisabledMessage = "Apex approval lock/unlock api preference not enabled."

func (vm *VM) approvalLockPreferenceDisabled(op string, args []Value) bool {
	if vm.Org == nil || vm.Org.HasFeature("ApexApprovalLockUnlock") || vm.currentAsyncKind != "" {
		return false
	}
	version := vm.currentSourceExecutionPolicy().APIVersion
	if vm.inTopLevelAnonymousSource() {
		if version != "61.0" && (len(version) != 4 || version[2:] != ".0" || !developerFieldDescribeFeatures(vm.Org.Features) ||
			!(apexversion.Range{Since: 50, Until: 69}).Allows(version)) {
			return false
		}
	} else {
		// A plain Developer org has the disabled default. A declared Developer
		// edition keeps it when unrelated features change the describe projection.
		if vm.currentMethod.ClassName == "" || vm.testContext == nil || vm.testContext.Draining || vm.currentTrigger {
			return false
		}
		// The saved result-ID capture passes a scalar Id to the partial
		// lock/unlock overload and observes the disabled preference.
		partialID := len(args) == 2 && args[1].Kind == ValueBool && !args[1].Bool && isApexIDLikeValue(args[0])
		standaloneAdmin := partialID && vm.Org.TestProjectHasNoPackages && vm.Org.HasFeature(project.UnspecifiedStandardFieldShape) &&
			!vm.platformCacheSetupPhase && !vm.testContext.SetupDML &&
			vm.currentUserProfileName(vm.fieldPermissionPrincipal()) == "System Administrator"
		if !standaloneAdmin && !vm.defaultDeveloperFieldOrg() && !vm.Org.HasFeature(project.StandardFieldEditionDeveloper) {
			return false
		}
		switch version {
		case "50.0", "62.0", "67.0", "68.0":
			// Scalar lock validates a record's missing Id before checking the preference.
			if op == "lock" && len(args) == 1 && strings.EqualFold(runtimeObjectType(args[0]), "Account") &&
				developerFieldDescribeFeatures(vm.Org.Features) {
				_, id, exists := objectFieldValue(args[0], "Id")
				return exists && id.Kind != ValueNull
			}
			return true
		}
		if op == "isLocked" || !(apexversion.Range{Since: 51, Until: 67}).Allows(version) {
			return false
		}
		// At the intervening APIs, a scalar record must supply its Id before
		// the preference check. The row itself need not exist.
		input := args[0]
		return isApexIDLikeValue(input) || strings.EqualFold(input.Type, "List<Id>") ||
			(input.Kind == ValueObject && sObjectIDFromFields(input.Fields) != "")
	}
	// These scalar locks validate that the record has an ID, then check the
	// preference before the shared DML path can look up that row.
	if op != "lock" || args[0].Kind != ValueObject || sObjectIDFromFields(args[0].Fields) == "" {
		return false
	}
	switch strings.ToLower(runtimeObjectType(args[0])) {
	case "account":
		return len(args) == 1
	case "contact", "lead":
		return len(args) == 2 && args[1].Kind == ValueBool && !args[1].Bool
	default:
		return false
	}
}

func (vm *VM) executeAutomationLock(op string, args []Value, result *Result) (Value, error) {
	if len(args) < 1 || len(args) > 2 {
		return Null, fmt.Errorf("Approval.%s expects record or Id and optional Boolean", op)
	}
	input := args[0]
	// Approval.lock and unlock reject generic SObject lists before checking the preference.
	if approvalGenericSObjectList(input) {
		return Null, newExceptionError("System.TypeException", "Unexpected list type: SObject")
	}
	// Salesforce reports this preference failure even through catch (Exception).
	if vm.approvalLockPreferenceDisabled(op, args) {
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: approvalLockPreferenceDisabledMessage, Stack: vm.stackFrames()}
	}
	value, err := vm.approvalLockInput(input, true)
	if err != nil {
		return Null, err
	}
	forwarded := append([]Value(nil), args...)
	forwarded[0] = value
	// The partial-lock mixed-DML result is captured for Approval.lock only.
	previousApprovalLock := vm.approvalLockCall
	vm.approvalLockCall = op == "lock"
	defer func() { vm.approvalLockCall = previousApprovalLock }()
	resultType := "Approval.LockResult"
	if op == "unlock" {
		resultType = "Approval.UnlockResult"
	}
	return vm.executeDatabaseRecordAction(op, forwarded, result, resultType)
}

func (vm *VM) executeAutomationIsLocked(args []Value) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("Approval.isLocked expects record or Id")
	}
	if vm.approvalLockPreferenceDisabled("isLocked", args) {
		return Null, newExceptionError("System.NoAccessException", approvalLockPreferenceDisabledMessage)
	}
	if approvalGenericSObjectList(args[0]) {
		return Null, newExceptionError("System.TypeException", "Invalid conversion from runtime type List<SObject> to List<Id>")
	}
	value, err := vm.approvalLockInput(args[0], false)
	if err != nil {
		return Null, err
	}
	return vm.executeApprovalIsLocked([]Value{value})
}

// Request fields are nullable, and the String-valued identity
// accessors preserve their text rather than coercing it through the Id type.
func callApprovalRequestMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch strings.ToLower(receiver.Type) {
	case "approval.processrequest", "approval.processsubmitrequest", "approval.processworkitemrequest":
	default:
		return Null, receiver, false, false, nil
	}
	fields := []string{"Comments", "NextApproverIds"}
	if strings.EqualFold(receiver.Type, "Approval.ProcessSubmitRequest") {
		fields = append(fields, "ObjectId", "ProcessDefinitionNameOrId", "SkipEntryCriteria", "SubmitterId")
	}
	if strings.EqualFold(receiver.Type, "Approval.ProcessWorkitemRequest") {
		fields = append(fields, "Action", "WorkitemId")
	}
	for _, field := range fields {
		if strings.EqualFold(method, "get"+field) && len(args) == 0 {
			if _, value, ok := objectFieldValue(receiver, field); ok {
				return value, receiver, false, true, nil
			}
			return Null, receiver, false, true, nil
		}
		if strings.EqualFold(method, "set"+field) && len(args) == 1 {
			value := args[0]
			if field == "NextApproverIds" && strings.EqualFold(receiver.Type, "Approval.ProcessSubmitRequest") {
				value = copiedListArgument(value)
			}
			receiver.Fields[passiveAccessorFieldName(receiver, field)] = value
			return Null, receiver, true, true, nil
		}
	}
	return Null, receiver, false, false, nil
}

func validateInvocableInvocation(action Value) error {
	standard := action.Fields["standard"]
	custom := standard.Kind != ValueBool || !standard.Bool
	kind, name := action.Fields["type"], action.Fields["name"]
	if kind.Kind == ValueNull {
		displayName := "unknown"
		if custom && name.Kind == ValueString {
			displayName = name.Text
		}
		return newExceptionError("System.NullPointerException", "Specify a type for the "+displayName+" custom invocable action.")
	}
	if kind.Kind != ValueString {
		return fmt.Errorf("Invocable.Action.invoke expects a String action type")
	}
	named := strings.EqualFold(kind.Text, "apex") || strings.EqualFold(kind.Text, "flow") || strings.EqualFold(kind.Text, "quickAction")
	if !named && !strings.EqualFold(kind.Text, "chatterPost") {
		return newExceptionError("System.TypeException", fmt.Sprintf("%q isn't a valid action type.", kind.Text))
	}
	if named && name.Kind == ValueNull {
		return newExceptionError("System.NullPointerException", "Specify a name for the "+kind.Text+" custom invocable action type.")
	}
	return nil
}

type invocableMissingActionError struct{ name string }

func (e *invocableMissingActionError) Error() string {
	return "Action name not found: " + e.name
}

func invocablePrimitiveElement(typeName string) bool {
	return strings.EqualFold(typeName, "String")
}

// Only the automation DTOs use this native display syntax.
func automationDTOString(value Value, seen map[uint64]bool) (string, bool) {
	var w textWriter
	ok := writeAutomationDTOText(&w, value, seen)
	return w.String(), ok
}

func writeAutomationDTOText(w *textWriter, value Value, seen map[uint64]bool) bool {
	if value.Kind != ValueObject {
		return false
	}
	var fields []string
	name := ""
	switch strings.ToLower(value.Type) {
	case "invocable.action":
		name = "Action"
		fields = []string{"apiVersion", "invocations", "invokeFromLightningComponent", "name", "namespace", "type", "version"}
	case "invocable.action.result":
		name = "Result"
		fields = []string{"action", "errors", "invocationParameters", "outputParameters", "success"}
	case "invocable.action.error":
		name = "Error"
		fields = []string{"code", "message"}
	default:
		return false
	}
	if value.Ref != 0 {
		if seen[value.Ref] {
			w.WriteString("(already output)")
			return true
		}
		seen[value.Ref] = true
	}
	w.WriteString(name)
	w.WriteString(":[")
	for i, field := range fields {
		if w.full {
			return true
		}
		if i > 0 {
			w.WriteString(", ")
		}
		_, item, _ := objectFieldValue(value, field)
		w.WriteString(field)
		w.WriteString("=")
		writeAutomationDTOValueText(w, item, seen)
	}
	w.WriteString("]")
	return true
}

func writeAutomationDTOValueText(w *textWriter, value Value, seen map[uint64]bool) {
	if w.full {
		return
	}
	if writeAutomationDTOText(w, value, seen) {
		return
	}
	if value.Kind == ValueList || value.Kind == ValueMap {
		if value.Ref != 0 {
			if seen[value.Ref] {
				w.WriteString("(already output)")
				return
			}
			seen[value.Ref] = true
		}
	}
	if value.Kind == ValueList {
		w.WriteString("(")
		for i, item := range value.Coll.GetList() {
			if w.full {
				return
			}
			if i > 0 {
				w.WriteString(", ")
			}
			writeAutomationDTOValueText(w, item, seen)
		}
		w.WriteString(")")
		return
	}
	if value.Kind == ValueMap {
		w.WriteString("{")
		forEachTextKey(w, value.Coll.GetMap(), nil, nil, func(i int, key string) {
			if i > 0 {
				w.WriteString(", ")
			}
			writeAutomationDTOValueText(w, mapStoredKey(value, key), seen)
			w.WriteString("=")
			writeAutomationDTOValueText(w, value.Coll.GetMap()[key], seen)
		})
		w.WriteString("}")
		return
	}
	writeValueTextWithSeen(w, value, seen)
}

func automationID(value Value) (Value, error) {
	if value.Kind == ValueNull {
		return Null, nil
	}
	text, ok := idValueText(value)
	if !ok {
		return Null, newExceptionError("System.StringException", "Invalid id: "+value.String())
	}
	if err := validateApexID(text); err != nil {
		return Null, newExceptionError("System.StringException", "Invalid id: "+text)
	}
	return platformScalar("Id", apexIDTo18(text)), nil
}
