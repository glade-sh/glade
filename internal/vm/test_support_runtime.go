package vm

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// Setup data work is charged to each test method's
// outer budget. Preserve only the counters captured by these native controls.
func (vm *VM) RestoreTestSetupLimits(used Limits) {
	vm.limits.Queries = used.Queries
	vm.limits.AggregateQueries = used.AggregateQueries
	vm.limits.QueryRows = used.QueryRows
	vm.limits.DMLStatements = used.DMLStatements
	vm.limits.DMLRows = used.DMLRows
	// Native rows (test_runner_coverage_carry Setup*Test, API 62.0 and 67.0): a
	// test method after a setup that queued async work reads the setup's
	// Queueable, future and async counts.
	vm.limits.QueueableJobs = used.QueueableJobs
	vm.limits.FutureCalls = used.FutureCalls
	vm.limits.AsyncJobs = used.AsyncJobs
}

func (vm *VM) testSetMock(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("Test.setMock expects mock type and mock instance")
	}
	if err := vm.requireTestContext("Test.setMock"); err != nil {
		return Null, newExceptionError("TypeException", "Test.setMock() can only be called from test methods")
	}
	if args[0].Kind == ValueNull {
		// A null type token is rejected before validating the mock.
		return Null, newExceptionError("System.NullPointerException", "Null type token")
	}
	mockType, ok := testMockTypeName(args[0])
	if !ok {
		return Null, fmt.Errorf("Test.setMock expects mock type")
	}
	if strings.EqualFold(mockType, "WebServiceMock") || strings.EqualFold(mockType, "System.WebServiceMock") {
		vm.testContext.WebServiceMock = args[1]
		return Null, nil
	}
	if !strings.EqualFold(mockType, "HttpCalloutMock") && !strings.EqualFold(mockType, "System.HttpCalloutMock") {
		if strings.EqualFold(mockType, "String") {
			return Null, newExceptionError("System.TypeException", "Supplied type is not an interface")
		}
		return Null, unsupportedCallError("Test.setMock " + mockType + " mock surface")
	}
	if args[1].Kind == ValueObject {
		// Native callout-mocks cm08 (62.0 and 67.0): a source class that
		// does not implement HttpCalloutMock is refused at registration. The
		// WebServiceMock path has no captured mismatch row and keeps base.
		if class, sourceClass := vm.lookupClass(args[1].Type); sourceClass && !class.PlatformType {
			interfaces := vm.resolvedInterfaceNamesInHierarchy(class)
			implements := false
			for _, iface := range interfaces {
				if strings.EqualFold(iface, "HttpCalloutMock") || strings.EqualFold(iface, "System.HttpCalloutMock") {
					implements = true
				}
			}
			if !implements && (vm.typeMatches(args[1].Type, "HttpCalloutMock", nil) || vm.typeMatches(args[1].Type, "System.HttpCalloutMock", nil)) {
				implements = true
			}
			if !implements {
				return Null, newExceptionError("System.TypeException", "Mock object doesn't implement the supplied interface")
			}
		}
	}
	if vm.heapMaySample && vm.samplesSavedObjects() && args[1].Kind == ValueObject {
		vm.sampleLoad("Type")
		// async_callback_heap/org.tsv:984. A top-level test mock
		// also loads the interface on registration. A nested mock
		// already paid for it when constructed.
		switch vm.currentMethod.APIVersion {
		case "50.0", "62.0", "66.0":
			if c, ok := vm.lookupClass(args[1].Type); ok && c.IsTest && !c.PlatformType && !c.Dependency && !c.Nested && len(c.Fields) == 0 {
				vm.sampleLoad("HttpCalloutMock")
			}
		}
		vm.sampleLoad("Test.setMock")
	}
	vm.testContext.HTTPMock = args[1]
	vm.testContext.httpMockSourceUnit = vm.currentMethod.SourceUnit
	vm.testContext.httpMockDependency = vm.currentMethod.Dependency
	return Null, nil
}

func (vm *VM) resolveRegisteredHTTPMockMethod(request Value) (Method, bool, bool) {
	// A callback can enter through shared transport code. Bind its overloads to
	// the source context that registered the mock, rather than that transport.
	previous := vm.currentMethod
	if vm.testContext.httpMockSourceUnit != "" {
		vm.currentMethod.SourceUnit = vm.testContext.httpMockSourceUnit
		vm.currentMethod.Dependency = vm.testContext.httpMockDependency
		vm.typeContextNow = nil
	}
	defer func() { vm.currentMethod, vm.typeContextNow = previous, nil }()
	return vm.resolveInstanceMethodForArgs(vm.testContext.HTTPMock.Type, "respond", []Value{request})
}

