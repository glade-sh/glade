package vm

import (
	encodingbinary "encoding/binary"
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/glade-sh/glade/internal/ir"
)

type DebugPauseReason string

const (
	DebugPauseBreakpoint DebugPauseReason = "breakpoint"
	DebugPauseStep       DebugPauseReason = "step"
)

type DebugAction string

const (
	DebugActionContinue DebugAction = "continue"
	DebugActionStop     DebugAction = "stop"
)

type DebugBreakpoint struct {
	File   string
	Line   int
	Column int
}

type DebugLocation struct {
	Symbol string
	File   string
	Line   int
	Column int
}

type DebugPause struct {
	Reason   DebugPauseReason
	Location DebugLocation
	Stack    []StackFrame
	Vars     map[string]Value
	Statics  map[string]Value
}

// DebugProbe is the cheap description of an execution point that a Precheck
// sees before any variables are copied.
type DebugProbe struct {
	Reason     DebugPauseReason
	Location   DebugLocation
	StackDepth int
}

type DebugHooks struct {
	Breakpoints []DebugBreakpoint
	Step        bool
	// Precheck, when set, is asked first whether the point needs a pause. It
	// runs before the stack, globals and statics are copied, so a false answer
	// costs no snapshot and OnPause is not called. A true answer builds the
	// full snapshot and calls OnPause as before.
	Precheck func(DebugProbe) bool
	OnPause  func(DebugPause) DebugAction
}

type DebugStopError struct {
	Location DebugLocation
}

func (e *DebugStopError) Error() string {
	if e.Location.Line > 0 {
		return fmt.Sprintf("debug execution stopped at line %d", e.Location.Line)
	}
	return "debug execution stopped"
}

func (vm *VM) maybePauseForDebug(inst ir.Instruction) error {
	if !vm.hasDebugHooks || !vm.hasStatement {
		return nil
	}
	reason, ok := vm.debugPauseReason()
	if !ok {
		return nil
	}
	location := DebugLocation{
		Symbol: vm.currentStatement.Symbol,
		File:   vm.currentStatement.File,
		Line:   vm.currentStatement.Line,
		Column: vm.currentStatement.Column,
	}
	if location.Symbol == "" {
		location.Symbol = string(inst.Op)
	}
	if vm.debugHooks.Precheck != nil && !vm.debugHooks.Precheck(DebugProbe{Reason: reason, Location: location, StackDepth: vm.debugStackDepth()}) {
		return nil
	}
	pause := DebugPause{
		Reason:   reason,
		Location: location,
		Stack:    stackFrames(vm.rawStackFrames()),
		Vars:     vm.debugLocals(),
		Statics:  vm.debugStaticValues(),
	}
	action := DebugActionContinue
	if vm.debugHooks.OnPause != nil {
		action = vm.debugHooks.OnPause(pause)
	}
	if action == DebugActionStop {
		return &DebugStopError{Location: location}
	}
	return nil
}

// debugStackDepth is len(stackFrames(rawStackFrames())) without building them.
func (vm *VM) debugStackDepth() int {
	depth := len(vm.callStack)
	if vm.hasStatement && vm.currentStatement.Line > 0 {
		depth++
	}
	return depth
}

func (vm *VM) debugPauseReason() (DebugPauseReason, bool) {
	for _, breakpoint := range vm.debugHooks.Breakpoints {
		if breakpoint.Line <= 0 || breakpoint.Line != vm.currentStatement.Line {
			continue
		}
		if breakpoint.Column > 0 && vm.currentStatement.Column > 0 && breakpoint.Column != vm.currentStatement.Column {
			continue
		}
		if !debugFileMatches(breakpoint.File, vm.currentStatement.File) {
			continue
		}
		return DebugPauseBreakpoint, true
	}
	if vm.debugHooks.Step {
		return DebugPauseStep, true
	}
	return "", false
}

func debugFileMatches(breakpointFile, statementFile string) bool {
	breakpointFile = filepath.ToSlash(strings.TrimSpace(breakpointFile))
	statementFile = filepath.ToSlash(strings.TrimSpace(statementFile))
	if breakpointFile == "" || statementFile == "" {
		return true
	}
	if breakpointFile == statementFile {
		return true
	}
	return strings.HasSuffix(statementFile, "/"+breakpointFile) || strings.HasSuffix(breakpointFile, "/"+statementFile)
}

