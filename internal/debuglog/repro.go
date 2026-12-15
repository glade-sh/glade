package debuglog

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/apexlog"
)

type reproEntryPoint struct {
	Namespace string
	ClassName string
	Method    string
	// Line is the source line a stack frame recorded inside Method, or 0. It
	// selects the overload the frame ran.
	Line int
	// Signed reports that the log recorded the parameter list, as METHOD_ENTRY
	// does; Arity is then its parameter count and selects the overload.
	Signed bool
	Arity  int
}

type reproSetupObject struct {
	ObjectName string
	Rows       int
	Fields     map[string]string
	Evidence   string
}

type reproDML struct {
	Operation string
	Object    string
	Rows      int
	Evidence  string
}

type ReplayPlan struct {
	Source       string              `json:"source"`
	EntryPoint   ReplayEntryPoint    `json:"entryPoint"`
	SetupObjects []ReplaySetupObject `json:"setupObjects,omitempty"`
	Warnings     []string            `json:"warnings,omitempty"`
}

type ReplayOptions struct {
	MinConfidence float64
	EntryIndex    int
	UseEntryIndex bool
	SourceIndex   SourceIndex
}

type ReplayEntryPoint struct {
	Namespace string `json:"namespace,omitempty"`
	ClassName string `json:"className,omitempty"`
	Method    string `json:"method,omitempty"`
}

type ReplaySetupObject struct {
	ObjectName string            `json:"objectName"`
	Rows       int               `json:"rows"`
	Fields     map[string]string `json:"fields,omitempty"`
	Evidence   string            `json:"evidence,omitempty"`
}

func SynthesizeReplay(annotated AnnotatedLog, minConfidence float64) (ReplayPlan, error) {
	return SynthesizeReplayWithOptions(annotated, ReplayOptions{MinConfidence: minConfidence})
}

func SynthesizeReplayWithOptions(annotated AnnotatedLog, opts ReplayOptions) (ReplayPlan, error) {
	if len(annotated.Log.Entries) == 0 && len(annotated.Entries) == 0 {
		return ReplayPlan{}, errors.New("cannot synthesize replay from an empty log")
	}
	minConfidence := opts.MinConfidence
	if minConfidence <= 0 {
		minConfidence = 0.5
	}
	useAnonymous := !opts.UseEntryIndex && strings.TrimSpace(annotated.Log.AnonymousApex) != ""
	var callable func(reproEntryPoint) bool
	if sourceIndexHasMethods(opts.SourceIndex) {
		callable = func(point reproEntryPoint) bool {
			return replayEntryPointLocation(opts.SourceIndex, point, minConfidence).File != ""
		}
	}
	entryPoint := inferEntryPoint(annotated, opts.SourceIndex, callable)
	if opts.UseEntryIndex {
		// A selection replays only its own call. The captured Execute
		// Anonymous body can hold sibling statements the selection excludes.
		selected, err := selectedReplayEntryPoint(annotated, opts.EntryIndex, nil, opts.SourceIndex, minConfidence)
		if err != nil {
			return ReplayPlan{}, err
		}
		entryPoint = selected
	} else if !useAnonymous {
		if !sourceIndexHasMethods(opts.SourceIndex) {
			return ReplayPlan{}, errors.New("replay requires a local source index")
		}
		if replayEntryPointLocation(opts.SourceIndex, entryPoint, minConfidence).File == "" {
			return ReplayPlan{}, errors.New("replay entry point is not backed by a callable local zero-argument static method")
		}
	}
	setups := inferSetupObjects(annotated)
	warnings := replayWarnings(annotated, entryPoint, setups)

	var b strings.Builder
	if useAnonymous {
		fmt.Fprintln(&b, annotated.Log.AnonymousApex)
	}
	fmt.Fprintf(&b, "// Replay source synthesized from an Apex debug log.\n")
	fmt.Fprintf(&b, "// Source matching threshold: %.2f\n", minConfidence)
	for _, warning := range warnings {
		fmt.Fprintf(&b, "// Warning: %s\n", warning)
	}
	if useAnonymous {
		fmt.Fprintf(&b, "// Replay uses the Execute Anonymous source captured in the log.\n")
		if len(setups) > 0 {
			fmt.Fprintf(&b, "// Setup evidence is reported in JSON but not executed because query-derived rows can be incomplete.\n")
		}
	} else if len(setups) > 0 {
		fmt.Fprintf(&b, "\n")
		for _, setup := range setups {
			writeSetupObjectWithIndent(&b, setup, "")
		}
		fmt.Fprintf(&b, "\n")
	}
	if useAnonymous {
		// The captured anonymous body is the entry point.
	} else if entryPoint.ClassName == "" || entryPoint.Method == "" {
		fmt.Fprintf(&b, "// Fill in the entry point. The log did not include CODE_UNIT_STARTED or stack frames.\n")
		fmt.Fprintf(&b, "System.assert(true);\n")
	} else {
		fmt.Fprintf(&b, "%s;\n", entryPointCall(entryPoint))
	}

	return ReplayPlan{
		Source:       b.String(),
		EntryPoint:   ReplayEntryPoint{Namespace: entryPoint.Namespace, ClassName: entryPoint.ClassName, Method: entryPoint.Method},
		SetupObjects: replaySetupObjects(setups),
		Warnings:     warnings,
	}, nil
}