func (vm *VM) testSetContinuationResponse(args []Value) (Value, error) {
	if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueObject || !strings.EqualFold(args[1].Type, "HttpResponse") {
		return Null, fmt.Errorf("Test.setContinuationResponse expects label String and HttpResponse")
	}
	if err := vm.requireTestContext("Test.setContinuationResponse"); err != nil {
		return Null, err
	}
	if vm.testContext.ContinuationResponses == nil {
		vm.testContext.ContinuationResponses = make(map[string]Value)
	}
	vm.testContext.ContinuationResponses[args[0].Text] = args[1]
	return Null, nil
}
func (vm *VM) continuationGetResponse(args []Value) (Value, error) {
	if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) {
		return Null, fmt.Errorf("Continuation.getResponse expects label String")
	}
	if args[0].Kind == ValueNull || vm.testContext == nil || vm.testContext.ContinuationResponses == nil {
		return typedNull("HttpResponse"), nil
	}
	if response, ok := vm.testContext.ContinuationResponses[args[0].Text]; ok {
		return response, nil
	}
	return typedNull("HttpResponse"), nil
}
func (vm *VM) testInvokeContinuationMethod(args []Value, result *Result) (Value, error) {
	if len(args) != 2 || args[0].Kind != ValueObject || args[1].Kind != ValueObject || !strings.EqualFold(args[1].Type, "Continuation") {
		return Null, fmt.Errorf("Test.invokeContinuationMethod expects controller Object and Continuation")
	}
	if err := vm.requireTestContext("Test.invokeContinuationMethod"); err != nil {
		return Null, err
	}
	methodValue, ok := args[1].Fields["ContinuationMethod"]
	if !ok || methodValue.Kind == ValueNull {
		methodValue, ok = args[1].Fields["continuationMethod"]
	}
	if !ok || methodValue.Kind != ValueString || methodValue.Text == "" {
		return Null, fmt.Errorf("Continuation.ContinuationMethod must be set before Test.invokeContinuationMethod")
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(args[0].Type, methodValue.Text, nil)
	if ambiguous {
		return Null, vm.ambiguousOverloadError(args[0].Type+"."+methodValue.Text, nil)
	}
	if !ok {
		return Null, unsupportedCallError(args[0].Type + "." + methodValue.Text)
	}
	return vm.callMethodWithReceiver(target, args[0], nil, result)
}
func (vm *VM) testNotificationActionHandler(args []Value, result *Result) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("Test.testNotificationActionHandler expects handler and actionable notification")
	}
	if err := vm.requireTestContext("Test.testNotificationActionHandler"); err != nil {
		return Null, err
	}
	if args[0].Kind != ValueObject || !vm.typeMatches(args[0].Type, "Messaging.NotificationActionHandler", nil) {
		return Null, fmt.Errorf("Test.testNotificationActionHandler expects Messaging.NotificationActionHandler")
	}
	if args[1].Kind != ValueObject || !strings.EqualFold(args[1].Type, "Messaging.ActionableNotification") {
		return Null, fmt.Errorf("Test.testNotificationActionHandler expects Messaging.ActionableNotification")
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(args[0].Type, "executeAction", []Value{args[1]})
	if ambiguous {
		return Null, vm.ambiguousOverloadError(args[0].Type+".executeAction", []Value{args[1]})
	}
	if !ok {
		return Null, fmt.Errorf("Messaging.NotificationActionHandler %s must implement executeAction", args[0].Type)
	}
	value, err := vm.callMethodWithReceiver(target, args[0], []Value{args[1]}, result)
	if err != nil {
		return Null, err
	}
	if value.Kind == ValueNull || (value.Kind == ValueObject && strings.EqualFold(value.Type, "Messaging.ActionResult")) {
		return value, nil
	}
	return Null, fmt.Errorf("Messaging.NotificationActionHandler %s executeAction must return Messaging.ActionResult", args[0].Type)
}
func (vm *VM) testSandboxPostCopyScript(args []Value, result *Result) (Value, error) {
	if len(args) != 4 && len(args) != 5 {
		return Null, fmt.Errorf("Test.testSandboxPostCopyScript expects script, organizationId, sandboxId, sandboxName[, isRunAsAutoProcUser]")
	}
	if err := vm.requireTestContext("Test.testSandboxPostCopyScript"); err != nil {
		return Null, err
	}
	if args[0].Kind != ValueObject || !vm.typeMatches(args[0].Type, "SandboxPostCopy", nil) {
		return Null, fmt.Errorf("Test.testSandboxPostCopyScript expects SandboxPostCopy")
	}
	if !isApexIDLikeValue(args[1]) || !isApexIDLikeValue(args[2]) || args[3].Kind != ValueString {
		return Null, fmt.Errorf("Test.testSandboxPostCopyScript expects organization Id, sandbox Id, and sandbox name")
	}
	runAsAutoProcUser := Bool(false)
	if len(args) == 5 {
		if args[4].Kind != ValueBool {
			return Null, fmt.Errorf("Test.testSandboxPostCopyScript isRunAsAutoProcUser expects Boolean")
		}
		runAsAutoProcUser = args[4]
	}
	context := Object("SandboxContext")
	context.Fields["organizationId"] = platformScalar("Id", scalarText(args[1]))
	context.Fields["sandboxId"] = platformScalar("Id", scalarText(args[2]))
	context.Fields["sandboxName"] = args[3]
	context.Fields["isRunAsAutoProcUser"] = runAsAutoProcUser
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(args[0].Type, "runApexClass", []Value{context})
	if ambiguous {
		return Null, vm.ambiguousOverloadError(args[0].Type+".runApexClass", []Value{context})
	}
	if !ok {
		return Null, fmt.Errorf("SandboxPostCopy %s must implement runApexClass", args[0].Type)
	}
	_, err := vm.callMethodWithReceiver(target, args[0], []Value{context}, result)
	return Null, err
}
func (vm *VM) canvasTestMockRenderContext(args []Value) (Value, error) {
	if len(args) != 2 || args[0].Kind != ValueMap || args[1].Kind != ValueMap {
		return Null, fmt.Errorf("Canvas.Test.mockRenderContext expects app and environment Map<String,String> values")
	}
	if err := vm.requireTestContext("Canvas.Test.mockRenderContext"); err != nil {
		return Null, err
	}
	app := Object("Canvas.ApplicationContext")
	bindCanvasContextMap(&app, args[0])
	env := Object("Canvas.EnvironmentContext")
	bindCanvasContextMap(&env, args[1])
	env.Fields["entityFields"] = typedList("List<String>")
	ctx := Object("Canvas.RenderContext")
	ctx.Fields["applicationContext"] = app
	ctx.Fields["environmentContext"] = env
	return ctx, nil
}
func (vm *VM) canvasTestCanvasLifecycle(args []Value, result *Result) (Value, error) {
	if len(args) != 2 || args[0].Kind != ValueObject || args[1].Kind != ValueObject || !strings.EqualFold(args[1].Type, "Canvas.RenderContext") {
		return Null, fmt.Errorf("Canvas.Test.testCanvasLifecycle expects CanvasLifecycleHandler and RenderContext")
	}
	if err := vm.requireTestContext("Canvas.Test.testCanvasLifecycle"); err != nil {
		return Null, err
	}
	target, ok, ambiguous := vm.resolveInstanceMethodForArgs(args[0].Type, "onRender", []Value{args[1]})
	if ambiguous {
		return Null, vm.ambiguousOverloadError(args[0].Type+".onRender", []Value{args[1]})
	}
	if !ok {
		return Null, nil
	}
	_, err := vm.callMethodWithReceiver(target, args[0], []Value{args[1]}, result)
	return Null, err
}
func bindCanvasContextMap(target *Value, source Value) {
	if target == nil || source.Kind != ValueMap {
		return
	}
	for encoded, value := range source.Coll.GetMap() {
		keyValue := mapStoredKey(source, encoded)
		if keyValue.Kind != ValueString {
			continue
		}
		target.Fields[canvasContextFieldName(keyValue.Text)] = value
	}
}
func canvasContextFieldName(key string) string {
	switch strings.ToLower(strings.ReplaceAll(key, "_", "")) {
	case "canvasurl", "keycanvasurl":
		return "canvasUrl"
	case "developername", "keydevelopername":
		return "developerName"
	case "displaylocation", "keydisplaylocation":
		return "displayLocation"
	case "locationurl", "keylocationurl":
		return "locationUrl"
	case "name", "keyname":
		return "name"
	case "namespace", "keynamespace":
		return "namespace"
	case "sublocation", "keysublocation":
		return "sublocation"
	case "version", "keyversion":
		return "version"
	default:
		return key
	}
}
func (vm *VM) testCreateStub(args []Value) (Value, error) {
	if len(args) != 2 {
		return Null, fmt.Errorf("Test.createStub expects Type and StubProvider")
	}
	// A null type is dereferenced first.
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
	}
	if err := vm.requireTestContext("Test.createStub"); err != nil {
		return Null, newExceptionError("System.TypeException", "Test.createStub() can only be called from test methods")
	}
	stubbedType, ok := testMockTypeName(args[0])
	if !ok || stubbedType == "" {
		return Null, fmt.Errorf("Test.createStub expects Type")
	}
	if args[1].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "stubProvider cannot be null")
	}
	// Captured at named APIs 62/67/68: a namespaced caller encounters the
	// namespace boundary for String.class before the user-defined-type check.
	if strings.EqualFold(stubbedType, "String") && vm.currentCallerNamespace() != "" {
		return Null, newExceptionError("System.TypeException", "Test.createStub() can only be called with classes in the current namespace")
	}
	// A source class may shadow a standard object. Explicit Schema
	// qualification still selects the record rather than the source class.
	class, hasClass := vm.lookupClass(stubbedType)
	_, schemaRecord := vm.explicitSchemaRecordType(stubbedType)
	sourceClass := hasClass && !class.PlatformType && !schemaRecord
	if strings.EqualFold(stubbedType, "String") || (!sourceClass && (isCommonSObjectTypeName(stubbedType) || vm.isSObjectType(stubbedType))) {
		return Null, newExceptionError("System.TypeException", "Test.createStub() can only be invoked on user defined types.")
	}
	if args[1].Kind != ValueObject || !vm.typeMatches(args[1].Type, "StubProvider", nil) {
		return Null, fmt.Errorf("Test.createStub expects StubProvider")
	}
	if resolved, ok := vm.resolveClassName(stubbedType); ok {
		stubbedType = resolved
		if class, classOK := vm.lookupClass(resolved); classOK {
			if class.PlatformType && strings.EqualFold(shortTypeName(class.Name), "HttpRequest") {
				return Null, newExceptionError("System.TypeException", "Test.createStub() can only be called with classes in the current namespace")
			}
			// Native NS330A/NS330B/NS332B/NS332C: inner classes and interfaces,
			// including a test class's own, are refused after the null-provider check.
			if !class.Dependency && classIsInner(class) {
				return Null, newExceptionError("System.TypeException", "Test.createStub() cannot be called with inner Apex classes")
			}
			// Native stub-provider st13 (62.0 and 67.0): a Database.Batchable
			// class is refused before the provider is consulted.
			for _, iface := range vm.resolvedInterfaceNamesInHierarchy(class) {
				if batchableInterfaceName(iface) {
					return Null, newExceptionError("System.TypeException", "Test.createStub() cannot be invoked for batch apex")
				}
			}
			onlyPrivateConstructors := len(class.Constructors) > 0
			for _, constructor := range class.Constructors {
				if constructor.Access != "" && !strings.EqualFold(constructor.Access, "private") {
					onlyPrivateConstructors = false
					break
				}
			}
			if onlyPrivateConstructors {
				return Null, newExceptionError("System.TypeException", "Classes with only private constructors cannot be mocked.")
			}
			stubbedType = vm.classTypeToken(class)
		}
	} else {
		if strings.EqualFold(stubbedType, "HttpRequest") || strings.EqualFold(stubbedType, "System.HttpRequest") {
			return Null, newExceptionError("System.TypeException", "Test.createStub() can only be called with classes in the current namespace")
		}
		return Null, unsupportedCallError("Test.createStub local proxy for unknown type " + stubbedType)
	}
	proxy := Object(stubbedType)
	proxy.Fields["__gladeStubProvider"] = args[1]
	proxy.Fields["__gladeStubbedType"] = String(stubbedType)
	if _, ok := vm.lookupClass(stubbedType); ok {
		// Test.createStub should return a proxy without executing user constructors
		// or instance initializers of the stubbed type.
		vm.initializeFields(&proxy, stubbedType)
	}
	return proxy, nil
}
func (vm *VM) testCreateSoqlStub(args []Value) (Value, error) {
	if len(args) != 2 || !isSObjectTypeToken(args[0]) {
		return Null, fmt.Errorf("Test.createSoqlStub expects Schema.SObjectType and SoqlStubProvider")
	}
	if err := vm.requireTestContext("Test.createSoqlStub"); err != nil {
		return Null, err
	}
	if args[1].Kind != ValueObject || !vm.typeMatches(args[1].Type, "SoqlStubProvider", nil) {
		return Null, fmt.Errorf("Test.createSoqlStub expects SoqlStubProvider")
	}
	objectName, err := vm.schemaDescribeObjectName(args[0])
	if err != nil {
		return Null, err
	}
	if vm.testContext.SoqlStubs == nil {
		vm.testContext.SoqlStubs = make(map[string]Value)
	}
	vm.testContext.SoqlStubs[strings.ToLower(objectName)] = args[1]
	return Null, nil
}
func (vm *VM) testCreateStubQueryRow(args []Value) (Value, error) {
	if len(args) != 2 || !isSObjectTypeToken(args[0]) || args[1].Kind != ValueMap {
		return Null, fmt.Errorf("Test.createStubQueryRow expects Schema.SObjectType and Map<String,Object>")
	}
	if err := vm.requireTestContext("Test.createStubQueryRow"); err != nil {
		return Null, err
	}
	objectName, err := vm.schemaDescribeObjectName(args[0])
	if err != nil {
		return Null, err
	}
	return vm.stubQueryRowFromMap(objectName, args[1])
}
func (vm *VM) testCreateStubQueryRows(args []Value) (Value, error) {
	if len(args) != 2 || !isSObjectTypeToken(args[0]) || args[1].Kind != ValueList {
		return Null, fmt.Errorf("Test.createStubQueryRows expects Schema.SObjectType and List<Map<String,Object>>")
	}
	if err := vm.requireTestContext("Test.createStubQueryRows"); err != nil {
		return Null, err
	}
	objectName, err := vm.schemaDescribeObjectName(args[0])
	if err != nil {
		return Null, err
	}
	rows := typedList("List<" + objectName + ">")
	for _, item := range args[1].Coll.GetList() {
		if item.Kind != ValueMap {
			return Null, fmt.Errorf("Test.createStubQueryRows expects List<Map<String,Object>>")
		}
		row, err := vm.stubQueryRowFromMap(objectName, item)
		if err != nil {
			return Null, err
		}
		rows.SetList(append(rows.Coll.GetList(), row))
	}
	return rows, nil
}
func (vm *VM) stubQueryRowFromMap(objectName string, fields Value) (Value, error) {
	row := Object(objectName)
	for rawKey, fieldValue := range fields.Coll.GetMap() {
		key := mapStoredKey(fields, rawKey)
		if key.Kind != ValueString || strings.TrimSpace(key.Text) == "" {
			return Null, fmt.Errorf("Test.createStubQueryRow field names must be strings")
		}
		vm.setExplicitSObjectFieldValue(&row, key.Text, fieldValue)
		markQueriedSObjectField(&row, key.Text)
	}
	return row, nil
}
func (vm *VM) testLoadData(args []Value, result *Result) (Value, error) {
	// Test context is checked before either nullable argument.
	if err := vm.requireTestContext("Test.loadData"); err != nil {
		return Null, newExceptionError("System.TypeException", "Test.loadData() can only be called from test methods")
	}
	if len(args) != 2 {
		return Null, fmt.Errorf("Test.loadData expects Schema.SObjectType and static resource name")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "sObject type token cannot be null")
	}
	if args[1].Kind == ValueNull {
		return Null, newExceptionError("System.NullPointerException", "staticResourceName cannot be null")
	}
	if !isSObjectTypeToken(args[0]) || args[1].Kind != ValueString {
		return Null, fmt.Errorf("Test.loadData expects Schema.SObjectType and static resource name")
	}
	objectName, err := vm.schemaDescribeObjectName(args[0])
	if err != nil {
		return Null, err
	}
	content, ok, err := vm.testLoadDataStaticResourceContent(args[1].Text)
	if err != nil {
		return Null, err
	}
	if !ok {
		return Null, newExceptionError("System.NullPointerException", "Static Resource not found: "+args[1].Text)
	}
	reader := csv.NewReader(strings.NewReader(content))
	reader.TrimLeadingSpace = true
	rows, err := reader.ReadAll()
	if err != nil {
		return Null, fmt.Errorf("Test.loadData CSV parse failed: %w", err)
	}
	// The trimmed parse hides a space-only cell. Keep the plain parse to tell a
	// blank cell from a space (native loaddata-settings ld03b).
	var plainRows [][]string
	if plain, plainErr := csv.NewReader(strings.NewReader(content)).ReadAll(); plainErr == nil && len(plain) == len(rows) {
		plainRows = plain
	}
	out := typedList("List<" + objectName + ">")
	if len(rows) == 0 {
		return Null, newExceptionError("System.StringException", "Static Resource has no content: "+args[1].Text)
	}
	headers := rows[0]
	if err := vm.validateTestLoadDataHeaders(objectName, headers); err != nil {
		return Null, err
	}
	for rowIndex, csvRow := range rows[1:] {
		record := Object(objectName)
		for i, header := range headers {
			fieldName := strings.TrimSpace(header)
			if fieldName == "" {
				continue
			}
			raw := ""
			if i < len(csvRow) {
				raw = csvRow[i]
			}
			if raw == "" && plainRows != nil {
				if plainRow := plainRows[rowIndex+1]; i < len(plainRow) && strings.TrimSpace(plainRow[i]) == "" {
					raw = plainRow[i]
				}
			}
			if lookupField, value, handled, err := vm.testLoadDataRelationshipValue(objectName, fieldName, raw); handled || err != nil {
				if err != nil {
					return Null, err
				}
				vm.setExplicitSObjectFieldValue(&record, lookupField, value)
				continue
			}
			value, err := vm.testLoadDataFieldValue(objectName, fieldName, raw)
			if err != nil {
				var csvErr testLoadDataCSVError
				if errors.As(err, &csvErr) {
					return Null, newExceptionError("System.StringException", strings.ReplaceAll(csvErr.message, "{line}", strconv.Itoa(rowIndex+2)))
				}
				return Null, fmt.Errorf("Test.loadData row %d %s.%s: %w", rowIndex+2, objectName, fieldName, err)
			}
			vm.setExplicitSObjectFieldValue(&record, fieldName, value)
		}
		out.SetList(append(out.Coll.GetList(), record))
	}
	if len(out.Coll.GetList()) == 0 {
		return Null, newExceptionError("System.StringException", "Static Resource has no content: "+args[1].Text)
	}
	// Apex triggers run once with every record of the file, and the insert is one
	// DML statement; only DML of a trigger is cut into chunks of 200.
	// NATIVE apextest/testdata/conformance/load-data-trigger-runs/org.tsv isTest 50.0, 62.0, 67.0, 68.0
	//
	// Without a trigger the insert goes in windows of 200, the size that batched
	// flow actions and roll-up checks take. A window of the returned list lets the
	// Ids land on the records the caller receives. A window that fails rolls back
	// the earlier ones (org capture load_data_trigger_chunks).
	loadDataChunkSize := 200
	options := dml.Options{}
	if vm.hasTriggersForDML("insert", []storage.Record{{Object: objectName}}) {
		loadDataChunkSize = len(out.Coll.GetList())
		options.ApexLoadData = true
	}
	rollback := vm.beginDMLRollbackPoint(len(out.Coll.GetList()) > loadDataChunkSize, false)
	defer vm.finishDMLRollbackPoint(rollback)
	for start := 0; start < len(out.Coll.GetList()); start += loadDataChunkSize {
		chunk := out
		chunk.Ref = 0
		chunk.SetList(out.Coll.GetList()[start:min(start+loadDataChunkSize, len(out.Coll.GetList()))])
		inserted, err := vm.applyDML("insert", chunk, true, "", options, result)
		if err == nil {
			for _, row := range inserted {
				if row.Success || row.Error == "" {
					continue
				}
				message := row.Error
				if row.StatusCode == "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY" {
					message = "Script-thrown exception"
				}
				err = newExceptionError("System.SObjectException", message)
				break
			}
		}
		if err != nil {
			if rollbackErr := vm.restoreDMLRollbackPoint(rollback); rollbackErr != nil {
				return Null, rollbackErr
			}
			return Null, err
		}
	}
	vm.refreshLoadedRecords(objectName, out.Coll.GetList())
	return out, nil
}

