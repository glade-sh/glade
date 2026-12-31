package vm

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"errors"
	"fmt"
	"hash"
	"math"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/stablemath"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func industryMapResult() Value {
	result := typedMap("Map<String,Object>")
	for key, value := range map[string]Value{
		"success": Bool(true),
		"records": typedList("List<Object>"),
		"errors":  typedList("List<Object>"),
	} {
		encoded := mapKey(String(key))
		result.Coll.GetMap()[encoded] = value
		result.Coll.GetMapKeys()[encoded] = String(key)
	}
	return result
}

func (vm *VM) orgID() string {
	if vm.Org != nil && vm.Org.OrgID != "" {
		return vm.Org.OrgID
	}
	return storage.DefaultOrgID
}

func firstStringField(record storage.Record, names ...string) string {
	for _, name := range names {
		value, ok := record.GetField(name)
		if ok && value.Kind == storage.ValueString {
			return value.String
		}
	}
	return ""
}

func userInfoField(user Value, field, fallback string) string {
	if value, ok := userInfoFieldValue(user, field); ok {
		return value
	}
	return fallback
}

func userInfoFieldValue(user Value, field string) (string, bool) {
	if user.Kind == ValueObject {
		_, value, ok := objectFieldValue(user, field)
		if ok {
			if value.Kind == ValueString {
				return value.Text, true
			}
			if value.Kind == ValueObject {
				if raw, err := platformScalarText(value, value.Type); err == nil {
					return raw, true
				}
			}
		}
		return "", false
	}
	if user.Kind == ValueString {
		if !strings.EqualFold(field, "Id") && !strings.EqualFold(field, "Username") {
			return "", false
		}
		return user.Text, true
	}
	return "", false
}

func recordFieldString(record storage.Record, field string) string {
	if record.Fields == nil {
		return ""
	}
	value, ok := record.Fields[field]
	if !ok {
		return ""
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
		return value.String
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueDecimal:
		return value.Decimal
	default:
		return ""
	}
}

func (vm *VM) currentUserInfoField(field, fallback string) string {
	if vm.testContext != nil {
		if value, ok := userInfoFieldValue(vm.testContext.CurrentUser, field); ok {
			return value
		}
		if value, ok := vm.currentUserStoredField(vm.testContext.CurrentUser, field); ok {
			return value
		}
		if strings.EqualFold(field, "UserType") {
			return vm.userTypeFromCurrentUserProfile(vm.testContext.CurrentUser, fallback)
		}
		return fallback
	}
	if vm.executionUser.Kind != "" && vm.executionUser.Kind != ValueNull {
		if value, ok := userInfoFieldValue(vm.executionUser, field); ok {
			return value
		}
		if value, ok := vm.currentUserStoredField(vm.executionUser, field); ok {
			return value
		}
		if strings.EqualFold(field, "UserType") {
			return vm.userTypeFromCurrentUserProfile(vm.executionUser, fallback)
		}
		return fallback
	}
	// Anonymous execution shares the org's default user with Apex tests.
	// Fixture-backed context fields must not silently fall back to VM defaults.
	// DML reads the default user's Id for every defaulted field; read it from
	// the stored record when the record cannot shadow it.
	if field == "Id" {
		if id, ok := vm.defaultOrgUserID(); ok {
			return id
		}
	}
	if user := vm.defaultOrgUser(); user.Kind != "" {
		if value, ok := userInfoFieldValue(user, field); ok {
			return value
		}
		if value, ok := vm.currentUserStoredField(user, field); ok {
			return value
		}
	}
	return fallback
}

func (vm *VM) currentUserStoredField(user Value, field string) (string, bool) {
	if vm == nil || vm.Org == nil || strings.TrimSpace(field) == "" {
		return "", false
	}
	userID := userInfoField(user, "Id", "")
	if strings.TrimSpace(userID) == "" {
		return "", false
	}
	users, ok := vm.Org.Objects["User"]
	if !ok {
		return "", false
	}
	_, record, ok := storage.LookupRecordByID(users.Records, storage.ID(userID))
	if !ok {
		return "", false
	}
	if strings.EqualFold(field, "Id") {
		return string(record.ID), true
	}
	if value, ok := record.GetField(field); ok {
		switch value.Kind {
		case storage.ValueString, storage.ValueDate, storage.ValueDateTime:
			return value.String, true
		case storage.ValueID:
			return string(value.ID), true
		case storage.ValueDecimal:
			return value.Decimal, true
		case storage.ValueBoolean:
			if value.Boolean {
				return "true", true
			}
			return "false", true
		}
	}
	return "", false
}

func (vm *VM) userTypeFromCurrentUserProfile(user Value, fallback string) string {
	if vm == nil || vm.Org == nil {
		return fallback
	}
	profileID := userInfoField(user, "ProfileId", "")
	if strings.TrimSpace(profileID) == "" {
		if value, ok := vm.currentUserStoredField(user, "ProfileId"); ok {
			profileID = value
		}
	}
	if strings.TrimSpace(profileID) == "" {
		return fallback
	}
	profiles, ok := vm.Org.Objects["Profile"]
	if !ok {
		return fallback
	}
	_, profile, ok := storage.LookupRecordByID(profiles.Records, storage.ID(profileID))
	if !ok {
		return fallback
	}
	if value, ok := profile.GetField("UserType"); ok && strings.TrimSpace(value.String) != "" {
		return value.String
	}
	name := strings.ToLower(strings.TrimSpace(recordFieldString(profile, "Name")))
	switch {
	case strings.Contains(name, "guest"):
		return "Guest"
	case strings.Contains(name, "community hub login user plus"):
		return "PowerCustomerSuccess"
	case strings.Contains(name, "community hub login"):
		return "CspLitePortal"
	case strings.Contains(name, "customer community plus"):
		return "PowerCustomerSuccess"
	case strings.Contains(name, "customer community"):
		return "CspLitePortal"
	default:
		return fallback
	}
}

func (vm *VM) currentUserTimeZoneID() string {
	return vm.currentUserInfoField("TimeZoneSidKey", "UTC")
}

// CurrentUserLogTimeZone returns the execution user's display name and offset at the log instant.
func (vm *VM) CurrentUserLogTimeZone(instant time.Time) (string, string) {
	id := vm.currentUserInfoField("TimeZoneSidKey", "")
	model := id
	switch id {
	case "America/Los_Angeles":
	case "America/Toronto":
		model = "America/New_York"
	case "Europe/Zurich":
		model = "Europe/Berlin"
	case "Asia/Hong_Kong":
		user, _ := storage.StandardObjectDefinition("User")
		for _, choice := range user.Fields["TimeZoneSidKey"].PicklistValues {
			if choice.Value == id {
				offset, _, _ := strings.Cut(strings.TrimPrefix(choice.Label, "("), ")")
				return choice.Label, offset
			}
		}
		return "", ""
	default:
		return "", ""
	}
	offset, name := supportedNamedTimeZones[model].displayNameAt(instant)
	gmt := "GMT" + formatTimeZoneDisplayOffset(offset)
	return fmt.Sprintf("(%s) %s (%s)", gmt, name, id), gmt
}

func stringField(value Value, field string) string {
	if value.Kind != ValueObject {
		return ""
	}
	_, raw, ok := objectFieldValue(value, field)
	if !ok {
		return ""
	}
	switch raw.Kind {
	case ValueString:
		return raw.Text
	case ValueObject:
		if strings.EqualFold(raw.Type, "Id") && raw.Text != "" {
			return raw.Text
		}
		if raw.Text != "" {
			return raw.Text
		}
		if nested, ok := raw.Fields["value"]; ok && nested.Kind == ValueString {
			return nested.Text
		}
	}
	return ""
}

func storageIDValueEquals(value storage.Value, text string) bool {
	return storage.IDsEqual(storage.ID(storageValueIDText(value)), storage.ID(text))
}

func storageValueIDText(value storage.Value) string {
	switch value.Kind {
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueString:
		return value.String
	default:
		return ""
	}
}

func storageStringValueEquals(value storage.Value, text string) bool {
	return value.Kind == storage.ValueString && strings.EqualFold(value.String, text)
}

func (vm *VM) shouldEnqueueFuture(method Method) bool {
	if vm.testContext == nil {
		// Hosts with an isolated post-commit drain enqueue their futures.
		// Bare VM entry points keep their inline execution contract.
		return vm.isolateAsyncJobFailures && vm.currentAsyncKind == "" && methodHasModifier(method.Modifiers, "future")
	}
	if vm.inEventSubscriberTrigger() && methodHasModifier(method.Modifiers, "future") {
		// automated_process_user_mode rows: accepted and never run in a test.
		return true
	}
	if vm.testContext.Draining {
		// async_stack_depth mixed_four (istest and project runner, API 62/67):
		// a future submitted by a Queueable body drained at stopTest is
		// accepted and runs at the end of the test, like one of a scheduled
		// callback (test-late-jobs queueToFuture*, schedToFuture*).
		return (vm.currentAsyncKind == "Queueable" || vm.currentAsyncKind == "ScheduledApex") && vm.futureBodyDepth == 0 && methodHasModifier(method.Modifiers, "future")
	}
	return methodHasModifier(method.Modifiers, "future")
}

func (vm *VM) enqueueFuture(method Method, args []Value, result *Result) (Value, error) {
	if vm.testContext == nil && !vm.isolateAsyncJobFailures {
		return Null, nil
	}
	if !method.IsStatic {
		return Null, fmt.Errorf("@future method %s must be static", method.Name)
	}
	if err := vm.checkSourceUnit(method.File); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("futureCalls", 1); err != nil {
		return Null, err
	}
	if err := vm.incrementLimit("asyncJobs", 1); err != nil {
		return Null, err
	}
	if len(args) != len(method.Params) {
		return Null, fmt.Errorf("%s expects %d arguments", method.Name, len(method.Params))
	}
	coercedArgs := make([]Value, len(args))
	resolutionClass := vm.methodTypeResolutionClass(&method)
	// In a test a future runs with the collections of its caller, whether the
	// test, a trigger or another job calls it: each side sees what the other
	// changes. Outside of a test it gets a copy, in which two arguments that are
	// one list are still one.
	// NATIVE apextest/testdata/conformance/job_state_at_enqueue/org.tsv JobT.future, JobT.realFuture, JobLaterT istest 50.0, 62.0, 67.0, 68.0
	// NATIVE apextest/testdata/conformance/job_state_at_enqueue/real.tsv future 50.0, 68.0
	callersOwn := vm.testContext != nil
	copied := make(map[uint64]Value)
	for i, param := range method.Params {
		paramType := vm.resolveTypeNameInClass(resolutionClass, param.Type)
		coerced, err := vm.coerceAssignable(paramType, vm.valueWithTypesResolvedInClass(resolutionClass, args[i]))
		if err != nil {
			return Null, fmt.Errorf("%s parameter %s: %w", method.Name, param.Name, err)
		}
		coerced.Static = paramType
		if callersOwn {
			vm.adoptCollection(&coerced)
		} else {
			coerced = cloneValueDetachedPreserveRefsSeen(coerced, copied)
		}
		coercedArgs[i] = coerced
	}
	job := AsyncJob{
		ID:     vm.nextAsyncJobID(),
		Kind:   "Future",
		Method: method,
		Args:   coercedArgs,
	}
	if vm.testContext == nil {
		vm.setEventSubscriberJobContext(&job)
		vm.submitAsyncJob(&vm.localAsyncJobs, job)
		vm.recordAsyncJob(job, "Queued", "")
		// UW10: submitting a future blocks callouts in the caller transaction.
		vm.markCalloutPendingWork()
		return Null, nil
	}
	vm.setEventSubscriberJobContext(&job)
	vm.bindTestRunAsUser(&job)
	if vm.testContext.Draining || vm.inEventSubscriberTrigger() {
		vm.submitAfterStopDrain(job)
		return Null, nil
	}
	vm.noteAttemptFuture(job)
	vm.submitAsyncJob(&vm.testContext.AsyncJobs, job)
	// The saved-test UW10 and UW10Qualified native rows show that submitting
	// a callout-enabled future leaves pending work through source API 59.
	if apiVersionAtMost(vm.currentMethod.APIVersion, 59) && futureMethodAllowsCallout(method) {
		vm.markCalloutPendingWork()
	}
	vm.recordAsyncJob(job, "Queued", "")
	appendTrace(result, "apex.async.enqueue", "apex.async", map[string]any{
		"kind":   job.Kind,
		"jobId":  job.ID,
		"method": method.Name,
	})
	return Null, nil
}

func (vm *VM) assertError(message string) error {
	return &RuntimeError{
		Type:      "System.AssertException",
		Message:   message,
		Stack:     vm.stackFrames(),
		stackText: stackTraceString(vm.rawStackFrames()),
	}
}

func (vm *VM) apexPagesMessagesFromValue(value Value, result *Result) ([]Value, error) {
	if value.Kind == ValueList {
		messages := make([]Value, 0, len(value.Coll.GetList()))
		for _, item := range value.Coll.GetList() {
			nested, err := vm.apexPagesMessagesFromValue(item, result)
			if err != nil {
				return nil, err
			}
			messages = append(messages, nested...)
		}
		return messages, nil
	}
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "ApexPages.Message") {
		return []Value{value}, nil
	}
	if value.Kind == ValueObject && isExceptionType(value.Type) {
		summary := ""
		if _, message, ok := objectFieldValue(value, "message"); ok {
			text, err := vm.displayString(message, result)
			if err != nil {
				return nil, err
			}
			summary = text
		}
		if summary == "" {
			summary = value.String()
		}
		message := Object("ApexPages.Message")
		severity, _ := apexPagesSeverityStaticValue("ApexPages.Severity.ERROR")
		message.Fields["severity"] = severity
		message.Fields["summary"] = String(summary)
		message.Fields["detail"] = String(summary)
		return []Value{message}, nil
	}
	return nil, fmt.Errorf("ApexPages.addMessages expects Exception or ApexPages.Message list")
}

func (vm *VM) addApexPageMessages(messages []Value) {
	for _, message := range messages {
		vm.addApexPageMessage(message)
	}
}

func (vm *VM) addApexPageMessage(message Value) {
	for _, existing := range vm.pageMessages {
		if apexPagesMessagesEquivalent(existing, message) {
			return
		}
	}
	vm.pageMessages = append(vm.pageMessages, message)
}

func apexPagesMessagesEquivalent(left, right Value) bool {
	if left.Kind != ValueObject || right.Kind != ValueObject ||
		!strings.EqualFold(left.Type, "ApexPages.Message") ||
		!strings.EqualFold(right.Type, "ApexPages.Message") {
		return left.Equal(right)
	}
	if !apexPagesMessageSeverityEqual(left, right) {
		return false
	}
	return apexPagesMessageFieldEqual(left, right, "summary") &&
		apexPagesMessageFieldEqual(left, right, "detail")
}

func apexPagesMessageSeverityEqual(left, right Value) bool {
	leftSeverity, leftOK := apexPagesSeverityName(left.Fields["severity"])
	rightSeverity, rightOK := apexPagesSeverityName(right.Fields["severity"])
	if leftOK || rightOK {
		return leftOK && rightOK && strings.EqualFold(leftSeverity, rightSeverity)
	}
	return apexPagesMessageFieldEqual(left, right, "severity")
}

func apexPagesMessageFieldEqual(left, right Value, field string) bool {
	leftValue, leftOK := left.Fields[field]
	rightValue, rightOK := right.Fields[field]
	if !leftOK || !rightOK {
		return leftOK == rightOK
	}
	return leftValue.Equal(rightValue)
}

func apexPagesMessageHashCode(message Value) int32 {
	severity, _ := apexPagesSeverityName(message.Fields["severity"])
	summary := ""
	if value, ok := message.Fields["summary"]; ok {
		summary = value.String()
	}
	detail := ""
	if value, ok := message.Fields["detail"]; ok {
		detail = value.String()
	}
	return javaStringHashCode(severity + "\x00" + summary + "\x00" + detail)
}

func (vm *VM) requireTestContext(callee string) error {
	if vm.testContext == nil {
		return fmt.Errorf("%s is only available in test context", callee)
	}
	return nil
}

func (vm *VM) calleeStartsWithRuntimeReceiver(callee string, args []Value) bool {
	return vm.calleeReceiver(callee, args) == runtimeReceiver
}

type receiverKind uint8

const (
	unresolvedReceiver receiverKind = iota
	runtimeReceiver
	platformStaticReceiver
)

func (vm *VM) calleeReceiver(callee string, args []Value) receiverKind {
	root, member, ok := strings.Cut(callee, ".")
	if !ok || root == "" {
		return unresolvedReceiver
	}
	if _, ok := vm.Globals[root]; ok {
		return runtimeReceiver
	}
	if !vm.hasExactRuntimeClass(root) {
		if _, ok := vm.lookupGlobalName(root); ok {
			return runtimeReceiver
		}
	}
	if this, ok := vm.Globals["this"]; ok && this.Kind == ValueObject && !vm.runtimeOnlyDerivedField(this, root, callee, args) {
		if _, _, ok := objectFieldValue(this, root); ok {
			return runtimeReceiver
		}
		if _, _, ok := vm.lookupReceiverField(this.Type, root); ok {
			return runtimeReceiver
		}
	}
	if vm.currentClass != "" {
		if field, owner, ok := vm.lookupStaticField(vm.currentClass, root); ok {
			if !vm.typeBeforeInheritedCall(root, owner, field, callee) || !vm.callsTypeBeforeInheritedStatic(owner) {
				return runtimeReceiver
			}
			if vm.lexicalSourceClass(root) {
				if class, method, found := vm.splitClassMember(callee); found {
					if _, matched, _ := vm.resolveStaticMethodForArgs(class, method, args); matched {
						return unresolvedReceiver
					}
					if enum, ok := vm.lookupClass(class); ok && len(enum.EnumValues) != 0 {
						return unresolvedReceiver
					}
				}
			} else if _, local := vm.lookupGlobalName(root); !local && !strings.Contains(member, ".") {
				// A local spelled like the type keeps the call, as a plain
				// local does. NATIVE inherited_receiver/org.tsv Local.
				// NATIVE inherited-static-names-type/org.tsv:210-213.
				// Keep the dotted receiver fallback from reading the field again.
				if _, known := vm.generatedPlatformStaticMethodByNameArity(root, member, len(args)); known {
					return platformStaticReceiver
				}
			}
			return runtimeReceiver
		}
	}
	return unresolvedReceiver
}

// A subclass field cannot change a class reference in an inherited method.
// NATIVE class_name_and_subclass_member/org.tsv and static_factory_receiver.json.
func (vm *VM) derivedFieldBehindClass(receiver Value, name string) (Field, bool) {
	context := vm.codeClass()
	if context == "" || strings.EqualFold(receiver.Type, context) || !vm.isSubclass(receiver.Type, context) {
		return Field{}, false
	}
	if _, _, found := vm.lookupFieldForReceiver(context, name, vm.currentMethod.Dependency); found {
		return Field{}, false
	}
	field, owner, found := vm.lookupFieldForReceiver(receiver.Type, name, vm.currentMethod.Dependency)
	if !found || strings.EqualFold(owner, context) || !vm.isSubclass(owner, context) {
		return Field{}, false
	}
	return field, true
}

func (vm *VM) lexicalSourceClass(name string) bool {
	class, ok := vm.lookupClass(name)
	return ok && !class.PlatformType
}

func (vm *VM) runtimeOnlyDerivedField(receiver Value, name, callee string, args []Value) bool {
	field, derived := vm.derivedFieldBehindClass(receiver, name)
	if !derived {
		return false
	}
	if field.Access == "" || strings.EqualFold(field.Access, "private") {
		return true
	}
	className, methodName, ok := vm.splitClassMember(callee)
	if !ok || !vm.lexicalSourceClass(className) {
		return false
	}
	_, found, _ := vm.resolveStaticMethodForArgs(className, methodName, args)
	return found
}

func (vm *VM) readsClassStatic(receiver Value, parts []string) bool {
	if len(parts) < 2 || strings.EqualFold(receiver.Type, vm.codeClass()) || !vm.lexicalSourceClass(parts[0]) {
		return false
	}
	if _, derived := vm.derivedFieldBehindClass(receiver, parts[0]); !derived {
		return false
	}
	_, _, found := vm.lookupStaticField(parts[0], parts[1])
	return found
}

func (vm *VM) hasExactRuntimeClass(name string) bool {
	if vm == nil || strings.TrimSpace(name) == "" {
		return false
	}
	if _, ok := vm.classEntryRaw(name); ok {
		return true
	}
	if _, ok := lookupGeneratedPlatformTypeNamed(name); ok {
		return true
	}
	if class, ok := vm.resolveEnumClass(name); ok && class.Name == name {
		return true
	}
	return isBuiltinTypeName(name)
}

func (vm *VM) webServiceCalloutInvoke(args []Value, result *Result) (Value, error) {
	if len(args) != 4 {
		return Null, fmt.Errorf("WebServiceCallout.invoke expects stub, request, response map, and options")
	}
	if args[2].Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Argument 3 cannot be null")
	}
	if args[2].Kind != ValueMap {
		return Null, fmt.Errorf("WebServiceCallout.invoke expects response map")
	}
	if args[3].Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Argument 4 cannot be null")
	}
	if args[3].Kind != ValueList {
		return Null, fmt.Errorf("WebServiceCallout.invoke expects 7 option strings")
	}
	if len(args[3].Coll.GetList()) != 7 {
		return Null, newExceptionError("TypeException", fmt.Sprintf("Invalid info with length %d", len(args[3].Coll.GetList())))
	}
	for _, option := range args[3].Coll.GetList() {
		if option.Kind != ValueString && option.Kind != ValueNull {
			return Null, fmt.Errorf("WebServiceCallout.invoke expects 7 option strings")
		}
	}
	if vm.testContext == nil || vm.testContext.WebServiceMock.Kind == ValueObject {
		if err := vm.checkCalloutAllowed(); err != nil {
			return Null, err
		}
	}
	// A missing callout stub fails before hosted transport. Registered
	// mocks keep their existing response-map dispatch, including null stubs.
	if args[0].Kind == ValueNull && vm.testContext == nil {
		return Null, newExceptionError("CalloutException", "Web service callout failed: Callout stub not found: null")
	}
	if vm.testContext == nil {
		return Null, unsupportedCallError("WebServiceCallout.invoke real network transport")
	}
	if vm.testContext.WebServiceMock.Kind != ValueObject {
		return Null, newExceptionError("TypeException", "Methods defined as TestMethod do not support Web service callouts")
	}
	if err := vm.incrementLimit("callouts", 1); err != nil {
		return Null, err
	}
	appendTrace(result, "apex.callout.webservice", "apex.callout", map[string]any{"operation": "WebServiceCallout.invoke"})
	// The mock receives the caller's response map unchanged. Generated WSDL
	// methods seed response_x with null and require the mock to supply a result.
	if args[2].Coll.GetMap() == nil {
		args[2].SetMap(make(map[string]Value))
	}
	if args[2].Coll.GetMapKeys() == nil {
		args[2].SetMapKeys(make(map[string]Value))
	}
	mockArgs := []Value{
		args[0],
		args[1],
		args[2],
		args[3].Coll.GetList()[0],
		args[3].Coll.GetList()[1],
		args[3].Coll.GetList()[3],
		args[3].Coll.GetList()[4],
		args[3].Coll.GetList()[5],
		args[3].Coll.GetList()[6],
	}
	mock := vm.testContext.WebServiceMock
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(mock.Type, "doInvoke", mockArgs)
	if ambiguous {
		return Null, vm.ambiguousOverloadError(mock.Type+".doInvoke", mockArgs)
	}
	if !ok {
		return Null, fmt.Errorf("WebServiceMock %s must implement doInvoke", mock.Type)
	}
	_, err := vm.callMethodWithReceiver(target, mock, mockArgs, result)
	return Null, err
}

func (vm *VM) emptyChildRelationshipForEach(expr ir.Expr) (Value, bool) {
	path := expr.Name
	if path == "" {
		path = expr.Callee
	}
	// Direct traversal of getSObjects uses the empty relationship view even
	// though the getter itself returns null. A stored null list still throws.
	dot := strings.LastIndex(path, ".")
	if expr.Kind == ir.ExprCall && dot >= 0 && strings.EqualFold(path[dot+1:], "getSObjects") && expr.Left == nil && len(expr.Args) == 1 && expr.Args[0].Kind == ir.ExprLiteral {
		relationship, err := parseLiteral(expr.Args[0].Value)
		if err != nil || relationship.Kind != ValueString {
			return Null, false
		}
		path = path[:dot] + "." + relationship.Text
	}
	parts := strings.Split(path, ".")
	if len(parts) < 2 {
		return Null, false
	}
	rootName := parts[0]
	if actual, ok := vm.lookupGlobalName(rootName); ok {
		rootName = actual
	}
	receiver, ok := vm.Globals[rootName]
	if !ok || receiver.Kind != ValueObject {
		return Null, false
	}
	if len(parts) > 2 {
		value, err := vm.lookupPath(receiver, parts[1:len(parts)-1])
		if err != nil || value.Kind != ValueObject {
			return Null, false
		}
		receiver = value
	}
	relationshipName := parts[len(parts)-1]
	if relationshipType, ok := vm.jsonSObjectChildRelationshipType(receiver.Type, relationshipName); ok {
		children := List()
		children.Type = relationshipType
		return children, true
	}
	return Null, false
}

func forEachExprContext(expr ir.Expr) string {
	switch {
	case expr.Name != "":
		return ": " + expr.Name
	case expr.Callee != "":
		return ": " + expr.Callee
	default:
		return ""
	}
}

func (vm *VM) executeObjectForEach(source string, inst ir.Instruction, result *Result, iterable Value) (execOutcome, error) {
	iterator := iterable
	if !isIteratorValue(iterator) {
		var err error
		iterator, err = vm.iteratorForObject(iterable, result)
		if err != nil {
			return execOutcome{}, err
		}
	}
	_, existed := vm.Globals[inst.Name]
	previous := vm.Globals[inst.Name]
	previousType, hadType := vm.VarTypes[inst.Name]
	const iteratorName = forEachIteratorName
	previousIterator, hadIterator := vm.Globals[iteratorName]
	previousIteratorType, hadIteratorType := vm.VarTypes[iteratorName]
	defer func() {
		if existed {
			vm.Globals[inst.Name] = previous
		} else {
			delete(vm.Globals, inst.Name)
		}
		if hadType {
			vm.VarTypes[inst.Name] = previousType
		} else {
			delete(vm.VarTypes, inst.Name)
		}
		if hadIterator {
			vm.Globals[iteratorName] = previousIterator
		} else {
			delete(vm.Globals, iteratorName)
		}
		if hadIteratorType {
			vm.VarTypes[iteratorName] = previousIteratorType
		} else {
			delete(vm.VarTypes, iteratorName)
		}
	}()
	vm.Globals[iteratorName] = iterator
	vm.VarTypes[iteratorName] = iterator.Type
	for iteration := 0; ; iteration++ {
		if err := vm.chargeLoopIteration("enhanced for", iteration); err != nil {
			return execOutcome{}, err
		}
		hasNext, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "hasNext", nil, result)
		if err != nil {
			return execOutcome{}, err
		}
		if !handled || hasNext.Kind != ValueBool {
			return execOutcome{}, fmt.Errorf("enhanced for iterator requires Boolean hasNext")
		}
		if !hasNext.Bool {
			return execOutcome{}, nil
		}
		value, handled, err := vm.callValueMember(iteratorName, vm.Globals[iteratorName], "next", nil, result)
		if err != nil {
			return execOutcome{}, err
		}
		if !handled {
			return execOutcome{}, fmt.Errorf("enhanced for iterator requires next")
		}
		coerced, err := vm.coerceAssignable(inst.Type, value)
		if err != nil {
			return execOutcome{}, fmt.Errorf("%s %s: %w", inst.Type, inst.Name, err)
		}
		vm.Globals[inst.Name] = coerced
		vm.VarTypes[inst.Name] = inst.Type
		out, err := vm.executeProgram(ir.Program{Instructions: inst.Then, Source: source}, result)
		if err != nil {
			return execOutcome{}, err
		}
		switch out.signal {
		case signalNone:
		case signalContinue:
		case signalBreak:
			return execOutcome{}, nil
		default:
			return out, nil
		}
	}
}