// SynthesizeTest creates a best-effort Apex test class from annotated subscriber
// log evidence. It favors concrete log-backed setup and fill-in comments where
// the log does not contain enough shape to produce exact Apex.
func SynthesizeTest(annotated AnnotatedLog, minConfidence float64) (string, error) {
	if len(annotated.Log.Entries) == 0 && len(annotated.Entries) == 0 {
		return "", errors.New("cannot synthesize repro from an empty log")
	}
	entryPoint := inferEntryPoint(annotated, SourceIndex{}, nil)
	className := reproClassName(entryPoint)
	setups := inferSetupObjects(annotated)
	dml := inferDML(annotated)
	exception := firstException(annotated)

	var b strings.Builder
	apiVersion := strings.TrimSpace(annotated.Log.APIVersion)
	if apiVersion == "" {
		apiVersion = "unknown"
	}
	fmt.Fprintf(&b, "/**\n")
	fmt.Fprintf(&b, " * Test synthesized from subscriber debug log.\n")
	fmt.Fprintf(&b, " * API Version: %s\n", apiVersion)
	fmt.Fprintf(&b, " * Source matching threshold: %.2f\n", minConfidence)
	fmt.Fprintf(&b, " */\n")
	fmt.Fprintf(&b, "@IsTest\n")
	fmt.Fprintf(&b, "private class %s {\n", className)

	if len(setups) > 0 {
		fmt.Fprintf(&b, "    @TestSetup\n")
		fmt.Fprintf(&b, "    static void setup() {\n")
		for _, setup := range setups {
			writeSetupObject(&b, setup)
		}
		fmt.Fprintf(&b, "    }\n\n")
	}

	fmt.Fprintf(&b, "    @IsTest\n")
	fmt.Fprintf(&b, "    static void reproEntryPoint() {\n")
	if entryPoint.ClassName == "" || entryPoint.Method == "" {
		fmt.Fprintf(&b, "        // Fill in the entry point. The log did not include CODE_UNIT_STARTED or stack frames.\n")
		fmt.Fprintf(&b, "        System.assert(true);\n")
	} else if exception != nil {
		fmt.Fprintf(&b, "        Test.startTest();\n")
		fmt.Fprintf(&b, "        try {\n")
		fmt.Fprintf(&b, "            %s;\n", entryPointCall(entryPoint))
		fmt.Fprintf(&b, "            System.assert(false, %s);\n", apexString("subscriber log raised "+exception.Data.ExceptionType))
		fmt.Fprintf(&b, "        } catch (Exception e) {\n")
		fmt.Fprintf(&b, "            // subscriber.log:%d %s %s\n", exception.Line, exception.Kind, strings.TrimSpace(exception.Data.ExceptionType))
		fmt.Fprintf(&b, "            // Remove try/catch after the product code handles this path.\n")
		if exception.Data.ExceptionType != "" {
			fmt.Fprintf(&b, "            System.assertEquals(%s, e.getTypeName());\n", apexString(exception.Data.ExceptionType))
		}
		if exception.Data.ExceptionText != "" {
			fmt.Fprintf(&b, "            System.assert(e.getMessage().contains(%s));\n", apexString(shortExceptionText(exception.Data.ExceptionText)))
		}
		fmt.Fprintf(&b, "        }\n")
		fmt.Fprintf(&b, "        Test.stopTest();\n")
	} else {
		fmt.Fprintf(&b, "        Test.startTest();\n")
		fmt.Fprintf(&b, "        %s;\n", entryPointCall(entryPoint))
		fmt.Fprintf(&b, "        Test.stopTest();\n")
		fmt.Fprintf(&b, "        // subscriber log shows no exception for this entry point.\n")
		fmt.Fprintf(&b, "        System.assert(true);\n")
	}

	for _, d := range dml {
		writeDMLAssertion(&b, d)
	}
	fmt.Fprintf(&b, "    }\n")
	fmt.Fprintf(&b, "}\n")
	return b.String(), nil
}