// refreshLoadedRecords copies the stored values of fields that differ from the
// loaded records, which is how a trigger change reaches the list that
// Test.loadData returns while plain DML leaves its variables unchanged.
func (vm *VM) refreshLoadedRecords(objectName string, records []Value) {
	if vm == nil || vm.Org == nil {
		return
	}
	canonical, ok := vm.resolveObjectName(objectName)
	if !ok {
		return
	}
	state := vm.Org.Objects[canonical]
	for i := range records {
		_, idValue, ok := objectFieldValue(records[i], "Id")
		if !ok || idValue.Kind == ValueNull {
			continue
		}
		idText, ok := idValueText(idValue)
		if !ok || idText == "" {
			continue
		}
		stored, found := state.Records[storage.ID(idText)]
		if !found {
			continue
		}
		for name, value := range stored.Fields {
			current, present := records[i].Fields[name]
			next := vmValueFromStorage(value)
			if present && current.Kind == next.Kind && current.String() == next.String() {
				continue
			}
			vm.setExplicitSObjectFieldValue(&records[i], name, next)
		}
	}
}

func (vm *VM) validateTestLoadDataHeaders(objectName string, headers []string) error {
	if vm == nil || vm.Org == nil {
		return nil
	}
	canonicalObject := objectName
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		canonicalObject = resolved
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return nil
	}
	for _, header := range headers {
		fieldName := strings.TrimSpace(header)
		if fieldName == "" {
			return newExceptionError("StringException", fmt.Sprintf("Test.loadData %s CSV header contains a blank field name", objectName))
		}
		if vm.testLoadDataRelationshipHeader(object.Definition, fieldName) {
			continue
		}
		if _, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, fieldName); !ok {
			return newExceptionError("System.StringException", "Unknown field: "+fieldName)
		}
	}
	return nil
}