func (vm *VM) iteratorForObject(iterable Value, result *Result) (Value, error) {
	if iterable.Kind == ValueNull {
		return Null, newNullDereferenceError("enhanced for over null collection")
	}
	dispatchType := runtimeObjectType(iterable)
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(dispatchType, "iterator", nil)
	if ambiguous {
		return Null, vm.ambiguousOverloadError(dispatchType+".iterator", nil)
	}
	if !ok && iterable.Static != "" && !strings.EqualFold(iterable.Static, dispatchType) {
		target, ok, ambiguous = vm.resolveInstanceMethodForArgs(iterable.Static, "iterator", nil)
		if ambiguous {
			return Null, vm.ambiguousOverloadError(iterable.Static+".iterator", nil)
		}
	}
	if !ok {
		return Null, fmt.Errorf("enhanced for requires List, Set, or Iterable, got %s", iterable.Kind)
	}
	iterator, err := vm.callMethodWithReceiver(target, iterable, nil, result)
	if err != nil {
		return Null, err
	}
	if iterator.Kind == ValueNull {
		return Null, newNullDereferenceError("enhanced for over null iterator")
	}
	return iterator, nil
}

// ensureObjectComplete reports whether ensureObject would leave the object's
// schema as it is: the object exists and already has every field and relation
// of definition that the standard field policy keeps. It reads definition and
// never keeps it. Like ensureObject on that path, it gives the object a record
// map if it has none.
func ensureObjectComplete(org *storage.OrgState, definition storage.ObjectDefinition) bool {
	existing, ok := org.Objects[definition.APIName]
	if !ok {
		return false
	}
	// This ensure only adds absent fields/relations. Prove that its exact
	// merge would be a no-op before copying a frozen definition. Record
	// map initialization does not change schema preparation. A field the
	// applied standard field policy removed stays removed: re-adding it
	// would undo EnsureStandardObject on every call.
	for name := range definition.Fields {
		if _, ok := existing.Definition.Fields[name]; !ok && !storage.StandardFieldPolicyRemovesField(existing.Definition, name) {
			return false
		}
	}
	for _, relation := range definition.Relations {
		found := false
		for _, current := range existing.Definition.Relations {
			if current.Field == relation.Field {
				found = true
				break
			}
		}
		if !found && !storage.StandardFieldPolicyRemovesField(existing.Definition, relation.Field) {
			return false
		}
	}
	if existing.Records == nil {
		existing.SetRecords(make(map[storage.ID]storage.Record))
		org.Objects[definition.APIName] = existing
	}
	return true
}

// ensureObject treats definition as a read-only template. Schema writes own
// the fields and relationships they install.
func ensureObject(org *storage.OrgState, definition storage.ObjectDefinition) {
	if org.Objects == nil {
		org.Objects = make(map[string]storage.ObjectState)
	}
	if ensureObjectComplete(org, definition) {
		return
	}
	if existing, ok := org.Objects[definition.APIName]; ok {
		org.ClearRuntimeSchemaStamp()
		existing.Definition = existing.Definition.Clone()
		definition = definition.Clone()
		if existing.Records == nil {
			existing.SetRecords(make(map[storage.ID]storage.Record))
		}
		if existing.Definition.Fields == nil {
			existing.Definition.Fields = definition.Fields
		} else {
			for name, field := range definition.Fields {
				if _, ok := existing.Definition.Fields[name]; !ok && !storage.StandardFieldPolicyRemovesField(existing.Definition, name) {
					existing.Definition.Fields[name] = field
				}
			}
		}
		for _, relation := range definition.Relations {
			found := false
			for _, existingRelation := range existing.Definition.Relations {
				if existingRelation.Field == relation.Field {
					found = true
					break
				}
			}
			if !found && !storage.StandardFieldPolicyRemovesField(existing.Definition, relation.Field) {
				existing.Definition.Relations = append(existing.Definition.Relations, relation)
			}
		}
		org.Objects[definition.APIName] = existing
		return
	}
	org.ClearRuntimeSchemaStamp()
	org.Objects[definition.APIName] = storage.NewObjectState(definition.Clone())
}

func (vm *VM) recordApexClass(className string) storage.ID {
	vm.ensureAsyncObjects()
	return vm.recordApexClassRecord(className)
}

func (vm *VM) recordApexClassRecord(className string) storage.ID {
	fallbackID := storage.ID(asyncApexClassID(className))
	if vm.Org == nil || className == "" {
		return fallbackID
	}
	storage.EnsureMutableObjectRecords(vm.Org, "ApexClass")
	object := vm.Org.Objects["ApexClass"]
	namespace, localName := splitApexClassName(className)
	if namespace == "" {
		namespace = vm.apexClassNamespace(localName)
	}
	projection := func() storage.Record {
		return storage.Record{
			ID:     fallbackID,
			Object: "ApexClass",
			Fields: map[string]storage.Value{
				"Name":            storage.StringValue(localName),
				"NamespacePrefix": apexClassNamespaceValue(namespace),
			},
		}
	}
	if id, ok := findApexClassRecordID(object, localName, namespace); ok {
		// The publisher may already have projected this class for its own job.
		if id == fallbackID && vm.saveSubscriber != nil && vm.isolationJournal != nil {
			vm.isolationJournal.RequireProjection(projection())
		}
		return id
	}
	if _, ok := object.Records[fallbackID]; ok {
		return fallbackID
	}
	vm.recordIsolationJournalMutation("ApexClass", fallbackID, storage.Record{}, false)
	object.PutRecord(fallbackID, projection())
	vm.Org.Objects["ApexClass"] = object
	return fallbackID
}

func findApexClassRecordID(object storage.ObjectState, localName, namespace string) (storage.ID, bool) {
	for id, record := range object.Records {
		if !storageStringValueEquals(record.Fields["Name"], localName) {
			continue
		}
		nsValue := record.Fields["NamespacePrefix"]
		if strings.TrimSpace(namespace) == "" {
			if nsValue.Kind == storage.ValueNull || (nsValue.Kind == storage.ValueString && strings.TrimSpace(nsValue.String) == "") {
				return id, true
			}
			continue
		}
		if storageStringValueEquals(nsValue, namespace) {
			return id, true
		}
	}
	return "", false
}

func (vm *VM) apexClassNamespace(localName string) string {
	if vm == nil {
		return ""
	}
	if class, ok := vm.lookupClass(localName); ok && strings.TrimSpace(class.Namespace) != "" {
		return class.Namespace
	}
	if vm.Org != nil {
		return strings.TrimSpace(vm.Org.Namespace)
	}
	return ""
}

func splitApexClassName(className string) (string, string) {
	namespace, localName, ok := strings.Cut(className, ".")
	if !ok || strings.TrimSpace(namespace) == "" || strings.TrimSpace(localName) == "" {
		return "", className
	}
	return namespace, localName
}

func apexClassNamespaceValue(namespace string) storage.Value {
	if strings.TrimSpace(namespace) == "" {
		return storage.NullValue()
	}
	return storage.StringValue(namespace)
}

func (vm *VM) sObjectNameForIDPrefix(prefix string) (string, bool) {
	if vm.Org != nil {
		if name, ok := vm.orgObjectNameForKeyPrefix(prefix); ok {
			return name, true
		}
		owner := storage.StandardKeyPrefixOwner(prefix)
		// A lazy org installs an object with the prefix the unique assignment
		// gives it, which can differ from the catalog prefix.
		if spreadOwner := vm.Org.SpreadKeyPrefixOwner(prefix); spreadOwner != "" {
			owner = spreadOwner
		}
		if owner != "" {
			if name, ok := vm.lazyStandardObject(owner); ok {
				return name, true
			}
		}
	}
	name, ok := standardSObjectPrefixes()[prefix]
	return name, ok
}

// orgObjectNameForKeyPrefix returns the first object in name order whose key
// prefix is prefix. One pass keeps the smallest matching name, which is the
// object a scan of the sorted names would reach first.
func (vm *VM) orgObjectNameForKeyPrefix(prefix string) (string, bool) {
	return orgObjectNameForKeyPrefix(vm.Org, prefix)
}

func scanOrgObjectNameForKeyPrefix(objects map[string]storage.ObjectState, prefix string) (string, bool) {
	keyPrefixScans.Add(1)
	name, found := "", false
	for candidate := range objects {
		if found && candidate >= name {
			continue
		}
		if objects[candidate].Definition.KeyPrefix == prefix {
			name, found = candidate, true
		}
	}
	return name, found
}

func (vm *VM) sObjectNameForID(idText string) (string, bool) {
	if len(idText) < 3 {
		return "", false
	}
	if vm.Org != nil {
		if name, ok := vm.orgObjectNameHoldingID(storage.ID(idText)); ok {
			return name, true
		}
		if vm.outboundTemplateStockRowID(idText) {
			return "OutboundEngagementTmplView", true
		}
	}
	return vm.sObjectNameForIDPrefix(idText[:3])
}

// orgObjectNameHoldingID returns the first object in name order that stores
// id, in its 15 or 18 character form: the object a scan of the sorted names
// would reach first.
func (vm *VM) orgObjectNameHoldingID(id storage.ID) (string, bool) {
	if id == "" {
		return "", false
	}
	objects := vm.Org.Objects
	name, found := "", false
	// An exact key is a map lookup. Find the smallest name that holds one.
	for candidate := range objects {
		if found && candidate >= name {
			continue
		}
		if _, ok := objects[candidate].Records[id]; ok {
			name, found = candidate, true
		}
	}
	// The other form of the Id needs a walk of an object's records. Only an
	// object that sorts before the exact holder can still win.
	for candidate := range objects {
		if found && candidate >= name {
			continue
		}
		records := objects[candidate].Records
		if len(records) == 0 {
			continue
		}
		if vm.recordAccess != nil {
			// File links can name many different parents in one read.
			if _, ok := vm.sharingRecord(candidate, id); ok {
				name, found = candidate, true
			}
		} else if _, _, ok := storage.LookupRecordByID(records, id); ok {
			name, found = candidate, true
		}
	}
	return name, found
}

func idTextFromValue(value Value) (string, bool) {
	switch value.Kind {
	case ValueString:
		return value.Text, true
	case ValueObject:
		if strings.EqualFold(value.Type, "Id") {
			return platformScalarObjectText(value)
		}
	}
	return "", false
}

func idPrefix(idText string) string {
	if len(idText) < 3 {
		return idText
	}
	return idText[:3]
}

var standardSObjectPrefixes = sync.OnceValue(func() map[string]string {
	prefixes := map[string]string{
		"001": "Account",
		"003": "Contact",
		"005": "User",
		"006": "Opportunity",
		"00G": "Group",
		"00Q": "Lead",
		"00T": "Task",
		"00U": "Event",
		"00D": "Organization",
		"500": "Case",
		"701": "Campaign",
		"707": "AsyncApexJob",
	}
	for objectName, prefix := range storage.StandardKeyPrefixes() {
		if prefix != "" {
			prefixes[prefix] = objectName
		}
	}
	return prefixes
})

var commonSObjectTypeNames []string
var commonSObjectTypeNameSet map[string]bool

type generatedPlatformType struct {
	Name             string
	Kind             apexast.DeclarationKind
	SuperClass       string
	Interfaces       []string
	IsAbstract       bool
	EnumHashBase     *int64
	Fields           map[string]Field
	FieldOrder       []string
	StaticFields     map[string]Field
	StaticFieldOrder []string
	Constructors     []Method
}

func datetimeLegacyIsoFractionalTruncate(value Value) bool {
	flag, ok := value.Fields["legacyIsoFractionalTruncate"]
	return ok && flag.Kind == ValueBool && flag.Bool
}

func defaultURLPort(scheme string) int64 {
	switch strings.ToLower(scheme) {
	case "http":
		return 80
	case "https":
		return 443
	case "ftp":
		return 21
	default:
		return -1
	}
}

const dateSecondOfDayField = "gladeDateSecondOfDay"

// An Apex Date renders a calendar day, but a timestamp supplied by a system
// field retains the time for equality and conversion to Datetime.
func platformDateInstant(value Value) (time.Time, error) {
	date, err := parsePlatformDate(value)
	return date.Add(time.Duration(value.Fields[dateSecondOfDayField].Int) * time.Second), err
}

func parsePlatformDate(value Value) (time.Time, error) {
	text, err := platformScalarText(value, "Date")
	if err != nil {
		return time.Time{}, err
	}
	date, err := parseDateText(text)
	if err != nil {
		if extended, ok := parseExtendedDateYear(text); ok {
			return extended, nil
		}
		return parsePlatformDateText(text)
	}
	return date, nil
}

func parsePlatformDatetime(value Value) (time.Time, error) {
	text, err := platformScalarText(value, "Datetime")
	if err != nil {
		return time.Time{}, err
	}
	parsed, err := parseDatetimeTextAllowDateOnly(text)
	if err != nil {
		if parsed, err = parsePlatformDatetimeText(text); err != nil {
			return time.Time{}, newExceptionError("System.TypeException", "Invalid date/time: "+text)
		}
		return parsed, nil
	}
	return parsed.UTC(), nil
}

// julianWallClock returns the wall clock of a civil date and time as a UTC
// instant on the calendar the native Datetime builders use: java.util's
// GregorianCalendar, which reads a civil date before 1582-10-15 as Julian.
// Native dth_DthHash_T_i27 (surf_collections_strings): newInstanceGmt(Date,
// Time) and valueOfGmt for 1582-10-14 23:59:59.999 land ten days after the
// proleptic Gregorian instant of the same civil date. Dates from the cutover
// on use the Gregorian calendar, so the helper changes nothing there.
func julianWallClock(year, month, day, hour, minute, second, millisecond int) time.Time {
	days := hybridDays(year, month, day)
	clock := (int64(hour)*3600+int64(minute)*60+int64(second))*1000 + int64(millisecond)
	return time.UnixMilli(days*86400000 + clock).UTC()
}

// gregorianCutover is 1582-10-15T00:00:00Z, the first instant of the Gregorian calendar.
var gregorianCutover = time.Date(1582, time.October, 15, 0, 0, 0, 0, time.UTC)

// julianReadInstant shifts a pre-cutover instant by whole days so the proleptic
// Gregorian fields of the result are the hybrid-calendar civil fields of the
// original. The Datetime readers (year, month, day, date, format, text and
// their Gmt forms) call it, so they read back the civil date the builders
// (julianWallClock) were given. Instants from the cutover on come back
// unchanged. The time of day and the instant itself (getTime, hashCode,
// comparison, JSON) are not affected.
func julianReadInstant(t time.Time) time.Time {
	if !t.Before(gregorianCutover) {
		return t
	}
	unix := t.UTC().Unix()
	days := unix / 86400
	if unix%86400 < 0 {
		days--
	}
	year, month, day := hybridCivil(days)
	if year < 1 {
		return t
	}
	midnight := time.Unix(days*86400, 0).UTC()
	return t.Add(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Sub(midnight))
}

// julianDayNumber is the Julian-calendar civil date to day number conversion.
func julianDayNumber(year, month, day int) int {
	a := (14 - month) / 12
	y := year + 4800 - a
	m := month + 12*a - 3
	return day + (153*m+2)/5 + 365*y + y/4 - 32083
}

// datetimeFromCapturedLocalParts builds a Datetime from civil parts the way the
// native builders do, with the Julian reading of pre-cutover dates.
func datetimeFromCapturedLocalParts(year, month, day, hour, minute, second, millisecond int, zoneID string) (time.Time, error) {
	wall := julianWallClock(year, month, day, hour, minute, second, millisecond)
	return datetimeFromLocalParts(wall.Year(), int(wall.Month()), wall.Day(), wall.Hour(), wall.Minute(), wall.Second(), wall.Nanosecond()/int(time.Millisecond), zoneID)
}

func datetimeFromLocalParts(year, month, day, hour, minute, second, millisecond int, zoneID string) (time.Time, error) {
	canonical, offset, ok := parseFixedTimeZoneID(zoneID)
	if ok {
		return time.Date(year, time.Month(month), day, hour, minute, second, millisecond*int(time.Millisecond), time.FixedZone(canonical, int(offset/time.Second))).UTC(), nil
	}
	zone, ok := supportedNamedTimeZone(zoneID)
	if !ok {
		if zoneID == "Pacific/Kiritimati" {
			return datetimeKiritimatiFromUniqueLocalParts(year, month, day, hour, minute, second, millisecond)
		}
		return time.Time{}, unsupportedCallError("Datetime.newInstance timezone " + zoneID)
	}
	// Native dt03 (surf_datetime_locale): an ambiguous local time takes the
	// post-transition (standard-time) occurrence, as valueOf does.
	return zone.instantFromLocal(year, time.Month(month), day, hour, minute, second, millisecond, true), nil
}

func datetimeKiritimatiFromUniqueLocalParts(year, month, day, hour, minute, second, millisecond int) (time.Time, error) {
	const zoneID = "Pacific/Kiritimati"
	location, err := storage.LoadTimeZone(zoneID)
	if err != nil {
		return time.Time{}, unsupportedCallError("Datetime.newInstance timezone " + zoneID)
	}
	wall := time.Date(year, time.Month(month), day, hour, minute, second, millisecond*int(time.Millisecond), time.UTC)
	offsets := make(map[int]struct{})
	for delta := -48 * time.Hour; delta <= 48*time.Hour; delta += time.Hour {
		_, offset := wall.Add(delta).In(location).Zone()
		offsets[offset] = struct{}{}
	}
	var matches []time.Time
	for offset := range offsets {
		candidate := wall.Add(-time.Duration(offset) * time.Second).UTC()
		local := candidate.In(location)
		if local.Year() != wall.Year() || local.Month() != wall.Month() || local.Day() != wall.Day() ||
			local.Hour() != wall.Hour() || local.Minute() != wall.Minute() || local.Second() != wall.Second() || local.Nanosecond() != wall.Nanosecond() {
			continue
		}
		duplicate := false
		for _, match := range matches {
			if match.Equal(candidate) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			matches = append(matches, candidate)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	// Salesforce's choice for skipped or repeated Kiritimati civil times is
	// unsettled here; keep those cases unsupported instead of guessing.
	return time.Time{}, unsupportedCallError("Datetime.newInstance timezone " + zoneID)
}

func datetimeValueOfLocalClock(value time.Time, zoneID string) (time.Time, error) {
	// A repeated civil time resolves to the later instant, as newInstance does
	// (surf_datetime_locale dt03 and dg01: Los Angeles, Sydney, Auckland, Adelaide).
	if zoneID == "America/Los_Angeles" {
		if _, ok := supportedNamedTimeZone(zoneID); ok {
			return datetimeFromCapturedLocalParts(value.Year(), int(value.Month()), value.Day(), value.Hour(), value.Minute(), value.Second(), 0, zoneID)
		}
	}
	if zoneID == "Pacific/Kiritimati" {
		return time.Time{}, unsupportedCallError("Datetime.newInstance timezone " + zoneID)
	}
	return datetimeFromCapturedLocalParts(value.Year(), int(value.Month()), value.Day(), value.Hour(), value.Minute(), value.Second(), 0, zoneID)
}

func addMonthsClamped(value time.Time, months int) time.Time {
	year, month, day := value.Date()
	monthIndex := year*12 + int(month) - 1 + months
	targetYear := monthIndex / 12
	targetMonthIndex := monthIndex % 12
	if targetMonthIndex < 0 {
		targetMonthIndex += 12
		targetYear--
	}
	targetMonth := time.Month(targetMonthIndex + 1)
	if maxDay := daysInMonth(targetYear, targetMonth); day > maxDay {
		day = maxDay
	}
	return time.Date(targetYear, targetMonth, day, value.Hour(), value.Minute(), value.Second(), value.Nanosecond(), value.Location())
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func parseDatetimeText(text string) (time.Time, error) {
	text = normalizeDatetimeShortTimezoneOffset(strings.TrimSpace(text))
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z0700",
		"2006-01-02T15:04:05Z0700",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999Z0700",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05Z0700",
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05",
	} {
		if value, err := time.Parse(layout, text); err == nil {
			year := value.Year()
			if err := validateDateParts(year, int(value.Month()), value.Day()); err != nil {
				return time.Time{}, err
			}
			return value, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported Datetime value %q", text)
}

var datetimeValueOfLocalPartsPattern = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2}) (\d{1,2}):(\d{1,2}):(\d+)`)

// The string overload reads calendar/clock fields, carries overflow and ignores
// the suffix after the seconds. It does not accept the ISO separator. Keep the
// shared ISO parser for stored values and implicit assignment separate.
// Native controls: P023/P024 and preservation O001-O016, controls K010-K020/K049-K050.
func parseDatetimeValueOfText(text string) (time.Time, error) {
	trimmed := strings.TrimSpace(text)
	matches := datetimeValueOfLocalPartsPattern.FindStringSubmatch(trimmed)
	if matches == nil {
		return time.Time{}, fmt.Errorf("unsupported Datetime value %q", text)
	}
	year, _ := strconv.Atoi(matches[1])
	month, _ := strconv.Atoi(matches[2])
	day, _ := strconv.Atoi(matches[3])
	hour, _ := strconv.Atoi(matches[4])
	minute, _ := strconv.Atoi(matches[5])
	second, _ := strconv.Atoi(matches[6])
	value := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
	if value.Year() < 1 || value.Year() > 9999 {
		return time.Time{}, fmt.Errorf("unsupported Datetime value %q", text)
	}
	return value, nil
}

var datetimeShortTimezoneOffsetPattern = regexp.MustCompile(`^(.+[T ][0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?)([+-])([0-9]{1,2})$`)
var datetimeUnsignedShortTimezoneOffsetPattern = regexp.MustCompile(`^(.+[T ][0-9]{2}:[0-9]{2}:[0-9]{2})([0-9]{1,2})$`)

func normalizeDatetimeShortTimezoneOffset(text string) string {
	matches := datetimeShortTimezoneOffsetPattern.FindStringSubmatch(text)
	if matches != nil {
		hour, err := strconv.Atoi(matches[3])
		if err != nil {
			return text
		}
		return fmt.Sprintf("%s%s%02d:00", matches[1], matches[2], hour)
	}
	matches = datetimeUnsignedShortTimezoneOffsetPattern.FindStringSubmatch(text)
	if matches == nil {
		return text
	}
	hour, err := strconv.Atoi(matches[2])
	if err != nil || hour > 14 {
		return text
	}
	return fmt.Sprintf("%s+%02d:00", matches[1], hour)
}

func parseDatetimeTextAllowDateOnly(text string) (time.Time, error) {
	if value, err := parseDatetimeText(text); err == nil {
		return value, nil
	}
	return parseDateText(text)
}

// parse is locale-dependent; it does not share valueOf or ISO assignment grammar.
func parseDatetimeParseTextForLocale(text, zoneID, locale string) (time.Time, error) {
	if locale == "en_CA" {
		// date_parse_pivot_c14 (API 62.0 and 67.0, en_CA user): the format() text is
		// "2008-01-28, 3:04 p.m."; "PM", "pm" and unpadded month/hour parse, while the
		// 24-hour form, the slash form, a missing comma and "PM." throw. Two-digit years
		// pivot like Date.parse.
		return parseDatetimeParseFields(text, zoneID, datetimeParseDashPattern, 2, 3, 1, false)
	}
	if grammar, ok := dayFirstParseGrammars[locale]; ok {
		return parseDayFirstDatetimeParse(text, zoneID, grammar)
	}
	if !apexYearPivotCaptured(locale) {
		return parseDatetimeParseTextLegacy(text, zoneID)
	}
	return parseDatetimeParseText(text, zoneID)
}

// apexYearPivotCaptured reports whether date_parse_pivot_c14 covers the
// locale's month-first fallback grammar. Only en_US (and en_CA, handled
// above) were captured; the date_parse_pivot_locales_c4 day-first locales
// (dayFirstParseGrammars) are handled above too. Other locales keep the
// earlier Go-layout grammar until rows exist for them.
func apexYearPivotCaptured(locale string) bool {
	return locale == "" || locale == "en_US"
}

func parseDatetimeParseText(text, zoneID string) (time.Time, error) {
	return parseDatetimeParseFields(text, zoneID, datetimeParseSlashPattern, 1, 2, 3, true)
}

// parseDatetimeParseTextLegacy is the pre-pivot month-first grammar
// (two- or four-digit years, Go's 69 pivot) kept for uncaptured locales.
func parseDatetimeParseTextLegacy(text, zoneID string) (time.Time, error) {
	text = strings.TrimSpace(text)
	location := time.UTC
	if strings.TrimSpace(zoneID) != "" {
		if loaded, err := storage.LoadTimeZone(zoneID); err == nil {
			location = loaded
		}
	}
	for _, layout := range []string{
		"1/2/2006, 3:04 PM",
		"01/02/2006, 03:04 PM",
		"1/2/06, 3:04 PM",
		"01/02/06, 03:04 PM",
	} {
		if value, err := time.ParseInLocation(layout, text, location); err == nil {
			if err := validateDateParts(value.Year(), int(value.Month()), value.Day()); err != nil {
				return time.Time{}, err
			}
			return value, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
}

func parseDateText(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	if idx := strings.Index(text, ","); idx > 0 {
		if value, err := parseDateText(text[:idx]); err == nil {
			return value, nil
		}
	}
	for _, layout := range []string{
		"2006-01-02", "2006-1-2",
		"2006-01-02 15:04:05", "2006-1-2 15:04:05",
		"2006-01-02T15:04:05", "2006-1-2T15:04:05",
	} {
		if value, err := time.Parse(layout, text); err == nil {
			if err := validateDateParts(value.Year(), int(value.Month()), value.Day()); err != nil {
				return time.Time{}, err
			}
			return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	if value, err := parseDatetimeText(text); err == nil {
		return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC), nil
	}
	return time.Time{}, fmt.Errorf("unsupported Date value %q", text)
}

func parsePlatformDateText(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{"2006-01-02", "2006-1-2"} {
		if value, err := time.Parse(layout, text); err == nil {
			if value.Year() < 0 || value.Year() > 9999 {
				return time.Time{}, fmt.Errorf("unsupported Date value %q", text)
			}
			if value.Format("2006-01-02") != text {
				return time.Time{}, fmt.Errorf("unsupported Date value %q", text)
			}
			return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported Date value %q", text)
}

func parsePlatformDatetimeText(text string) (time.Time, error) {
	normalized := normalizeDatetimeShortTimezoneOffset(strings.TrimSpace(text))
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02T15:04:05.999999999Z0700",
		"2006-01-02T15:04:05Z0700",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999Z0700",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05Z0700",
		"2006-01-02 15:04:05.000",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.000",
		"2006-01-02T15:04:05",
	} {
		if value, err := time.Parse(layout, normalized); err == nil {
			if value.Year() < 0 || value.Year() > 9999 {
				return time.Time{}, fmt.Errorf("unsupported Datetime value %q", text)
			}
			return value, nil
		}
	}
	if value, err := parsePlatformDateText(text); err == nil {
		return value, nil
	}
	return time.Time{}, fmt.Errorf("unsupported Datetime value %q", text)
}

// Date.parse uses the locale grammar; Date.valueOf retains its separate parser.
func parseDateParseTextForLocale(text, locale string) (time.Time, error) {
	if locale == "en_CA" {
		// Org capture 2026-11-03 (API 62.0 and 67.0, en_CA user): yyyy-MM-dd and the unpadded
		// yyyy-M-d parse; m/d/y, y/m/d, month 13 and 1990-02-30 throw "Invalid date". No
		// fallback to the en_US layouts: the capture rejects them. The year token follows
		// parseApexYearToken (date_parse_pivot_c14): "00" throws here, unlike en_US.
		return parseDateParseFields(text, dateParseDashPattern, 2, 3, 1, false)
	}
	if grammar, ok := dayFirstParseGrammars[locale]; ok {
		// Org captures scratch_country_locale_no, _de and _gb: the month-first
		// layout does not apply to these locales, so there is no fallback.
		return parseDateParseFields(text, grammar.date, 2, 1, 3, grammar.zeroTwoDigit)
	}
	if locale == "ja_JP" && dateParseMonthFirstFullYear.MatchString(strings.TrimSpace(text)) {
		// Native dt02 (surf_datetime_locale): a ja_JP user's Date.parse rejects
		// the month-first m/d/yyyy form that en_US accepts. Two-digit years
		// have no row and keep the legacy grammar.
		return time.Time{}, fmt.Errorf("unsupported Date parse value %q", text)
	}
	if !apexYearPivotCaptured(locale) {
		return parseDateParseTextLegacy(text)
	}
	return parseDateParseText(text)
}

func parseDateParseText(text string) (time.Time, error) {
	return parseDateParseFields(text, dateParseSlashPattern, 1, 2, 3, true)
}

// parseDateParseTextLegacy is the pre-pivot month-first grammar kept for
// uncaptured locales (see apexYearPivotCaptured).
func parseDateParseTextLegacy(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{"1/2/2006", "01/02/2006", "1/2/06", "01/02/06"} {
		if value, err := time.Parse(layout, text); err == nil {
			if err := validateDateParts(value.Year(), int(value.Month()), value.Day()); err != nil {
				return time.Time{}, err
			}
			return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported Date parse value %q", text)
}

// Date.parse and Datetime.parse field grammars. Month and day take one or two
// digits; the year token follows parseApexYearToken.
var dateParseMonthFirstFullYear = regexp.MustCompile(`^\d{1,2}/\d{1,2}/\d{4}$`)

var (
	dateParseSlashPattern     = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d+)$`)
	dateParseDashPattern      = regexp.MustCompile(`^(\d+)-(\d{1,2})-(\d{1,2})$`)
	datetimeParseSlashPattern = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d+), (\d{1,2}):(\d{2}) (AM|PM)$`)
	datetimeParseDashPattern  = regexp.MustCompile(`^(\d+)-(\d{1,2})-(\d{1,2}), (\d{1,2}):(\d{2}) (AM|PM|am|pm|a\.m\.|p\.m\.)$`)
)

// dayFirstParseGrammars are the day-first Date.parse and Datetime.parse
// grammars captured in date_parse_pivot_locales_c4 (API 62.0 and 67.0):
// dd.MM.y (de_DE, no, no_NO) and dd/MM/y (en_GB, fr_FR; fr_FR date_locale_a12_c14
// round-trips 28/01/2008 too), then ", HH:mm" or, for fr_FR, " HH:mm". The year
// token pivots as parseApexYearToken; "00" is 2000 only for de_DE. ISO, slash
// month-first and 12-hour forms throw.
type dayFirstParseGrammar struct {
	date, datetime *regexp.Regexp
	zeroTwoDigit   bool
}

var (
	dayFirstDotDate     = regexp.MustCompile(`^(\d{2})\.(\d{2})\.(\d+)$`)
	dayFirstDotDatetime = regexp.MustCompile(`^(\d{2})\.(\d{2})\.(\d+), (\d{1,2}):(\d{2})$`)
	dayFirstSlashDate   = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d+)$`)
	// surf_datetime_locale dt02: an en_GB user's Date.parse accepts unpadded
	// day and month ("3/8/2026" is 3 August).
	dayFirstSlashDateLoose = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})/(\d+)$`)
	dayFirstSlashDatetime  = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d+), (\d{1,2}):(\d{2})$`)
	dayFirstSpaceDatetime  = regexp.MustCompile(`^(\d{2})/(\d{2})/(\d+) (\d{1,2}):(\d{2})$`)
	dayFirstParseGrammars  = map[string]dayFirstParseGrammar{
		"de_DE": {date: dayFirstDotDate, datetime: dayFirstDotDatetime, zeroTwoDigit: true},
		"no":    {date: dayFirstDotDate, datetime: dayFirstDotDatetime},
		"no_NO": {date: dayFirstDotDate, datetime: dayFirstDotDatetime},
		"en_GB": {date: dayFirstSlashDateLoose, datetime: dayFirstSlashDatetime},
		"fr_FR": {date: dayFirstSlashDate, datetime: dayFirstSpaceDatetime},
	}
)