func replaySetupObjects(setups []reproSetupObject) []ReplaySetupObject {
	out := make([]ReplaySetupObject, 0, len(setups))
	for _, setup := range setups {
		fields := make(map[string]string, len(setup.Fields))
		for key, value := range setup.Fields {
			fields[key] = value
		}
		out = append(out, ReplaySetupObject{
			ObjectName: setup.ObjectName,
			Rows:       setup.Rows,
			Fields:     fields,
			Evidence:   setup.Evidence,
		})
	}
	return out
}

func replayWarnings(annotated AnnotatedLog, entryPoint reproEntryPoint, setups []reproSetupObject) []string {
	var warnings []string
	if entryPoint.ClassName == "" || entryPoint.Method == "" {
		warnings = append(warnings, "entry point could not be inferred; capture Apex Code at DEBUG or higher")
	}
	if len(setups) == 0 {
		warnings = append(warnings, "no setup data could be inferred; capture Database at INFO or higher")
	}
	if !logContainsKind(annotated.Log.Entries, "METHOD_ENTRY") {
		warnings = append(warnings, "log has no METHOD_ENTRY detail; capture Apex Code at FINER or FINEST for better call-stack replay")
	}
	return warnings
}

func logContainsKind(entries []apexlog.Entry, kind string) bool {
	needle := "|" + kind
	for _, entry := range entries {
		if string(entry.Kind) == kind || strings.Contains(entry.Raw, needle) {
			return true
		}
	}
	return false
}

// inferEntryPoint returns the first replay candidate the local source can
// call. Candidates are ordered by how directly the log names the entry: the
// code unit, the frames of a thrown exception from the failing frame outward,
// the method entries in recorded order, then the frames of the fatal stack.
// A recorded METHOD_ENTRY is the caller the transaction went through, so a
// callable frame deeper in the fatal stack never displaces it; the fatal stack
// serves logs that record no usable method entry. A frame or entry that needs
// arguments yields to the next candidate; with no callable candidate the
// first one is reported.
func inferEntryPoint(annotated AnnotatedLog, index SourceIndex, callable func(reproEntryPoint) bool) reproEntryPoint {
	var first reproEntryPoint
	found := false
	accept := func(point reproEntryPoint) bool {
		if point.ClassName == "" || point.Method == "" {
			return false
		}
		if !found {
			first, found = point, true
		}
		return callable == nil || callable(point)
	}
	for i, entry := range annotated.Log.Entries {
		if entry.Kind != apexlog.EntryCodeUnitStarted {
			continue
		}
		if point := codeUnitEntryPoint(annotated.Log.Entries[i:], index); accept(point) {
			return point
		}
	}
	stackEntry := func(kind apexlog.EntryKind) (reproEntryPoint, bool) {
		for _, entry := range annotated.Log.Entries {
			if entry.Kind != kind {
				continue
			}
			if point, ok := entryPointFromStack(entry.Data.StackFrames, accept, true); ok {
				return point, true
			}
		}
		return reproEntryPoint{}, false
	}
	if point, ok := stackEntry(apexlog.EntryExceptionThrown); ok {
		return point
	}
	owners := enclosingReplayFrames(annotated.Log.Entries)
	for i, entry := range annotated.Log.Entries {
		if entry.Kind != apexlog.EntryMethodEntry {
			continue
		}
		point := parseMethodEntryPoint(entry.Raw)
		if strings.EqualFold(point.ClassName, point.Method) {
			continue
		}
		if owner := owners[i]; owner >= 0 {
			caller := annotated.Log.Entries[owner]
			switch caller.Kind {
			case apexlog.EntryMethodEntry:
				if parseMethodEntryPoint(caller.Raw).sameMethod(point) {
					continue
				}
			case apexlog.EntryCodeUnitStarted:
				unit := parseCodeUnitPoint(caller.Data.CodeUnit)
				if point.Signed && unit.matchesMethod(point) && len(unit.methodsAtLine(index, entry.Data.SourceLine)) > 0 {
					continue
				}
			}
		}
		if accept(point) {
			return point
		}
	}
	// A fatal frame records no signature, so it is a candidate only when the
	// local source can confirm a callable overload holds its line.
	if callable != nil {
		if point, ok := stackEntry(apexlog.EntryFatalError); ok {
			return point
		}
	}
	return first
}