// Show the same enclosing names a trigger member can read. Inspect storage
// without running an accessor or changing the paused invocation.
func (vm *VM) debugLocals() map[string]Value {
	locals := make(map[string]Value, len(vm.Globals))
	for name, v := range vm.Globals {
		locals[name] = debugValue(v)
	}
	if !vm.inTriggerType() && !vm.currentMethod.isTriggerLocal() {
		return locals
	}
	for _, types := range []map[string]string{vm.triggerTypes, vm.triggerHidden.types} {
		for name := range types {
			if _, local := vm.lookupGlobalName(name); local {
				continue
			}
			if frame, _, actual, ok := vm.outerLocal(name); ok {
				locals[actual] = debugValue(frame[actual])
			}
		}
	}
	return locals
}

func (vm *VM) debugStaticValues() map[string]Value {
	out := make(map[string]Value)
	for className, class := range vm.classEntriesNoLazy() {
		fields := orderedFieldNames(class.StaticFields, class.StaticFieldOrder)
		if len(fields) == 0 {
			continue
		}
		value := Object(class.Name)
		if value.Type == "" {
			value.Type = className
		}
		for _, fieldName := range fields {
			field := class.StaticFields[fieldName]
			fieldValue := field.Value
			if fieldValue.Kind == "" {
				fieldValue = defaultValue(field.Type, field.Value)
			}
			value.Fields[fieldName] = debugValue(fieldValue)
		}
		value.Type = triggerDisplayName(value.Type)
		out[triggerDisplayName(className)] = value
	}
	return out
}

func cloneValues(in map[string]Value) map[string]Value {
	out := make(map[string]Value, len(in))
	for name, value := range in {
		out[name] = cloneValue(value)
	}
	return out
}

func cloneValue(value Value) Value {
	value.jsonGeneratorBuffer = nil
	switch value.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		return cloneValueWithSeen(value, make(map[uint64]bool))
	}
	// Scalars cannot contain cycles and carry no nested containers, so
	// cloneValueWithSeen would return them unchanged. Skip the per-call
	// seen-set allocation for the common scalar case (cloneValue is called
	// per field across static-field and value clones). The defensive guard
	// keeps the slow path for any non-container value that unexpectedly holds
	// nested collections.
	if value.Fields == nil && value.Coll.GetMap() == nil && value.Coll.GetMapKeys() == nil &&
		value.Coll.GetList() == nil && value.Coll.GetSet() == nil && value.Coll.GetMapOrder() == nil {
		return value
	}
	return cloneValueWithSeen(value, make(map[uint64]bool))
}

func debugValue(v Value) Value {
	return cloneValueOnce(v, make(map[uint64]bool), nil, true)
}

func cloneValueWithSeen(value Value, seen map[uint64]bool) Value {
	return cloneValueOnce(value, seen, nil, false)
}

// deepCloneRecords is cloneValue for SObject.clone(..., true), List.deepClone
// and Map.deepClone. It copies each record that a record leads to once, and the
// copies name each other as the originals do. The elements of a List or Map are
// copied each for itself: a record that two of them lead to becomes two.
//
// NATIVE internal/apextest/testdata/conformance/record_cycle_clones/org.tsv istest and anonymous 50.0, 62.0, 67.0, 68.0
func deepCloneRecords(value Value) Value {
	return deepCloneElements(value, make(map[uint64]bool))
}

// deepCloneRecord is deepCloneRecords for SObject.clone(..., true). The clone has
// a list of its own of the child rows, and the rows are those of the original.
// No row asks for the child rows of a parent, or for those of an element of a
// List or Map; they are copied.
//
// NATIVE internal/apextest/testdata/conformance/shared_parent_records/org.tsv ShrQueriedT.childOfClone istest 50.0, 62.0, 67.0, 68.0
func deepCloneRecord(record Value) Value {
	var childRows map[string]Value
	for name, field := range record.Fields {
		if field.Kind == ValueList && !isInternalSObjectField(name) {
			if childRows == nil {
				childRows = make(map[string]Value)
			}
			childRows[name] = field
		}
	}
	if childRows == nil {
		return deepCloneRecords(record)
	}
	record.Fields = maps.Clone(record.Fields)
	for name := range childRows {
		delete(record.Fields, name)
	}
	cloned := deepCloneRecords(record)
	for name, rows := range childRows {
		cloned.Fields[name] = shallowCopyListValue(rows)
	}
	return cloned
}