func parseDayFirstDatetimeParse(text, zoneID string, grammar dayFirstParseGrammar) (time.Time, error) {
	text = strings.TrimSpace(text)
	match := grammar.datetime.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	year, err := parseApexYearToken(match[3], grammar.zeroTwoDigit)
	if err != nil {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	day, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	if err := validateDateParts(year, month, day); err != nil {
		return time.Time{}, err
	}
	hour, _ := strconv.Atoi(match[4])
	minute, _ := strconv.Atoi(match[5])
	if hour > 23 || minute > 59 {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	location := time.UTC
	if strings.TrimSpace(zoneID) != "" {
		if loaded, err := storage.LoadTimeZone(zoneID); err == nil {
			location = loaded
		}
	}
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, location), nil
}

// parseApexYearToken resolves the year digits of Date.parse and Datetime.parse
// as captured in date_parse_pivot_c14 (API 62.0 and 67.0, en_US and en_CA):
// 1..59 is 20yy and 60..99 is 19yy whatever the digit count ("5", "090" and
// "0090" pivot too), 100..999 and more than four digits throw, 1000..9999 is
// literal. "0" throws; "00" is 2000 only in the slash (en_US) grammar.
func parseApexYearToken(digits string, zeroTwoDigit bool) (int, error) {
	if len(digits) > 4 {
		return 0, fmt.Errorf("year out of range")
	}
	value, err := strconv.Atoi(digits)
	if err != nil {
		return 0, err
	}
	switch {
	case value == 0:
		if zeroTwoDigit && len(digits) == 2 {
			return 2000, nil
		}
		return 0, fmt.Errorf("year out of range")
	case value < 60:
		return 2000 + value, nil
	case value < 100:
		return 1900 + value, nil
	case value < 1000:
		return 0, fmt.Errorf("year out of range")
	}
	return value, nil
}

func parseDateParseFields(text string, pattern *regexp.Regexp, monthIndex, dayIndex, yearIndex int, zeroTwoDigit bool) (time.Time, error) {
	text = strings.TrimSpace(text)
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, fmt.Errorf("unsupported Date parse value %q", text)
	}
	year, err := parseApexYearToken(match[yearIndex], zeroTwoDigit)
	if err != nil {
		return time.Time{}, fmt.Errorf("unsupported Date parse value %q", text)
	}
	month, _ := strconv.Atoi(match[monthIndex])
	day, _ := strconv.Atoi(match[dayIndex])
	if err := validateDateParts(year, month, day); err != nil {
		return time.Time{}, err
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC), nil
}

func parseDatetimeParseFields(text, zoneID string, pattern *regexp.Regexp, monthIndex, dayIndex, yearIndex int, zeroTwoDigit bool) (time.Time, error) {
	text = strings.TrimSpace(text)
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	year, err := parseApexYearToken(match[yearIndex], zeroTwoDigit)
	if err != nil {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	month, _ := strconv.Atoi(match[monthIndex])
	day, _ := strconv.Atoi(match[dayIndex])
	if err := validateDateParts(year, month, day); err != nil {
		return time.Time{}, err
	}
	hour, _ := strconv.Atoi(match[4])
	minute, _ := strconv.Atoi(match[5])
	if hour < 1 || hour > 12 || minute > 59 {
		return time.Time{}, fmt.Errorf("unsupported Datetime parse value %q", text)
	}
	hour %= 12
	if strings.HasPrefix(strings.ToLower(match[6]), "p") {
		hour += 12
	}
	location := time.UTC
	if strings.TrimSpace(zoneID) != "" {
		if loaded, err := storage.LoadTimeZone(zoneID); err == nil {
			location = loaded
		}
	}
	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, location), nil
}

func parseDateObjectText(text string) (time.Time, error) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{"1/2/2006", "01/02/2006", "1/2/06", "01/02/06"} {
		if value, err := time.Parse(layout, text); err == nil {
			if err := validateDateParts(value.Year(), int(value.Month()), value.Day()); err != nil {
				return time.Time{}, err
			}
			return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported Date object value %q", text)
}

func formatPlatformDatetime(value time.Time) string {
	utc := value.UTC()
	ms := utc.Nanosecond() / int(time.Millisecond)
	if ms == 0 {
		return utc.Format("2006-01-02T15:04:05Z")
	}
	frac := strings.TrimRight(fmt.Sprintf("%03d", ms), "0")
	return fmt.Sprintf("%s.%sZ", utc.Format("2006-01-02T15:04:05"), frac)
}

func formatPlatformDate(value time.Time) string {
	return value.UTC().Format("2006-01-02")
}

type datetimeFormatZone struct {
	id, shortName, longName string
	offset                  time.Duration
}

// Resolve the requested ID before the unknown-ID fallback. Hybrid calendar
// formatting uses the captured standard time, including across the cutover.
func resolveDatetimeFormatZone(id string, raw time.Time, explicit bool) (datetimeFormatZone, time.Time, error) {
	if raw.Year() >= 1 && raw.Before(hybridYearEnd) {
		if zone, ok := hybridFormatZones[id]; ok {
			offset := time.Duration(zone.minutes) * time.Minute
			local := raw.In(time.FixedZone(zone.shortName, int(offset/time.Second)))
			return datetimeFormatZone{id: id, shortName: zone.shortName, longName: zone.longName, offset: offset}, hybridLocal(raw, local), nil
		}
	}
	if explicit {
		zone, err := fixedTimeZone(id)
		if err != nil {
			return datetimeFormatZone{}, time.Time{}, err
		}
		id = zone.Fields["id"].Text
	}
	instant := julianReadInstant(raw)
	canonical, offset, local, label, ok := resolveTimeZoneForInstant(id, instant)
	// The one-argument overload follows a Kiritimati user's offset history,
	// including the date-line change in 1994 (datetime_local_format F01-F06).
	if !ok && !explicit && id == "Pacific/Kiritimati" {
		if loc, err := storage.LoadTimeZone(id); err == nil {
			local = instant.In(loc)
			_, seconds := local.Zone()
			canonical, offset, label, ok = id, time.Duration(seconds)*time.Second, "LINT", true
		}
	}
	if !ok {
		return datetimeFormatZone{}, time.Time{}, newExceptionError("System.StringException", "Invalid timezone")
	}
	return datetimeFormatZone{id: canonical, shortName: label, offset: offset}, hybridLocal(raw, local), nil
}

func formatApexDatetimePattern(value time.Time, pattern string, zone datetimeFormatZone, locale string, hybridFields *hybridDatetimeFields) (string, error) {
	var b strings.Builder
	for i := 0; i < len(pattern); {
		ch := pattern[i]
		if ch == '\'' {
			next, literal, err := readApexDatePatternLiteral(pattern, i)
			if err != nil {
				return "", fmt.Errorf("Unrecognized format: %s", pattern)
			}
			b.WriteString(literal)
			i = next
			continue
		}
		if (ch < 'A' || ch > 'Z') && (ch < 'a' || ch > 'z') {
			b.WriteByte(ch)
			i++
			continue
		}
		j := i + 1
		for j < len(pattern) && pattern[j] == ch {
			j++
		}
		token := pattern[i:j]
		i = j
		if hybridFields != nil {
			if text := hybridFields.formatToken(token); text != "" {
				b.WriteString(text)
				continue
			}
		}
		text, err := formatApexDatetimeToken(value, token, zone, locale)
		if err != nil {
			return "", fmt.Errorf("Unrecognized format: %s", pattern)
		}
		b.WriteString(text)
	}
	return b.String(), nil
}

func readApexDatePatternLiteral(pattern string, start int) (int, string, error) {
	if start+1 < len(pattern) && pattern[start+1] == '\'' {
		return start + 2, "'", nil
	}
	var b strings.Builder
	for i := start + 1; i < len(pattern); i++ {
		if pattern[i] != '\'' {
			b.WriteByte(pattern[i])
			continue
		}
		if i+1 < len(pattern) && pattern[i+1] == '\'' {
			b.WriteByte('\'')
			i++
			continue
		}
		return i + 1, b.String(), nil
	}
	return 0, "", fmt.Errorf("Datetime.format unsupported unterminated quoted literal")
}

func formatApexDatetimeToken(value time.Time, token string, zone datetimeFormatZone, locale string) (string, error) {
	count := len(token)
	switch token[0] {
	case 'y', 'Y':
		year := value.Year()
		if token[0] == 'Y' {
			year, _ = apexDatetimeWeekYear(value, locale)
		}
		if count == 2 {
			return fmt.Sprintf("%02d", year%100), nil
		}
		return fmt.Sprintf("%0*d", maxInt(count, 4), year), nil
	case 'M', 'L':
		month := value.Month()
		switch {
		case count >= 4:
			return month.String(), nil
		case count == 3:
			return month.String()[:3], nil
		case count == 2:
			return fmt.Sprintf("%02d", int(month)), nil
		default:
			return strconv.Itoa(int(month)), nil
		}
	case 'd':
		return formatPaddedDateNumber(value.Day(), count), nil
	case 'D':
		return formatPaddedDateNumber(value.YearDay(), count), nil
	case 'H':
		return formatPaddedDateNumber(value.Hour(), count), nil
	case 'k':
		hour := value.Hour()
		if hour == 0 {
			hour = 24
		}
		return formatPaddedDateNumber(hour, count), nil
	case 'K':
		return formatPaddedDateNumber(value.Hour()%12, count), nil
	case 'h':
		hour := value.Hour() % 12
		if hour == 0 {
			hour = 12
		}
		return formatPaddedDateNumber(hour, count), nil
	case 'm':
		return formatPaddedDateNumber(value.Minute(), count), nil
	case 's':
		return formatPaddedDateNumber(value.Second(), count), nil
	case 'S':
		millisecond := value.Nanosecond() / int(time.Millisecond)
		return formatPaddedDateNumber(millisecond, count), nil
	case 'a':
		if value.Hour() < 12 {
			return "AM", nil
		}
		return "PM", nil
	case 'E':
		name := value.Weekday().String()
		if count >= 4 {
			return name, nil
		}
		return name[:3], nil
	case 'u':
		weekday := int(value.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		return formatPaddedDateNumber(weekday, count), nil
	case 'w':
		_, week := apexDatetimeWeekYear(value, locale)
		return formatPaddedDateNumber(week, count), nil
	case 'W':
		first := time.Date(value.Year(), value.Month(), 1, 0, 0, 0, 0, time.UTC)
		firstWeekday := salesforceLocaleFirstWeekday(locale)
		leadingDays := (int(first.Weekday()) - int(firstWeekday) + 7) % 7
		return formatPaddedDateNumber((value.Day()-1+leadingDays)/7+1, count), nil
	case 'F':
		// Java/Apex's F token is the ordinal occurrence of the weekday in
		// the month (1 through 5), rather than a week-of-year number.
		return formatPaddedDateNumber((value.Day()-1)/7+1, count), nil
	case 'G':
		if value.Year() < 1 {
			return "BC", nil
		}
		return "AD", nil
	case 'c', 'e':
		return "", unsupportedCallError(fmt.Sprintf("Datetime.format locale-dependent pattern token %q", token))
	case 'Z':
		return formatRFC822Offset(zone.offset), nil
	case 'z':
		if count < 4 {
			return zone.shortName, nil
		}
		if zone.longName != "" {
			return zone.longName, nil
		}
		if zone.id == "GMT" {
			return "Greenwich Mean Time", nil
		}
		if zone.id == "UTC" {
			return "Coordinated Universal Time", nil
		}
		if zone.id == "Pacific/Kiritimati" {
			return "Line Is. Time", nil // Owned API 62/67 F01-F05, en_US.
		}
		if named, ok := supportedNamedTimeZone(zone.id); ok {
			_, name := named.longNameAt(value)
			if name == "" {
				return "", unsupportedCallError("Datetime.format long zone name " + zone.id)
			}
			return name, nil
		}
		return zone.shortName, nil
	case 'X':
		if count > 3 {
			return "", fmt.Errorf("Datetime.format unsupported pattern token %q", token)
		}
		if zone.offset == 0 {
			return "Z", nil
		}
		text := formatRFC822Offset(zone.offset)
		switch count {
		case 1:
			return text[:3], nil
		case 2:
			return text, nil
		default:
			return text[:3] + ":" + text[3:], nil
		}
	default:
		return "", fmt.Errorf("Datetime.format unsupported pattern token %q", token)
	}
}

func formatPaddedDateNumber(value, count int) string {
	return fmt.Sprintf("%0*d", count, value)
}

// The captured en_US calendar starts on Sunday and week 1 includes January 1
// (P078/P084). Preserve the previous ISO calculation for other locale profiles.
func apexDatetimeWeekYear(value time.Time, locale string) (int, int) {
	if locale != "en_US" {
		return value.ISOWeek()
	}
	date := time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
	weekStart := func(year int) time.Time {
		first := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		return first.AddDate(0, 0, -int(first.Weekday()))
	}
	year := date.Year()
	start := weekStart(year)
	if next := weekStart(year + 1); !date.Before(next) {
		year++
		start = next
	} else if date.Before(start) {
		year--
		start = weekStart(year)
	}
	return year, int(date.Sub(start)/(24*time.Hour))/7 + 1
}

func formatRFC822Offset(offset time.Duration) string {
	sign := "+"
	if offset < 0 {
		sign = "-"
		offset = -offset
	}
	totalMinutes := int(offset / time.Minute)
	return fmt.Sprintf("%s%02d%02d", sign, totalMinutes/60, totalMinutes%60)
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func dateFromNewInstanceParts(year, month, day int) (time.Time, error) {
	value := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if value.Year() < 0 || value.Year() > 9999 {
		return time.Time{}, newExceptionError("System.TypeException", fmt.Sprintf("invalid Date parts: year=%d month=%d day=%d", year, month, day))
	}
	return value, nil
}

func validateDateParts(year, month, day int) error {
	if year < 1 || year > 9999 {
		return newExceptionError("System.TypeException", fmt.Sprintf("invalid Date parts: year=%d month=%d day=%d", year, month, day))
	}
	value := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if value.Year() != year || int(value.Month()) != month || value.Day() != day {
		return newExceptionError("System.TypeException", fmt.Sprintf("invalid Date parts: year=%d month=%d day=%d", year, month, day))
	}
	return nil
}

func validateTimeParts(hour, minute, second int) error {
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 || second < 0 || second > 59 {
		return fmt.Errorf("invalid Time parts: hour=%d minute=%d second=%d", hour, minute, second)
	}
	return nil
}

func parseTimeText(text string) (string, error) {
	for _, layout := range []string{"15:04:05.000", "15:04:05.000Z", "15:04:05", "15:04:05Z"} {
		if value, err := time.Parse(layout, text); err == nil {
			return formatPlatformTimeWithMillis(value.Hour(), value.Minute(), value.Second(), value.Nanosecond()/int(time.Millisecond)), nil
		}
	}
	return "", fmt.Errorf("unsupported Time value %q", text)
}

func parsePlatformTime(value Value) (time.Duration, error) {
	text, err := platformScalarText(value, "Time")
	if err != nil {
		return 0, err
	}
	parsed, err := parseTimeText(text)
	if err != nil {
		return 0, newExceptionError("System.TypeException", "Invalid time: "+text)
	}
	t, err := time.Parse("15:04:05.000", ensureTimeMillis(parsed))
	if err != nil {
		return 0, err
	}
	return time.Duration(t.Hour())*time.Hour +
		time.Duration(t.Minute())*time.Minute +
		time.Duration(t.Second())*time.Second +
		time.Duration(t.Nanosecond()), nil
}

func ensureTimeMillis(text string) string {
	if strings.Contains(text, ".") {
		return text
	}
	return text + ".000"
}

func formatPlatformTime(hour, minute, second, millisecond int) string {
	base := fmt.Sprintf("%02d:%02d:%02d", hour, minute, second)
	if millisecond == 0 {
		return base
	}
	return fmt.Sprintf("%s.%03d", base, millisecond)
}

func formatPlatformTimeWithMillis(hour, minute, second, millisecond int) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03d", hour, minute, second, millisecond)
}

func formatPlatformTimeZulu(hour, minute, second, millisecond int) string {
	return fmt.Sprintf("%02d:%02d:%02d.%03dZ", hour, minute, second, millisecond)
}

func toTwelveHour(hour int) int {
	value := hour % 12
	if value == 0 {
		return 12
	}
	return value
}

func ampm(hour int) string {
	if hour < 12 {
		return "AM"
	}
	return "PM"
}

func platformTimeFromDuration(value time.Duration) Value {
	day := 24 * time.Hour
	value %= day
	if value < 0 {
		value += day
	}
	hour := int(value / time.Hour)
	value %= time.Hour
	minute := int(value / time.Minute)
	value %= time.Minute
	second := int(value / time.Second)
	value %= time.Second
	millisecond := int(value / time.Millisecond)
	return platformScalar("Time", formatPlatformTimeWithMillis(hour, minute, second, millisecond))
}

func fixedTimeZone(id string) (Value, error) {
	canonical, offset, ok := "", time.Duration(0), false
	// Native factory controls Z010/Z016/Z019/Z022/Z025: IDs are case-sensitive,
	// Etc/UTC keeps its identity, and offset IDs use GMT rather than UTC.
	switch id {
	case "UTC", "GMT", "Etc/UTC":
		canonical, ok = id, true
	default:
		if strings.HasPrefix(id, "GMT+") || strings.HasPrefix(id, "GMT-") {
			canonical, offset, ok = parseFixedTimeZoneID(id)
		}
	}
	locationName := ""
	if !ok {
		location, locationOK := supportedNamedTimeZone(id)
		if !locationOK {
			canonical, offset, locationName = "GMT", 0, "UTC" // T105-T112: unknown ID fallback.
		} else {
			canonical = id
			offset = location.standardOffset
			locationName = location.id
		}
	} else if canonical == "UTC" || canonical == "GMT" || canonical == "Etc/UTC" {
		locationName = "UTC"
	}
	out := Object("TimeZone")
	out.listOrigin = platformTimeZone
	out.Fields["id"] = String(canonical)
	out.Fields["offsetMillis"] = Int(int64(offset / time.Millisecond))
	out.Fields["location"] = String(locationName)
	return out, nil
}

type modeledTimeZone struct {
	id string
	// goZone names the zone data when it is not id; shownID is the ID that
	// getDisplayName prints when it is not id.
	goZone, shownID string
	// standardLong and daylightLong are the zzzz names where they differ
	// from the getDisplayName names.
	standardLong, daylightLong string
	standardOffset             time.Duration
	daylightOffset             time.Duration
	standardLabel              string
	daylightLabel              string
	standardDisplayName        string
	daylightDisplayName        string
	daylightRule               string
	// historicBeforeYear, when set, reads the zone's real offset history for
	// instants before that UTC year, as the native TimeZone does (native
	// dth_DthTz_T_tz_*, surf_collections_strings: Kolkata 1900 is +05:21:10,
	// Los Angeles June 1905 is PST, Adelaide January 1970 is +09:30). Before
	// the first recorded transition the zone keeps its standard offset.
	historicBeforeYear int
	// historicNames names offsets the zone held in the past that are neither its
	// standard nor its daylight offset (native TzDisp: Kolkata 1943 is IDT, India
	// Daylight Time, at +06:30).
	historicNames map[time.Duration]historicZoneName
}

type historicZoneName struct{ label, display string }

var supportedNamedTimeZones = map[string]modeledTimeZone{
	// Owned API62/67/68 factory/offset/display/format snapshots, January/July2026.
	// Europe/Paris: flow_core action-outputs AO_002 offsets and labels plus the
	// standard display name in its ORG-RUN.txt (API 62.0, 67.0). Its daylight
	// display name was not observable at capture and mirrors Europe/Berlin.
	"Africa/Johannesburg": {id: "Africa/Johannesburg", standardOffset: 2 * time.Hour, standardLabel: "SAST", standardDisplayName: "South Africa Standard Time"},
	"Australia/Brisbane":  {id: "Australia/Brisbane", standardOffset: 10 * time.Hour, standardLabel: "AEST", standardDisplayName: "Australian Eastern Standard Time"},
	"America/Los_Angeles": {id: "America/Los_Angeles", historicBeforeYear: 2008, standardOffset: -8 * time.Hour, daylightOffset: -7 * time.Hour, standardLabel: "PST", daylightLabel: "PDT", standardDisplayName: "Pacific Standard Time", daylightDisplayName: "Pacific Daylight Time", daylightRule: "us"},
	"America/New_York":    {id: "America/New_York", standardOffset: -5 * time.Hour, daylightOffset: -4 * time.Hour, standardLabel: "EST", daylightLabel: "EDT", standardDisplayName: "Eastern Standard Time", daylightDisplayName: "Eastern Daylight Time", daylightRule: "us"},
	"America/Chicago":     {id: "America/Chicago", standardOffset: -6 * time.Hour, daylightOffset: -5 * time.Hour, standardLabel: "CST", daylightLabel: "CDT", standardDisplayName: "Central Standard Time", daylightDisplayName: "Central Daylight Time", daylightRule: "us"},
	"America/Denver":      {id: "America/Denver", standardOffset: -7 * time.Hour, daylightOffset: -6 * time.Hour, standardLabel: "MST", daylightLabel: "MDT", standardDisplayName: "Mountain Standard Time", daylightDisplayName: "Mountain Daylight Time", daylightRule: "us"},
	"America/Phoenix":     {id: "America/Phoenix", standardOffset: -7 * time.Hour, standardLabel: "MST", standardDisplayName: "Mountain Standard Time"},
	"America/Panama":      {id: "America/Panama", standardOffset: -5 * time.Hour, standardLabel: "EST", standardDisplayName: "Eastern Standard Time"},
	"Europe/London":       {id: "Europe/London", standardOffset: 0, daylightOffset: time.Hour, standardLabel: "GMT", daylightLabel: "BST", standardDisplayName: "Greenwich Mean Time", daylightDisplayName: "British Summer Time", daylightRule: "europe"},
	"Europe/Dublin":       {id: "Europe/Dublin", standardOffset: 0, daylightOffset: time.Hour, standardLabel: "GMT", daylightLabel: "IST", standardDisplayName: "Greenwich Mean Time", daylightDisplayName: "Irish Standard Time", daylightRule: "europe"},
	"Europe/Berlin":       {id: "Europe/Berlin", standardOffset: time.Hour, daylightOffset: 2 * time.Hour, standardLabel: "CET", daylightLabel: "CEST", standardDisplayName: "Central European Standard Time", daylightDisplayName: "Central European Summer Time", daylightRule: "europe"},
	"Europe/Paris":        {id: "Europe/Paris", standardOffset: time.Hour, daylightOffset: 2 * time.Hour, standardLabel: "CET", daylightLabel: "CEST", standardDisplayName: "Central European Standard Time", daylightDisplayName: "Central European Summer Time", daylightRule: "europe"},
	"Europe/Oslo":         {id: "Europe/Oslo", standardOffset: time.Hour, daylightOffset: 2 * time.Hour, standardLabel: "CET", daylightLabel: "CEST", standardDisplayName: "Central European Standard Time", daylightDisplayName: "Central European Summer Time", daylightRule: "europe"},
	"Asia/Ho_Chi_Minh":    {id: "Asia/Ho_Chi_Minh", standardOffset: 7 * time.Hour, standardLabel: "ICT", standardDisplayName: "Indochina Time"},
	"Asia/Kolkata":        {id: "Asia/Kolkata", historicBeforeYear: 2008, historicNames: map[time.Duration]historicZoneName{6*time.Hour + 30*time.Minute: {"IDT", "India Daylight Time"}, 5*time.Hour + 21*time.Minute + 10*time.Second: {"IST", "India Standard Time"}}, standardOffset: 5*time.Hour + 30*time.Minute, standardLabel: "IST", standardDisplayName: "India Standard Time"},
	// Asia/Singapore: stdlib_core_c14 String (API 62.0, 67.0) observed the +0800 offset; label and display name captured 2026-11-06 (scratch org, API 68.0 anonymous).
	"Asia/Singapore":    {id: "Asia/Singapore", standardOffset: 8 * time.Hour, standardLabel: "SGT", standardDisplayName: "Singapore Standard Time"},
	"Asia/Tokyo":        {id: "Asia/Tokyo", standardOffset: 9 * time.Hour, standardLabel: "JST", standardDisplayName: "Japan Standard Time"},
	"Pacific/Honolulu":  {id: "Pacific/Honolulu", standardOffset: -10 * time.Hour, standardLabel: "HST", standardDisplayName: "Hawaii-Aleutian Standard Time"},
	"Pacific/Pago_Pago": {id: "Pacific/Pago_Pago", standardOffset: -11 * time.Hour, standardLabel: "SST", standardDisplayName: "Samoa Standard Time"},
	// Native g2p-004 h1 rows (g2p_hybrid_weekday_locale): an explicit Kiritimati
	// zone reads +14 at every captured instant before 1583. The modern offset
	// history (-10:40, -10:00, +14:00) is applied by the Datetime.format
	// one-argument path, and a date before the first recorded transition keeps
	// the standard offset.
	"Pacific/Kiritimati": {id: "Pacific/Kiritimati", historicBeforeYear: 1995, standardOffset: 14 * time.Hour, standardLabel: "LINT",
		// datetime_local_format F02/F03: the earlier offsets keep the LINT label.
		historicNames: map[time.Duration]historicZoneName{-(10*time.Hour + 40*time.Minute): {"LINT", "Line Is. Time"}, -10 * time.Hour: {"LINT", "Line Is. Time"}}},
	// Owned API 62/67 dh01 and dg01 (surf_datetime_locale): offsets, labels and
	// the ambiguous and skipped civil times. Display names were not captured, so
	// getDisplayName and the long zone pattern stay unsupported for these three.
	"Asia/Kathmandu":     {id: "Asia/Kathmandu", standardOffset: 5*time.Hour + 45*time.Minute, standardLabel: "NPT"},
	"Australia/Adelaide": {id: "Australia/Adelaide", historicBeforeYear: 2008, standardOffset: 9*time.Hour + 30*time.Minute, daylightOffset: 10*time.Hour + 30*time.Minute, standardLabel: "ACST", daylightLabel: "ACDT", standardDisplayName: "Australian Central Standard Time (South Australia)", daylightDisplayName: "Australian Central Daylight Time (South Australia)", daylightRule: "sydney"},
	"Pacific/Auckland":   {id: "Pacific/Auckland", standardOffset: 12 * time.Hour, daylightOffset: 13 * time.Hour, standardLabel: "NZST", daylightLabel: "NZDT", daylightRule: "auckland"},
	"Australia/Sydney":   {id: "Australia/Sydney", standardOffset: 10 * time.Hour, daylightOffset: 11 * time.Hour, standardLabel: "AEST", daylightLabel: "AEDT", standardDisplayName: "Australian Eastern Standard Time", daylightDisplayName: "Australian Eastern Daylight Time", daylightRule: "sydney"},
}

func supportedNamedTimeZone(id string) (modeledTimeZone, bool) {
	if id == "US/Pacific" {
		id = "America/Los_Angeles" // T097-T104: retain the alias ID in the returned TimeZone.
	}
	if location, ok := supportedNamedTimeZones[id]; ok {
		if captured, ok := capturedJavaZones[id]; ok {
			location.standardLong, location.daylightLong = captured.standardLong, captured.daylightLong
			if location.standardDisplayName == "" {
				location.standardDisplayName, location.daylightDisplayName = captured.standardName, captured.daylightName
			}
		}
		return location, true
	}
	return capturedNamedTimeZone(id)
}

// capturedNamedTimeZone builds the model of any other ID that Java knows. Its
// offsets at an instant come from the zone data.
func capturedNamedTimeZone(id string) (modeledTimeZone, bool) {
	captured, ok := capturedJavaZones[id]
	if !ok {
		return modeledTimeZone{}, false
	}
	zone := modeledTimeZone{
		id:                  id,
		goZone:              captured.goZone,
		shownID:             captured.shownID,
		standardLong:        captured.standardLong,
		standardOffset:      captured.standard * time.Minute,
		standardLabel:       captured.standardLabel,
		standardDisplayName: captured.standardName,
		historicBeforeYear:  math.MaxInt32,
	}
	if captured.hasDaylight {
		// The zone data says when daylight time is in force; the rule name
		// only admits the second offset.
		zone.daylightRule = "data"
		zone.daylightOffset = captured.daylight * time.Minute
		zone.daylightLabel = captured.daylightLabel
		zone.daylightDisplayName = captured.daylightName
		zone.daylightLong = captured.daylightLong
	}
	return zone, true
}

func resolveTimeZoneForInstant(id string, instant time.Time) (string, time.Duration, time.Time, string, bool) {
	canonical, offset, ok := parseFixedTimeZoneID(id)
	if ok {
		if strings.EqualFold(id, "GMT") {
			canonical = "GMT"
		}
		local := instant.UTC().In(time.FixedZone(canonical, int(offset/time.Second)))
		return canonical, offset, local, canonical, true
	}
	location, ok := supportedNamedTimeZone(id)
	if !ok {
		return "", 0, time.Time{}, "", false
	}
	offset, label := location.offsetAt(instant)
	local := instant.UTC().In(time.FixedZone(label, int(offset/time.Second)))
	return id, offset, local, label, true
}

func timeZoneOffsetMillis(receiver Value, instant time.Time) (Value, error) {
	locationValue := receiver.Fields["location"]
	if locationValue.Kind == ValueString && locationValue.Text != "" && locationValue.Text != "UTC" {
		location, ok := supportedNamedTimeZone(locationValue.Text)
		if !ok {
			return Null, unsupportedCallError("TimeZone.getOffset " + locationValue.Text)
		}
		offset, _ := location.offsetAt(instant)
		return Int(int64(offset / time.Millisecond)), nil
	}
	offsetValue := receiver.Fields["offsetMillis"]
	if offsetValue.Kind != ValueInt {
		return Null, fmt.Errorf("TimeZone offset is missing")
	}
	return offsetValue, nil
}

func (vm *VM) timeZoneDisplayName(receiver Value) (Value, error) {
	idValue := receiver.Fields["id"]
	if idValue.Kind != ValueString {
		return idValue, nil
	}
	offset := time.Duration(0)
	longName := "Pacific Standard Time"
	locationValue := receiver.Fields["location"]
	if locationValue.Kind == ValueString && locationValue.Text != "" {
		if locationValue.Text == "UTC" {
			longName = "Coordinated Universal Time"
			if idValue.Text == "GMT" {
				longName = "Greenwich Mean Time" // T010/T106.
			}
		} else if location, ok := supportedNamedTimeZone(locationValue.Text); ok {
			offset, longName = location.displayNameAt(vm.fakeNow)
			if longName == "" {
				return Null, unsupportedCallError("TimeZone.getDisplayName " + locationValue.Text)
			}
		}
	} else if offsetValue := receiver.Fields["offsetMillis"]; offsetValue.Kind == ValueInt {
		offset = time.Duration(offsetValue.Int) * time.Millisecond
	}
	// The long zzzz name of Adelaide carries a region suffix that
	// TimeZone.getDisplayName does not (native TzDisp).
	longName = strings.TrimSuffix(longName, " (South Australia)")
	shown := idValue.Text
	if location, ok := supportedNamedTimeZone(shown); ok && location.shownID != "" {
		shown = location.shownID
	}
	return String(fmt.Sprintf("(GMT%s) %s (%s)", formatTimeZoneDisplayOffset(offset), longName, shown)), nil
}

func formatTimeZoneDisplayOffset(offset time.Duration) string {
	sign := "+"
	if offset < 0 {
		sign = "-"
		offset = -offset
	}
	totalMinutes := int(offset / time.Minute)
	return fmt.Sprintf("%s%02d:%02d", sign, totalMinutes/60, totalMinutes%60)
}

func (zone modeledTimeZone) offsetAt(instant time.Time) (time.Duration, string) {
	if instant.Before(hybridYearEnd) {
		// Native g2p-004 h1 rows: before 1583 a named zone reads its standard
		// offset, never a daylight or local-mean-time offset (Berlin +1 in
		// June 1400 and October 1582, Kiritimati +14).
		return zone.standardOffset, zone.standardLabel
	}
	if offset, label, ok := zone.historicOffsetAt(instant); ok {
		return offset, label
	}
	if zone.daylightRule == "" || !zone.isDaylight(instant.UTC()) {
		return zone.standardOffset, zone.standardLabel
	}
	return zone.daylightOffset, zone.daylightLabel
}

// historicLocation is the real zone data behind a zone that reads its history.
func (zone modeledTimeZone) historicLocation() *time.Location {
	if zone.historicBeforeYear == 0 {
		return nil
	}
	if cached, ok := historicLocations.Load(zone.id); ok {
		return cached.(*time.Location)
	}
	name := zone.id
	if zone.goZone != "" {
		name = zone.goZone
	}
	location, err := storage.LoadTimeZone(name)
	if err != nil {
		return nil
	}
	historicLocations.Store(zone.id, location)
	return location
}

var historicLocations sync.Map

func (zone modeledTimeZone) historicOffsetAt(instant time.Time) (time.Duration, string, bool) {
	if zone.historicBeforeYear == 0 || instant.UTC().Year() >= zone.historicBeforeYear {
		return 0, "", false
	}
	location := zone.historicLocation()
	if location == nil {
		return 0, "", false
	}
	local := instant.In(location)
	start, _ := local.ZoneBounds()
	name, seconds := local.Zone()
	offset := time.Duration(seconds) * time.Second
	if start.IsZero() {
		// Before the first recorded transition (local mean time) the native
		// zone keeps its standard offset.
		return zone.standardOffset, zone.standardLabel, true
	}
	if label, _, moved := zone.movedStandard(instant, offset); moved {
		return offset, label, true
	}
	switch {
	case offset == zone.standardOffset:
		return offset, zone.standardLabel, true
	case zone.daylightRule != "" && offset == zone.daylightOffset:
		return offset, zone.daylightLabel, true
	}
	if named, ok := zone.historicNames[offset]; ok {
		return offset, named.label, true
	}
	return offset, name, true
}

// historicOffsetsNear lists the distinct offsets the zone had within two days
// of a wall-clock time, so a local time resolves against the real transitions.
// beforeFirstTransition reports an instant before the first recorded offset
// change of a zone that reads its history.
func (zone modeledTimeZone) beforeFirstTransition(instant time.Time) bool {
	location := zone.historicLocation()
	if location == nil {
		return false
	}
	// A zone that never changed, such as GMT, has no such instant.
	start, end := instant.In(location).ZoneBounds()
	return start.IsZero() && !end.IsZero()
}

// formatGMTOffsetLabel renders an offset as GMT-8 or GMT+5:30.
func formatGMTOffsetLabel(offset time.Duration) string {
	sign := "+"
	if offset < 0 {
		sign, offset = "-", -offset
	}
	minutes := int(offset / time.Minute)
	if minutes%60 == 0 {
		return fmt.Sprintf("GMT%s%d", sign, minutes/60)
	}
	return fmt.Sprintf("GMT%s%d:%02d", sign, minutes/60, minutes%60)
}

func (zone modeledTimeZone) historicOffsetsNear(wall time.Time) []time.Duration {
	if zone.historicBeforeYear == 0 || wall.Year() >= zone.historicBeforeYear {
		return nil
	}
	location := zone.historicLocation()
	if location == nil {
		return nil
	}
	var offsets []time.Duration
	seen := map[time.Duration]bool{}
	end := wall.Add(48 * time.Hour)
	for at := wall.Add(-48 * time.Hour); !at.After(end); {
		offset, _, _ := zone.historicOffsetAt(at)
		if !seen[offset] {
			seen[offset] = true
			offsets = append(offsets, offset)
		}
		_, boundary := at.In(location).ZoneBounds()
		if boundary.IsZero() {
			break
		}
		at = boundary
	}
	return offsets
}

var movedStandardNames = map[string]string{"MST": "Mountain Standard Time", "CST": "Central Standard Time", "EST": "Eastern Standard Time"}

// movedStandard names a zone that stopped changing its clocks in 2026 and kept
// its daylight offset as standard time: Salesforce then names it by that offset
// (NATIVE timezone_ids/org.tsv: Vancouver, Edmonton, Winnipeg).
func (zone modeledTimeZone) movedStandard(instant time.Time, offset time.Duration) (string, string, bool) {
	if zone.historicBeforeYear != math.MaxInt32 || zone.daylightRule == "" || offset != zone.daylightOffset || instant.UTC().Year() < 2026 {
		return "", "", false
	}
	location := zone.historicLocation()
	if location == nil {
		return "", "", false
	}
	local := instant.In(location)
	if local.IsDST() {
		return "", "", false
	}
	label, _ := local.Zone()
	name, ok := movedStandardNames[label]
	return label, name, ok
}

// longNameAt is the zzzz name at an instant.
func (zone modeledTimeZone) longNameAt(instant time.Time) (time.Duration, string) {
	if zone.standardLong == "" {
		return zone.displayNameAt(instant)
	}
	offset, _ := zone.offsetAt(instant)
	// An offset of the zone's history keeps its own name, as for
	// getDisplayName (native IN 1943: India Daylight Time).
	if _, historic := zone.historicNames[offset]; historic {
		if _, _, history := zone.historicOffsetAt(instant); history {
			return zone.displayNameAt(instant)
		}
	}
	if _, name, moved := zone.movedStandard(instant, offset); moved {
		return offset, name
	}
	if zone.daylightRule != "" && offset == zone.daylightOffset {
		return offset, zone.daylightLong
	}
	return offset, zone.standardLong
}

func (zone modeledTimeZone) displayNameAt(instant time.Time) (time.Duration, string) {
	offset, _ := zone.offsetAt(instant)
	if named, ok := zone.historicNames[offset]; ok {
		if _, _, history := zone.historicOffsetAt(instant); history {
			return offset, named.display
		}
	}
	if _, name, moved := zone.movedStandard(instant, offset); moved {
		return offset, name
	}
	// Daylight follows the offset in force, so the display name uses the same
	// history as the offset (LA 2006-03-20 is Pacific Standard Time).
	if zone.daylightRule != "" && offset == zone.daylightOffset && zone.daylightDisplayName != "" {
		return offset, zone.daylightDisplayName
	}
	return offset, zone.standardDisplayName
}

func (zone modeledTimeZone) instantFromLocal(year int, month time.Month, day, hour, minute, second, millisecond int, preferStandard bool) time.Time {
	local := time.Date(year, month, day, hour, minute, second, millisecond*int(time.Millisecond), time.UTC)
	offsets := []time.Duration{zone.standardOffset}
	if zone.daylightRule != "" && zone.daylightOffset != zone.standardOffset {
		offsets = append(offsets, zone.daylightOffset)
	}
	for _, offset := range zone.historicOffsetsNear(local) {
		if offset != zone.standardOffset && offset != zone.daylightOffset {
			offsets = append(offsets, offset)
		}
	}
	var matches []time.Time
	for _, offset := range offsets {
		candidate := local.Add(-offset)
		actualOffset, _ := zone.offsetAt(candidate)
		if candidate.Add(actualOffset).Equal(local) {
			matches = append(matches, candidate.UTC())
		}
	}
	if len(matches) > 0 {
		sort.Slice(matches, func(i, j int) bool { return matches[i].Before(matches[j]) })
		if preferStandard {
			return matches[len(matches)-1]
		}
		return matches[0]
	}
	return local.Add(-zone.standardOffset).UTC()
}

func (zone modeledTimeZone) isDaylight(instant time.Time) bool {
	year := instant.Year()
	switch zone.daylightRule {
	case "us":
		start := localRuleTransitionUTC(year, time.March, nthWeekdayOfMonth(year, time.March, time.Sunday, 2), 2, zone.standardOffset)
		end := localRuleTransitionUTC(year, time.November, nthWeekdayOfMonth(year, time.November, time.Sunday, 1), 2, zone.daylightOffset)
		return !instant.Before(start) && instant.Before(end)
	case "europe":
		start := time.Date(year, time.March, lastWeekdayOfMonth(year, time.March, time.Sunday), 1, 0, 0, 0, time.UTC)
		end := time.Date(year, time.October, lastWeekdayOfMonth(year, time.October, time.Sunday), 1, 0, 0, 0, time.UTC)
		return !instant.Before(start) && instant.Before(end)
	case "auckland":
		start := localRuleTransitionUTC(year, time.September, lastWeekdayOfMonth(year, time.September, time.Sunday), 2, zone.standardOffset)
		end := localRuleTransitionUTC(year, time.April, nthWeekdayOfMonth(year, time.April, time.Sunday, 1), 3, zone.daylightOffset)
		return !instant.Before(start) || instant.Before(end)
	case "sydney":
		start := localRuleTransitionUTC(year, time.October, nthWeekdayOfMonth(year, time.October, time.Sunday, 1), 2, zone.standardOffset)
		end := localRuleTransitionUTC(year, time.April, nthWeekdayOfMonth(year, time.April, time.Sunday, 1), 3, zone.daylightOffset)
		return !instant.Before(start) || instant.Before(end)
	default:
		return false
	}
}

func localRuleTransitionUTC(year int, month time.Month, day, hour int, offsetBefore time.Duration) time.Time {
	return time.Date(year, month, day, hour, 0, 0, 0, time.UTC).Add(-offsetBefore)
}

func nthWeekdayOfMonth(year int, month time.Month, weekday time.Weekday, n int) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	delta := (int(weekday) - int(first.Weekday()) + 7) % 7
	return 1 + delta + 7*(n-1)
}

func lastWeekdayOfMonth(year int, month time.Month, weekday time.Weekday) int {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC)
	delta := (int(last.Weekday()) - int(weekday) + 7) % 7
	return last.Day() - delta
}