func (vm *VM) testLoadDataStaticResourceContent(name string) (string, bool, error) {
	rawName := strings.TrimSpace(name)
	resourceNamespace, resourceName, hasNamespace := strings.Cut(rawName, "__")
	if hasNamespace {
		if !strings.EqualFold(resourceNamespace, strings.TrimSpace(vm.Org.Namespace)) {
			return "", false, newExceptionError("StringException", fmt.Sprintf("Test.loadData static resource %s namespace %s does not match local package namespace %s", rawName, resourceNamespace, vm.Org.Namespace))
		}
		content, ok := vm.staticResourceContent(resourceName)
		return content, ok, nil
	}
	content, ok := vm.staticResourceContent(rawName)
	return content, ok, nil
}
func (vm *VM) staticResourceContent(name string) (string, bool) {
	if vm == nil || vm.Org == nil {
		return "", false
	}
	resourceName, namespace, hasNamespace := strings.Cut(strings.TrimSpace(name), "__")
	if hasNamespace {
		if namespace == "" {
			return "", false
		}
		if !strings.EqualFold(resourceName, vm.Org.Namespace) {
			return "", false
		}
		name = namespace
	}
	for _, resource := range vm.Org.Metadata.StaticResources {
		if !strings.EqualFold(resource.Name, name) {
			continue
		}
		if hasNamespace && strings.TrimSpace(resource.NamespacePrefix) != "" && !strings.EqualFold(resource.NamespacePrefix, resourceName) {
			continue
		}
		if resource.Content != "" {
			return resource.Content, true
		}
		if resource.ContentPath != "" {
			content, err := os.ReadFile(resource.ContentPath)
			if err == nil {
				return string(content), true
			}
		}
		return "", false
	}
	return "", false
}