// enclosingReplayFrames identifies the activation that owns each execution row.
// A code unit or system call masks the enclosing Apex method until it returns.
func enclosingReplayFrames(entries []apexlog.Entry) []int {
	startForExit := map[apexlog.EntryKind]apexlog.EntryKind{
		apexlog.EntryCodeUnitFinished: apexlog.EntryCodeUnitStarted,
		apexlog.EntryMethodExit:       apexlog.EntryMethodEntry,
		apexlog.EntryConstructorExit:  apexlog.EntryConstructorEntry,
		apexlog.EntrySystemMethodExit: apexlog.EntrySystemMethodEntry,
	}
	frames := make([]int, len(entries))
	var stack []int
	for i, entry := range entries {
		frames[i] = -1
		if len(stack) > 0 {
			frames[i] = stack[len(stack)-1]
		}
		switch entry.Kind {
		case apexlog.EntryCodeUnitStarted, apexlog.EntryMethodEntry, apexlog.EntryConstructorEntry, apexlog.EntrySystemMethodEntry:
			stack = append(stack, i)
		case apexlog.EntryCodeUnitFinished, apexlog.EntryMethodExit, apexlog.EntryConstructorExit, apexlog.EntrySystemMethodExit:
			for j := len(stack) - 1; j >= 0; j-- {
				kind := entries[stack[j]].Kind
				if kind == startForExit[entry.Kind] {
					stack = stack[:j]
					break
				}
				if kind == apexlog.EntryCodeUnitStarted {
					break
				}
			}
		case apexlog.EntryExecutionStarted, apexlog.EntryExecutionFinished:
			stack = stack[:0]
		case apexlog.EntryUserDebug:
			if frames[i] >= 0 {
				owner := entries[frames[i]]
				method, _, _ := strings.Cut(owner.Data.MethodSymbol, "(")
				if owner.Kind == apexlog.EntrySystemMethodEntry && strings.EqualFold(method, "System.debug") {
					// System.debug emits USER_DEBUG on behalf of its Apex caller.
					frames[i] = frames[frames[i]]
				}
			}
		}
	}
	return frames
}

// selectedReplayEntryPoint resolves the call that replaying one log row runs.
// The editor action and the CLI both decide through it, so they agree.
func selectedReplayEntryPoint(annotated AnnotatedLog, entryIndex int, frames []int, index SourceIndex, minConfidence float64) (reproEntryPoint, error) {
	callable := func(point reproEntryPoint) bool {
		return replayEntryPointLocation(index, point, minConfidence).File != ""
	}
	selected, ok := inferEntryPointAtEntry(annotated, entryIndex, frames, index, callable)
	if !ok {
		return reproEntryPoint{}, fmt.Errorf("log entry %d is not replayable", entryIndex)
	}
	if !sourceIndexHasMethods(index) {
		return reproEntryPoint{}, fmt.Errorf("log entry %d is not replayable without a local source index", entryIndex)
	}
	if !callable(selected) {
		return reproEntryPoint{}, fmt.Errorf("log entry %d is not replayable from local source", entryIndex)
	}
	return selected, nil
}