func parseFixedTimeZoneID(id string) (string, time.Duration, bool) {
	trimmed := strings.TrimSpace(id)
	if trimmed != id {
		return "", 0, false
	}
	upper := strings.ToUpper(trimmed)
	switch upper {
	case "UTC", "GMT", "ETC/UTC", "Z":
		return "UTC", 0, true
	}
	if !strings.HasPrefix(upper, "GMT+") && !strings.HasPrefix(upper, "GMT-") && !strings.HasPrefix(upper, "UTC+") && !strings.HasPrefix(upper, "UTC-") {
		return "", 0, false
	}
	prefix := upper[:3]
	signText := upper[3:4]
	rest := upper[4:]
	if prefix == "GMT" && (len(rest) == 3 || len(rest) == 4) && allASCIIDigits(rest) {
		// T089-T096 and the records55 timezone_ids rows: compact HMM and HHMM.
		rest = rest[:len(rest)-2] + ":" + rest[len(rest)-2:]
	}
	parts := strings.Split(rest, ":")
	if len(parts) > 2 || parts[0] == "" {
		return "", 0, false
	}
	if len(parts[0]) > 2 || !allASCIIDigits(parts[0]) {
		return "", 0, false
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return "", 0, false
	}
	minutes := 0
	if len(parts) == 2 {
		if len(parts[1]) != 2 || !allASCIIDigits(parts[1]) {
			return "", 0, false
		}
		minutes, err = strconv.Atoi(parts[1])
		if err != nil {
			return "", 0, false
		}
	}
	if hours > 23 || minutes > 59 {
		return "", 0, false
	}
	offset := time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
	if signText == "-" {
		offset = -offset
	}
	return fmt.Sprintf("GMT%s%02d:%02d", signText, hours, minutes), offset, true
}

func allASCIIDigits(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return text != ""
}

const (
	defaultHttpTimeoutMillis int64 = 10000
	maxHttpTimeoutMillis     int64 = 120000
)

func validateHttpRequest(request Value) error {
	endpoint, ok := request.Fields["endpoint"]
	if !ok || endpoint.Kind != ValueString {
		return newExceptionError("CalloutException", "Endpoint can not be null")
	}
	if strings.TrimSpace(endpoint.Text) == "" {
		return fmt.Errorf("HttpRequest endpoint is required before Http.send")
	}
	if err := validateHttpEndpoint(endpoint.Text); err != nil {
		return err
	}
	method, ok := request.Fields["method"]
	if !ok || method.Kind != ValueString {
		return fmt.Errorf("HttpRequest method is required before Http.send")
	}
	if strings.TrimSpace(method.Text) == "" {
		return fmt.Errorf("HttpRequest method is required before Http.send")
	}
	if _, err := normalizeHttpMethod(method.Text); err != nil {
		return err
	}
	if timeout, ok := request.Fields["timeout"]; ok {
		if timeout.Kind != ValueInt {
			return fmt.Errorf("HttpRequest timeout must be Integer")
		}
		return validateHttpTimeout(timeout.Int)
	}
	return nil
}

func validateHttpEndpoint(endpoint string) error {
	trimmed := strings.TrimSpace(endpoint)
	if trimmed == "" {
		return fmt.Errorf("HttpRequest endpoint is required")
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "callout:") {
		if strings.TrimSpace(trimmed[len("callout:"):]) == "" {
			return fmt.Errorf("HttpRequest endpoint named credential is required")
		}
		return nil
	}
	parsed, err := url.Parse(trimmed)
	if err == nil && parsed.Scheme == "" {
		return newExceptionError("CalloutException", "no protocol: "+endpoint)
	}
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("HttpRequest endpoint must be an absolute http, https, or callout URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("HttpRequest endpoint must use http, https, or callout scheme")
	}
	return nil
}

func normalizeHttpMethod(method string) (string, error) {
	trimmed := strings.TrimSpace(method)
	if trimmed == "" {
		return "", fmt.Errorf("HttpRequest method is required")
	}
	upper := strings.ToUpper(trimmed)
	switch upper {
	case "DELETE", "GET", "HEAD", "PATCH", "POST", "PUT", "TRACE":
		return upper, nil
	default:
		return "", fmt.Errorf("HttpRequest method %q is not supported", method)
	}
}

func validateHttpTimeout(timeout int64) error {
	if timeout < 1 || timeout > maxHttpTimeoutMillis {
		return newExceptionError("CalloutException", fmt.Sprintf("Timeout must be between 1 and %d", maxHttpTimeoutMillis))
	}
	return nil
}

func httpSetHeader(receiver Value, name string, value Value) {
	headers, ok := receiver.Fields["headers"]
	if !ok || headers.Kind != ValueMap {
		headers = Map()
	}
	keyName := strings.ToLower(name)
	if receiver.Type == "HttpRequest" || receiver.Type == "HttpResponse" {
		// Distinct case spellings remain distinct keys.
		keyName = name
	}
	key := mapKey(String(keyName))
	headers.Coll.GetMap()[key] = value
	if headers.Coll.GetMapKeys() == nil {
		headers.SetMapKeys(make(map[string]Value))
	}
	headers.Coll.GetMapKeys()[key] = String(name)
	receiver.Fields["headers"] = headers
}

func httpGetHeader(receiver Value, name string) Value {
	headers, ok := receiver.Fields["headers"]
	if !ok || headers.Kind != ValueMap {
		return Null
	}
	for rawKey, original := range headers.Coll.GetMapKeys() {
		if original.Kind == ValueString && original.Text == name {
			if value, ok := headers.Coll.GetMap()[rawKey]; ok {
				return value
			}
		}
	}
	return Null
}

func httpHeaderKeys(receiver Value) Value {
	headers, ok := receiver.Fields["headers"]
	if !ok || headers.Kind != ValueMap {
		return typedList("List<String>")
	}
	keys := make([]string, 0, len(headers.Coll.GetMap()))
	for rawKey := range headers.Coll.GetMap() {
		decoded := valueFromMapKey(rawKey)
		if decoded.Kind == ValueString {
			if original, ok := headers.Coll.GetMapKeys()[rawKey]; ok && original.Kind == ValueString {
				keys = append(keys, original.Text)
				continue
			}
			keys = append(keys, decoded.Text)
		}
	}
	sort.Strings(keys)
	out := make([]Value, 0, len(keys))
	for _, key := range keys {
		out = append(out, String(key))
	}
	return typedList("List<String>", out...)
}

func (vm *VM) assertMessage(base string, extra []Value, result *Result) (string, error) {
	if len(extra) == 0 {
		return base, nil
	}
	message, err := vm.displayString(extra[0], result)
	if err != nil {
		return "", err
	}
	return base + ": " + message, nil
}

func blobStringArg(name string, args []Value) (string, error) {
	if len(args) != 1 || args[0].Kind != ValueObject || args[0].Type != "Blob" {
		return "", fmt.Errorf("%s expects Blob", name)
	}
	return args[0].Fields["value"].String(), nil
}

func normalizeCryptoAlgorithm(algorithm string) string {
	normalized := strings.ToUpper(strings.TrimSpace(algorithm))
	normalized = strings.ReplaceAll(normalized, "-", "")
	normalized = strings.ReplaceAll(normalized, "_", "")
	return normalized
}

func cryptoRequiredArguments(args []Value) error {
	for _, arg := range args {
		if arg.Kind == ValueNull {
			return newExceptionError("System.NullPointerException", "Argument cannot be null.")
		}
	}
	return nil
}

func cryptoDataSize(size, limit int) error {
	if size > limit {
		return newExceptionError("System.InvalidParameterValueException", fmt.Sprintf("Invalid data. Input data is %d bytes, which exceeds the limit of %d bytes.", size, limit))
	}
	return nil
}

func cryptoMACKeySize(size int) error {
	if size >= 4096 {
		return newExceptionError("System.SecurityException", "Private Key should be of size less than 4k")
	}
	if size == 0 {
		return newExceptionError("System.SecurityException", "Empty key")
	}
	return nil
}

func generateDigest(algorithm string, data []byte) ([]byte, error) {
	normalized := strings.ToUpper(algorithm)
	switch normalized {
	case "MD5":
		sum := md5.Sum(data)
		return sum[:], nil
	case "SHA1", "SHA-1":
		sum := sha1.Sum(data)
		return sum[:], nil
	case "SHA224":
		sum := sha256.Sum224(data)
		return sum[:], nil
	case "SHA256", "SHA-256":
		sum := sha256.Sum256(data)
		return sum[:], nil
	case "SHA384", "SHA-384":
		sum := sha512.Sum384(data)
		return sum[:], nil
	case "SHA512", "SHA-512":
		sum := sha512.Sum512(data)
		return sum[:], nil
	case "SHA3-256":
		sum := sha3.Sum256(data)
		return sum[:], nil
	case "SHA3-384":
		sum := sha3.Sum384(data)
		return sum[:], nil
	case "SHA3-512":
		sum := sha3.Sum512(data)
		return sum[:], nil
	default:
		return nil, newExceptionError("SecurityException", fmt.Sprintf("%s MessageDigest not available", algorithm))
	}
}

func generateMac(algorithm string, input, privateKey []byte) ([]byte, error) {
	normalized := normalizeCryptoAlgorithm(algorithm)
	var mac hash.Hash
	switch normalized {
	case "HMACMD5":
		mac = hmac.New(md5.New, privateKey)
	case "HMACSHA1":
		mac = hmac.New(sha1.New, privateKey)
	case "HMACSHA256":
		mac = hmac.New(sha256.New, privateKey)
	case "HMACSHA384":
		mac = hmac.New(sha512.New384, privateKey)
	case "HMACSHA512":
		mac = hmac.New(sha512.New, privateKey)
	default:
		return nil, fmt.Errorf("Algorithm %s not available", algorithm)
	}
	if _, err := mac.Write(input); err != nil {
		return nil, err
	}
	return mac.Sum(nil), nil
}

func encryptAESCBC(algorithm string, privateKey, initializationVector, clearText []byte) ([]byte, error) {
	keySize, err := aesKeySizeForAlgorithm(algorithm)
	if err != nil {
		return nil, err
	}
	if len(privateKey) != keySize {
		return nil, newExceptionError("System.InvalidParameterValueException", fmt.Sprintf("Invalid private key. Must be %d bytes.", keySize))
	}
	if len(initializationVector) != aes.BlockSize {
		return nil, newExceptionError("System.InvalidParameterValueException", "Invalid initialization vector. Must be 16 bytes.")
	}
	block, err := aes.NewCipher(privateKey)
	if err != nil {
		return nil, err
	}
	padded := pkcs7Pad(clearText, aes.BlockSize)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, initializationVector).CryptBlocks(out, padded)
	return out, nil
}

func decryptAESCBC(algorithm string, privateKey, initializationVector, cipherText []byte) ([]byte, error) {
	keySize, err := aesKeySizeForAlgorithm(algorithm)
	if err != nil {
		return nil, err
	}
	if len(privateKey) != keySize {
		return nil, newExceptionError("System.InvalidParameterValueException", fmt.Sprintf("Invalid private key. Must be %d bytes.", keySize))
	}
	if len(initializationVector) != aes.BlockSize {
		return nil, newExceptionError("System.InvalidParameterValueException", "Invalid initialization vector. Must be 16 bytes.")
	}
	if err := cryptoDataSize(len(cipherText), 1048608); err != nil {
		return nil, err
	}
	if len(cipherText)%aes.BlockSize != 0 {
		return nil, newExceptionError("System.SecurityException", "Input length must be multiple of 16 when decrypting with padded cipher")
	}
	if len(cipherText) == 0 {
		return []byte{}, nil
	}
	block, err := aes.NewCipher(privateKey)
	if err != nil {
		return nil, err
	}
	padded := make([]byte, len(cipherText))
	cipher.NewCBCDecrypter(block, initializationVector).CryptBlocks(padded, cipherText)
	clearText, err := pkcs7Unpad(padded, aes.BlockSize)
	if err != nil {
		return nil, newExceptionError("System.SecurityException", "Given final block not properly padded. Such issues can arise if a bad key is used during decryption.")
	}
	return clearText, nil
}

func managedIV(privateKey, clearText []byte) []byte {
	sum := sha256.Sum256(append(append([]byte("glade-managed-iv:"), privateKey...), clearText...))
	iv := make([]byte, aes.BlockSize)
	copy(iv, sum[:aes.BlockSize])
	return iv
}

