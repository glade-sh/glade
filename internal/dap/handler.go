package dap

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/vm"
)

const (
	localsReference  = 1
	staticsReference = 2
	triggerReference = 3
	firstVarRef      = 4
)

type Handler struct {
	stateMu     sync.Mutex
	seqMu       sync.Mutex
	snapshot    Snapshot
	launch      LaunchHandler
	launchCtx   LaunchHandlerContext
	seq         int
	breakpoints map[string][]Breakpoint
	varRefs     map[int]vm.Value
	varRefKeys  map[string]int
	nextVarRef  int
	live        *LiveSession
	events      chan Event
	pending     *pendingLiveSession

	inflightMu  sync.Mutex
	inflightSeq int
	inflight    context.CancelFunc
	// cancelled holds request ids cancelled before they started. disconnected
	// is set once the client has asked to disconnect.
	cancelled    map[int]bool
	disconnected bool
}

type pendingLiveSession struct {
	machine   *vm.VM
	program   ir.Program
	className string
	namedTest bool
	start     func(*vm.VM)
	done      LiveSessionDoneHook
}

type LiveSessionDoneHook func(machine *vm.VM, err error) error

func NewHandler(snapshot Snapshot) *Handler {
	return &Handler{
		snapshot:    snapshot,
		breakpoints: make(map[string][]Breakpoint),
		varRefs:     make(map[int]vm.Value),
		varRefKeys:  make(map[string]int),
		nextVarRef:  firstVarRef,
		events:      make(chan Event, 64),
	}
}

func (h *Handler) Handle(request Request) []any {
	switch request.Command {
	case CommandInitialize:
		return h.withInitializedEvent(request)
	case CommandLaunch, CommandAttach:
		return h.handleLaunch(request)
	case CommandSetBreakpoints:
		return []any{h.handleSetBreakpoints(request)}
	case CommandConfigurationDone:
		return h.handleConfigurationDone(request)
	case CommandThreads:
		threads := h.normalizedThreads()
		return []any{h.success(request, map[string]any{"threads": threads})}
	case CommandStackTrace:
		return []any{h.handleStackTrace(request)}
	case CommandScopes:
		return []any{h.handleScopes(request)}
	case CommandVariables:
		return []any{h.handleVariables(request)}
	case CommandEvaluate:
		return []any{h.handleEvaluate(request)}
	case CommandContinue:
		if live := h.liveSession(); live != nil {
			live.Continue()
		}
		return []any{h.success(request, map[string]any{"allThreadsContinued": true})}
	case CommandNext, CommandStepIn, CommandStepOut:
		if live := h.liveSession(); live != nil {
			switch request.Command {
			case CommandStepIn:
				live.StepIn()
			case CommandStepOut:
				live.StepOut()
			default:
				live.StepOver()
			}
			return []any{h.success(request, nil)}
		}
		return h.withStoppedEvent(request, "step")
	case CommandPause:
		if live := h.liveSession(); live != nil {
			live.Pause()
			return []any{h.success(request, nil)}
		}
		return h.withStoppedEvent(request, "pause")
	case CommandCancel:
		return []any{h.success(request, nil)}
	case CommandDisconnect:
		if live := h.liveSession(); live != nil {
			live.Disconnect()
		}
		return []any{h.success(request, nil), h.event("terminated", nil)}
	default:
		return []any{h.failure(request, fmt.Sprintf("unsupported command %q", request.Command))}
	}
}

func (h *Handler) SuccessResponse(request Request, body any) Response {
	return h.success(request, body)
}

func (h *Handler) FailureResponse(request Request, message string) Response {
	return h.failure(request, message)
}

func (h *Handler) EventMessage(name string, body any) Event {
	return h.event(name, body)
}

func (h *Handler) Events() <-chan Event {
	return h.events
}

func (h *Handler) PublishEvent(event Event) {
	h.events <- event
}

func (h *Handler) PrepareLiveSession(machine *vm.VM, program ir.Program) {
	h.PrepareLiveSessionWithDone(machine, program, nil)
}

func (h *Handler) PrepareLiveSessionWithDone(machine *vm.VM, program ir.Program, done LiveSessionDoneHook) {
	h.PrepareLiveSessionInClassWithDone(machine, program, "", done)
}