func inferEntryPointAtEntry(annotated AnnotatedLog, entryIndex int, frames []int, index SourceIndex, stackCallable func(reproEntryPoint) bool) (reproEntryPoint, bool) {
	if entryIndex < 0 || entryIndex >= len(annotated.Log.Entries) {
		return reproEntryPoint{}, false
	}
	entry := annotated.Log.Entries[entryIndex]
	switch entry.Kind {
	case apexlog.EntryCodeUnitStarted:
		point := codeUnitEntryPoint(annotated.Log.Entries[entryIndex:], index)
		return point, point.ClassName != "" && point.Method != ""
	case apexlog.EntryMethodEntry, apexlog.EntryConstructorEntry:
		point := parseMethodEntryPoint(entry.Raw)
		if point.ClassName != "" && point.Method != "" && !strings.EqualFold(point.ClassName, point.Method) {
			return point, true
		}
	case apexlog.EntryExceptionThrown, apexlog.EntryFatalError:
		return entryPointFromStack(entry.Data.StackFrames, stackCallable, false)
	}
	switch entry.Kind {
	case apexlog.EntryUserDebug, apexlog.EntryStatementExecute:
	default:
		return reproEntryPoint{}, false
	}
	if frames == nil {
		frames = enclosingReplayFrames(annotated.Log.Entries[:entryIndex+1])
	}
	if frame := frames[entryIndex]; frame >= 0 {
		owner := annotated.Log.Entries[frame]
		switch owner.Kind {
		case apexlog.EntryMethodEntry:
			point := parseMethodEntryPoint(owner.Raw)
			if !point.Signed {
				point.Line = entry.Data.SourceLine
			}
			return point, point.Method != "" && !strings.EqualFold(point.ClassName, point.Method)
		case apexlog.EntryCodeUnitStarted:
			// The annotation may link a namespaced symbol to an unqualified
			// checkout. Only the identity recorded in the log can justify replay.
			if entryIndex < len(annotated.Entries) && annotated.Entries[entryIndex].Best.Symbol != "" {
				point := parseCodeUnitPoint(owner.Data.CodeUnit)
				point.Line = entry.Data.SourceLine
				return point, point.Method != "" && !strings.EqualFold(point.ClassName, point.Method)
			}
			return reproEntryPoint{}, false
		case apexlog.EntryConstructorEntry, apexlog.EntrySystemMethodEntry:
			return reproEntryPoint{}, false
		}
	}
	if entryIndex < len(annotated.Entries) {
		candidate := annotated.Entries[entryIndex].Best
		ns, typ, method := parseMethodEntrySymbol("|METHOD_ENTRY|" + candidate.Symbol)
		if typ != "" && method != "" && !strings.EqualFold(typ, method) {
			return reproEntryPoint{Namespace: ns, ClassName: typ, Method: method, Line: entry.Data.SourceLine}, true
		}
	}
	return reproEntryPoint{}, false
}

func pointFromStackFrame(frame apexlog.StackFrame) reproEntryPoint {
	return reproEntryPoint{Namespace: frame.Namespace, ClassName: frame.Class, Method: frame.Method, Line: frame.Line}
}

func entryPointFromStack(frames []apexlog.StackFrame, accept func(reproEntryPoint) bool, automatic bool) (reproEntryPoint, bool) {
	for i, frame := range frames {
		point := pointFromStackFrame(frame)
		if automatic && i+1 < len(frames) && point.sameMethod(pointFromStackFrame(frames[i+1])) {
			// Replaying a direct same-name callee would bypass its caller's overload.
			continue
		}
		if point.ClassName != "" && point.Method != "" && (accept == nil || accept(point)) {
			return point, true
		}
	}
	return reproEntryPoint{}, false
}

func parseCodeUnitPoint(symbol string) reproEntryPoint {
	ns, typ, method := parseCodeUnitSymbol(symbol)
	return reproEntryPoint{Namespace: ns, ClassName: typ, Method: method}
}

func (unit reproEntryPoint) matchesMethod(candidate reproEntryPoint) bool {
	if candidate.Namespace == "" {
		candidate.Namespace = unit.Namespace
	}
	return unit.sameMethod(candidate)
}

func (point reproEntryPoint) sameMethod(other reproEntryPoint) bool {
	return strings.EqualFold(point.ClassName, other.ClassName) && strings.EqualFold(point.Method, other.Method) &&
		strings.EqualFold(point.Namespace, other.Namespace)
}

// methodBySymbol returns a fresh slice, so filtering it preserves the index.
func (point reproEntryPoint) methodsAtLine(index SourceIndex, line int) []sourceMethod {
	methods := methodBySymbol(index, point.Namespace, point.ClassName, point.Method)
	return slices.DeleteFunc(methods, func(m sourceMethod) bool {
		return m.StartLine <= 0 || line < m.StartLine || line > m.EndLine
	})
}