// seen holds the lists and maps that value is in. One that holds itself is cut
// off where it is met again, as in every other deep copy.
func deepCloneElements(value Value, seen map[uint64]bool) Value {
	value.jsonGeneratorBuffer = nil
	isList, isMap := value.Kind == ValueList && value.Coll.GetList() != nil, value.Kind == ValueMap && value.Coll.GetMap() != nil
	if !isList && !isMap || seen[value.Ref] {
		return cloneValueOnce(value, seen, make(map[uint64]Value), false)
	}
	if value.Ref != 0 {
		seen[value.Ref] = true
		defer delete(seen, value.Ref)
	}
	bare := value
	if isList {
		bare.SetList(make([]Value, len(value.Coll.GetList())))
		out := cloneValue(bare)
		for i, element := range value.Coll.GetList() {
			out.Coll.GetList()[i] = deepCloneElements(element, seen)
		}
		return out
	}
	bare.SetMap(make(map[string]Value, len(value.Coll.GetMap())))
	out := cloneValue(bare)
	for key, element := range value.Coll.GetMap() {
		out.Coll.GetMap()[key] = deepCloneElements(element, seen)
	}
	return out
}

// cloneValueOnce keeps in copies the copy of each object by the Ref of the
// original. Without copies an object held twice becomes two, and one that holds
// itself is cut off where it is met again.
func cloneValueOnce(value Value, seen map[uint64]bool, copies map[uint64]Value, display bool) Value {
	value = value.currentMapKeySet()
	if display {
		value.Type = triggerDisplayName(value.Type)
		value.Static = triggerDisplayName(value.Static)
		value.Runtime = triggerDisplayName(value.Runtime)
		value.Fields = displayFields(value.Fields)
	}
	out := value
	out.detachOptionalCheck()
	out.jsonGeneratorBuffer = nil
	out.setPrimitive(clonePrimitiveSetState(value.Coll.getPrimitive()))
	out.mapKeySetSource = nil
	out.setKeyHashes(nil)
	switch value.Kind {
	case ValueObject, ValueList, ValueSet, ValueMap:
		if value.Ref != 0 {
			if copied, ok := copies[value.Ref]; ok {
				copied.Static, copied.Runtime = value.Static, value.Runtime
				return copied
			}
			if seen[value.Ref] {
				if preserveRepeatedCloneReference(value) {
					return value
				}
				// A new identity: a write to the cut off holder must not reach
				// the original.
				out.Ref = newValueRef()
				if out.Fields = nil; value.Kind == ValueObject {
					out.Fields = make(map[string]Value)
				}
				out.SetMap(nil)
				out.SetMapKeys(nil)
				out.SetList(nil)
				out.SetSet(nil)
				out.setHashes(nil)
				return out
			}
			seen[value.Ref] = true
			defer delete(seen, value.Ref)
		}
		out.Ref = newValueRef()
	}
	if value.Fields != nil {
		out.Fields = make(map[string]Value, len(value.Fields))
		if copies != nil && value.Kind == ValueObject && value.Ref != 0 {
			copies[value.Ref] = out
		}
		for name, child := range value.Fields {
			out.Fields[name] = cloneValueOnce(child, seen, copies, display)
		}
	}
	out.Coll = out.emptied(value.Coll)
	if value.Coll.GetMap() != nil {
		for name, child := range value.Coll.GetMap() {
			out.Coll.GetMap()[name] = cloneValueOnce(child, seen, copies, display)
		}
	}
	if value.Coll.GetMapKeys() != nil {
		for name, child := range value.Coll.GetMapKeys() {
			out.Coll.GetMapKeys()[name] = cloneValueOnce(child, seen, copies, display)
		}
	}
	if value.Coll.GetList() != nil {
		for i, child := range value.Coll.GetList() {
			out.Coll.GetList()[i] = cloneValueOnce(child, seen, copies, display)
		}
	}
	if value.Coll.GetSet() != nil {
		for i, child := range value.Coll.GetSet() {
			out.Coll.GetSet()[i] = cloneValueOnce(child, seen, copies, display)
		}
	}
	if display && out.Kind == ValueMap {
		out.SetMap(value.mapEntriesForDisplay(out.Coll.GetMap(), out.Coll.GetMapKeys(), out.Coll.GetMapOrder()))
	}
	if out.Type == "JSONParser" && out.Fields["tokens"].Type == jsonParserPackedType {
		tokens := out.Fields["tokens"]
		data := []byte(tokens.Text)
		for i := 0; i < int(tokens.Int); i++ {
			ref := newValueRef()
			if len(data) > 0 {
				encodingbinary.LittleEndian.PutUint64(data[i*jsonParserPackedHeader+80:], ref)
			}
		}
		tokens.Text = string(data)
		out.Fields["tokens"] = tokens
		cleared := out.Fields["lastClearedToken"]
		cleared.Runtime = ""
		out.Fields["lastClearedToken"] = cleared
	}

	bindPrimitiveSetCloneState(value, &out)
	return out
}

func preserveRepeatedCloneReference(value Value) bool {
	if value.Kind != ValueObject {
		return false
	}
	if _, ok := value.Fields["__gladeStubProvider"]; ok {
		return true
	}
	return false
}