func (h *Handler) PrepareLiveSessionInClassWithDone(machine *vm.VM, program ir.Program, className string, done LiveSessionDoneHook) {
	h.PrepareLiveSessionInClassWithHooks(machine, program, className, false, nil, done)
}

// PrepareLiveSessionInClassWithHooks installs request-local resources only when
// execution actually starts, so an abandoned pending launch retains none.
func (h *Handler) PrepareLiveSessionInClassWithHooks(machine *vm.VM, program ir.Program, className string, namedTest bool, start func(*vm.VM), done LiveSessionDoneHook) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	h.pending = &pendingLiveSession{machine: machine, program: program, className: className, namedTest: namedTest, start: start, done: done}
}

func (h *Handler) handleEvaluate(request Request) Response {
	var args struct {
		Expression string `json:"expression"`
	}
	if err := request.DecodeArguments(&args); err != nil {
		return h.failure(request, err.Error())
	}
	h.stateMu.Lock()
	value, ok := evaluateSnapshotExpression(h.snapshot.Vars, h.snapshot.Statics, args.Expression)
	if !ok {
		h.stateMu.Unlock()
		return h.failure(request, fmt.Sprintf("unknown expression %q", args.Expression))
	}
	ref := 0
	if hasChildValues(value) {
		ref = h.variableReferenceLocked("eval."+args.Expression, value)
	}
	h.stateMu.Unlock()
	return h.success(request, map[string]any{
		"result":             previewValue(value),
		"type":               string(value.Kind),
		"variablesReference": ref,
	})
}

func (h *Handler) handleSetBreakpoints(request Request) Response {
	var args struct {
		Source      Source `json:"source"`
		Breakpoints []struct {
			Line   int `json:"line"`
			Column int `json:"column,omitempty"`
		} `json:"breakpoints"`
		Lines []int `json:"lines"`
	}
	if err := request.DecodeArguments(&args); err != nil {
		return h.failure(request, err.Error())
	}
	path := args.Source.Path
	if path == "" {
		path = args.Source.Name
	}
	var points []Breakpoint
	for i, bp := range args.Breakpoints {
		points = append(points, Breakpoint{
			ID:       breakpointID(path, i, bp.Line, bp.Column),
			Verified: bp.Line > 0,
			Source:   &args.Source,
			Line:     bp.Line,
			Column:   bp.Column,
		})
	}
	if len(args.Breakpoints) == 0 {
		for i, line := range args.Lines {
			points = append(points, Breakpoint{
				ID:       breakpointID(path, i, line, 0),
				Verified: line > 0,
				Source:   &args.Source,
				Line:     line,
			})
		}
	}
	h.stateMu.Lock()
	h.breakpoints[path] = points
	h.stateMu.Unlock()
	return h.success(request, map[string]any{"breakpoints": points})
}

func (h *Handler) DebugHooks(onPause func(vm.DebugPause) vm.DebugAction) vm.DebugHooks {
	points := make([]vm.DebugBreakpoint, 0)
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	for path, breakpoints := range h.breakpoints {
		for _, breakpoint := range breakpoints {
			if !breakpoint.Verified {
				continue
			}
			file := path
			if file == "" && breakpoint.Source != nil {
				file = breakpoint.Source.Path
				if file == "" {
					file = breakpoint.Source.Name
				}
			}
			points = append(points, vm.DebugBreakpoint{
				File:   file,
				Line:   breakpoint.Line,
				Column: breakpoint.Column,
			})
		}
	}
	return vm.DebugHooks{Breakpoints: points, OnPause: onPause}
}

func (h *Handler) ExecuteToBreakpoint(machine *vm.VM, program ir.Program) (vm.Result, []Event, error) {
	var events []Event
	hooks := h.DebugHooks(func(pause vm.DebugPause) vm.DebugAction {
		events = append(events, h.ApplyPause(pause))
		return vm.DebugActionStop
	})
	machine.SetDebugHooks(hooks)
	result, err := machine.Execute(program)
	if err != nil {
		var stop *vm.DebugStopError
		if !errors.As(err, &stop) {
			return result, events, err
		}
		return result, events, nil
	}
	return result, events, nil
}