// A code unit can name a method without identifying its overload. Use the
// signature or source line recorded for that method within the same unit.
func codeUnitEntryPoint(entries []apexlog.Entry, index SourceIndex) reproEntryPoint {
	point := parseCodeUnitPoint(entries[0].Data.CodeUnit)
	if point.ClassName == "" || point.Method == "" {
		return point
	}
	evidence := point
	depth := 0
	nestedUnits := 0
	for _, entry := range entries[1:] {
		switch entry.Kind {
		case apexlog.EntryExecutionStarted, apexlog.EntryExecutionFinished:
			return evidence
		case apexlog.EntryCodeUnitStarted:
			nestedUnits++
			continue
		case apexlog.EntryCodeUnitFinished:
			if nestedUnits == 0 {
				return evidence
			}
			nestedUnits--
			continue
		}
		if nestedUnits > 0 {
			continue
		}
		switch entry.Kind {
		case apexlog.EntryMethodExit, apexlog.EntryConstructorExit:
			if depth > 0 {
				depth--
			}
		case apexlog.EntryMethodEntry, apexlog.EntryConstructorEntry:
			depth++
			if depth > 1 || entry.Kind != apexlog.EntryMethodEntry {
				continue
			}
			candidate := parseMethodEntryPoint(entry.Raw)
			if candidate.Signed && point.matchesMethod(candidate) {
				// METHOD_ENTRY records the caller's line and the callee's
				// signature. A call from this unit's own overload identifies
				// the outer activation by its call site.
				if len(point.methodsAtLine(index, entry.Data.SourceLine)) > 0 {
					if evidence.Line == 0 {
						evidence.Line = entry.Data.SourceLine
					}
				} else if evidence.Line == 0 {
					candidate.Namespace = point.Namespace
					// This entry identifies the outer overload. An unsigned
					// stack frame can share its line with another overload.
					return candidate
				}
			}
		case apexlog.EntryStatementExecute, apexlog.EntryUserDebug:
			// A row the unit runs itself lies inside the overload it entered.
			if depth == 0 && evidence.Line == 0 && len(point.methodsAtLine(index, entry.Data.SourceLine)) > 0 {
				evidence.Line = entry.Data.SourceLine
			}
		case apexlog.EntryExceptionThrown, apexlog.EntryFatalError:
			var outer reproEntryPoint
			count := 0
			for _, frame := range entry.Data.StackFrames {
				candidate := pointFromStackFrame(frame)
				if frame.Line > 0 && point.matchesMethod(candidate) {
					outer = candidate
					count++
				}
			}
			outer.Namespace = point.Namespace
			// Of multiple same-name activations, the outermost frame ran the unit.
			if count > 1 {
				return outer
			}
			if count == 1 && evidence.Line == 0 {
				evidence = outer
			}
		}
	}
	return evidence
}

func sourceIndexHasMethods(index SourceIndex) bool {
	return len(index.methods) > 0 || len(index.methodsBySymbol) > 0
}

func replayEntryPointLocation(index SourceIndex, entry reproEntryPoint, minConfidence float64) EditorLocation {
	if entry.ClassName == "" || entry.Method == "" {
		return EditorLocation{}
	}
	var methods []sourceMethod
	if entry.Line > 0 {
		methods = entry.methodsAtLine(index, entry.Line)
	}
	if len(methods) == 0 {
		methods = methodBySymbol(index, entry.Namespace, entry.ClassName, entry.Method)
	}
	if !entry.Signed && len(methods) > 1 {
		// Without a signature, the recorded line must identify one overload.
		return EditorLocation{}
	}
	for _, method := range methods {
		// A recorded signature names the overload with that parameter count.
		if entry.Signed && method.ParameterCount != entry.Arity {
			continue
		}
		if !sourceMethodCanReplay(method) {
			continue
		}
		location := EditorLocation{
			File:       method.File,
			Line:       method.StartLine,
			Symbol:     methodSymbol(method.Namespace, method.TypeName, method.Name),
			Reason:     "replay entry point",
			Confidence: 0.9,
		}
		if locationMeetsConfidence(location, minConfidence) {
			return location
		}
	}
	return EditorLocation{}
}

func sourceMethodCanReplay(method sourceMethod) bool {
	if method.File == "" || method.ParameterCount != 0 {
		return false
	}
	if strings.EqualFold(method.TypeName, method.Name) {
		return false
	}
	return method.PublicStatic && !method.TestOnly
}

func parseMethodEntrySymbol(raw string) (namespace, typeName, methodName string) {
	point := parseMethodEntryPoint(raw)
	return point.Namespace, point.ClassName, point.Method
}