func (vm *VM) testLoadDataRelationshipHeader(definition storage.ObjectDefinition, header string) bool {
	relationship, externalField, ok := strings.Cut(strings.TrimSpace(header), ".")
	if !ok || relationship == "" || externalField == "" || vm == nil || vm.Org == nil {
		return false
	}
	_, parentObject, ok := vm.testLoadDataRelationshipField(definition, relationship)
	if !ok {
		return false
	}
	parentState, ok := vm.Org.Objects[parentObject]
	if !ok {
		return false
	}
	parentFieldName, ok := storage.ResolveFieldName(parentState.Definition, vm.Org.Namespace, externalField)
	if !ok {
		return false
	}
	parentField := parentState.Definition.Fields[parentFieldName]
	return parentField.ExternalID || strings.EqualFold(parentFieldName, "Id")
}

func (vm *VM) testLoadDataRelationshipValue(objectName, header, raw string) (string, Value, bool, error) {
	relationship, externalField, ok := strings.Cut(strings.TrimSpace(header), ".")
	if !ok || relationship == "" || externalField == "" || vm == nil || vm.Org == nil {
		return "", Null, false, nil
	}
	canonicalObject := objectName
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		canonicalObject = resolved
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return "", Null, false, nil
	}
	lookupField, parentObject, ok := vm.testLoadDataRelationshipField(object.Definition, relationship)
	if !ok {
		return "", Null, false, nil
	}
	if strings.TrimSpace(raw) == "" {
		return lookupField.APIName, Null, true, nil
	}
	parentState, ok := vm.Org.Objects[parentObject]
	if !ok {
		return "", Null, true, newExceptionError("DmlException", fmt.Sprintf("FIELD_INTEGRITY_EXCEPTION: Test.loadData %s.%s references unknown object %s", objectName, header, parentObject))
	}
	parentFieldName, ok := storage.ResolveFieldName(parentState.Definition, vm.Org.Namespace, externalField)
	if !ok {
		return "", Null, true, newExceptionError("DmlException", fmt.Sprintf("FIELD_INTEGRITY_EXCEPTION: Test.loadData %s.%s references unknown external ID field", objectName, header))
	}
	parentField := parentState.Definition.Fields[parentFieldName]
	if !parentField.ExternalID && !strings.EqualFold(parentFieldName, "Id") {
		return "", Null, true, newExceptionError("DmlException", fmt.Sprintf("FIELD_INTEGRITY_EXCEPTION: Test.loadData %s.%s field is not an external ID", objectName, header))
	}
	matches := make([]storage.Record, 0, 1)
	for _, record := range parentState.Records {
		if strings.EqualFold(storageStringForExternalID(record, parentFieldName), strings.TrimSpace(raw)) {
			matches = append(matches, record)
		}
	}
	if len(matches) == 0 {
		return "", Null, true, newExceptionError("DmlException", fmt.Sprintf("FIELD_INTEGRITY_EXCEPTION: Test.loadData %s.%s external ID %s matched no %s record", objectName, header, raw, parentObject))
	}
	if len(matches) > 1 {
		return "", Null, true, newExceptionError("DmlException", fmt.Sprintf("DUPLICATE_VALUE: Test.loadData %s.%s external ID %s matched multiple %s records", objectName, header, raw, parentObject))
	}
	return lookupField.APIName, platformScalar("Id", string(matches[0].ID)), true, nil
}