func (h *Handler) ApplyPause(pause vm.DebugPause) Event {
	h.stateMu.Lock()
	h.snapshot = Snapshot{
		Threads: []Thread{{ID: 1, Name: "main"}},
		Frames:  stackFramesFromPause(pause),
		Vars:    isolateSnapshotValues(pause.Vars),
		Statics: isolateSnapshotValues(pause.Statics),
	}
	h.varRefs = make(map[int]vm.Value)
	h.varRefKeys = make(map[string]int)
	h.nextVarRef = firstVarRef
	h.stateMu.Unlock()
	reason := string(pause.Reason)
	if reason == "" {
		reason = "pause"
	}
	return h.event("stopped", map[string]any{
		"reason":            reason,
		"threadId":          1,
		"allThreadsStopped": true,
	})
}

func stackFramesFromPause(pause vm.DebugPause) []StackFrame {
	if len(pause.Stack) == 0 {
		return []StackFrame{stackFrameFromDebugLocation(1, pause.Location)}
	}
	frames := make([]StackFrame, 0, len(pause.Stack))
	for i, frame := range pause.Stack {
		frames = append(frames, StackFrame{
			ID:     i + 1,
			Name:   frame.Symbol,
			Source: sourceFromFile(frame.File),
			Line:   frame.Line,
			Column: frame.Column,
		})
	}
	return frames
}

func stackFrameFromDebugLocation(id int, location vm.DebugLocation) StackFrame {
	return StackFrame{
		ID:     id,
		Name:   location.Symbol,
		Source: sourceFromFile(location.File),
		Line:   location.Line,
		Column: location.Column,
	}
}

func sourceFromFile(file string) *Source {
	if file == "" {
		return &Source{Name: "anonymous.apex"}
	}
	return &Source{Name: filepath.Base(file), Path: file}
}

func (h *Handler) handleStackTrace(request Request) Response {
	var args struct {
		StartFrame int `json:"startFrame"`
		Levels     int `json:"levels"`
	}
	if err := request.DecodeArguments(&args); err != nil {
		return h.failure(request, err.Error())
	}
	frames := h.normalizedFrames()
	start := args.StartFrame
	if start < 0 {
		start = 0
	}
	if start > len(frames) {
		start = len(frames)
	}
	end := len(frames)
	if args.Levels > 0 && start+args.Levels < end {
		end = start + args.Levels
	}
	return h.success(request, map[string]any{
		"stackFrames": frames[start:end],
		"totalFrames": len(frames),
	})
}

func (h *Handler) handleScopes(request Request) Response {
	var args struct {
		FrameID int `json:"frameId"`
	}
	if err := request.DecodeArguments(&args); err != nil {
		return h.failure(request, err.Error())
	}
	h.stateMu.Lock()
	scopes := h.scopesLocked()
	h.stateMu.Unlock()
	return h.success(request, map[string]any{"scopes": scopes})
}

func (h *Handler) handleVariables(request Request) Response {
	var args struct {
		VariablesReference int `json:"variablesReference"`
		Start              int `json:"start"`
		Count              int `json:"count"`
	}
	if err := request.DecodeArguments(&args); err != nil {
		return h.failure(request, err.Error())
	}
	var pending []pendingVariable
	h.stateMu.Lock()
	if args.VariablesReference == localsReference {
		pending = h.variablesFromNamedValuesLocked("locals", h.localsLocked(), args.Start, args.Count)
	} else if args.VariablesReference == staticsReference {
		pending = h.variablesFromNamedValuesLocked("statics", namedValuesFromMap(h.snapshot.Statics), args.Start, args.Count)
	} else if args.VariablesReference == triggerReference {
		pending = h.variablesFromNamedValuesLocked("trigger", h.triggerContextLocked(), args.Start, args.Count)
	} else if value, ok := h.varRefs[args.VariablesReference]; ok {
		children, start, count := pagedChildValues(value, args.Start, args.Count)
		pending = h.variablesFromNamedValuesLocked(fmt.Sprintf("ref:%d", args.VariablesReference), children, start, count)
	} else {
		h.stateMu.Unlock()
		return h.failure(request, fmt.Sprintf("unknown variablesReference %d", args.VariablesReference))
	}
	h.stateMu.Unlock()
	variables := make([]Variable, 0, len(pending))
	for _, item := range pending {
		variables = append(variables, variableFromValue(item.name, item.value, item.ref))
	}
	return h.success(request, map[string]any{"variables": variables})
}