func encryptAESGCM(algorithm string, privateKey, initializationVector, clearText, additionalData []byte) ([]byte, error) {
	if normalizeCryptoAlgorithm(algorithm) != "AES256GCM" {
		return nil, fmt.Errorf("Crypto.encryptWithManagedIV authenticated data only supports AES256-GCM")
	}
	if len(privateKey) != 32 {
		return nil, fmt.Errorf("Crypto.encryptWithManagedIV AES256-GCM privateKey expects 32 bytes, got %d", len(privateKey))
	}
	block, err := aes.NewCipher(privateKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(initializationVector) != aead.NonceSize() {
		return nil, fmt.Errorf("Crypto.encryptWithManagedIV AES256-GCM initializationVector expects %d bytes, got %d", aead.NonceSize(), len(initializationVector))
	}
	return aead.Seal(nil, initializationVector, clearText, additionalData), nil
}

func decryptAESGCM(algorithm string, privateKey, initializationVector, cipherText, additionalData []byte) ([]byte, error) {
	if normalizeCryptoAlgorithm(algorithm) != "AES256GCM" {
		return nil, fmt.Errorf("Crypto.decryptWithManagedIV authenticated data only supports AES256-GCM")
	}
	if len(privateKey) != 32 {
		return nil, fmt.Errorf("Crypto.decryptWithManagedIV AES256-GCM privateKey expects 32 bytes, got %d", len(privateKey))
	}
	block, err := aes.NewCipher(privateKey)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(initializationVector) != aead.NonceSize() {
		return nil, fmt.Errorf("Crypto.decryptWithManagedIV AES256-GCM initializationVector expects %d bytes, got %d", aead.NonceSize(), len(initializationVector))
	}
	return aead.Open(nil, initializationVector, cipherText, additionalData)
}

func localCryptoSignature(algorithm string, input []byte) ([]byte, error) {
	digestAlgorithm, err := signatureDigestAlgorithm(algorithm)
	if err != nil {
		return nil, err
	}
	return generateDigest(digestAlgorithm, input)
}

func signatureDigestAlgorithm(algorithm string) (string, error) {
	normalized := normalizeCryptoAlgorithm(algorithm)
	switch normalized {
	case "RSA", "RSASHA1", "ECDSASHA1":
		return "SHA1", nil
	case "RSASHA256", "ECDSASHA256":
		return "SHA256", nil
	case "RSASHA384", "ECDSASHA384":
		return "SHA384", nil
	case "RSASHA512", "ECDSASHA512":
		return "SHA512", nil
	default:
		return "", fmt.Errorf("unsupported signature algorithm %q", algorithm)
	}
}

func aesKeySizeForAlgorithm(algorithm string) (int, error) {
	// CBC suffixes are accepted, while the AES name itself is case-sensitive.
	normalized := strings.TrimSuffix(algorithm, "-CBC")
	switch normalized {
	case "AES128":
		return 16, nil
	case "AES192":
		return 24, nil
	case "AES256":
		return 32, nil
	default:
		return 0, newExceptionError("System.InvalidParameterValueException", fmt.Sprintf("Invalid algorithm '%s'. Must be AES128, AES192, AES256, AES384, or AES512.", algorithm))
	}
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	out := make([]byte, len(data)+padding)
	copy(out, data)
	for i := len(data); i < len(out); i++ {
		out[i] = byte(padding)
	}
	return out
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("invalid PKCS7 padding length")
	}
	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, fmt.Errorf("invalid PKCS7 padding")
	}
	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, fmt.Errorf("invalid PKCS7 padding")
		}
	}
	return data[:len(data)-padding], nil
}

func mathUnary(callee string, args []Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Argument cannot be null.")
	}
	if len(args) != 1 || (args[0].Kind != ValueInt && args[0].Kind != ValueDecimal) {
		return Null, fmt.Errorf("%s expects numeric argument", callee)
	}
	n := numericFloat(args[0])
	if math.IsInf(n, 0) || math.IsNaN(n) {
		return Null, fmt.Errorf("%s argument must be finite", callee)
	}
	switch callee {
	case "Math.abs":
		if args[0].Kind == ValueInt {
			if args[0].Int < 0 {
				return integerOperationResult(-args[0].Int, isLongIntValue(args[0])), nil
			}
			return args[0], nil
		}
		return decimalAbsValue(args[0])
	case "Math.floor", "Math.ceil", "Math.rint":
		// Only Decimal floor/ceil retain exact decimal arithmetic. rint
		// evaluates in floating point, including its Decimal overload.
		if callee != "Math.rint" && args[0].Kind == ValueDecimal && !isFloatBackedDecimal(args[0]) {
			mode := "FLOOR"
			if callee == "Math.ceil" {
				mode = "CEILING"
			}
			if result, ok := exactMathRound(callee, args[0], mode); ok {
				return result, nil
			}
		}
		switch callee {
		case "Math.floor":
			return finiteMathResult(callee, math.Floor(n), args[0])
		case "Math.ceil":
			return finiteMathResult(callee, math.Ceil(n), args[0])
		default:
			return finiteMathResult(callee, roundHalfEven(n), args[0])
		}
	case "Math.round":
		if args[0].Kind == ValueDecimal && !isFloatBackedDecimal(args[0]) {
			if result, ok := exactMathRound(callee, args[0], "HALF_EVEN"); ok {
				rounded, err := int32FromDecimalValue(callee, result)
				if err != nil {
					return Null, err
				}
				return Int(int64(rounded)), nil
			}
		}
		// Double half ties round toward positive infinity. Unlike Decimal
		// narrowing, Math.round(Double) reports Integer overflow.
		rounded := mathRoundDouble(n)
		if rounded < math.MinInt32 || rounded > math.MaxInt32 {
			return Null, newExceptionError("System.MathException", "Integer overflow: "+strconv.FormatFloat(rounded, 'f', 0, 64))
		}
		return Int(int64(rounded)), nil
	case "Math.roundToLong":
		if args[0].Kind == ValueDecimal && !isFloatBackedDecimal(args[0]) {
			if result, ok := exactMathRound(callee, args[0], "HALF_EVEN"); ok {
				rounded, err := int64FromDecimalValue(callee, result)
				if err != nil {
					return Null, err
				}
				return longIntValue(rounded), nil
			}
		}
		return longIntValue(doubleToLong(mathRoundDouble(n))), nil
	case "Math.signum":
		sign := 0
		if !isFloatBackedDecimal(args[0]) {
			if rat, ok := valueDecimalRat(args[0]); ok {
				sign = rat.Sign()
			} else {
				sign = signumFloat(n)
			}
		} else {
			sign = signumFloat(n)
		}
		return finiteMathResult(callee, float64(sign), args[0])
	case "Math.sqrt":
		if n < 0 {
			return Null, newExceptionError("System.MathException", "Negative argument: "+doubleDisplayText(n))
		}
		return finiteMathResult(callee, math.Sqrt(n), args[0])
	case "Math.cbrt":
		return finiteMathResult(callee, stablemath.CbrtStable(n), args[0])
	case "Math.acos":
		if n < -1 || n > 1 {
			return Null, newExceptionError("System.MathException", "Invalid argument")
		}
		return finiteMathResult(callee, mathAcos(n), args[0])
	case "Math.asin":
		if n < -1 || n > 1 {
			return Null, newExceptionError("System.MathException", "Invalid argument")
		}
		return finiteMathResult(callee, stablemath.AsinStable(n), args[0])
	case "Math.atan":
		return finiteMathResult(callee, stablemath.AtanStable(n), args[0])
	case "Math.cos":
		return finiteMathResult(callee, stablemath.CosStable(n), args[0])
	case "Math.sin":
		return finiteMathResult(callee, stablemath.SinStable(n), args[0])
	case "Math.tan":
		return finiteMathResult(callee, mathTan(n), args[0])
	case "Math.cosh":
		return finiteMathResult(callee, mathCosh(n), args[0])
	case "Math.sinh":
		return finiteMathResult(callee, stablemath.SinhStable(n), args[0])
	case "Math.tanh":
		return finiteMathResult(callee, stablemath.TanhStable(n), args[0])
	case "Math.exp":
		return finiteMathResult(callee, stablemath.ExpStable(n), args[0])
	case "Math.log":
		return finiteMathResult(callee, stablemath.LogStable(n), args[0])
	case "Math.log10":
		return finiteMathResult(callee, stablemath.Log10Stable(n), args[0])
	default:
		return Null, unsupportedCallError(callee)
	}
}

func signumFloat(value float64) int {
	switch {
	case value > 0:
		return 1
	case value < 0:
		return -1
	default:
		return 0
	}
}

func mathBinary(callee string, args []Value) (Value, error) {
	if len(args) == 2 && (args[0].Kind == ValueNull || args[1].Kind == ValueNull) {
		message := "Argument cannot be null."
		if callee == "Math.mod" && !strings.EqualFold(args[0].Type, "Long") && !strings.EqualFold(args[1].Type, "Long") {
			message = "Script-thrown exception"
		}
		return Null, newExceptionError("NullPointerException", message)
	}
	if len(args) != 2 || !isMathNumeric(args[0]) || !isMathNumeric(args[1]) {
		return Null, fmt.Errorf("%s expects two numeric arguments", callee)
	}
	if callee == "Math.mod" && (args[0].Kind != ValueInt || args[1].Kind != ValueInt) {
		return Null, unsupportedCallError(callee)
	}
	if callee == "Math.max" || callee == "Math.min" {
		if args[0].Kind == ValueInt && args[1].Kind == ValueInt {
			longResult := isLongIntValue(args[0]) || isLongIntValue(args[1])
			if callee == "Math.max" {
				if args[0].Int >= args[1].Int {
					return mathIntegerResult(args[0], longResult), nil
				}
				return mathIntegerResult(args[1], longResult), nil
			}
			if args[0].Int <= args[1].Int {
				return mathIntegerResult(args[0], longResult), nil
			}
			return mathIntegerResult(args[1], longResult), nil
		}
		if !isFloatBackedDecimal(args[0]) && !isFloatBackedDecimal(args[1]) {
			if result, ok := exactMathExtremum(args[0], args[1], callee == "Math.max"); ok {
				return result, nil
			}
		}
	}
	left := numericFloat(args[0])
	right := numericFloat(args[1])
	if math.IsInf(left, 0) || math.IsNaN(left) || math.IsInf(right, 0) || math.IsNaN(right) {
		return Null, fmt.Errorf("%s arguments must be finite", callee)
	}
	switch callee {
	case "Math.max":
		if args[0].Kind == ValueInt && args[1].Kind == ValueInt {
			return Int(int64(math.Max(left, right))), nil
		}
		return decimalAsDouble(Decimal(math.Max(left, right))), nil
	case "Math.min":
		if args[0].Kind == ValueInt && args[1].Kind == ValueInt {
			return Int(int64(math.Min(left, right))), nil
		}
		return decimalAsDouble(Decimal(math.Min(left, right))), nil
	case "Math.mod":
		if right == 0 {
			return Null, newExceptionError("MathException", "Divide by 0")
		}
		if args[0].Kind == ValueInt && args[1].Kind == ValueInt {
			result := Int(args[0].Int % args[1].Int)
			if isLongIntValue(args[0]) || isLongIntValue(args[1]) {
				result.Type = "Long"
			}
			return result, nil
		}
		return decimalAsDouble(Decimal(math.Mod(left, right))), nil
	case "Math.pow":
		return finiteDoubleResult(callee, stablemath.PowStable(left, right))
	case "Math.atan2":
		return finiteMathResult(callee, stablemath.Atan2Stable(left, right), args...)
	default:
		return Null, unsupportedCallError(callee)
	}
}

func isLongIntValue(value Value) bool {
	return value.Kind == ValueInt && strings.EqualFold(strings.TrimSpace(value.Type), "Long")
}

func mathIntegerResult(value Value, longResult bool) Value {
	if longResult {
		value.Type = "Long"
	}
	return value
}

func mathRoundDouble(n float64) float64 {
	// Adding 0.5 to n can lose precision before rounding: a large integral n
	// can increase, and the Double just below 0.5 can become 1.0. Compare the
	// fractional distance instead, retaining half ties toward positive infinity.
	floored := math.Floor(n)
	if n-floored >= 0.5 {
		return floored + 1
	}
	return floored
}

func exactMathRound(callee string, value Value, mode string) (Value, bool) {
	rat, ok := valueDecimalRat(value)
	if !ok {
		return Null, false
	}
	rounded, err := roundRatToScale(callee, rat, 0, mode)
	if err != nil {
		return Null, false
	}
	result := decimalFromRat(rounded, 0)
	result.Text = normalizeComputedDecimalText(result.Text)
	return result, true
}

func exactMathExtremum(left, right Value, maximum bool) (Value, bool) {
	leftRat, leftOK := valueDecimalRat(left)
	rightRat, rightOK := valueDecimalRat(right)
	if !leftOK || !rightOK {
		return Null, false
	}
	selected := left
	comparison := leftRat.Cmp(rightRat)
	if (maximum && comparison < 0) || (!maximum && comparison > 0) {
		selected = right
	}
	if selected.Kind == ValueDecimal {
		return selected, true
	}
	converted, err := decimalFromText(strconv.FormatInt(selected.Int, 10))
	if err != nil {
		return Null, false
	}
	return converted, true
}

func finiteMathResult(callee string, value float64, args ...Value) (Value, error) {
	for _, arg := range args {
		if isFloatBackedDecimal(arg) {
			return finiteDoubleResult(callee, value)
		}
	}
	for _, arg := range args {
		if arg.Kind == ValueDecimal {
			return finiteDecimalResult(callee, value)
		}
	}
	// Integral arguments promote to the Double overload.
	return finiteDoubleResult(callee, value)
}

func finiteDecimalResult(callee string, value float64) (Value, error) {
	if math.IsInf(value, 0) || math.IsNaN(value) {
		text := "Infinity"
		if math.IsNaN(value) {
			text = "NaN"
		}
		return Null, newExceptionError("System.MathException", "Cannot represent Double '"+text+"' as a Decimal")
	}
	result := Decimal(value)
	result.Text = doubleDisplayText(value)
	// Decimal Math results retain the positive exponent sign (R246), while
	// the Double overload keeps its own display contract.
	if mantissa, exponent, scientific := strings.Cut(result.Text, "E"); scientific && !strings.HasPrefix(exponent, "-") {
		result.Text = mantissa + "E+" + exponent
	}
	return result, nil
}

func finiteDoubleResult(callee string, value float64) (Value, error) {
	result := decimalAsDouble(Decimal(value))
	result.Text = doubleDisplayText(value)
	return result, nil
}

func isMathNumeric(value Value) bool {
	return value.Kind == ValueInt || value.Kind == ValueDecimal
}

func numericFloat(value Value) float64 {
	if value.Kind == ValueInt {
		return float64(value.Int)
	}
	return value.Decimal
}

// The Math kernels below adapt the public fdlibm acos, tan, cosh and exp
// algorithms (https://netlib.org/fdlibm/). Their evaluation order matters:
// Go's math kernels differ in the last bit from the owned Salesforce rows
// R007/R008, R029/R030 and R077/R078.
//
// Copyright (C) 1993, 2004 by Sun Microsystems, Inc. All rights reserved.
// Developed at SunSoft, a Sun Microsystems, Inc. business.
// Permission to use, copy, modify, and distribute this software is freely
// granted, provided that this notice is preserved.

func mathPolynomial(x float64, coefficients ...float64) float64 {
	result := coefficients[len(coefficients)-1]
	for i := len(coefficients) - 2; i >= 0; i-- {
		// Explicit rounding prevents contraction into a fused multiply-add.
		result = coefficients[i] + float64(x*result)
	}
	return result
}

func mathAcos(x float64) float64 {
	const (
		pio2High = 1.57079632679489655800e+00
		pio2Low  = 6.12323399573676603587e-17
	)
	abs := math.Abs(x)
	if abs == 1 {
		if x > 0 {
			return 0
		}
		return math.Pi
	}
	if abs > 1 || math.IsNaN(x) {
		return math.NaN()
	}
	if abs < 0x1p-57 {
		return pio2High
	}
	z := x * x
	if abs >= 0.5 {
		z = (1 - abs) * 0.5
	}
	p := float64(z * mathPolynomial(z,
		1.66666666666666657415e-01, -3.25565818622400915405e-01,
		2.01212532134862925881e-01, -4.00555345006794114027e-02,
		7.91534994289814532176e-04, 3.47933107596021167570e-05))
	q := mathPolynomial(z, 1,
		-2.40339491173441421878e+00, 2.02094576023350569471e+00,
		-6.88283971605453293030e-01, 7.70381505559019352791e-02)
	r := p / q
	if abs < 0.5 {
		return pio2High - (x - (pio2Low - float64(x*r)))
	}
	s := math.Sqrt(z)
	if x < 0 {
		w := float64(r*s) - pio2Low
		return math.Pi - float64(2*(s+w))
	}
	// Split sqrt into a high part and its residual before recombining.
	f := math.Float64frombits(math.Float64bits(s) & 0xffffffff00000000)
	c := (z - float64(f*f)) / (s + f)
	w := float64(r*s) + c
	return 2 * (f + w)
}

func mathCosh(x float64) float64 {
	x = math.Abs(x)
	if math.IsInf(x, 0) || math.IsNaN(x) {
		return x
	}
	if x < 0.5*math.Ln2 {
		t := stablemath.Expm1Stable(x)
		w := 1 + t
		if x < 0x1p-55 {
			return w
		}
		return 1 + (t*t)/(w+w)
	}
	if x < 22 {
		t := mathExp(x)
		return float64(0.5*t) + 0.5/t
	}
	if x < 7.09782712893383973096e+02 {
		return 0.5 * mathExp(x)
	}
	if x <= 7.10475860073943977113e+02 {
		w := mathExp(0.5 * x)
		return float64(0.5*w) * w
	}
	return math.Inf(1)
}

// mathExp is used inside cosh; Math.exp retains its existing Go kernel.
func mathExp(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return x
	}
	if x > 7.09782712893383973096e+02 {
		return math.Inf(1)
	}
	if x < -7.45133219101941108420e+02 {
		return 0
	}
	const (
		ln2High = 6.93147180369123816490e-01
		ln2Low  = 1.90821492927058770002e-10
		invLn2  = 1.44269504088896338700e+00
	)
	var hi, lo float64
	k := 0
	absHigh := uint32(math.Float64bits(x)>>32) & 0x7fffffff
	if absHigh > 0x3fd62e42 {
		if absHigh < 0x3ff0a2b2 {
			k = 1
			if x < 0 {
				k = -1
			}
		} else {
			k = int(float64(invLn2*x) + math.Copysign(0.5, x))
		}
		hi = x - float64(float64(k)*ln2High)
		lo = float64(float64(k) * ln2Low)
		x = hi - lo
	} else if absHigh < 0x3e300000 {
		return 1 + x
	}
	t := x * x
	c := x - float64(t*mathPolynomial(t,
		1.66666666666666019037e-01, -2.77777777770155933842e-03,
		6.61375632143793436117e-05, -1.65339022054652515390e-06,
		4.13813679705723846039e-08))
	if k == 0 {
		return 1 - ((x*c)/(c-2) - x)
	}
	y := 1 - ((lo - (x*c)/(2-c)) - hi)
	return math.Ldexp(y, k)
}

func mathTan(x float64) float64 {
	abs := math.Abs(x)
	if abs < 0x1p-28 {
		return x
	}
	// Keep Go's existing large-argument reduction. The fdlibm kernel and
	// split-pi reduction below cover the small and medium arguments.
	if abs > 0x1p19*(math.Pi/2) || math.IsNaN(x) {
		return stablemath.TanStable(x)
	}
	y, tail, n := mathTanReduce(x)
	mode := 1
	if n&1 != 0 {
		mode = -1
	}
	return mathTanKernel(y, tail, mode)
}

func mathTanReduce(x float64) (float64, float64, int) {
	const (
		invPiOver2 = 6.36619772367581382433e-01
		piOver2A   = 1.57079632673412561417e+00
		piOver2AT  = 6.07710050650619224932e-11
		piOver2B   = 6.07710050630396597660e-11
		piOver2BT  = 2.02226624879595063154e-21
		piOver2C   = 2.02226624871116645580e-21
		piOver2CT  = 8.47842766036889956997e-32
	)
	ix := uint32(math.Float64bits(x)>>32) & 0x7fffffff
	if ix <= 0x3fe921fb {
		return x, 0, 0
	}
	abs := math.Abs(x)
	n := int(float64(abs*invPiOver2) + 0.5)
	fn := float64(n)
	r := abs - float64(fn*piOver2A)
	w := float64(fn * piOver2AT)
	y := r - w
	if ix < 0x4002d97c {
		if ix == 0x3ff921fb {
			r -= piOver2B
			w = piOver2BT
			y = r - w
		}
	} else {
		exponent := int(ix >> 20)
		difference := exponent - int((math.Float64bits(y)>>52)&0x7ff)
		if difference > 16 {
			t := r
			w = float64(fn * piOver2B)
			r = t - w
			w = float64(fn*piOver2BT) - ((t - r) - w)
			y = r - w
			difference = exponent - int((math.Float64bits(y)>>52)&0x7ff)
			if difference > 49 {
				t = r
				w = float64(fn * piOver2C)
				r = t - w
				w = float64(fn*piOver2CT) - ((t - r) - w)
				y = r - w
			}
		}
	}
	tail := (r - y) - w
	if x < 0 {
		return -y, -tail, -n
	}
	return y, tail, n
}

func mathTanKernel(x, y float64, mode int) float64 {
	const (
		piOver4     = 7.85398163397448278999e-01
		piOver4Tail = 3.06161699786838301793e-17
	)
	negative := x < 0
	ix := uint32(math.Float64bits(x)>>32) & 0x7fffffff
	transform := ix >= 0x3fe59428
	if transform {
		if negative {
			x, y = -x, -y
		}
		x = (piOver4 - x) + (piOver4Tail - y)
		y = 0
	}
	z := x * x
	w := z * z
	r := mathPolynomial(w,
		1.33333333333201242699e-01, 2.18694882948595424599e-02,
		3.59207910759131235356e-03, 5.88041240820264096874e-04,
		7.81794442939557092300e-05, -1.85586374855275456654e-05)
	v := float64(z * mathPolynomial(w,
		5.39682539762260521377e-02, 8.86323982359930005737e-03,
		1.45620945432529025516e-03, 2.46463134818469906812e-04,
		7.14072491382608190305e-05, 2.59073051863633712884e-05))
	s := z * x
	r = y + float64(z*(float64(s*(r+v))+y))
	r += float64(3.33333333333334091986e-01 * s)
	w = x + r
	if transform {
		v = float64(mode)
		result := v - float64(2*(x-((w*w)/(w+v)-r)))
		if negative {
			return -result
		}
		return result
	}
	if mode == 1 {
		return w
	}
	// Compensate the reciprocal instead of losing the low part in -1/w.
	z = math.Float64frombits(math.Float64bits(w) & 0xffffffff00000000)
	v = r - (z - x)
	a := -1 / w
	t := math.Float64frombits(math.Float64bits(a) & 0xffffffff00000000)
	s = 1 + float64(t*z)
	return t + float64(a*(s+float64(t*v)))
}

func builtinEnumStaticValue(typeName, memberName string) (Value, bool) {
	if rest, ok := stripLeadingSystemNamespace(typeName); ok {
		typeName = rest
	}
	if canonical, names, ok := coreEnumSpec(typeName); ok {
		return namedEnumStaticValue(canonical, names, canonical+"."+memberName)
	}
	switch {
	case strings.EqualFold(typeName, "AccessLevel"):
		for _, known := range []string{"USER_MODE", "SYSTEM_MODE"} {
			if strings.EqualFold(memberName, known) {
				return accessLevelValue(known), true
			}
		}
	case strings.EqualFold(typeName, "AccessType"):
		return namedEnumStaticValue("AccessType", accessTypeNames, "AccessType."+memberName)
	case strings.EqualFold(typeName, "RoundingMode"):
		if mode, ok := canonicalDecimalRoundingModeName(memberName); ok {
			return Value{Kind: ValueObject, Type: "RoundingMode", Text: mode}, true
		}
	case strings.EqualFold(typeName, "LoggingLevel"):
		if level, ok := canonicalLoggingLevelName(memberName); ok {
			return Value{Kind: ValueObject, Type: "LoggingLevel", Text: level}, true
		}
	case strings.EqualFold(typeName, "TriggerOperation"):
		if operation, ok := canonicalTriggerOperationName(memberName); ok {
			return Value{Kind: ValueObject, Type: "TriggerOperation", Text: operation}, true
		}
	case strings.EqualFold(typeName, "StatusCode"):
		if statusCode, ok := canonicalStatusCodeName(memberName); ok {
			return Value{Kind: ValueObject, Type: "StatusCode", Text: statusCode}, true
		}
	case strings.EqualFold(typeName, "JSONToken"):
		if token, ok := canonicalJSONTokenName(memberName); ok {
			return Value{Kind: ValueObject, Type: "JSONToken", Text: token}, true
		}
	case strings.EqualFold(typeName, "XmlTag"):
		if tag, ok := canonicalXmlTagName(memberName); ok {
			return Value{Kind: ValueObject, Type: "XmlTag", Text: tag}, true
		}
	case strings.EqualFold(typeName, "DisplayType") || strings.EqualFold(typeName, "Schema.DisplayType"):
		return schemaDisplayTypeStaticValue("Schema.DisplayType." + memberName)
	case strings.EqualFold(typeName, "SOAPType") || strings.EqualFold(typeName, "SoapType") || strings.EqualFold(typeName, "Schema.SOAPType") || strings.EqualFold(typeName, "Schema.SoapType"):
		return schemaSOAPTypeStaticValue("Schema.SOAPType." + memberName)
	case strings.EqualFold(typeName, "FieldDescribeOptions") || strings.EqualFold(typeName, "Schema.FieldDescribeOptions"):
		for _, known := range schemaFieldDescribeOptionNames {
			if strings.EqualFold(memberName, known) {
				return Value{Kind: ValueObject, Type: "Schema.FieldDescribeOptions", Text: known}, true
			}
		}
	case strings.EqualFold(typeName, "SObjectDescribeOptions") || strings.EqualFold(typeName, "Schema.SObjectDescribeOptions"):
		for _, known := range schemaSObjectDescribeOptionNames {
			if strings.EqualFold(memberName, known) {
				return Value{Kind: ValueObject, Type: "Schema.SObjectDescribeOptions", Text: known}, true
			}
		}
	}
	return Null, false
}

func canonicalTriggerOperationName(name string) (string, bool) {
	for _, candidate := range triggerOperationNames {
		if strings.EqualFold(name, candidate) {
			return candidate, true
		}
	}
	return "", false
}

func canonicalStatusCodeName(name string) (string, bool) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", false
	}
	return strings.ToUpper(trimmed), true
}

func jsonSuppressNulls(callee string, args []Value) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if len(args) != 1 || args[0].Kind != ValueBool {
		return false, fmt.Errorf("%s expects suppressApexObjectNulls Boolean", callee)
	}
	return args[0].Bool, nil
}

func typedJSONMapKey(typeName, key string, input jsonTypedInput) (Value, error) {
	if strings.EqualFold(typeName, "String") || strings.EqualFold(typeName, "Object") {
		return String(key), nil
	}
	if input.source != "" {
		switch canonicalJSONScalarType(typeName) {
		case "Boolean":
			// K103/K107-K110: only the untrimmed, case-insensitive "true" key
			// becomes true; the remaining String keys become false.
			return Bool(strings.EqualFold(key, "true")), nil
		case "Blob":
			// K117-K119: JSON map keys share Apex's base64 decoder.
			decoded, err := decodeApexBase64(key)
			if err != nil {
				return Null, err
			}
			return platformScalar("Blob", string(decoded)), nil
		case "Double", "Decimal":
			// K120/K121/K132-K135: blank numeric keys are rejected before
			// their values, even though scalar fields accept blank as null.
			if strings.TrimSpace(key) == "" {
				return Null, jsonMapKeyInputError(typeName, key, input, jsonTypeMappingError(typeName, key))
			}
		}
	}
	value, ok, err := typedScalarFromJSON(typeName, key)
	if err != nil {
		if input.source != "" {
			return Null, jsonMapKeyInputError(typeName, key, input, err)
		}
		return Null, err
	}
	if ok {
		return value, nil
	}
	if input.source != "" {
		return Null, jsonDeserializeException("No mapping for apex type: %s", typeName)
	}
	return Null, jsonDeserializeException("JSON.deserialize supports Map keys only for scalar/String/Object targets, got %s", typeName)
}

// EnableLocalDescribeAliases exposes the raw describe map to local hosts
// through Schema.getAppDescribe and Schema.getModuleDescribe.
func (vm *VM) EnableLocalDescribeAliases() {
	vm.localDescribeAliases = true
}

func (vm *VM) schemaAppModuleDescribe() (Value, error) {
	if !vm.localDescribeAliases {
		return Null, newExceptionError("System.SecurityException", "Your organization does not have permission to access this describe method.")
	}
	return vm.schemaGlobalDescribe(), nil
}

func (vm *VM) schemaGlobalDescribe() Value {
	if vm.eagerGlobalDescribe {
		vm.materializeLazyStandardSpread()
	} else {
		// The map reads names only: installed objects plus the ones a lazy
		// spread still owes (buildSchemaGlobalDescribe). A token installs its
		// object when something reads it.
		vm.installPresenceReadSpreadObjects()
	}
	vm.ensureMetadataCacheGeneration()
	key := vm.globalDescribeAvailabilityKey()
	if vm.globalDescribeVersionCaches != nil {
		if cached := vm.globalDescribeVersionCaches[key]; cached != nil {
			vm.globalDescribeCache = cached
			return *cached
		}
	}
	out, shared := vm.sharedGlobalDescribeBuild()
	if !shared {
		out = vm.buildSchemaGlobalDescribe()
	}
	vm.globalDescribeCache = &out
	if vm.globalDescribeVersionCaches == nil {
		vm.globalDescribeVersionCaches = make(map[string]*Value)
	}
	vm.globalDescribeVersionCaches[key] = &out
	return out
}