// parseMethodEntryPoint reads the method a METHOD_ENTRY or CONSTRUCTOR_ENTRY
// line names, with the parameter count of its recorded signature.
func parseMethodEntryPoint(raw string) reproEntryPoint {
	if !strings.Contains(raw, "|METHOD_ENTRY|") && !strings.Contains(raw, "|CONSTRUCTOR_ENTRY|") {
		return reproEntryPoint{}
	}
	parts := strings.Split(raw, "|")
	if len(parts) < 3 {
		return reproEntryPoint{}
	}
	symbol := strings.TrimSpace(parts[len(parts)-1])
	var point reproEntryPoint
	if open := strings.Index(symbol, "("); open >= 0 {
		if end := strings.LastIndex(symbol, ")"); end > open {
			point.Signed = true
			point.Arity = signatureArity(symbol[open+1 : end])
		}
		symbol = strings.TrimSpace(symbol[:open])
	}
	point.Namespace, point.ClassName, point.Method = parseCodeUnitSymbol(symbol)
	return point
}

// signatureArity counts the comma-separated parameter types of a signature,
// ignoring commas inside generic type arguments.
func signatureArity(params string) int {
	if strings.TrimSpace(params) == "" {
		return 0
	}
	count, depth := 1, 0
	for _, r := range params {
		switch r {
		case '<':
			depth++
		case '>':
			depth--
		case ',':
			if depth == 0 {
				count++
			}
		}
	}
	return count
}

func reproClassName(entry reproEntryPoint) string {
	base := sanitizeApexIdentifier(entry.ClassName) + titleIdentifier(entry.Method) + "ReproTest"
	if strings.Trim(base, "ReproTest") == "" || base == "ReproTest" {
		return "SubscriberLogReproTest"
	}
	return base
}

func inferSetupObjects(annotated AnnotatedLog) []reproSetupObject {
	byObject := make(map[string]reproSetupObject)
	for i, entry := range annotated.Log.Entries {
		if entry.Kind != apexlog.EntrySOQLExecuteBegin || strings.TrimSpace(entry.Data.SOQLQuery) == "" {
			continue
		}
		objectName, fields := parseSetupFromSOQL(entry.Data.SOQLQuery)
		if objectName == "" {
			continue
		}
		rows := entry.Data.SOQLRows
		if rows <= 0 {
			rows = followingSOQLRows(annotated.Log.Entries, i)
		}
		if rows <= 0 {
			rows = 1
		}
		key := strings.ToLower(objectName)
		current := byObject[key]
		if current.ObjectName == "" {
			current = reproSetupObject{ObjectName: objectName, Fields: make(map[string]string), Rows: rows, Evidence: fmt.Sprintf("subscriber.log:%d %s", entry.Line, entry.Kind)}
		}
		if rows > current.Rows {
			current.Rows = rows
		}
		for field, value := range fields {
			current.Fields[field] = value
		}
		byObject[key] = current
	}
	out := make([]reproSetupObject, 0, len(byObject))
	for _, setup := range byObject {
		out = append(out, setup)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].ObjectName) < strings.ToLower(out[j].ObjectName)
	})
	return out
}

func followingSOQLRows(entries []apexlog.Entry, start int) int {
	for i := start + 1; i < len(entries); i++ {
		switch entries[i].Kind {
		case apexlog.EntrySOQLExecuteEnd:
			return entries[i].Data.SOQLRows
		case apexlog.EntrySOQLExecuteBegin, apexlog.EntryCodeUnitFinished:
			return 0
		}
	}
	return 0
}

func inferDML(annotated AnnotatedLog) []reproDML {
	out := make([]reproDML, 0)
	for _, entry := range annotated.Log.Entries {
		if entry.Kind != apexlog.EntryDMLBegin {
			continue
		}
		objectName := strings.TrimSpace(entry.Data.DMLType)
		if objectName == "" {
			continue
		}
		rows := entry.Data.DMLRows
		if rows <= 0 {
			rows = 1
		}
		out = append(out, reproDML{
			Operation: strings.TrimSpace(entry.Data.DMLOperation),
			Object:    objectName,
			Rows:      rows,
			Evidence:  fmt.Sprintf("subscriber.log:%d %s", entry.Line, entry.Kind),
		})
	}
	return out
}

func firstException(annotated AnnotatedLog) *apexlog.Entry {
	for i := range annotated.Log.Entries {
		entry := &annotated.Log.Entries[i]
		if entry.Kind == apexlog.EntryExceptionThrown || entry.Kind == apexlog.EntryFatalError {
			return entry
		}
	}
	return nil
}

func writeSetupObject(b *strings.Builder, setup reproSetupObject) {
	writeSetupObjectWithIndent(b, setup, "        ")
}