func (h *Handler) withInitializedEvent(request Request) []any {
	return []any{
		h.success(request, map[string]any{
			"supportsConfigurationDoneRequest": true,
			"supportsSetVariable":              false,
			"supportsStepBack":                 false,
			"supportsRestartRequest":           false,
			"supportsCancelRequest":            true,
		}),
		h.event("initialized", nil),
	}
}

func (h *Handler) withStoppedEvent(request Request, reason string) []any {
	threadID := 1
	var args struct {
		ThreadID int `json:"threadId"`
	}
	if err := request.DecodeArguments(&args); err == nil && args.ThreadID > 0 {
		threadID = args.ThreadID
	}
	return []any{
		h.success(request, nil),
		h.event("stopped", map[string]any{
			"reason":            reason,
			"threadId":          threadID,
			"allThreadsStopped": true,
		}),
	}
}

func (h *Handler) handleLaunch(request Request) []any {
	var args LaunchRequest
	if err := request.DecodeArguments(&args); err != nil {
		return []any{h.failure(request, err.Error())}
	}
	h.stateMu.Lock()
	launch, launchCtx := h.launch, h.launchCtx
	h.stateMu.Unlock()
	if launch == nil && launchCtx == nil {
		return []any{h.failure(request, "launch not implemented")}
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.inflightMu.Lock()
	h.inflightSeq, h.inflight = request.Seq, cancel
	if h.disconnected || h.cancelled[request.Seq] {
		cancel()
	}
	delete(h.cancelled, request.Seq)
	h.inflightMu.Unlock()
	var err error
	if launchCtx != nil {
		err = launchCtx(ctx, args)
	} else {
		err = launch(args)
	}
	h.inflightMu.Lock()
	h.inflightSeq, h.inflight = 0, nil
	h.inflightMu.Unlock()
	cancelled := ctx.Err() != nil
	cancel()
	if cancelled {
		// A launch that installed its session just before the cancel must not
		// leave it for configurationDone to start.
		h.stateMu.Lock()
		h.pending = nil
		h.stateMu.Unlock()
		return []any{h.failure(request, "cancelled")}
	}
	if err != nil {
		return []any{h.failure(request, err.Error())}
	}
	messages := []any{h.success(request, nil)}
	if h.hasBreakpoints() {
		h.startPendingLiveSession()
		return messages
	}
	messages = append(messages, h.event("initialized", nil))
	return messages
}

func (h *Handler) handleConfigurationDone(request Request) []any {
	h.startPendingLiveSession()
	return []any{h.success(request, nil)}
}

// Interrupt is called by the transport as soon as a request is read, before the
// request is handled. A cancel request for the launch in flight, or a
// disconnect, cancels the launch context so a slow launch ends early.
func (h *Handler) Interrupt(request Request) {
	switch request.Command {
	case CommandCancel:
		var args struct {
			RequestID int `json:"requestId"`
		}
		_ = request.DecodeArguments(&args)
		h.inflightMu.Lock()
		if h.inflight != nil && (args.RequestID == 0 || args.RequestID == h.inflightSeq) {
			h.inflight()
		} else if args.RequestID > 0 {
			// The request may be queued behind another or not started yet.
			if h.cancelled == nil {
				h.cancelled = make(map[int]bool)
			}
			h.cancelled[args.RequestID] = true
		}
		h.inflightMu.Unlock()
	case CommandDisconnect, CommandTerminate:
		h.inflightMu.Lock()
		h.disconnected = true
		if h.inflight != nil {
			h.inflight()
		}
		h.inflightMu.Unlock()
	}
}

// SetLaunchHandlerContext is like SetLaunchHandler. The context ends when the
// client cancels the launch request or disconnects.
func (h *Handler) SetLaunchHandlerContext(handler LaunchHandlerContext) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	h.launchCtx = handler
}

func (h *Handler) SetLaunchHandler(handler LaunchHandler) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	h.launch = handler
}

func (h *Handler) success(request Request, body any) Response {
	return Response{
		Seq:        h.nextSeq(),
		Type:       MessageTypeResponse,
		RequestSeq: request.Seq,
		Success:    true,
		Command:    request.Command,
		Body:       body,
	}
}

func (h *Handler) failure(request Request, message string) Response {
	return Response{
		Seq:        h.nextSeq(),
		Type:       MessageTypeResponse,
		RequestSeq: request.Seq,
		Success:    false,
		Command:    request.Command,
		Message:    message,
	}
}