func (vm *VM) testLoadDataRelationshipField(definition storage.ObjectDefinition, relationship string) (storage.Field, string, bool) {
	for _, field := range definition.Fields {
		if field.Type != storage.FieldReference {
			continue
		}
		if !testLoadDataRelationshipNameMatches(vm.Org.Namespace, storage.ParentRelationshipName(field), relationship) && !testLoadDataRelationshipNameMatches(vm.Org.Namespace, field.RelationshipName, relationship) {
			continue
		}
		for _, target := range field.ReferenceTo {
			parentObject := target
			if resolved, ok := vm.resolveObjectName(target); ok {
				parentObject = resolved
			}
			return field, parentObject, true
		}
	}
	return storage.Field{}, "", false
}

func testLoadDataRelationshipNameMatches(namespace, expected, actual string) bool {
	if strings.EqualFold(expected, actual) {
		return true
	}
	if strings.TrimSpace(namespace) == "" {
		return false
	}
	return strings.EqualFold(storage.StripNamespaceToken(namespace, expected), storage.StripNamespaceToken(namespace, actual))
}

func storageStringForExternalID(record storage.Record, field string) string {
	value, ok := record.GetField(field)
	if !ok {
		return ""
	}
	switch value.Kind {
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueString, storage.ValueBlob, storage.ValueDate, storage.ValueDateTime:
		return value.String
	default:
		return ""
	}
}