func (vm *VM) buildSchemaGlobalDescribe() Value {
	out := Map()
	out.Type = "Schema.GlobalDescribeMap"
	out.globalDescribeEntriesCanonical = true
	if vm.Org == nil {
		return out
	}
	// Installed plus owed names are the object set of the completed spread
	// among the objects the shape allows (storage.SpreadOwedObjectNames), so
	// the map is the one a completed org builds.
	owed := storage.SpreadOwedObjectNames(vm.Org)
	names := make([]string, 0, len(vm.Org.Objects)+len(owed))
	seen := make(map[string]bool, cap(names))
	omitPrivacyRequest := vm.omitHistoricalDeveloperPrivacyRequest()
	historicalFeatureObjects := apexversion.Before(vm.currentMethod.APIVersion, 51)
	add := func(name string) {
		if (omitPrivacyRequest && strings.EqualFold(name, "PrivacyRTBFRequest")) ||
			(historicalFeatureObjects && vm.historicalFeatureDescribeObjectHidden(name)) ||
			!vm.allowsStandardObject(name) {
			return
		}
		key := strings.ToLower(strings.TrimSpace(name))
		if key == "" || seen[key] {
			return
		}
		names = append(names, name)
		seen[key] = true
	}
	for name := range vm.Org.Objects {
		add(name)
	}
	for _, name := range owed {
		add(name)
	}
	supplemented := vm.usesPlainDeveloper62Inventory()
	if supplemented {
		for _, name := range plainDeveloper62GlobalCatalogSupplement {
			add(name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var token Value
		if supplemented && slices.Contains(plainDeveloper62GlobalCatalogSupplement[:], name) {
			token = plainTestInventoryTypeToken(name)
		} else {
			token = sObjectTypeToken(name)
		}
		for _, alias := range vm.schemaDescribeMapAliases(name) {
			vm.putSchemaGlobalDescribeAlias(&out, alias, name, token)
		}
	}
	fillDescribeMapStoredKeys(&out)
	// It is the VM's own, also where no share holds it: what Apex does to the map
	// it gets never reaches the next Schema.getGlobalDescribe().
	return keepMapInCache(out)
}

// fillDescribeMapStoredKeys stores each key's value on a describe map, exactly
// as readers derive it from the encoded key, so a typed view can share the
// storage instead of rebuilding it. Enumeration order is left to the readers.
func fillDescribeMapStoredKeys(out *Value) {
	stored := make(map[string]Value, len(out.Coll.GetMap()))
	for key := range out.Coll.GetMap() {
		stored[key] = valueFromMapKey(key)
	}
	out.SetMapKeys(stored)
	out.SetMapOrder(sortedMapKeys(out.Coll.GetMap()))
	out.mapBackingShared = true
}

func (vm *VM) putSchemaGlobalDescribeAlias(out *Value, alias, objectName string, token Value) {
	key := mapKey(String(alias))
	if existing, ok := out.Coll.GetMap()[key]; ok && !vm.schemaGlobalDescribeAliasShouldReplace(alias, objectName, existing) {
		return
	}
	out.Coll.GetMap()[key] = token
}

// foldClassKeyBuf is the max identifier length handled allocation-free by the
// fold-lookup helpers. Apex class/namespace names are far shorter; longer names
// fall back to the allocating canonicalClassLookupKey path.
const foldClassKeyBuf = 256

func resultForLookup() *Result {
	return &Result{}
}

func newRestRequest() Value {
	request := Object("RestRequest")
	request.Fields["requestURI"] = Null
	request.Fields["resourcePath"] = Null
	request.Fields["httpMethod"] = Null
	request.Fields["remoteAddress"] = Null
	request.Fields["headers"] = typedMap("Map<String,String>")
	request.Fields["params"] = typedMap("Map<String,String>")
	request.Fields["requestBody"] = Null
	return request
}

func newPageReference(rawURL string) Value {
	page := Object("PageReference")
	page.Fields["url"] = String(rawURL)
	page.Fields["parameters"] = pageReferenceParameters(rawURL)
	page.Fields["headers"] = pageReferenceHeaders()
	page.Fields["cookies"] = typedMap("Map<String,Cookie>")
	// The pageref_empty/default and external_boundary/default cases are redirects;
	// paths within the current origin retain server-side navigation by default.
	parsed, err := url.Parse(rawURL)
	page.Fields["redirect"] = Bool(rawURL == "" || (err == nil && parsed.IsAbs()))
	return page
}

func newCookie(args []Value) (Value, error) {
	if len(args) != 5 && len(args) != 6 && len(args) != 7 {
		return Null, fmt.Errorf("Cookie constructor expects 5, 6, or 7 arguments")
	}
	if (args[0].Kind != ValueString && args[0].Kind != ValueNull) || (args[1].Kind != ValueString && args[1].Kind != ValueNull) || (args[2].Kind != ValueString && args[2].Kind != ValueNull) || args[3].Kind != ValueInt || args[4].Kind != ValueBool {
		return Null, fmt.Errorf("Cookie constructor expects name, value, path, maxAge, and isSecure")
	}
	// authorization and request context cookies_null_name/value/path: the name is required, the value
	// remains a raw null, and a null path defaults to the origin root.
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Argument 1 cannot be null")
	}
	cookie := Object("Cookie")
	cookie.Runtime = "System.Cookie"
	cookie.Fields["name"] = args[0]
	cookie.Fields["value"] = args[1]
	cookie.Fields["path"] = args[2]
	if args[2].Kind == ValueNull {
		cookie.Fields["path"] = String("/")
	}
	cookie.Fields["maxAge"] = args[3]
	cookie.Fields["secure"] = args[4]
	cookie.Fields["sameSite"] = Null
	cookie.Fields["httpOnly"] = Bool(false)
	if len(args) >= 6 {
		if args[5].Kind != ValueString {
			return Null, fmt.Errorf("Cookie constructor sameSite expects String")
		}
		cookie.Fields["sameSite"] = args[5]
	}
	if len(args) == 7 {
		if args[6].Kind != ValueBool {
			return Null, fmt.Errorf("Cookie constructor isHttpOnly expects Boolean")
		}
		cookie.Fields["httpOnly"] = args[6]
	}
	return cookie, nil
}

func newLocation(latitude, longitude Value) Value {
	location := Object("Location")
	location.Runtime = "System.Location"
	if latitude.Kind != ValueNull {
		latitude = decimalAsDouble(Decimal(numericFloat(latitude)))
		latitude.Text = doubleDisplayText(latitude.Decimal)
	}
	if longitude.Kind != ValueNull {
		longitude = decimalAsDouble(Decimal(numericFloat(longitude)))
		longitude.Text = doubleDisplayText(longitude.Decimal)
	}
	location.Fields["latitude"] = latitude
	location.Fields["longitude"] = longitude
	return location
}

func locationNewInstance(args []Value) (Value, error) {
	if len(args) != 2 || (args[0].Kind != ValueNull && !isMathNumeric(args[0])) || (args[1].Kind != ValueNull && !isMathNumeric(args[1])) {
		return Null, fmt.Errorf("Location.newInstance expects latitude and longitude")
	}
	// API62/API67 L137-L144: missing and out-of-range coordinates fail
	// outside Apex catch handling; two missing coordinates form an empty point.
	if args[0].Kind == ValueNull && args[1].Kind == ValueNull {
		return newLocation(Null, Null), nil
	}
	if args[0].Kind == ValueNull {
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: "Latitude value is missing "}
	}
	if args[1].Kind == ValueNull {
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: "Longitude value is missing "}
	}
	if latitude := numericFloat(args[0]); latitude < -90 || latitude > 90 {
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: "Latitude outside valid range.  Should be between -90 and 90."}
	}
	if longitude := numericFloat(args[1]); longitude < -180 || longitude > 180 {
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: "Longitude outside valid range. Should be between -180 and 180."}
	}
	return newLocation(args[0], args[1]), nil
}

func locationString(location Value) string {
	var w textWriter
	writeLocationText(&w, location)
	return w.String()
}

func writeLocationText(w *textWriter, location Value) {
	_, latitude, hasLatitude := objectFieldValue(location, "latitude")
	_, longitude, hasLongitude := objectFieldValue(location, "longitude")
	if !hasLatitude {
		latitude = Null
	}
	if !hasLongitude {
		longitude = Null
	}
	w.WriteString("System.Location[getLatitude=")
	latitude.writeText(w)
	w.WriteString(";getLongitude=")
	longitude.writeText(w)
	w.WriteString(";]")
}

func newDomainFromHostname(hostname string) Value {
	host := strings.ToLower(strings.TrimSpace(hostname))
	host = strings.TrimSuffix(host, ".")
	domain := Object("Domain")
	domain.Fields["hostname"] = String(host)
	domain.Fields["domainType"] = domainTypeForHostname(host)
	domain.Fields["myDomainName"] = String(domainLabel(host))
	domain.Fields["packageName"] = Null
	if packageName := domainPackageName(host); packageName != "" {
		domain.Fields["packageName"] = String(packageName)
	}
	domain.Fields["sandboxName"] = Null
	domain.Fields["sitesSubdomainName"] = Null
	return domain
}

func domainParserHost(value Value) (string, error) {
	switch value.Kind {
	case ValueNull:
		if strings.EqualFold(strings.TrimPrefix(value.Type, "System."), "URL") {
			return "", newExceptionError("System.NullPointerException", "Script-thrown exception")
		}
		return "", newExceptionError("System.InvalidParameterValueException", "Specify a hostname")
	case ValueString:
		return hostFromURLText(value.Text), nil
	case ValueObject:
		if strings.EqualFold(value.Type, "URL") || strings.EqualFold(value.Type, "Url") {
			raw, err := platformScalarText(value, "URL")
			if err != nil {
				return "", err
			}
			return hostFromURLText(raw), nil
		}
	}
	return "", fmt.Errorf("DomainParser.parse expects hostname String or URL")
}

func hostFromURLText(raw string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	if parsed, err := url.Parse(text); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	if parsed, err := url.Parse("https://" + text); err == nil && parsed.Hostname() != "" {
		return parsed.Hostname()
	}
	return text
}

func domainLabel(host string) string {
	host = strings.TrimSpace(host)
	if host == "" {
		return ""
	}
	first := strings.Split(host, ".")[0]
	if before, _, ok := strings.Cut(first, "--"); ok {
		first = before
	}
	return first
}

func domainPackageName(host string) string {
	first := strings.Split(strings.TrimSpace(host), ".")[0]
	_, packageName, ok := strings.Cut(first, "--")
	if !ok {
		return ""
	}
	return packageName
}

func domainTypeForHostname(host string) Value {
	normalized := strings.ToLower(host)
	name := "ORG_MY_DOMAIN"
	switch {
	case strings.Contains(normalized, "content") || strings.HasSuffix(normalized, ".file.force.com"):
		name = "CONTENT_DOMAIN"
	case strings.Contains(normalized, "builder"):
		name = "EXPERIENCE_CLOUD_SITES_BUILDER_DOMAIN"
	case strings.Contains(normalized, "live-preview"):
		name = "EXPERIENCE_CLOUD_SITES_LIVE_PREVIEW_DOMAIN"
	case strings.Contains(normalized, "preview"):
		name = "EXPERIENCE_CLOUD_SITES_PREVIEW_DOMAIN"
	case strings.Contains(normalized, "salesforce-sites"):
		name = "SALESFORCE_SITES_DOMAIN"
	case strings.Contains(normalized, "site"):
		name = "EXPERIENCE_CLOUD_SITES_DOMAIN"
	case strings.Contains(normalized, "visualforce") || strings.HasSuffix(normalized, ".vf.force.com"):
		name = "VISUALFORCE_DOMAIN"
	case strings.Contains(normalized, "lightning-container") || strings.HasSuffix(normalized, ".container.force.com"):
		name = "LIGHTNING_CONTAINER_COMPONENT_DOMAIN"
	case strings.Contains(normalized, "lightning"):
		name = "LIGHTNING_DOMAIN"
	case strings.Contains(normalized, "setup"):
		name = "SETUP_DOMAIN"
	}
	return Value{Kind: ValueObject, Type: "DomainType", Text: name}
}

func localDomainHostname(orgHost, kind, packageName string) string {
	normalizedPackage := strings.ToLower(strings.TrimSpace(packageName))
	if normalizedPackage == "" {
		normalizedPackage = "c"
	}
	if strings.EqualFold(kind, "OrgMyDomainHostname") || strings.EqualFold(kind, "ORG_MY_DOMAIN") {
		return orgHost
	}
	if stem, ok := strings.CutSuffix(orgHost, ".my.salesforce.com"); ok {
		suffixes := map[string]string{
			"contenthostname":                         ".file.force.com",
			"experiencecloudsitesbuilderhostname":     ".builder.salesforce-experience.com",
			"experiencecloudsiteshostname":            ".my.site.com",
			"experiencecloudsiteslivepreviewhostname": ".live-preview.salesforce-experience.com",
			"experiencecloudsitespreviewhostname":     ".preview.salesforce-experience.com",
			"lightninghostname":                       ".lightning.force.com",
			"salesforcesiteshostname":                 ".my.salesforce-sites.com",
			"setuphostname":                           ".my.salesforce-setup.com",
		}
		if suffix, ok := suffixes[strings.ToLower(kind)]; ok {
			return stem + suffix
		}
		if strings.EqualFold(kind, "VisualforceHostname") || strings.EqualFold(kind, "LightningContainerComponentHostname") {
			label, environment, _ := strings.Cut(stem, ".")
			if environment != "" {
				environment += "."
			}
			suffix := "vf.force.com"
			if strings.EqualFold(kind, "LightningContainerComponentHostname") {
				suffix = "container.force.com"
			}
			return label + "--" + normalizedPackage + "." + environment + suffix
		}
	}
	label := domainLabel(orgHost)
	switch strings.ToLower(kind) {
	case "contenthostname":
		return label + ".content.local"
	case "experiencecloudsitesbuilderhostname":
		return label + ".builder.sites.local"
	case "experiencecloudsiteshostname":
		return label + ".sites.local"
	case "experiencecloudsiteslivepreviewhostname":
		return label + ".live-preview.sites.local"
	case "experiencecloudsitespreviewhostname":
		return label + ".preview.sites.local"
	case "lightningcontainercomponenthostname":
		return label + "--" + normalizedPackage + ".lightning-container.local"
	case "lightninghostname":
		return label + ".lightning.local"
	case "salesforcesiteshostname":
		return label + ".salesforce-sites.local"
	case "setuphostname":
		return label + ".setup.local"
	case "visualforcehostname":
		return label + "--" + normalizedPackage + ".visualforce.local"
	default:
		return orgHost
	}
}

func locationCoordinate(location Value, field string) (float64, bool) {
	if location.Kind != ValueObject || (!strings.EqualFold(location.Type, "Location") && !strings.EqualFold(location.Type, "Address")) {
		return 0, false
	}
	_, value, ok := objectFieldValue(location, field)
	if !ok || !isMathNumeric(value) {
		return 0, false
	}
	return numericFloat(value), true
}

func locationDistance(left, right Value, unit string) (Value, error) {
	// API62/API67 L101-L136 and C011-C014 retain independent unit radii.
	// L145-L152 reject aliases and surrounding whitespace, accepting case only.
	var radius float64
	switch strings.ToLower(unit) {
	case "km":
		radius = 6371.009
	case "mi":
		radius = 3958.761
	default:
		return Null, &RuntimeError{Type: "System.UnexpectedException", Message: "Invalid distance unit specified"}
	}
	leftLat, ok := locationCoordinate(left, "latitude")
	if !ok {
		return Null, fmt.Errorf("Location.getDistance expects Location latitude")
	}
	leftLon, ok := locationCoordinate(left, "longitude")
	if !ok {
		return Null, fmt.Errorf("Location.getDistance expects Location longitude")
	}
	rightLat, ok := locationCoordinate(right, "latitude")
	if !ok {
		return Null, fmt.Errorf("Location.getDistance expects other Location latitude")
	}
	rightLon, ok := locationCoordinate(right, "longitude")
	if !ok {
		return Null, fmt.Errorf("Location.getDistance expects other Location longitude")
	}
	lat1 := leftLat * math.Pi / 180
	lat2 := rightLat * math.Pi / 180
	dLat := (rightLat - leftLat) * math.Pi / 180
	dLon := (rightLon - leftLon) * math.Pi / 180
	sinLat := stablemath.SinStable(dLat / 2)
	sinLon := stablemath.SinStable(dLon / 2)
	a := float64(sinLat*sinLat) + float64(float64(float64(stablemath.CosStable(lat1)*stablemath.CosStable(lat2))*sinLon)*sinLon)
	a = math.Max(0, math.Min(1, a))
	angle := 2 * stablemath.Atan2Stable(math.Sqrt(a), math.Sqrt(1-a))
	distance := radius * angle
	return decimalAsDouble(Decimal(distance)), nil
}

func newQueueableDuplicateSignatureBuilder() Value {
	builder := Object("QueueableDuplicateSignature.Builder")
	builder.Fields["parts"] = typedList("List<String>")
	return builder
}

func newCurrencyValue(amount Value, isoCode string) Value {
	value := Object("CURRENCY")
	value.Fields["amount"] = Decimal(numericFloat(amount))
	value.Fields["isoCode"] = String(strings.ToUpper(strings.TrimSpace(isoCode)))
	return value
}

func currencyAmountText(value Value) string {
	if amount, ok := value.Fields["amount"]; ok {
		switch amount.Kind {
		case ValueDecimal:
			return strconv.FormatFloat(amount.Decimal, 'f', -1, 64)
		case ValueInt:
			return strconv.FormatInt(amount.Int, 10)
		}
	}
	return "0"
}

func currencyISOCode(value Value) string {
	if iso, ok := value.Fields["isoCode"]; ok && iso.Kind == ValueString && iso.Text != "" {
		return iso.Text
	}
	return "USD"
}

func formatLocalThreadingToken(id string) string {
	return "ref:_00Dlocal._" + id + ":ref"
}

func idText(value Value) string {
	id := scalarText(value)
	if id == "" {
		if text, ok := typedIDValueText(value); ok {
			id = text
		}
	}
	return strings.TrimSpace(id)
}

func recordIDFromEmail(subject, textBody, htmlBody Value) Value {
	for _, value := range []Value{subject, textBody, htmlBody} {
		if value.Kind != ValueString {
			continue
		}
		if id := recordIDFromThreadID(value.Text); id.Kind != ValueNull {
			return id
		}
	}
	return Null
}

func caseIDFromThreadID(text string) Value {
	if id := recordIDFromThreadID(text); id.Kind != ValueNull {
		if idText, ok := typedIDValueText(id); ok && strings.HasPrefix(idText, "500") {
			return id
		}
		return Null
	}
	start := strings.Index(text, "500")
	if start < 0 {
		return Null
	}
	end := start
	for end < len(text) {
		ch := text[end]
		if !((ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')) {
			break
		}
		end++
	}
	if end-start < 15 {
		return Null
	}
	id := text[start:end]
	if len(id) > 18 {
		id = id[:18]
	}
	return platformScalar("Id", id)
}

func recordIDFromThreadID(text string) Value {
	for _, token := range strings.FieldsFunc(text, func(r rune) bool {
		return r <= ' ' || r == '<' || r == '>' || r == '"' || r == '\'' || r == '[' || r == ']' || r == '(' || r == ')'
	}) {
		if !strings.Contains(strings.ToLower(token), "ref:") {
			continue
		}
		if id := idFromThreadingToken(token); id != "" {
			return platformScalar("Id", id)
		}
	}
	return Null
}

func idFromThreadingToken(token string) string {
	found := ""
	for i := 0; i < len(token); i++ {
		if !isSalesforceIDChar(token[i]) {
			continue
		}
		end := i
		for end < len(token) && isSalesforceIDChar(token[end]) {
			end++
		}
		if end-i >= 15 {
			id := token[i:end]
			if len(id) > 18 {
				id = id[:18]
			}
			found = id
		}
		i = end
	}
	return found
}

func isSalesforceIDChar(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func collatorCompare(left, right string) int64 {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}

func newPageTokenReference(rawURL string) Value {
	page := newPageReference(rawURL)
	page.Fields["__pageToken"] = Bool(true)
	return page
}

func pageReferenceParameters(rawURL string) Value {
	params := typedMap("Map<String,String>")
	params.Runtime = "pagereference-parameters"
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return params
	}
	for key, values := range parsed.Query() {
		if key == "" || len(values) == 0 {
			continue
		}
		encodedKey := mapKey(String(key))
		params.Coll.GetMap()[encodedKey] = String(values[len(values)-1])
		params.Coll.GetMapKeys()[encodedKey] = String(key)
	}
	return params
}

func pageReferenceURL(page Value) Value {
	raw, ok := page.Fields["url"]
	if !ok {
		return String("")
	}
	if raw.Kind == ValueNull {
		return raw
	}
	if raw.Kind != ValueString {
		return String("")
	}
	params, ok := page.Fields["parameters"]
	parsed, err := url.Parse(raw.Text)
	if err != nil {
		return raw
	}
	if !ok || params.Kind != ValueMap {
		return String(parsed.String())
	}
	if params.Equal(pageReferenceParameters(raw.Text)) {
		parsed.RawQuery = canonicalPageReferenceQuery(parsed.RawQuery)
		return String(parsed.String())
	}
	query := url.Values{}
	for rawKey, value := range params.Coll.GetMap() {
		key := mapStoredKey(params, rawKey)
		if key.Kind != ValueString || key.Text == "" || value.Kind == ValueNull {
			continue
		}
		if value.Kind == ValueString {
			query.Set(key.Text, value.Text)
			continue
		}
		query.Set(key.Text, value.String())
	}
	parsed.RawQuery = canonicalPageReferenceQuery(query.Encode())
	return String(parsed.String())
}

func pageReferenceAnchor(page Value) Value {
	urlValue := pageReferenceURL(page)
	if urlValue.Kind == ValueNull {
		return urlValue
	}
	if urlValue.Kind != ValueString || !strings.Contains(urlValue.Text, "#") {
		return Null
	}
	parsed, err := url.Parse(urlValue.Text)
	if err != nil {
		return Null
	}
	return String(parsed.Fragment)
}

func setPageReferenceAnchor(page *Value, anchor Value) error {
	if anchor.Kind != ValueString && anchor.Kind != ValueNull {
		return fmt.Errorf("PageReference.setAnchor expects String")
	}
	urlValue := pageReferenceURL(*page)
	if urlValue.Kind == ValueNull {
		return nil
	}
	rawURL := ""
	if urlValue.Kind == ValueString {
		rawURL = urlValue.Text
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if anchor.Kind == ValueNull {
		parsed.Fragment = ""
	} else {
		parsed.Fragment = strings.TrimPrefix(anchor.Text, "#")
	}
	page.Fields["url"] = String(parsed.String())
	return nil
}

var htmlVoidElementPattern = regexp.MustCompile(`(?i)<(area|base|br|col|embed|hr|img|input|link|meta|param|source|track|wbr)([^<>]*?)>`)

func (vm *VM) newPageReference(rawURL string) Value {
	return newPageReference(vm.normalizePageReferenceURL(rawURL))
}

func (vm *VM) normalizePageReferenceURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if !hasPrefixFold(rawURL, "page.") {
		return rawURL
	}
	rest := rawURL[len("Page."):]
	pageName := rest
	suffix := ""
	for _, sep := range []string{"?", "#"} {
		if idx := strings.Index(pageName, sep); idx >= 0 {
			suffix = pageName[idx:]
			pageName = pageName[:idx]
			break
		}
	}
	if pageName == "" || vm.pageReferences == nil {
		return rawURL
	}
	registered, ok := vm.pageReferences[strings.ToLower(pageName)]
	if !ok {
		return rawURL
	}
	return "/apex/" + registered + suffix
}

func newAuthVerificationResult(redirect, success, message Value) Value {
	result := Object("Auth.VerificationResult")
	result.Fields["redirect"] = redirect
	result.Fields["success"] = success
	result.Fields["message"] = message
	return result
}

func newSelectOption(value, label Value, disabled, escapeItem Value) Value {
	option := Object("SelectOption")
	option.Fields["value"] = value
	option.Fields["label"] = label
	option.Fields["disabled"] = disabled
	option.Fields["escapeItem"] = escapeItem
	return option
}

func newHttpRequest() Value {
	request := Object("HttpRequest")
	request.platformHTTPDTO = true
	request.Fields["endpoint"] = Null
	request.Fields["method"] = Null
	request.Fields["headers"] = typedMap("Map<String,String>")
	request.Fields["body"] = Null
	request.Fields["compressed"] = Bool(false)
	request.Fields["timeout"] = Int(defaultHttpTimeoutMillis)
	return request
}

func newHttpResponse() Value {
	response := Object("HttpResponse")
	response.platformHTTPDTO = true
	response.Fields["statusCode"] = Int(0)
	response.Fields["status"] = Null
	response.Fields["headers"] = typedMap("Map<String,String>")
	response.Fields["body"] = Null
	return response
}

func newContinuation(args []Value, namedArgs map[string]Value) (Value, error) {
	if len(args) == 1 && len(namedArgs) == 0 && args[0].Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
	}
	if len(args) != 1 || len(namedArgs) != 0 || args[0].Kind != ValueInt {
		return Null, fmt.Errorf("Continuation constructor expects timeout Integer")
	}
	continuation := Object("Continuation")
	continuation.Fields["timeout"] = args[0]
	continuation.Fields["Timeout"] = args[0]
	continuation.Fields["ContinuationMethod"] = Null
	continuation.Fields["state"] = Null
	continuation.Fields["requests"] = typedMap("Map<String,HttpRequest>")
	return continuation, nil
}

func newFormulaBuilder() Value {
	builder := Object("formulaeval.FormulaBuilder")
	builder.Fields["formulaText"] = String("")
	builder.Fields["referencedFields"] = typedSet("Set<String>")
	return builder
}

func newFormulaInstance(builder Value) Value {
	instance := Object("formulaeval.FormulaInstance")
	if formulaText, ok := builder.Fields["formulaText"]; ok {
		instance.Fields["formulaText"] = formulaText
	}
	if referencedFields, ok := builder.Fields["referencedFields"]; ok {
		instance.Fields["referencedFields"] = referencedFields
	} else {
		instance.Fields["referencedFields"] = typedSet("Set<String>")
	}
	return instance
}

func newDatacloudFindDuplicatesResult() Value {
	result := Object("Datacloud.FindDuplicatesResult")
	result.Fields["duplicateResults"] = typedList("List<Datacloud.DuplicateResult>")
	result.Fields["errors"] = typedList("List<Database.Error>")
	result.Fields["success"] = Bool(true)
	return result
}

func newActionResult() Value {
	result := Object("Messaging.ActionResult")
	result.Fields["success"] = Bool(false)
	result.Fields["message"] = Null
	result.Fields["errorCode"] = Null
	return result
}

func newActionResultBuilder() Value {
	builder := Object("Messaging.ActionResult.Builder")
	builder.Fields["success"] = Bool(false)
	builder.Fields["message"] = Null
	builder.Fields["errorCode"] = Null
	return builder
}

func newActionableNotification() Value {
	notification := Object("Messaging.ActionableNotification")
	for _, field := range []string{"actionIdentifier", "notificationTypeId", "recipientId", "senderId", "targetId", "targetPageRef"} {
		notification.Fields[field] = Null
	}
	return notification
}

func newActionableNotificationBuilder() Value {
	builder := Object("Messaging.ActionableNotification.Builder")
	for _, field := range []string{"actionIdentifier", "notificationTypeId", "recipientId", "senderId", "targetId", "targetPageRef"} {
		builder.Fields[field] = Null
	}
	return builder
}

func newCustomNotification(args []Value) Value {
	notification := Object("Messaging.CustomNotification")
	for _, field := range []string{"notificationTypeId", "senderId", "title", "body", "targetId", "targetPageRef"} {
		notification.Fields[field] = Null
	}
	if len(args) == 6 {
		notification.Fields["notificationTypeId"] = args[0]
		notification.Fields["senderId"] = args[1]
		notification.Fields["title"] = args[2]
		notification.Fields["body"] = args[3]
		notification.Fields["targetId"] = args[4]
		notification.Fields["targetPageRef"] = args[5]
	}
	return notification
}

func newPushNotification(args []Value) Value {
	notification := Object("Messaging.PushNotification")
	notification.Fields["payload"] = typedMap("Map<String,Object>")
	notification.Fields["ttl"] = Null
	if len(args) == 1 {
		notification.Fields["payload"] = args[0]
	}
	return notification
}