func (h *Handler) event(name string, body any) Event {
	return Event{
		Seq:   h.nextSeq(),
		Type:  MessageTypeEvent,
		Event: name,
		Body:  body,
	}
}

func (h *Handler) nextSeq() int {
	h.seqMu.Lock()
	defer h.seqMu.Unlock()
	h.seq++
	return h.seq
}

func (h *Handler) normalizedThreads() []Thread {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	return h.snapshot.normalizedThreads()
}

func (h *Handler) normalizedFrames() []StackFrame {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	return h.snapshot.normalizedFrames()
}

func (h *Handler) liveSession() *LiveSession {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	return h.live
}

func (h *Handler) hasBreakpoints() bool {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	for _, breakpoints := range h.breakpoints {
		for _, breakpoint := range breakpoints {
			if breakpoint.Verified {
				return true
			}
		}
	}
	return false
}

func (h *Handler) startPendingLiveSession() {
	h.stateMu.Lock()
	pending := h.pending
	h.pending = nil
	h.stateMu.Unlock()
	if pending == nil {
		return
	}
	if pending.start != nil {
		pending.start(pending.machine)
	}
	h.startLiveSessionInClass(pending.machine, pending.program, pending.className, pending.namedTest, pending.done)
}

func (h *Handler) setLiveSession(session *LiveSession) {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	h.live = session
}

func (h *Handler) scopesLocked() []Scope {
	scopes := []Scope{{
		Name:               "Locals",
		VariablesReference: localsReference,
		Expensive:          false,
		NamedVariables:     len(h.localsLocked()),
	}}
	if len(h.snapshot.Statics) > 0 {
		scopes = append(scopes, Scope{
			Name:               "Statics",
			VariablesReference: staticsReference,
			Expensive:          false,
			NamedVariables:     len(h.snapshot.Statics),
		})
	}
	if triggerValues := h.triggerContextLocked(); len(triggerValues) > 0 {
		scopes = append(scopes, Scope{
			Name:               "Trigger",
			VariablesReference: triggerReference,
			Expensive:          false,
			NamedVariables:     len(triggerValues),
		})
	}
	return scopes
}

func (h *Handler) localsLocked() []namedValue {
	values := make(map[string]vm.Value, len(h.snapshot.Vars))
	for name, value := range h.snapshot.Vars {
		if strings.HasPrefix(name, "Trigger.") {
			continue
		}
		values[name] = value
	}
	return namedValuesFromMap(values)
}

func (h *Handler) triggerContextLocked() []namedValue {
	values := make(map[string]vm.Value)
	for name, value := range h.snapshot.Vars {
		if !strings.HasPrefix(name, "Trigger.") {
			continue
		}
		values[strings.TrimPrefix(name, "Trigger.")] = value
	}
	return namedValuesFromMap(values)
}

// variablesFromNamedValuesLocked formats only the requested window of values,
// so a small page of a large collection formats and references only that page.
type pendingVariable struct {
	name  string
	value vm.Value
	ref   int
}

func (h *Handler) variablesFromNamedValuesLocked(prefix string, values []namedValue, start, count int) []pendingVariable {
	from, to := variableWindow(len(values), start, count)
	variables := make([]pendingVariable, 0, to-from)
	for _, value := range values[from:to] {
		ref := 0
		if hasChildValues(value.value) {
			ref = h.variableReferenceLocked(prefix+"."+value.name, value.value)
		}
		variables = append(variables, pendingVariable{value.name, value.value, ref})
	}
	return variables
}

func (h *Handler) variableReferenceLocked(key string, value vm.Value) int {
	if ref, ok := h.varRefKeys[key]; ok {
		h.varRefs[ref] = value
		return ref
	}
	ref := h.nextVarRef
	h.nextVarRef++
	h.varRefKeys[key] = ref
	h.varRefs[ref] = value
	return ref
}

func breakpointID(path string, index, line, column int) int {
	id := 17
	for _, r := range path {
		id = id*31 + int(r)
	}
	id = id*31 + index
	id = id*31 + line
	id = id*31 + column
	if id < 0 {
		id = -id
	}
	if id == 0 {
		return 1
	}
	return id
}

// variableWindow clamps a DAP start/count pair to [0, total]. A count of zero
// or less means every remaining item.
func variableWindow(total, start, count int) (int, int) {
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}
	end := total
	if count > 0 && start+count < end {
		end = start + count
	}
	return start, end
}