// testLoadDataCSVError is a native Test.loadData parse failure, thrown as a
// StringException before any row is inserted. {line} is the 1-based CSV line.
type testLoadDataCSVError struct{ message string }

func (e testLoadDataCSVError) Error() string { return e.message }

func (vm *VM) testLoadDataFieldValue(objectName, fieldName, raw string) (Value, error) {
	if raw == "" {
		return Null, nil
	}
	if vm == nil || vm.Org == nil {
		return String(raw), nil
	}
	canonicalObject := objectName
	if resolved, ok := vm.resolveObjectName(objectName); ok {
		canonicalObject = resolved
	}
	object, ok := vm.Org.Objects[canonicalObject]
	if !ok {
		return String(raw), nil
	}
	canonicalField := fieldName
	if resolved, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, fieldName); ok {
		canonicalField = resolved
	}
	field, ok := object.Definition.Fields[canonicalField]
	if !ok {
		return String(raw), nil
	}
	if strings.TrimSpace(raw) == "" && field.Type != storage.FieldDecimal {
		return Null, nil
	}
	switch field.Type {
	case storage.FieldBoolean:
		// Native loaddata-settings ld05 (62.0 and 67.0).
		switch {
		case strings.EqualFold(raw, "true") || raw == "1":
			return Bool(true), nil
		case strings.EqualFold(raw, "false") || raw == "0":
			return Bool(false), nil
		}
		return Null, testLoadDataCSVError{fmt.Sprintf("CSV Parse error: '%s' is not valid for type xsd:boolean, should be '0', '1', 'true' or 'false'", raw)}
	case storage.FieldInteger:
		parsed, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			return Null, err
		}
		return Int(parsed), nil
	case storage.FieldDecimal:
		// Native loaddata-settings ld03b and ld05 (62.0 and 67.0): a space-only
		// cell is not a blank number, and a bad number is a StringException.
		value, err := decimalFromText(strings.TrimSpace(raw))
		if err != nil || strings.TrimSpace(raw) == "" {
			return Null, testLoadDataCSVError{fmt.Sprintf("CSV Parse error: '%s' is not valid for the type xsd:double", raw)}
		}
		// Native loaddata-settings ld09: loaded into a custom setting's scale-zero
		// Number, a whole-number cell reads as the Decimal 5.0. Other objects are
		// uncaptured and keep their value.
		if text := strings.TrimSpace(raw); !strings.ContainsAny(text, ".eE") &&
			storage.IsCustomSettingDefinition(object.Definition) && field.ScaleSpecified && field.Scale == 0 &&
			strings.EqualFold(strings.TrimSpace(field.DisplayType), "DOUBLE") {
			if withPoint, convErr := decimalFromText(text + ".0"); convErr == nil {
				return withPoint, nil
			}
		}
		return value, nil
	case storage.FieldID, storage.FieldReference:
		// Native loaddata-settings ld06 (62.0 and 67.0): an Id column takes Ids,
		// not the Name of a parent record.
		if validateApexIDShape(raw) != nil {
			return Null, testLoadDataCSVError{"Invalid ID value on line {line}: " + raw}
		}
		if storage.ID(raw).HasInvalidChecksum() {
			return Null, newExceptionError("System.HandledException", fmt.Sprintf(`Invalid parameter value "%s" for parameter "id".`, raw))
		}
		return platformScalar("Id", raw), nil
	case storage.FieldDate:
		return platformScalar("Date", raw), nil
	case storage.FieldDateTime:
		return platformScalar("Datetime", raw), nil
	case storage.FieldBlob:
		return platformScalar("Blob", raw), nil
	default:
		return String(raw), nil
	}
}
func (vm *VM) testInstall(args []Value, result *Result) (Value, error) {
	if len(args) != 2 && len(args) != 3 {
		return Null, fmt.Errorf("Test.testInstall expects InstallHandler, previousVersion[, isPush]")
	}
	if err := vm.requireTestContext("Test.testInstall"); err != nil {
		return Null, newExceptionError("System.StringException", "Test.testInstall() can only be called from testMethods")
	}
	handler := args[0]
	if handler.Kind != ValueObject || handler.Type == "" {
		return Null, fmt.Errorf("Test.testInstall expects InstallHandler")
	}
	method, ok, ambiguous := vm.resolveInstanceMethodForArgs(handler.Type, "onInstall", []Value{Object("InstallContext")})
	if ambiguous {
		return Null, vm.ambiguousOverloadError(handler.Type+".onInstall", []Value{Object("InstallContext")})
	}
	if !ok {
		return Null, fmt.Errorf("Test.testInstall expects InstallHandler with onInstall")
	}
	context := Object("InstallContext")
	context.Fields["PreviousVersion"] = args[1]
	context.Fields["__installerId"] = platformScalar("Id", vm.currentUserInfoField("Id", "system"))
	if len(args) == 3 {
		context.Fields["IsPush"] = args[2]
	}
	vm.installContextDepth++
	defer func() {
		vm.installContextDepth--
	}()
	if _, err := vm.callMethodWithReceiver(method, handler, []Value{context}, result); err != nil {
		return Null, err
	}
	return Null, nil
}