func stringsFromList(value Value) []string {
	if value.Kind != ValueList {
		return nil
	}
	out := make([]string, 0, len(value.Coll.GetList()))
	for _, item := range value.Coll.GetList() {
		if item.Kind == ValueString {
			out = append(out, item.Text)
		}
	}
	return out
}

func stringValue(value Value) string {
	if value.Kind == ValueString {
		return value.Text
	}
	if text, ok := platformScalarObjectText(value); ok {
		return text
	}
	return ""
}

func boolValue(value Value) bool {
	return value.Kind == ValueBool && value.Bool
}

func (vm *VM) storageRecordStringField(record storage.Record, field string) string {
	if strings.EqualFold(field, "Id") {
		return string(record.ID)
	}
	if vm.Org != nil {
		if objectName, ok := vm.resolveObjectName(record.Object); ok {
			if object, ok := vm.Org.Objects[objectName]; ok {
				if resolved, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, field); ok {
					field = resolved
				}
			}
		}
	}
	return storageStringField(record, field)
}

func (vm *VM) recordByIDValue(value Value) (storage.Record, bool) {
	idText, ok := idValueText(value)
	if !ok || idText == "" || vm.Org == nil {
		return storage.Record{}, false
	}
	id := storage.ID(idText)
	if len(idText) >= 3 {
		if objectName, ok := vm.sObjectNameForIDPrefix(idText[:3]); ok {
			if object, ok := vm.Org.Objects[objectName]; ok {
				if record, ok := object.Records[id]; ok {
					return record, true
				}
			}
		}
	}
	for _, object := range vm.Org.Objects {
		if record, ok := object.Records[id]; ok {
			return record, true
		}
		for _, record := range object.Records {
			if record.ID == id {
				return record, true
			}
			if fieldID, ok := record.GetField("Id"); ok && storageIDFromValue(fieldID) == id {
				return record, true
			}
		}
	}
	return storage.Record{}, false
}

func storageStringField(record storage.Record, field string) string {
	value, ok := record.GetField(field)
	if !ok {
		return ""
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return value.String
	case storage.ValueDecimal:
		return value.Decimal
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueInteger:
		return strconv.FormatInt(value.Integer, 10)
	case storage.ValueBoolean:
		if value.Boolean {
			return "true"
		}
		return "false"
	default:
		return ""
	}
}

func newRestResponse() Value {
	response := Object("RestResponse")
	response.Fields["statusCode"] = Null
	response.Fields["headers"] = typedMap("Map<String,String>")
	response.Fields["responseBody"] = Null
	return response
}

func newRestContextResponse() Value {
	response := newRestResponse()
	response.Fields["statusCode"] = Int(200)
	return response
}

func typedMap(typeName string) Value {
	value := Map()
	value.Type = typeName
	return value
}

func typedList(typeName string, values ...Value) Value {
	value := List(values...)
	value.Type = typeName
	return value
}

func typedSet(typeName string) Value {
	value := Set()
	value.Type = typeName
	return value
}

const runtimeHTTPTypeName = "Http"

var canonicalRuntimeTypeNames = []string{
	runtimeHTTPTypeName, "HttpRequest", "HttpResponse", "StaticResourceCalloutMock", "MultiStaticResourceCalloutMock",
	"RestRequest", "RestResponse", "Continuation", "PageReference", "Cookie", "XmlStreamWriter", "VisualEditor.DataRow",
	"VisualEditor.DynamicPickListRows", "Dom.Document", "Dom.XmlNode", "Auth.UserData", "Auth.VerificationResult",
	"Auth.AuthConfiguration", "Auth.JWT", "Metadata.DeployContainer", "Metadata.CustomMetadata",
	"Metadata.CustomMetadataValue", "Metadata.CustomObject", "Metadata.CustomField", "Metadata.Metadata",
	"Metadata.DeployResult", "Metadata.DeployDetails", "Metadata.DeployMessage", "Metadata.DeployCallbackContext",
	"Metadata.AsyncResult", "SelectOption", "ApexPages.StandardController", "ApexPages.StandardSetController",
	"ApexPages.Message", "Messaging.SendEmailResult", "Messaging.EmailFileAttachment", "Messaging.SingleEmailMessage",
	"Messaging.MassEmailMessage", "Messaging.SendEmailOptions", "Messaging.CustomNotification",
	"Messaging.PushNotification", "Messaging.ActionResult", "Messaging.ActionableNotification",
	"Messaging.ActionResult.Builder", "Messaging.ActionableNotification.Builder", "Messaging.Builder",
	"Messaging.InboundEmail", "Messaging.InboundEnvelope", "Messaging.InboundEmailResult",
	"Messaging.RenderEmailTemplateBodyResult", "Messaging.RenderEmailTemplateError", "URL", "Version", "InstallContext", "UninstallContext",
}

// The catalog keeps the original spelling as its value, including when a
// caller uses a lower-case key. Earlier declarations win as in the scan.
var canonicalRuntimeTypeNameIndex = func() map[string]string {
	names := make(map[string]string, 2*len(canonicalRuntimeTypeNames))
	for i := len(canonicalRuntimeTypeNames) - 1; i >= 0; i-- {
		name := canonicalRuntimeTypeNames[i]
		names[name] = name
		names[strings.ToLower(name)] = name
	}
	return names
}()

func isCanonicalRuntimeTypeName(typeName string) bool {
	return isRuntimeHTTPTypeName(typeName) || lookupCanonicalRuntimeTypeName(strings.TrimSpace(typeName)) != ""
}

func canonicalRuntimeTypeName(typeName string) string {
	if isRuntimeHTTPTypeName(typeName) {
		return runtimeHTTPTypeName
	}
	typeName = strings.TrimSpace(typeName)
	if known := lookupCanonicalRuntimeTypeName(typeName); known != "" {
		return known
	}
	return typeName
}

// Keep the leading catalog entry on its original short comparison path.
func isRuntimeHTTPTypeName(typeName string) bool {
	return typeName == runtimeHTTPTypeName ||
		(len(typeName) == len(runtimeHTTPTypeName) && strings.EqualFold(typeName, runtimeHTTPTypeName))
}

func lookupCanonicalRuntimeTypeName(typeName string) string {
	if known := canonicalRuntimeTypeNameIndex[typeName]; known != "" {
		return known
	}
	if len(typeName) <= foldClassKeyBuf {
		var folded [foldClassKeyBuf]byte
		for i := 0; i < len(typeName); i++ {
			c := typeName[i]
			if c >= 0x80 {
				// EqualFold also matches Unicode variants such as ſ and K.
				return lookupCanonicalRuntimeTypeNameUnicode(typeName)
			}
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			folded[i] = c
		}
		return canonicalRuntimeTypeNameIndex[string(folded[:len(typeName)])]
	}
	for _, known := range canonicalRuntimeTypeNames {
		if strings.EqualFold(typeName, known) {
			return known
		}
	}
	return ""
}

// The catalog uses ASCII identifiers. A Unicode rune can match one of its
// letters only if the rune's simple-fold cycle contains an ASCII letter.
func lookupCanonicalRuntimeTypeNameUnicode(typeName string) string {
	var folded [foldClassKeyBuf]byte
	i := 0
	for _, r := range typeName {
		for original := r; r >= utf8.RuneSelf; {
			r = unicode.SimpleFold(r)
			if r == original {
				return ""
			}
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		folded[i] = byte(r)
		i++
	}
	return canonicalRuntimeTypeNameIndex[string(folded[:i])]
}

func (vm *VM) lookupRestContextField(name string) (Value, bool, error) {
	canonical, ok := canonicalRestContextPath(name)
	if !ok {
		return Null, false, nil
	}
	switch canonical {
	case "RestContext.request":
		if vm.restRequest.Kind == "" {
			return Null, true, nil
		}
		return vm.restRequest, true, nil
	case "RestContext.response":
		if vm.restResponse.Kind == "" {
			vm.restResponse = newRestContextResponse()
		}
		return vm.restResponse, true, nil
	default:
		for _, root := range []string{"RestContext.request", "RestContext.response"} {
			if strings.HasPrefix(canonical, root+".") {
				value, _, err := vm.lookupRestContextField(root)
				if err != nil {
					return Null, true, err
				}
				out, err := vm.lookupPath(value, strings.Split(strings.TrimPrefix(canonical, root+"."), "."))
				if err != nil {
					return Null, true, err
				}
				return out, true, nil
			}
		}
		return Null, false, nil
	}
}

func (vm *VM) assignRestContextField(name string, value Value) (bool, error) {
	canonical, ok := canonicalRestContextPath(name)
	if !ok {
		return false, nil
	}
	switch canonical {
	case "RestContext.request":
		if value.Kind != ValueNull && (value.Kind != ValueObject || value.Type != "RestRequest") {
			return true, fmt.Errorf("RestContext.request expects RestRequest")
		}
		vm.restRequest = value
		return true, nil
	case "RestContext.response":
		if value.Kind != ValueNull && (value.Kind != ValueObject || value.Type != "RestResponse") {
			return true, fmt.Errorf("RestContext.response expects RestResponse")
		}
		vm.restResponse = value
		return true, nil
	default:
		for _, root := range []string{"RestContext.request", "RestContext.response"} {
			if strings.HasPrefix(canonical, root+".") {
				current, _, err := vm.lookupRestContextField(root)
				if err != nil {
					return true, err
				}
				if current.Kind == ValueNull {
					return true, newNullDereferenceError("while assigning " + name)
				}
				if err := vm.assignPath(current, strings.Split(strings.TrimPrefix(canonical, root+"."), "."), value); err != nil {
					return true, err
				}
				if root == "RestContext.request" {
					vm.restRequest = current
				} else {
					vm.restResponse = current
				}
				return true, nil
			}
		}
		return false, nil
	}
}

func canonicalRestContextPath(name string) (string, bool) {
	// RestContext belongs to System; both names share its static state.
	if len(name) >= len("System.") && strings.EqualFold(name[:len("System.")], "System.") {
		name = name[len("System."):]
	}
	switch {
	case strings.EqualFold(name, "RestContext.request"):
		return "RestContext.request", true
	case strings.EqualFold(name, "RestContext.response"):
		return "RestContext.response", true
	default:
		for _, root := range []string{"RestContext.request", "RestContext.response"} {
			if len(name) > len(root) && strings.EqualFold(name[:len(root)], root) && name[len(root)] == '.' {
				return root + name[len(root):], true
			}
		}
		return "", false
	}
}

func (vm *VM) constructValue(typeName string, args []Value, namedArgs map[string]Value, result *Result) (Value, error) {
	return vm.constructValueWithLiteral(typeName, args, namedArgs, result, false)
}

func (vm *VM) constructValueLiteral(typeName string, args []Value, namedArgs map[string]Value, result *Result) (Value, error) {
	return vm.constructValueWithLiteral(typeName, args, namedArgs, result, true)
}

func (vm *VM) resolveUniqueNestedTypeName(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.Contains(typeName, ".") || vm.currentClass == "" {
		return "", false
	}
	commonSObjectType := isCommonSObjectTypeName(typeName)
	currentTops := vm.currentLexicalTopCandidates()
	if len(currentTops) == 0 {
		return "", false
	}
	currentTopKey := strings.ToLower(strings.Join(currentTops, "\x01"))
	typeKey := strings.ToLower(typeName)
	cacheKey := currentTopKey + "\x00" + typeKey
	if vm.uniqueNestedTypeCache != nil {
		if cached, ok := vm.uniqueNestedTypeCache[cacheKey]; ok {
			return cached.Name, cached.OK
		}
	} else {
		vm.uniqueNestedTypeCache = make(map[string]uniqueNestedTypeLookup)
	}
	suffix := "." + typeKey
	for _, entry := range vm.classNameSearchEntries() {
		if !strings.HasSuffix(entry.Lower, suffix) {
			continue
		}
		for _, currentTop := range currentTops {
			if nestedTypeBelongsToTop(entry.Name, currentTop) {
				vm.uniqueNestedTypeCache[cacheKey] = uniqueNestedTypeLookup{Name: entry.Name, OK: true}
				return entry.Name, true
			}
		}
	}
	if commonSObjectType {
		vm.uniqueNestedTypeCache[cacheKey] = uniqueNestedTypeLookup{}
		return "", false
	}
	// A gated stub class is never nested in the current top-level class (its
	// top is a gated namespace the source would have named), so only the
	// search across every class below can select one. Bind its candidates.
	vm.bindGatedPlatformClassesNamed(typeName)
	var unique string
	for _, entry := range vm.classNameSearchEntries() {
		if !strings.HasSuffix(entry.Lower, suffix) {
			continue
		}
		if _, ok := vm.lookupClass(typeName); ok {
			continue
		}
		candidate := entry.Name
		if class, ok := vm.lookupClass(entry.Name); ok {
			if methodHasModifier(class.Modifiers, TriggerTypeModifier) {
				continue
			}
			candidate = class.Name
		}
		if unique != "" && !strings.EqualFold(unique, candidate) {
			vm.uniqueNestedTypeCache[cacheKey] = uniqueNestedTypeLookup{}
			return "", false
		}
		unique = candidate
	}
	if unique != "" {
		vm.uniqueNestedTypeCache[cacheKey] = uniqueNestedTypeLookup{Name: unique, OK: true}
		return unique, true
	}
	vm.uniqueNestedTypeCache[cacheKey] = uniqueNestedTypeLookup{}
	return "", false
}

func (vm *VM) resolveTopLevelClassName(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.Contains(typeName, ".") {
		return "", false
	}
	currentNamespace := vm.currentExecutionNamespace()
	cached, cacheKey, ok := lookupTopLevelTypeCache(vm.topLevelTypeCache, currentNamespace, typeName)
	if ok {
		return cached.Name, cached.OK
	}
	if vm.topLevelTypeCache == nil {
		vm.topLevelTypeCache = make(map[string]uniqueNestedTypeLookup)
	}

	entry, ok := vm.topLevelClassLookupIndex()[canonicalClassLookupKey(typeName)]
	if !ok {
		vm.topLevelTypeCache[cacheKey] = uniqueNestedTypeLookup{}
		return "", false
	}
	if currentNamespace != "" {
		if candidate := entry.ByNamespace[canonicalClassLookupKey(currentNamespace)]; candidate != "" {
			vm.topLevelTypeCache[cacheKey] = uniqueNestedTypeLookup{Name: candidate, OK: true}
			return candidate, true
		}
	}
	if entry.Ambiguous || entry.Unique == "" {
		vm.topLevelTypeCache[cacheKey] = uniqueNestedTypeLookup{}
		return "", false
	}
	vm.topLevelTypeCache[cacheKey] = uniqueNestedTypeLookup{Name: entry.Unique, OK: true}
	return entry.Unique, true
}

// A hit can probe with a stack key. Only a miss needs a string to retain
// in the cache. Keep the original delimiter and Unicode lowercasing.
func lookupTopLevelTypeCache(cache map[string]uniqueNestedTypeLookup, namespace, name string) (uniqueNestedTypeLookup, string, bool) {
	length := len(namespace) + 1 + len(name)
	if length <= foldClassKeyBuf {
		var buf [foldClassKeyBuf]byte
		key := buf[:length]
		copy(key, namespace)
		key[len(namespace)] = '|'
		copy(key[len(namespace)+1:], name)
		for i, c := range key {
			if c >= 0x80 {
				key = appendLowerTypeKeyPart(buf[:0], namespace)
				key = append(key, '|')
				key = appendLowerTypeKeyPart(key, name)
				break
			}
			if c >= 'A' && c <= 'Z' {
				key[i] = c + 'a' - 'A'
			}
		}
		if cached, ok := cache[string(key)]; ok {
			return cached, "", true
		}
		return uniqueNestedTypeLookup{}, string(key), false
	}
	key := strings.ToLower(namespace) + "|" + strings.ToLower(name)
	cached, ok := cache[key]
	return cached, key, ok
}

func appendLowerTypeKeyPart(key []byte, part string) []byte {
	for _, r := range part {
		key = utf8.AppendRune(key, unicode.ToLower(r))
	}
	return key
}

func (vm *VM) classNameSearchEntries() []classNameSearchEntry {
	if vm.classNameSearchCache != nil {
		return vm.classNameSearchCache
	}
	entries := make([]classNameSearchEntry, 0, len(vm.Classes))
	for name, class := range vm.classEntriesRaw() {
		searchName := name
		if shell := class.lazy; shell != nil && name == shell.key {
			// The shell already owns the ASCII-folded spelling. ToLower
			// reuses it for ASCII names and still folds Unicode names.
			searchName = shell.canonicalKey
		}
		entries = append(entries, classNameSearchEntry{Name: name, Lower: strings.ToLower(searchName)})
	}
	slices.SortFunc(entries, func(a, b classNameSearchEntry) int {
		return strings.Compare(a.Name, b.Name)
	})
	vm.classNameSearchCache = entries
	return vm.classNameSearchCache
}

func (vm *VM) currentLexicalTopCandidates() []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			name = name[:dot]
		}
		key := strings.ToLower(name)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	add(vm.currentClass)
	if short := shortTypeName(vm.currentClass); short != "" && !strings.EqualFold(short, vm.currentClass) {
		add(short)
	}
	if class, ok := vm.lookupClass(vm.currentClass); ok {
		add(class.Name)
		if class.Namespace != "" {
			add(runtimeClassName(class))
		}
	}
	return out
}

func nestedTypeBelongsToTop(name, top string) bool {
	name = strings.TrimSpace(name)
	top = strings.TrimSpace(top)
	if name == "" || top == "" {
		return false
	}
	return hasPrefixFold(name, strings.ToLower(top)+".")
}

func (vm *VM) resolveOnlyNestedTypeName(typeName string) (string, bool) {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" || strings.Contains(typeName, ".") {
		return "", false
	}
	vm.bindGatedPlatformClassesNamed(typeName)
	var buf asciiLowerBuffer
	if cached, ok := vm.onlyNestedTypeCache[string(buf.lower(typeName))]; ok {
		return cached.Name, cached.OK
	}
	typeKey := strings.ToLower(typeName)
	if vm.onlyNestedTypeCache == nil {
		vm.onlyNestedTypeCache = make(map[string]uniqueNestedTypeLookup)
	}
	suffix := "." + typeKey
	unique := ""
	for _, entry := range vm.classNameSearchEntries() {
		if !strings.HasSuffix(entry.Lower, suffix) {
			continue
		}
		candidate := entry.Name
		if class, ok := vm.lookupClass(entry.Name); ok {
			if methodHasModifier(class.Modifiers, TriggerTypeModifier) {
				continue
			}
			candidate = class.Name
		}
		if unique != "" && !strings.EqualFold(unique, candidate) {
			vm.onlyNestedTypeCache[typeKey] = uniqueNestedTypeLookup{}
			return "", false
		}
		unique = candidate
	}
	if unique == "" {
		vm.onlyNestedTypeCache[typeKey] = uniqueNestedTypeLookup{}
		return "", false
	}
	vm.onlyNestedTypeCache[typeKey] = uniqueNestedTypeLookup{Name: unique, OK: true}
	return unique, true
}

func (vm *VM) queryLocatorIterable(typeName string, value Value) (Value, error) {
	records, ok := value.Fields["Records"]
	if !ok || records.Kind != ValueList {
		return Null, fmt.Errorf("Database.QueryLocator missing records")
	}
	iterable := List(append([]Value(nil), records.Coll.GetList()...)...)
	iterable.Type = typeName
	iterable.Fields = map[string]Value{"__queryLocator": value}
	elementType, ok := collectionElementType(typeName)
	if !ok {
		return iterable, nil
	}
	for i, item := range iterable.Coll.GetList() {
		coerced, err := vm.coerceAssignable(elementType, item)
		if err != nil {
			return Null, err
		}
		vm.setListElement(iterable, i, coerced)
	}
	return iterable, nil
}

func (vm *VM) resolveEnumClass(typeName string) (Class, bool) {
	// Enum resolution only reads registered classes. An empty runtime cannot
	// resolve an enum, so avoid class/catalog lookup and negative-cache setup.
	if len(vm.Classes) == 0 {
		return Class{}, false
	}
	cacheKey := typeInClass{vm.currentClass, typeName}
	if vm.enumLookup != nil {
		if cached, ok := vm.enumLookup[cacheKey]; ok {
			return cached.Class, cached.OK
		}
	} else {
		vm.enumLookup = make(map[typeInClass]enumClassLookup)
	}
	if enumType, ok := vm.resolveClassName(typeName); ok {
		if class, ok := vm.lookupClass(enumType); ok && len(class.EnumValues) > 0 {
			vm.enumLookup[cacheKey] = enumClassLookup{Class: class, OK: true}
			return class, true
		}
	}
	if !strings.Contains(typeName, ".") {
		// Gated stub enums of this simple name were entries before the gate.
		// A bind keeps the suffix memo as it would have been (see
		// bindGatedPlatformClass).
		vm.bindGatedPlatformClassesNamed(typeName)
		if vm.enumSuffixLookup == nil {
			vm.rebuildEnumSuffixLookup()
		}
		if cached, ok := vm.enumSuffixLookup[canonicalClassLookupKey(typeName)]; ok {
			vm.enumLookup[cacheKey] = cached
			return cached.Class, cached.OK
		}
	}
	vm.enumLookup[cacheKey] = enumClassLookup{}
	return Class{}, false
}

func (vm *VM) rebuildEnumSuffixLookup() {
	vm.enumSuffixLookup = make(map[string]enumClassLookup)
	vm.enumSuffixBuilt = true
	// Map order must not decide the answer: a project enum beats a platform
	// enum of the same bare name, and ties go to the smaller class name.
	for _, class := range vm.classEntriesNoLazy() {
		if len(class.EnumValues) == 0 {
			continue
		}
		name := class.Name
		if dot := strings.LastIndexByte(name, '.'); dot >= 0 && dot+1 < len(name) {
			key := canonicalClassLookupKey(name[dot+1:])
			if current, exists := vm.enumSuffixLookup[key]; !exists || enumSuffixPreferred(class, current.Class) {
				vm.enumSuffixLookup[key] = enumClassLookup{Class: class, OK: true}
			}
		}
	}
}

func enumSuffixPreferred(candidate, current Class) bool {
	if candidate.PlatformType != current.PlatformType {
		return !candidate.PlatformType
	}
	return candidate.Name < current.Name
}

func isLikelyEnumValueText(text string) bool {
	if text == "" {
		return false
	}
	if dot := strings.LastIndexByte(text, '.'); dot >= 0 {
		text = text[dot+1:]
	}
	for _, r := range text {
		if r >= 'A' && r <= 'Z' {
			continue
		}
		if r >= '0' && r <= '9' {
			continue
		}
		if r == '_' {
			continue
		}
		return false
	}
	return true
}

func (vm *VM) ensureAssignable(typeName string, value Value) error {
	_, err := vm.coerceAssignable(typeName, value)
	return err
}

func isDescribeSObjectResultType(typeName string) bool {
	return strings.EqualFold(typeName, "Schema.DescribeSObjectResult") || strings.EqualFold(typeName, "DescribeSObjectResult")
}

func isDescribeFieldResultType(typeName string) bool {
	return strings.EqualFold(typeName, "Schema.DescribeFieldResult") || strings.EqualFold(typeName, "DescribeFieldResult")
}

func isSObjectTypeToken(value Value) bool {
	return value.Kind == ValueObject && (strings.EqualFold(value.Type, "Schema.SObjectType") || strings.EqualFold(value.Type, "SObjectType"))
}

func (vm *VM) describeFromSObjectTypeToken(value Value) (Value, error) {
	objectValue, ok := value.Fields["object"]
	if !ok || objectValue.Kind != ValueString {
		return Null, fmt.Errorf("Schema.SObjectType token missing object")
	}
	objectName, definition, ok := vm.describeInventoryTokenDefinition(value, objectValue.Text)
	if !ok {
		return Null, fmt.Errorf("Schema.SObjectType.getDescribe unknown object %s", objectValue.Text)
	}
	return overlaySObjectDescribe(vm.describeSObjectValue(objectName, definition), "", ""), nil
}

func (vm *VM) describeFromSObjectFieldToken(value Value) (Value, error) {
	objectValue, objectOK := value.Fields["object"]
	fieldValue, fieldOK := value.Fields["field"]
	if !objectOK || objectValue.Kind != ValueString || !fieldOK || fieldValue.Kind != ValueString {
		return Null, fmt.Errorf("Schema.SObjectField token missing object or field")
	}
	return vm.describeFieldValue(objectValue.Text, fieldValue.Text)
}

func (vm *VM) coerceCastForOperand(typeName string, value Value, directQuery bool) (Value, error) {
	return vm.coerceCastOf(nil, typeName, value, directQuery)
}

// coerceCastOf casts the value of operand, which is nil when no expression
// stands behind the value. Only code saved before API 50 asks for it.
func (vm *VM) coerceCastOf(operand *ir.Expr, typeName string, value Value, directQuery bool) (Value, error) {
	// Owned native observations at API 62/67/68 reject a direct Datetime-to-Date cast.
	// Keep assignment coercion, nulls and the reverse temporal pair unchanged.
	if value.Kind == ValueObject && !value.classInstance && strings.EqualFold(value.Type, "Datetime") {
		targetType := vm.resolveTypeNameInCurrentExecutionContext(typeName)
		if scalar, ok := stripLeadingSystemNamespace(targetType); ok {
			targetType = scalar
		}
		if strings.EqualFold(targetType, "Date") {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(runtimeValueTypeName(value)), vm.typeExceptionDisplayName(typeName)))
		}
	}
	// E21 rows: an Object-held Map of class or SObject values fails the
	// cast with the same TypeException whether its graph is cyclic or not.
	if vm.recordMapToRecordTarget(typeName, value) {
		return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(runtimeValueTypeName(value)), vm.typeExceptionDisplayName(typeName)))
	}
	if !directQuery && vm.listSObjectCastRejectsRecord(typeName, value) {
		return Null, vm.listSObjectCastError(typeName, value)
	}
	if sObjectListViewCastRejectsUnrelatedConcrete(typeName, value) {
		return Null, vm.listSObjectCastError(typeName, value)
	}
	if value.Kind == ValueObject && value.classInstance && strings.EqualFold(canonicalRuntimePlatformType(typeName), "SObject") {
		return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to SObject", runtimeValueTypeName(value)))
	}
	// User-enum casts require an enum value, not its name.
	// Keep string coercion available to the separate JSON/assignment routes.
	if value.Kind == ValueString {
		if enum, ok := vm.resolveEnumClass(vm.resolveAssignableTargetType(typeName)); ok {
			return Null, newExceptionError("TypeException", fmt.Sprintf("Invalid conversion from runtime type String to %s", enum.Name))
		}
	}
	if err := vm.collectionCastError(typeName, value, operand); err != nil {
		return Null, err
	}
	if strings.EqualFold(value.Static, "Object") && strings.EqualFold(typeName, "Integer") && ((value.Kind == ValueInt && isLongIntValue(value)) || value.Kind == ValueDecimal) {
		return Null, newExceptionError("TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to Integer", scaleZeroNumberBoxedCastSourceName(value)))
	}
	if scaleZeroNumberBoxedLongCastRejected(typeName, value) {
		return Null, newExceptionError("TypeException", "Invalid conversion from runtime type "+scaleZeroNumberBoxedCastSourceName(value)+" to Long")
	}
	if value.Kind == ValueList || value.Kind == ValueSet {
		if base, _, known := vm.genericInterfaceCastParts(typeName); known && base == "iterable" {
			// An explicit Iterable cast changes the view without checking elements.
			value.Static = vm.resolveAssignableTargetType(typeName)
			return value, nil
		}
	}
	if vm.genericInterfaceImplementationCast(typeName, value) || vm.iteratorObjectImplementationCast(typeName, value) ||
		(value.Kind == ValueObject && vm.paymentGatewayResponseInterfaceMatch(runtimeObjectType(value), typeName)) {
		value.Static = typeName
		return value, nil
	}
	// A cast keeps today's Iterable list view of a QueryLocator; no native
	// cast row exists (query_locators V001 failed natively).
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Database.QueryLocator") && collectionBase(vm.resolveAssignableTargetType(typeName)) == "Iterable" {
		coerced, err := vm.queryLocatorIterable(vm.resolveAssignableTargetType(typeName), value)
		if err == nil {
			coerced.Static = typeName
		}
		return coerced, err
	}
	// A record and a same-named user class have different allocation provenance.
	// Reject this cast before assignment's equal-runtime-name shortcut accepts it.
	if value.Kind == ValueObject && !value.classInstance && vm.isSObjectLikeType(runtimeObjectType(value)) {
		if class, ok := vm.lookupClass(typeName); ok && !class.Dependency && sObjectTypeNamespaceEquivalent(runtimeObjectType(value), class.Name) {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(runtimeValueTypeName(value)), vm.typeExceptionDisplayName(typeName)))
		}
	}
	// Casting must leave even valid text intact for other views.
	// NATIVE collection_id_members/org.tsv:90-101
	if value.Kind == ValueList && vm.textListSeenAsIDs(typeName, value) {
		view := seenAs(typeName, value)
		view.Static = typeName
		return view, nil
	}
	coerced, err := vm.coerceAssignable(typeName, value)
	if err == nil {
		// Named and anonymous API 62/67 observations narrow an explicit
		// scalar Long cast to its signed low 32-bit word. Assignment and
		// Object-held numeric conversions keep their separate contracts.
		if value.Kind == ValueInt && isLongIntValue(value) && !strings.EqualFold(value.Static, "Object") &&
			strings.EqualFold(canonicalRuntimePlatformType(vm.resolveAssignableTargetType(typeName)), "Integer") {
			coerced.Int = int64(int32(value.Int))
		}
		coerced.Static = typeName
		return coerced, nil
	}
	// Cast diagnostics name the canonical target, including the lexical nested
	// target of a short spelling (NS342A/NS342C, NS352A-D).
	targetType := vm.typeExceptionDisplayName(typeName)
	if captured := vm.genericInterfaceCastErrorTarget(typeName, value); captured != "" {
		targetType = captured
	}
	// Native H1XC8-A@62.0/67.0: a failed (Iterator<Integer>) cast names the raw
	// interface, "Invalid conversion from runtime type X to System.Iterator".
	if collectionBase(typeName) == "Iterator" {
		if _, generic := collectionElementType(typeName); generic {
			targetType = "System.Iterator"
		}
	}
	// So does a failed cast to a batch.
	// NATIVE apextest/testdata/conformance/job-interfaces/org.tsv *Batch isTest 50.0, 62.0, 67.0, 68.0
	if base, generic := genericBaseName(typeName); generic && batchableInterfaceName(base) {
		targetType = "Database.Batchable"
	}
	if value.Kind == ValueDecimal && strings.EqualFold(typeName, "Integer") {
		converted, conversionErr := int32FromDecimalValue("Integer cast", value)
		if conversionErr != nil {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", runtimeValueTypeName(value), targetType))
		}
		return Int(int64(converted)), nil
	}
	if value.Kind == ValueDecimal && strings.EqualFold(typeName, "Long") {
		converted, conversionErr := int64FromDecimalValue("Long cast", value)
		if conversionErr != nil {
			return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", runtimeValueTypeName(value), targetType))
		}
		return longIntValue(converted), nil
	}
	var thrown *apexThrowError
	if errors.As(err, &thrown) {
		return Null, err
	}
	// A failed scalar cast to Id names the value. Text keeps its StringException.
	// NATIVE collection_edits/org.tsv:42-53,118-125
	if (isNumeric(value) || value.Kind == ValueBool) && strings.EqualFold(canonicalRuntimePlatformType(targetType), "Id") {
		return Null, newExceptionError("System.TypeException", "Invalid id: "+value.String())
	}
	sourceType := runtimeValueTypeName(value)
	// A failed cast reports the allocated list type even through a wider view.
	if value.Kind == ValueList && collectionBase(value.Runtime) == "List" {
		if allocated := typeExceptionCollectionName(value.Runtime); allocated != "" {
			sourceType = allocated
		}
	}
	return Null, newExceptionError("System.TypeException", fmt.Sprintf("Invalid conversion from runtime type %s to %s", vm.typeExceptionSourceName(sourceType), targetType))
}

