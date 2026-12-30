package vm

import "strings"

// First use belongs to the saved transaction. Held bytes are visited by
// identity and disappear with the last reference. A negative held size
// leaves the ordinary visitor in charge of the result.
type heapPrice struct{ once, held int }

var heapPrices = map[string]heapPrice{
	"Database.executeBatch":     {41, 11}, // heap_batch_launch singleBatch, doubleBatch and async_callback_heap beforestop/after
	"System.scheduleBatch":      {74, 3},  // heap_scheduled_batch name5XXX, name20XXX and async_callback_heap schbx
	"ScheduledBatch.context":    {0, 36},  // async_callback_heap sb, sbxt
	"List<Integer>.scope":       {12, 8},  // heap_batch_scopes listZeroX, listSoloX, listManyX
	"Map<String,Integer>.scope": {24, 8},  // heap_batch_scopes mapsZeroX, mapsSoloX, mapsManyX
	"List<Integer>.empty":       {86, 0},  // heap_batch_scopes listNoneX
	"Map<String,Integer>.empty": {104, 0}, // heap_batch_scopes mapsNoneX

	"Database.Cursor":               {128, 27}, // heap_cursor_locator dropCursor3, dropPage3XX
	"Database.Cursor.fetch":         {128, -1}, // heap_cursor_locator dropPage1XX, heap_sample_values k2
	"Database.QueryLocatorIterator": {68, 80},  // heap_cursor_locator iterator1, iterator3
	"SOQL.loop":                     {64, 8},   // heap_dynamic_loops plainTwice, plus the frame nesting slot
	"SOQL.row":                      {0, 64},   // heap_query_loops rowsId2XXXX, in addition to the page
	"SOQL.page":                     {37, 20},  // heap_query_loops pageIdName3
	"SYSTEM_MODE":                   {48, -1},  // heap_dynamic_loops plainModeX, modePlainX
	"SOQL.names":                    {13, -1},  // parent_query_heap Labels and Parents

	"Schema.RecordTypeInfo.master": {0, 45}, // heap_describe_results types0XXXX, heap_sample_values d19
	"Schema.RecordTypeInfo.custom": {8, 59}, // heap_describe_results types1XXXX and types2XXXX
	"Schema.DescribeFieldResult":   {4, 48}, // heap_describe_results fieldTwice, fieldAlias plus field texts

	"accesslevel":                  {54, -1},   // async_callback_heap/org.tsv alvx
	"pattern":                      {24, -1},   // regex_heap/org.tsv, outside the sampled saved route
	"matcher":                      {89, -1},   // regex_heap/org.tsv
	"assert":                       {51, -1},   // async_callback_heap asrtx
	"crypto":                       {87, -1},   // heap_crypto_long randomIntX
	"crypto.getRandomLong":         {4, -1},    // heap_crypto_long randomLong
	"encodingutil":                 {15, -1},   // async_callback_heap b64x
	"featuremanagement":            {21, -1},   // async_callback_heap featx
	"json":                         {24, -1},   // async_callback_heap jserx
	"network":                      {34, -1},   // async_callback_heap netwx
	"request":                      {1021, -1}, // async_callback_heap reqcx
	"site":                         {162, -1},  // async_callback_heap sitex
	"timezone":                     {21, -1},   // async_callback_heap tzox
	"timezone.callback":            {15, -1},   // async_callback_heap ibtz
	"type":                         {39, -1},   // async_callback_heap tforx
	"url":                          {73, -1},   // async_callback_heap urlox
	"userinfo":                     {105, -1},  // async_callback_heap uidtz
	"uuid":                         {21, -1},   // async_callback_heap uuidx
	"Math":                         {230, -1},  // g2p_math_heap and async_callback_heap mrand
	"Pattern":                      {24, 16},   // heap_regex_steps rangeCompileXXXXX, whose 30 include the first instance call
	"Matcher":                      {89, 16},   // heap_regex_steps plainShortMatcher
	"JSONGenerator":                {154, 16},  // heap_object_lifetime generatorXXXX
	"JSONParser":                   {103, 16},  // heap_object_lifetime parser10XXXXX
	"Location":                     {0, 12},    // heap_object_lifetime geoPointXXXXX
	"Messaging.SingleEmailMessage": {0, 24},    // heap_object_lifetime emailXXXXXXXX
	"System.Savepoint":             {0, 16},    // heap_object_lifetime rollbackHeldX
	"Database.DMLOptions":          {369, 32},  // heap_object_lifetime optionsXXXXXX
	"Database.SaveResult":          {0, 34},    // heap_object_lifetime insert1XXXXXX, insert3XXXXXX
	"LoggingLevel":                 {189, 0},   // heap_object_lifetime levelXXXXXXXX
	"AccessType":                   {100, 0},   // heap_object_lifetime accessXXXXXXX
	"Security.stripInaccessible":   {24, 24},   // heap_strip_access thrown, held; held is a decision that removed nothing, without its records
	"Type":                         {39, 16},   // heap_object_lifetime typeContactXX
	"Exception":                    {169, 320}, // heap_object_lifetime create5XXXXXX, throw50XXXXXX
	"Divide":                       {4, 15},    // heap_object_lifetime divideXXXXXXX
	"HttpCalloutMock":              {6, 4},     // heap_object_lifetime mockOnlyXXXXX
	"Test.setMock":                 {112, -1},  // heap_object_lifetime mockSetXXXXXX, plus the Type load
}

func (vm *VM) samplesSavedObjects() bool {
	e := vm.testExecutionEntry
	return e != nil && e.heapClass != "" && vm.limitCaps.nativeDefaults && vm.heapLoops.trigger == nil && vm.samplesSavedTestOperandSizes() && (vm.testContext == nil || vm.testContext.RunAsDepth == 0)
}