func (vm *VM) testUninstall(args []Value, result *Result) (Value, error) {
	if len(args) != 1 {
		return Null, fmt.Errorf("Test.testUninstall expects UninstallHandler")
	}
	if err := vm.requireTestContext("Test.testUninstall"); err != nil {
		return Null, err
	}
	handler := args[0]
	if handler.Kind != ValueObject || handler.Type == "" {
		return Null, fmt.Errorf("Test.testUninstall expects UninstallHandler")
	}
	context := Object("UninstallContext")
	context.Fields["organizationId"] = platformScalar("Id", vm.orgID())
	method, ok, ambiguous := vm.resolveInstanceMethodForArgs(handler.Type, "onUninstall", []Value{context})
	if ambiguous {
		return Null, vm.ambiguousOverloadError(handler.Type+".onUninstall", []Value{context})
	}
	if !ok {
		return Null, fmt.Errorf("Test.testUninstall expects UninstallHandler with onUninstall")
	}
	vm.installContextDepth++
	defer func() {
		vm.installContextDepth--
	}()
	if _, err := vm.callMethodWithReceiver(method, handler, []Value{context}, result); err != nil {
		return Null, err
	}
	return Null, nil
}

func testMockTypeName(value Value) (string, bool) {
	switch value.Kind {
	case ValueString:
		if value.Text == "" {
			return "", false
		}
		return value.Text, true
	case ValueObject:
		// Type.forName keeps its name in the scalar value field (NS332C forNameNested).
		if text := typeValueText(value); (strings.EqualFold(value.Type, "Type") || strings.EqualFold(value.Static, "Type") || strings.EqualFold(value.Runtime, "Type")) && text != "" {
			return text, true
		}
	}
	return "", false
}

// classIsInner reports a class or interface declared inside another type.
func classIsInner(class Class) bool {
	name := strings.TrimSpace(class.Name)
	if namespace := strings.TrimSpace(class.Namespace); namespace != "" && hasPrefixFold(name, namespace+".") {
		name = name[len(namespace)+1:]
	}
	return strings.Contains(name, ".")
}

// stubParameterName is the listOfParamNames entry of a stubbed call. Native
// NS320A, NS322B and NS322C: a method without a body (an interface method or
// an abstract method) reports unnamed__<i>; NS322A and NS322D: a method with
// a body reports its declared name.
func (vm *VM) stubParameterName(target Method, index int, declared string) string {
	if methodHasModifier(target.Modifiers, "abstract") {
		return fmt.Sprintf("unnamed__%d", index)
	}
	if class, ok := vm.lookupClass(target.ClassName); ok && class.IsInterface {
		return fmt.Sprintf("unnamed__%d", index)
	}
	return declared
}