func writeSetupObjectWithIndent(b *strings.Builder, setup reproSetupObject, indent string) {
	fmt.Fprintf(b, "%s// %s\n", indent, setup.Evidence)
	fmt.Fprintf(b, "%sList<%s> setup_%sRows = new List<%s>();\n", indent, setup.ObjectName, lowerIdentifier(setup.ObjectName), setup.ObjectName)
	rows := setup.Rows
	if rows <= 0 {
		rows = 1
	}
	for i := 1; i <= rows; i++ {
		fmt.Fprintf(b, "%ssetup_%sRows.add(new %s(%s));\n", indent, lowerIdentifier(setup.ObjectName), setup.ObjectName, constructorFields(setup.ObjectName, setup.Fields, i))
	}
	fmt.Fprintf(b, "%sinsert setup_%sRows;\n", indent, lowerIdentifier(setup.ObjectName))
}

func writeDMLAssertion(b *strings.Builder, d reproDML) {
	varName := lowerIdentifier(d.Object) + "Rows"
	fmt.Fprintf(b, "\n")
	fmt.Fprintf(b, "        // %s %s %s rows=%d\n", d.Evidence, strings.ToLower(d.Operation), d.Object, d.Rows)
	fmt.Fprintf(b, "        List<%s> %s = [SELECT Id FROM %s];\n", d.Object, varName, d.Object)
	fmt.Fprintf(b, "        System.assert(%s.size() >= %d, 'expected subscriber DML rows for %s');\n", varName, d.Rows, d.Object)
}

func entryPointCall(entry reproEntryPoint) string {
	className := strings.TrimSpace(entry.ClassName)
	if entry.Namespace != "" && !strings.Contains(className, ".") {
		className = strings.TrimSpace(entry.Namespace) + "." + className
	}
	return className + "." + strings.TrimSpace(entry.Method) + "()"
}

func parseSetupFromSOQL(query string) (string, map[string]string) {
	objectName := canonicalObjectName(parseFromObject(query))
	fields := parseEqualityFilters(query)
	return objectName, fields
}

func canonicalObjectName(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	parts := strings.Split(value, "__")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "__")
}

var equalityFilterRe = regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_]*)\s*=\s*'((?:[^']|'')*)'`)

func parseEqualityFilters(query string) map[string]string {
	out := make(map[string]string)
	whereIndex := strings.Index(strings.ToLower(query), " where ")
	if whereIndex < 0 {
		return out
	}
	where := query[whereIndex+7:]
	for _, match := range equalityFilterRe.FindAllStringSubmatch(where, -1) {
		if len(match) != 3 {
			continue
		}
		field := strings.TrimSpace(match[1])
		value := strings.ReplaceAll(match[2], "''", "'")
		if field != "" {
			out[field] = value
		}
	}
	return out
}

func constructorFields(objectName string, fields map[string]string, index int) string {
	merged := make(map[string]string, len(fields)+1)
	for field, value := range fields {
		merged[field] = value
	}
	if strings.EqualFold(objectName, "Account") {
		if _, ok := merged["Name"]; !ok {
			merged["Name"] = fmt.Sprintf("Synthetic Account %d", index)
		}
	}
	keys := make([]string, 0, len(merged))
	for key := range merged {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return ""
	}
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		value := merged[key]
		if index > 1 && keyLooksUnique(key) {
			value = value + " " + strconv.Itoa(index)
		}
		parts = append(parts, key+" = "+apexString(value))
	}
	return strings.Join(parts, ", ")
}

func keyLooksUnique(field string) bool {
	return strings.EqualFold(field, "Name") || strings.HasSuffix(strings.ToLower(field), "name")
}

func apexString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "\\'") + "'"
}

func shortExceptionText(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 80 {
		return value
	}
	return value[:80]
}

func sanitizeApexIdentifier(value string) string {
	value = strings.TrimSpace(value)
	var b strings.Builder
	for i, r := range value {
		if i == 0 {
			if unicode.IsLetter(r) || r == '_' {
				b.WriteRune(r)
			}
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String()
}

func titleIdentifier(value string) string {
	value = sanitizeApexIdentifier(value)
	if value == "" {
		return ""
	}
	return strings.ToUpper(value[:1]) + value[1:]
}

func lowerIdentifier(value string) string {
	value = sanitizeApexIdentifier(value)
	if value == "" {
		return "record"
	}
	return strings.ToLower(value[:1]) + value[1:]
}