// loadsSavedObjects is samplesSavedObjects for a class that is loaded by any
// code the test calls (heap_strip_access insideOther).
func (vm *VM) loadsSavedObjects() bool {
	e := vm.testExecutionEntry
	return e != nil && e.heapClass != "" && vm.limitCaps.nativeDefaults && vm.heapLoops.trigger == nil && vm.triggerDepth == 0 && vm.tracksSavedTestHeapOperands() && (vm.testContext == nil || vm.testContext.RunAsDepth == 0)
}

// noteEnumConstant loads the enum of a constant that the code reads. Whether it
// is kept, passed on, compared or asked for its name makes no difference.
// NATIVE heap_strip_access/org.tsv:8-11,28-37,40-45.
func (vm *VM) noteEnumConstant(value Value) {
	if vm.heapMaySample && value.Type == "AccessType" && vm.loadsSavedObjects() {
		vm.sampleLoad("AccessType")
	}
}

// noteHeldPrice sends the readings to the full walk once a class is loaded
// whose objects cost something else than their Go fields. The account knows
// that price for Pattern and Matcher. A load alone is part of the overhead.
func (e *testExecutionEntry) noteHeldPrice(name string) {
	if !heapRegexDelegate(name) && heapPrices[name].held >= 0 {
		e.heapHeldPrices = true
	}
}

func (vm *VM) sampleLoad(name string) {
	e := vm.testExecutionEntry
	if e.heapLibraries[name] {
		return
	}
	if e.heapLibraries == nil {
		e.heapLibraries = make(map[string]bool)
	}
	e.heapLibraries[name] = true
	e.noteHeldPrice(name)
	// A class literal and JSON.deserialize both load System.Type. Keep
	// the object marker for the held size even when the library is warm.
	if name == "Type" && e.heapLibraries["type"] {
		return
	}
	e.heapSampleExtra += heapPrices[name].once
}

// Observe actual results, including discarded ones. Never retain the
// object or the input strings to account for a library load.
func (vm *VM) observeHeapResult(v Value) {
	if v.Kind != ValueObject || !vm.samplesSavedObjects() {
		return
	}
	if v.classInstance {
		if isExceptionType(v.Type) && v.Fields["message"].Kind == ValueString {
			vm.sampleLoad("Exception")
		}
		return
	}
	switch v.Type {
	case "Pattern", "Matcher", "JSONParser", "JSONGenerator", "Database.DMLOptions", "LoggingLevel":
		vm.sampleLoad(v.Type)
	case "Type":
		if v.lexicalClassLiteral || !vm.testExecutionEntry.heapLibraries["type"] {
			vm.sampleLoad("Type")
		}
	case "Location", "Messaging.SingleEmailMessage", "System.Savepoint", "Database.Cursor", "Database.QueryLocatorIterator":
		vm.sampleLoad(v.Type)
	}
}

func (vm *VM) keepCaughtHeap(pos int, v Value) {
	if !vm.samplesSavedObjects() {
		return
	}
	switch {
	case exceptionTypeName(v.Type) == "MathException" && exceptionMessage(v) == "Divide by 0":
		vm.sampleLoad("Divide")
	case exceptionTypeName(v.Type) == "IllegalArgumentException" && vm.testExecutionEntry.heapBatchSubmitted && vm.testContext != nil && vm.testContext.Stopped:
		vm.sampleLoad("Exception")
	case v.classInstance && isExceptionType(v.Type) && v.Fields["message"].Kind == ValueString:
		vm.sampleLoad("Exception")
	default:
		return
	}
	vm.keepDeparted(pos, "catch", v, 0)
}

func (s *heapVisitSet) platformSize(v Value) (int, bool) {
	if !s.savedEntry || s.trigger != nil {
		return 0, false
	}
	if v.classInstance || exceptionTypeName(v.Type) == "IllegalArgumentException" {
		if s.loads["Exception"] && isExceptionType(v.Type) && v.Fields["message"].Kind == ValueString {
			return heapPrices["Exception"].held + approxValueSizeSeen(v.Fields["message"], s), true
		}
		return 0, false
	}
	if s.loads["Divide"] && exceptionTypeName(v.Type) == "MathException" && exceptionMessage(v) == "Divide by 0" {
		return heapPrices["Divide"].held, true
	}
	if v.Type == "Database.SaveResult" && v.Fields["success"].Bool && s.loads[v.Type] {
		return heapPrices[v.Type].held, true
	}
	if v.Type == "SObjectAccessDecision" && s.loads["Security.stripInaccessible"] {
		removed, changed := v.Fields["removedFields"], v.Fields["modifiedIndexes"]
		if len(removed.Coll.GetMap()) != 0 || len(changed.Coll.GetSet()) != 0 {
			return 0, false // Not measured.
		}
		return heapPrices["Security.stripInaccessible"].held + approxValueSizeSeen(v.Fields["records"], s), true
	}
	if v.Type == "Schema.RecordTypeInfo" {
		if v.Fields["master"].Bool {
			return heapPrices["Schema.RecordTypeInfo.master"].held, true
		}
		return heapPrices["Schema.RecordTypeInfo.custom"].held, true
	}
	if !s.loads[v.Type] {
		return 0, false
	}
	price, ok := heapPrices[v.Type]
	return price.held, ok && price.held >= 0
}

func (vm *VM) noteHeapMock(class *Class) {
	if !class.Nested || !vm.samplesSavedObjects() {
		return
	}
	for _, name := range class.Interfaces {
		if strings.EqualFold(strings.TrimPrefix(name, "System."), "HttpCalloutMock") {
			vm.sampleLoad("HttpCalloutMock")
			return
		}
	}
}