func evaluateSnapshotExpression(vars, statics map[string]vm.Value, expression string) (vm.Value, bool) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return vm.Null, false
	}
	if value, ok := vars[expression]; ok {
		return value, true
	}
	steps, ok := parseWatchExpression(expression)
	if !ok || len(steps) == 0 {
		return vm.Null, false
	}
	current, consumed, ok := expressionRootValue(vars, statics, steps)
	if !ok {
		if value, triggerConsumed, found := triggerRootValue(vars, steps); found {
			current = value
			consumed = triggerConsumed
			ok = true
		}
	}
	if !ok {
		return vm.Null, false
	}
	return evaluateWatchSteps(current, steps[consumed:])
}

type watchStep struct {
	name     string
	index    string
	hasIndex bool
}

func parseWatchExpression(expression string) ([]watchStep, bool) {
	var steps []watchStep
	for len(expression) > 0 {
		if expression[0] == '.' {
			return nil, false
		}
		nameEnd := 0
		for nameEnd < len(expression) && expression[nameEnd] != '.' && expression[nameEnd] != '[' {
			nameEnd++
		}
		if nameEnd == 0 {
			return nil, false
		}
		name := strings.TrimSpace(expression[:nameEnd])
		if name == "" {
			return nil, false
		}
		steps = append(steps, watchStep{name: name})
		expression = expression[nameEnd:]
		for strings.HasPrefix(expression, "[") {
			close := strings.IndexByte(expression, ']')
			if close < 0 {
				return nil, false
			}
			index := strings.TrimSpace(expression[1:close])
			if index == "" {
				return nil, false
			}
			if len(index) >= 2 {
				if (index[0] == '\'' && index[len(index)-1] == '\'') || (index[0] == '"' && index[len(index)-1] == '"') {
					index = index[1 : len(index)-1]
				}
			}
			steps = append(steps, watchStep{index: index, hasIndex: true})
			expression = expression[close+1:]
		}
		if expression == "" {
			break
		}
		if !strings.HasPrefix(expression, ".") {
			return nil, false
		}
		expression = expression[1:]
	}
	return steps, len(steps) > 0
}

func expressionRootValue(vars, statics map[string]vm.Value, steps []watchStep) (vm.Value, int, bool) {
	names := make([]string, 0, len(steps))
	for _, step := range steps {
		if step.hasIndex {
			break
		}
		names = append(names, step.name)
	}
	for count := len(names); count > 0; count-- {
		root := strings.Join(names[:count], ".")
		if value, ok := vars[root]; ok {
			return value, count, true
		}
		if value, ok := statics[root]; ok {
			return value, count, true
		}
	}
	return vm.Null, 0, false
}

func triggerRootValue(vars map[string]vm.Value, steps []watchStep) (vm.Value, int, bool) {
	if len(steps) == 0 || steps[0].hasIndex {
		return vm.Null, 0, false
	}
	root := "Trigger." + steps[0].name
	value, ok := vars[root]
	return value, 1, ok
}

func evaluateWatchSteps(current vm.Value, steps []watchStep) (vm.Value, bool) {
	for _, step := range steps {
		if step.name != "" {
			if current.Kind != vm.ValueObject {
				return vm.Null, false
			}
			next, ok := current.Fields[step.name]
			if !ok {
				return vm.Null, false
			}
			current = next
		}
		if step.hasIndex {
			next, ok := indexedValue(current, step.index)
			if !ok {
				return vm.Null, false
			}
			current = next
		}
	}
	return current, true
}

func indexedValue(value vm.Value, index string) (vm.Value, bool) {
	switch value.Kind {
	case vm.ValueList:
		i, err := strconv.Atoi(index)
		if err != nil || i < 0 || i >= len(value.Coll.GetList()) {
			return vm.Null, false
		}
		return value.Coll.GetList()[i], true
	case vm.ValueSet:
		i, err := strconv.Atoi(index)
		if err != nil || i < 0 || i >= len(value.Coll.GetSet()) {
			return vm.Null, false
		}
		return value.Coll.GetSet()[i], true
	case vm.ValueMap:
		next, ok := value.Coll.GetMap()[index]
		if !ok {
			return vm.Null, false
		}
		return next, true
	default:
		return vm.Null, false
	}
}