// iteratorObjectImplementationCast reports whether a user class implementing
// an Iterator casts to a typed Iterator<X>. Native API 62.0 and 67.0 do not
// check the type argument: an Iterator<Object> class casts to X = Integer
// (PA01, H1XC1-A, H1XC1O-A), Double (PA03, H1XC2-A), SObject (PA04, H1XC3-A),
// Long (H1XC4-A, H1TXC4), String (H1XC5-A, H1TXC5) and Account (H1XC6-A,
// H1TXC6), and an Iterator<Integer> class casts to Iterator<String> and
// Iterator<Object> (H1TB1, H1TB2 and -A). A class that implements no Iterator
// fails with "... to System.Iterator" (H1XC8-A, H1TXC8).
func (vm *VM) iteratorObjectImplementationCast(typeName string, value Value) bool {
	if value.Kind != ValueObject || !value.classInstance || collectionBase(typeName) != "Iterator" {
		return false
	}
	if _, ok := collectionElementType(typeName); !ok {
		return false
	}
	class, ok := vm.lookupClass(value.Type)
	if !ok {
		return false
	}
	for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
		iface = canonicalRuntimePlatformType(iface)
		if collectionBase(iface) == "Iterator" || strings.EqualFold(iface, "Iterator") {
			return true
		}
	}
	return false
}

func untypedIntegralDecimalLiteral(value Value) bool {
	if value.Kind != ValueDecimal || value.Type != "" || value.Static != "" {
		return false
	}
	rat, ok := valueDecimalRat(value)
	return ok && rat.IsInt()
}

func typeExceptionTargetName(typeName string) string {
	if strings.EqualFold(typeName, "DateTime") {
		return "Datetime"
	}
	if typed := typeExceptionCollectionName(typeName); typed != "" {
		return typed
	}
	return typeName
}

func typeExceptionCollectionName(typeName string) string {
	base := collectionBase(typeName)
	if base == "" && !isMapType(typeName) {
		return ""
	}
	if isMapType(typeName) {
		keyType, valueType, ok := mapTypeArgs(typeName)
		if !ok {
			return ""
		}
		return "Map<" + typeExceptionAnyName(keyType) + "," + typeExceptionAnyName(valueType) + ">"
	}
	elementType, ok := collectionElementType(typeName)
	if !ok {
		return ""
	}
	return base + "<" + typeExceptionAnyName(elementType) + ">"
}

func typeExceptionAnyName(typeName string) string {
	if strings.EqualFold(typeName, "Object") || strings.EqualFold(typeName, "System.Object") {
		return "ANY"
	}
	return typeName
}

func stringEnumCoercionTarget(typeName string) bool {
	switch {
	case strings.EqualFold(typeName, "Schema.SObjectType"), strings.EqualFold(typeName, "SObjectType"),
		strings.EqualFold(typeName, "Schema.SObjectField"), strings.EqualFold(typeName, "SObjectField"):
		return false
	}
	if strings.HasSuffix(typeName, "Type") {
		return true
	}
	switch typeName {
	case "TriggerOperation", "RoundingMode", "System.RoundingMode", "LoggingLevel", "AccessType", "System.AccessType", "ApexPages.Severity",
		"Schema.DisplayType", "DisplayType", "Schema.SOAPType", "SOAPType",
		"Metadata.DeployStatus", "Metadata.MetadataType":
		return true
	default:
		return false
	}
}

func mapStoredKey(value Value, rawKey string) Value {
	if value.Coll.GetMapKeys() != nil {
		if key, ok := value.Coll.GetMapKeys()[rawKey]; ok {
			return key
		}
	}
	return valueFromMapKey(rawKey)
}

func (vm *VM) runtimeError(thrown Value) error {
	return runtimeError(thrown, vm.callStack)
}

func runtimeError(thrown Value, stack []callFrame) error {
	message := "unhandled exception"
	errorType := "Exception"
	var exceptionMessage *string
	standardException := false
	thrown = annotateException(thrown, stack)
	if thrown.Kind != ValueNull {
		message = thrown.String()
		if thrown.Kind == ValueObject && thrown.Type != "" {
			errorType = triggerDisplayName(thrown.Type)
			_, standardException = typesys.StandardExceptionParent(thrown.Type)
			if _, present := thrown.Fields["message"]; !present && standardException {
				message = "Script-thrown exception"
			}
			if context, ok := thrown.Fields["__diagnosticContext"]; ok && context.Kind == ValueString && strings.TrimSpace(context.Text) != "" {
				rawMessage := message
				exceptionMessage = &rawMessage
				message += " (context: " + context.Text + ")"
			}
		}
	}
	err := &RuntimeError{
		Type:                       errorType,
		Message:                    message,
		exceptionMessage:           exceptionMessage,
		fromClassInstance:          thrown.classInstance,
		testResultMessageOnly:      thrown.exceptionFlags&exceptionTestResultMessageOnly != 0,
		builtinUnexpectedException: strings.EqualFold(errorType, "UnexpectedException") && !thrown.classInstance,
		projectException:           thrown.projectClass || thrown.classInstance,
		exceptionRefs:              exceptionRefs(thrown),
	}
	if len(stack) != 0 {
		err.Stack = stackFrames(dropActiveEntryFrame(stack))
		if len(stack) == 2 && stack[1].statement && stack[0].anonymousDirectThrow &&
			thrown.Kind == ValueObject && thrown.classInstance && !standardException && stack[0].anonymousCallerLine > 0 &&
			int(thrown.exceptionAnonymousCallerLine) == stack[0].anonymousCallerLine {
			triggerBoundary := false
			for _, frame := range stack {
				if !frame.triggerType && hasSuffixFold(frame.File, ".trigger") {
					triggerBoundary = true
					break
				}
			}
			if !triggerBoundary {
				err.Stack = append(err.Stack, StackFrame{Symbol: "AnonymousBlock", Line: stack[0].anonymousCallerLine, Column: 1})
				err.anonymousCallerProjected = true
			}
		}
	}
	return err
}

func classNameFromMethod(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[:i]
	}
	return ""
}

func apexMethodMemberName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

func defaultValue(typeName string, explicit Value) Value {
	if explicit.Kind != "" {
		if explicit.Kind == ValueNull && explicit.Type == "" {
			explicit.Type = typeName
		}
		if (strings.EqualFold(typeName, "Decimal") || strings.EqualFold(typeName, "Double")) && explicit.Kind == ValueInt {
			return Decimal(float64(explicit.Int))
		}
		if collectionBase(typeName) != "" || isMapType(typeName) {
			if coerced, err := coerceCollectionValue(typeName, explicit); err == nil {
				return cloneValue(coerced)
			}
		}
		return cloneValue(explicit)
	}
	switch typeName {
	case "String":
		return Value{Kind: ValueNull, Type: typeName}
	default:
		return Value{Kind: ValueNull, Type: typeName}
	}
}

func defaultStaticFieldValue(className, fieldName, typeName string, explicit Value) Value {
	if (explicit.Kind == "" || (explicit.Kind == ValueNull && isSObjectFieldTokenType(explicit.Type))) &&
		isSObjectFieldTokenType(typeName) && strings.TrimSpace(fieldName) != "" &&
		(isCommonSObjectTypeName(className) || isCustomObjectLikeName(className)) {
		return sObjectFieldToken(className, fieldName)
	}
	if emptySObjectFieldTokenValue(explicit) && isSObjectFieldTokenType(typeName) && strings.TrimSpace(fieldName) != "" &&
		(isCommonSObjectTypeName(className) || isCustomObjectLikeName(className)) {
		return sObjectFieldToken(className, fieldName)
	}
	return defaultValue(typeName, explicit)
}

func emptySObjectFieldTokenValue(value Value) bool {
	if value.Kind != ValueObject || !isSObjectFieldTokenType(value.Type) {
		return false
	}
	if field, ok := value.Fields["field"]; ok && field.Kind == ValueString && strings.TrimSpace(field.Text) != "" {
		return false
	}
	if name, ok := value.Fields["Name"]; ok && name.Kind == ValueString && strings.TrimSpace(name.Text) != "" {
		return false
	}
	if name, ok := value.Fields["name"]; ok && name.Kind == ValueString && strings.TrimSpace(name.Text) != "" {
		return false
	}
	return true
}

func (vm *VM) stackFrames() []StackFrame {
	return stackFrames(dropActiveEntryFrame(vm.rawStackFrames()))
}

func (vm *VM) rawStackFrames() []callFrame {
	frames := append([]callFrame(nil), vm.callStack...)
	if vm.hasStatement && vm.currentStatement.Line > 0 {
		frames = append(frames, vm.currentStatement)
	}
	for i := range frames {
		frames[i].Symbol = vm.qualifyStackFrameSymbol(frames[i].Symbol)
	}
	return frames
}

func (vm *VM) qualifyStackFrameSymbol(symbol string) string {
	symbol = strings.TrimSpace(symbol)
	if symbol == "" || hasPrefixFold(symbol, "class.") || hasPrefixFold(symbol, "trigger.") {
		return symbol
	}
	dot := strings.LastIndex(symbol, ".")
	if dot <= 0 {
		return symbol
	}
	className := symbol[:dot]
	class, ok := vm.lookupClass(className)
	if !ok {
		return symbol
	}
	token := vm.classTypeToken(class)
	if token == "" || strings.EqualFold(token, className) {
		return symbol
	}
	return token + symbol[len(className):]
}

func stackFrames(frames []callFrame) []StackFrame {
	out := make([]StackFrame, 0, len(frames))
	for i := len(frames) - 1; i >= 0; i-- {
		frame := frames[i]
		out = append(out, StackFrame{
			Symbol: triggerDisplayName(frame.Symbol),
			File:   frame.File,
			Line:   frame.Line,
			Column: frame.Column,

			trimmedLines:  frame.trimmedLines,
			triggerMethod: frame.triggerMethod,
			triggerType:   frame.triggerType,
		})
	}
	return out
}

func (vm *VM) callMethod(method Method, args []Value, result *Result) (Value, error) {
	// A bare future is a local inline approximation: it shares the caller's
	// CPU window, unlike the separate native future transaction.
	if vm.testContext == nil && vm.currentAsyncKind != "Future" && methodHasModifier(method.Modifiers, "future") {
		vm.calloutPendingWork.pending = true
	}
	return vm.callMethodWithReceiver(method, Null, args, result)
}

func activeInstanceSetterKey(owner, field string, receiver Value) string {
	key := owner + "." + field
	if receiver.Kind == ValueObject && receiver.Ref != 0 {
		key += "#" + strconv.FormatUint(receiver.Ref, 10)
	}
	return key
}

func (vm *VM) synchronizeFabricatedSObjectRelationships(value Value) Value {
	childrenName, childrenByRelation, ok := objectFieldValue(value, "childrenByRelation")
	if !ok || childrenByRelation.Kind != ValueMap {
		return value
	}
	fabricatedName, fabricated, ok := objectFieldValue(value, "fabricatedSObject")
	if !ok || fabricated.Kind != ValueObject {
		return value
	}
	nodesName, nodes, ok := objectFieldValue(fabricated, "nodes")
	if !ok || nodes.Kind != ValueList {
		return value
	}

	var childNodeType string
	for _, node := range nodes.Coll.GetList() {
		if node.Kind == ValueObject && objectHasFields(node, "fieldName", "children") {
			childNodeType = node.Type
			break
		}
	}
	if childNodeType == "" {
		if _, ok := vm.lookupClass("sfab_ChildRelationshipNode"); !ok {
			return value
		}
		childNodeType = "sfab_ChildRelationshipNode"
	}

	relationships := make(map[string]Value, len(childrenByRelation.Coll.GetMap()))
	relationshipOrder := make([]string, 0, len(childrenByRelation.Coll.GetMap()))
	for rawKey, childList := range childrenByRelation.Coll.GetMap() {
		relation := mapStoredKey(childrenByRelation, rawKey).String()
		if relation == "" || childList.Kind != ValueList {
			continue
		}
		fabricatedChildren := List()
		for i, child := range childList.Coll.GetList() {
			child = vm.synchronizeFabricatedSObjectRelationships(child)
			vm.setListElement(childList, i, child)
			if _, childFabricated, ok := objectFieldValue(child, "fabricatedSObject"); ok && childFabricated.Kind == ValueObject {
				fabricatedChildren.SetList(append(fabricatedChildren.Coll.GetList(), childFabricated))
			}
		}
		childrenByRelation.Coll.GetMap()[rawKey] = childList
		relationships[relation] = fabricatedChildren
		relationshipOrder = append(relationshipOrder, relation)
	}
	if len(relationships) == 0 {
		return value
	}

	filtered := make([]Value, 0, len(nodes.Coll.GetList())+len(relationships))
	for _, node := range nodes.Coll.GetList() {
		if node.Kind == ValueObject {
			if _, fieldName, ok := objectFieldValue(node, "fieldName"); ok && fieldName.Kind == ValueString {
				if _, replace := relationships[fieldName.Text]; replace && objectHasFields(node, "children") {
					continue
				}
			}
		}
		filtered = append(filtered, node)
	}
	for _, relation := range relationshipOrder {
		node := Object(childNodeType)
		node.Fields["fieldName"] = String(relation)
		node.Fields["children"] = relationships[relation]
		filtered = append(filtered, node)
	}
	nodes.SetList(filtered)
	fabricated.Fields[nodesName] = nodes
	value.Fields[fabricatedName] = fabricated
	value.Fields[childrenName] = childrenByRelation
	return value
}

func objectHasFields(value Value, names ...string) bool {
	if value.Kind != ValueObject {
		return false
	}
	for _, name := range names {
		if _, _, ok := objectFieldValue(value, name); !ok {
			return false
		}
	}
	return true
}

func (vm *VM) inferEmptySObjectListRuntimeType(returnType string, value Value, args []Value) string {
	if value.Kind != ValueList || len(value.Coll.GetList()) != 0 || value.Runtime != "" {
		return ""
	}
	elementType, ok := collectionElementType(returnType)
	if !ok || !strings.EqualFold(elementType, "SObject") {
		return ""
	}
	if queryText := inlineSOQLQueryText(value); queryText != "" {
		if objectName := vm.soqlResultObjectNameWithExpander(queryText, vm.expandSOQLBinds); objectName != "" {
			return "List<" + objectName + ">"
		}
	}
	return ""
}

func (vm *VM) sObjectNameFromIDSetValue(value Value) string {
	if value.Kind != ValueSet {
		return ""
	}
	elementType, ok := collectionElementType(value.Type)
	if ok && !strings.EqualFold(elementType, "Id") {
		return ""
	}
	objectName := ""
	for _, item := range value.Coll.GetSet() {
		idText, ok := idValueText(item)
		if !ok || idText == "" {
			return ""
		}
		name, ok := vm.sObjectNameForID(idText)
		if !ok {
			return ""
		}
		if objectName == "" {
			objectName = name
			continue
		}
		if !strings.EqualFold(objectName, name) {
			return ""
		}
	}
	return objectName
}

func methodHasModifier(modifiers []string, expected string) bool {
	for _, modifier := range modifiers {
		if strings.EqualFold(baseModifierName(modifier), expected) {
			return true
		}
	}
	return false
}

func baseModifierName(modifier string) string {
	modifier = strings.TrimSpace(strings.TrimPrefix(modifier, "@"))
	if idx := strings.IndexByte(modifier, '('); idx >= 0 {
		modifier = strings.TrimSpace(modifier[:idx])
	}
	return modifier
}

func describeFieldPermissionFlagName(method string) string {
	switch method {
	case "isCreateable":
		return "createable"
	case "isUpdateable":
		return "updateable"
	default:
		return "accessible"
	}
}

func describeFieldBooleanFlagName(method string) string {
	name := strings.TrimPrefix(method, "is")
	if name == "" {
		return method
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func standardControllerPage(record Value) Value {
	if _, id, ok := objectFieldValue(record, "Id"); ok {
		if idText, ok := idValueText(id); ok && idText != "" {
			// DML-created records retain the storage ID in a plain field while
			// Apex displays those IDs in their canonical 18-character form. Keep
			// caller-provided short IDs unchanged.
			if dmlAccessibleSObject(record) {
				idText = displayIDText(idText)
			}
			return newPageReference("/" + idText)
		}
	}
	return newPageReference("")
}

func standardSetCurrentPage(controller, records Value) Value {
	if records.Kind != ValueList {
		return List()
	}
	pageSize := int(controller.Fields["pageSize"].Int)
	pageNumber := int(controller.Fields["pageNumber"].Int)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageNumber <= 0 {
		pageNumber = 1
	}
	start := (pageNumber - 1) * pageSize
	if start >= len(records.Coll.GetList()) {
		return List()
	}
	end := start + pageSize
	if end > len(records.Coll.GetList()) {
		end = len(records.Coll.GetList())
	}
	return List(records.Coll.GetList()[start:end]...)
}

func standardSetPageCount(controller, records Value) int {
	if records.Kind != ValueList || len(records.Coll.GetList()) == 0 {
		return 1
	}
	pageSize := int(controller.Fields["pageSize"].Int)
	if pageSize <= 0 {
		pageSize = 20
	}
	pages := (len(records.Coll.GetList()) + pageSize - 1) / pageSize
	if pages < 1 {
		return 1
	}
	return pages
}

func (vm *VM) standardSetDML(receiver Value, op string, result *Result) (Value, Value, bool, bool, error) {
	records := receiver.Fields["records"]
	if records.Kind != ValueList {
		return Null, receiver, false, true, fmt.Errorf("ApexPages.StandardSetController.%s requires records", op)
	}
	if _, err := vm.applyDML(op, records, true, "", dml.Options{}, result); err != nil {
		return Null, receiver, false, true, err
	}
	return newPageReference("/home/home.jsp"), receiver, false, true, nil
}

func (vm *VM) callCustomNotificationMember(receiver Value, method string, args []Value, result *Result) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "setBody", "setNotificationTypeId", "setSenderId", "setTargetId", "setTargetPageRef", "setTitle":
		if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull && !(args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Id"))) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.CustomNotification.%s expects String", method)
		}
		value := args[0]
		if idText, ok := typedIDValueText(value); ok {
			value = String(idText)
		}
		receiver.Fields[customNotificationFieldName(method)] = value
		return Null, receiver, true, true, nil
	case "send":
		// Named tests suppress notification delivery and payload validation.
		if vm.testContext != nil && len(args) == 1 {
			return Null, receiver, false, true, nil
		}
		if err := vm.validateCustomNotificationSend(receiver, args); err != nil {
			return Null, receiver, false, true, err
		}
		return Null, receiver, false, true, newExceptionError("UnsupportedOperationException", "Messaging.CustomNotification.send requires hosted notification delivery")
	default:
		return Null, receiver, false, false, nil
	}
}

func customNotificationFieldName(method string) string {
	switch method {
	case "setNotificationTypeId":
		return "notificationTypeId"
	case "setSenderId":
		return "senderId"
	case "setTargetId":
		return "targetId"
	case "setTargetPageRef":
		return "targetPageRef"
	default:
		return emailMessageFieldName(method)
	}
}

func (vm *VM) callPushNotificationMember(receiver Value, method string, args []Value, result *Result) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "setPayload":
		if len(args) != 1 || args[0].Kind != ValueMap {
			return Null, receiver, false, true, fmt.Errorf("Messaging.PushNotification.setPayload expects Map<String,Object>")
		}
		receiver.Fields["payload"] = args[0]
		return Null, receiver, true, true, nil
	case "setTtl":
		if len(args) != 1 || args[0].Kind != ValueInt {
			return Null, receiver, false, true, fmt.Errorf("Messaging.PushNotification.setTtl expects Integer")
		}
		receiver.Fields["ttl"] = args[0]
		return Null, receiver, true, true, nil
	case "send":
		if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueSet {
			return Null, receiver, false, true, fmt.Errorf("Messaging.PushNotification.send expects application String and Set<String>")
		}
		appendTrace(result, "apex.notification.push.send", "apex.notification", map[string]any{"application": args[0].Text, "recipients": len(args[1].Coll.GetSet())})
		return Null, receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func messagingPushPayloadApple(args []Value) (Value, error) {
	if len(args) != 4 && len(args) != 8 {
		return Null, fmt.Errorf("Messaging.PushNotificationPayload.apple expects 4 or 8 arguments")
	}
	payload := typedMap("Map<String,Object>")
	aps := typedMap("Map<String,Object>")
	switch len(args) {
	case 4:
		if args[0].Kind != ValueString || args[1].Kind != ValueString || args[2].Kind != ValueInt || args[3].Kind != ValueMap {
			return Null, fmt.Errorf("Messaging.PushNotificationPayload.apple expects alert, sound, badgeCount, userData")
		}
		aps.Coll.GetMap()[mapKey(String("alert"))] = args[0]
		aps.Coll.GetMapKeys()[mapKey(String("alert"))] = String("alert")
		aps.Coll.GetMap()[mapKey(String("sound"))] = args[1]
		aps.Coll.GetMapKeys()[mapKey(String("sound"))] = String("sound")
		aps.Coll.GetMap()[mapKey(String("badge"))] = args[2]
		aps.Coll.GetMapKeys()[mapKey(String("badge"))] = String("badge")
	case 8:
		if args[0].Kind != ValueString || args[1].Kind != ValueString || args[2].Kind != ValueString || args[3].Kind != ValueList ||
			args[4].Kind != ValueString || args[5].Kind != ValueString || args[6].Kind != ValueInt || args[7].Kind != ValueMap {
			return Null, fmt.Errorf("Messaging.PushNotificationPayload.apple expects alertBody, actionLocKey, locKey, locArgs, launchImage, sound, badgeCount, userData")
		}
		alert := typedMap("Map<String,Object>")
		for key, value := range map[string]Value{
			"body":           args[0],
			"action-loc-key": args[1],
			"loc-key":        args[2],
			"loc-args":       args[3],
			"launch-image":   args[4],
		} {
			alert.Coll.GetMap()[mapKey(String(key))] = value
			alert.Coll.GetMapKeys()[mapKey(String(key))] = String(key)
		}
		aps.Coll.GetMap()[mapKey(String("alert"))] = alert
		aps.Coll.GetMapKeys()[mapKey(String("alert"))] = String("alert")
		aps.Coll.GetMap()[mapKey(String("sound"))] = args[5]
		aps.Coll.GetMapKeys()[mapKey(String("sound"))] = String("sound")
		aps.Coll.GetMap()[mapKey(String("badge"))] = args[6]
		aps.Coll.GetMapKeys()[mapKey(String("badge"))] = String("badge")
	}
	payload.Coll.GetMap()[mapKey(String("aps"))] = aps
	payload.Coll.GetMapKeys()[mapKey(String("aps"))] = String("aps")
	userData := args[len(args)-1]
	for key, value := range userData.Coll.GetMap() {
		if decoded, ok := userData.Coll.GetMapKeys()[key]; ok {
			payload.Coll.GetMapKeys()[key] = decoded
		}
		payload.Coll.GetMap()[key] = value
	}
	return payload, nil
}

func emailMessageFieldName(method string) string {
	if strings.HasPrefix(method, "get") && len(method) > len("get") {
		field := strings.TrimPrefix(method, "get")
		return strings.ToLower(field[:1]) + field[1:]
	}
	if strings.HasPrefix(method, "is") && len(method) > len("is") {
		field := strings.TrimPrefix(method, "is")
		return strings.ToLower(field[:1]) + field[1:]
	}
	if !strings.HasPrefix(method, "set") || len(method) <= len("set") {
		return method
	}
	field := strings.TrimPrefix(method, "set")
	return strings.ToLower(field[:1]) + field[1:]
}

func restMapPut(receiver *Value, field, key string, value Value, caseInsensitive bool) {
	current := receiver.Fields[field]
	if current.Kind != ValueMap {
		current = typedMap("Map<String,String>")
	}
	if caseInsensitive {
		for rawKey := range current.Coll.GetMap() {
			decoded := valueFromMapKey(rawKey)
			if decoded.Kind == ValueString && strings.EqualFold(decoded.Text, key) {
				delete(current.Coll.GetMap(), rawKey)
				break
			}
		}
	}
	current.Coll.GetMap()[mapKey(String(key))] = value
	receiver.Fields[field] = current
}

func restMapGet(receiver Value, field, key string) Value {
	current := receiver.Fields[field]
	if current.Kind != ValueMap {
		return Null
	}
	if value, ok := current.Coll.GetMap()[mapKey(String(key))]; ok {
		return value
	}
	for rawKey, value := range current.Coll.GetMap() {
		decoded := valueFromMapKey(rawKey)
		if decoded.Kind == ValueString && strings.EqualFold(decoded.Text, key) {
			return value
		}
	}
	return Null
}

func restMapKeys(receiver Value, field string) Value {
	current := receiver.Fields[field]
	if current.Kind != ValueMap {
		return typedList("List<String>")
	}
	keys := make([]string, 0, len(current.Coll.GetMap()))
	for rawKey := range current.Coll.GetMap() {
		decoded := valueFromMapKey(rawKey)
		if decoded.Kind == ValueString {
			keys = append(keys, decoded.Text)
		}
	}
	sort.Strings(keys)
	out := make([]Value, 0, len(keys))
	for _, key := range keys {
		out = append(out, String(key))
	}
	return typedList("List<String>", out...)
}
func vmFormulaDefaultShouldEvaluate(field storage.Field, rawDefault string) bool {
	if rawDefault == "" {
		return false
	}
	switch field.Type {
	case storage.FieldDate, storage.FieldDateTime:
		return strings.ContainsAny(rawDefault, "()")
	default:
		return false
	}
}
