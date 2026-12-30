package dml

import (
	"crypto/rand"
	"errors"
	"fmt"
	"html"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// An input of an action whose value Glade cannot read. In a flow of a save the input is
// null, as up to 0.5.5, and the save goes through; FlowActionInputsUnread names the input
// when the project is loaded. In an interview that Apex started the element fails and names
// the flow, the input and the resource, as a written value and an input of a subflow do
// (flow_value.go). An input that is empty stays null.
//
// The reader of a null cannot always tell why it is null. These stay null: a reference
// that names no global variable and that nothing in the interview holds, such as the
// record of an element that did not run, and a formula with an empty operand.

// flowActionUnreadError is an input that Glade cannot read. The element fails with it as
// it is, on every route.
type flowActionUnreadError struct{ err error }

func (e *flowActionUnreadError) Error() string { return e.err.Error() }
func (e *flowActionUnreadError) Unwrap() error { return e.err }

func flowActionUnreadOf(err error) error {
	var unread *flowActionUnreadError
	if errors.As(err, &unread) {
		return unread.err
	}
	return nil
}

func flowActionInputUnread(action, flow, input, what string) error {
	if what == "" {
		return nil
	}
	return &flowActionUnreadError{err: unreadError("action", action, flow, "fills "+input+" with", what)}
}

const flowActionFailed = "its action failed"

// Unread reports an input whose value is null or missing only because Glade cannot read
// it. err is set where the element fails with it; without err the input is null.
func (c FlowActionContext) Unread(action string, input storage.WorkflowFieldUpdate) (unread bool, err error) {
	if c.unread == nil {
		return false, nil
	}
	// NATIVE flow_action_answers/org.tsv 8.Aq8_auto_boom. An assigned
	// variable has its own value, even if its producer failed.
	if c.InterviewStartAPI != "" {
		reference := strings.TrimSpace(input.SourceField)
		if reference == "" {
			reference = strings.TrimSpace(input.UnreadReference)
		}
		if root, _, dotted := strings.Cut(reference, "."); dotted && c.frame.failed[flowFrameKey(root)] == flowActionFailed {
			message := "The flow failed to access the value for " + reference + " because it hasn't been set or assigned."
			return true, &flowActionUnreadError{err: &flowInterviewApexFault{err: errors.New(message), detail: message}}
		}
	}
	what, fails := c.unread(input)
	if what != "" && c.saves && !fails {
		c.frame.passOver(action + " input " + input.Name)
	}
	if what == "" || c.saves && !fails {
		return what != "", nil
	}
	return true, flowActionInputUnread(action, c.frame.flow, input.Name, what)
}

// flowActionInputWhat names what Glade cannot read in an input, or is empty. fails reports
// an output of a failed action, whose use fails in Salesforce too.
func (e *Engine) flowActionInputWhat(input storage.WorkflowFieldUpdate, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) (what string, fails bool) {
	if formula := strings.TrimSpace(input.Formula); formula != "" {
		return e.flowFormulaUnread(formula, frame, true)
	}
	if input.LiteralValue != "" || input.FlowLiteralString {
		return "", false
	}
	source := strings.TrimSpace(input.SourceField)
	if source == "" && strings.TrimSpace(input.UnreadReference) == "" {
		return "", false
	}
	read := e.flowReadReference(input.UnreadReference, source, record, definition, frame, false)
	switch {
	case read.state == flowUnread:
		if _, known := e.flowActionGlobal(read.resource, frame); known {
			return "", false
		}
		return read.what(), read.fails
	case read.state == flowUnsaid && neverRead(source):
		if _, known := e.flowActionGlobal(source, frame); known {
			return "", false
		}
		return source, false
	case read.state == flowUnsaid && frame != nil:
		// A default that the loader did not understand stands until the first value.
		key := flowFrameKey(source)
		if variable, declared := frame.variables[key]; declared && variable.DefaultUnknown && !frame.assigned[key] {
			return "the default of " + variable.Name, false
		}
	}
	return "", false
}

// NATIVE flow_action_answers/org.tsv 5.* and 6.*, for an interview that Apex started. The
// flow of a save gets the same values; it has no row. Direct references and
// the defaults they stand for share the reader used by action formulas.
func (e *Engine) flowActionGlobal(reference string, frame *flowFrame) (storage.Value, bool) {
	if frame != nil && !e.EarlierRefusalsOnly && e.Org != nil {
		switch strings.ToLower(strings.TrimSpace(reference)) {
		case "$api.session_id":
			return storage.StringValue("********"), true
		case "$flow.interviewguid":
			// Allocate once per local interview, even if several actions read it.
			if frame.interviewGUID == "" {
				var id [20]byte
				rand.Read(id[:])
				frame.interviewGUID = fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
			}
			return storage.StringValue(frame.interviewGUID), true
		case "$system.origindatetime":
			return storage.DateTimeValue("1900-01-01T00:00:00Z"), true
		case "$api.partner_server_url_620":
			origin, err := storage.NormalizeOrgDomainURL(e.Org.DomainURL)
			if err == nil && origin != "" {
				if id, ok := e.flowGlobalValue("$Organization.Id"); ok {
					return storage.StringValue(origin + "/services/Soap/u/62.0/" + id.String), true
				}
			}
		}
		if strings.HasPrefix(reference, "$Setup.") {
			return e.flowContextFormulaValue(reference, frame)
		}
	}
	return e.flowGlobalValue(reference)
}

// flowGlobalValue reads the global variables for which the formulas and the defaults of
// Glade have a reader, where a flow names one by itself. The Id of the organization has
// 15 characters (the capture flow-record-filters, section 2).
func (e *Engine) flowGlobalValue(reference string) (storage.Value, bool) {
	if e == nil || e.Org == nil {
		return storage.Value{}, false
	}
	reference = strings.TrimSpace(reference)
	parser := formulaParser{org: e.Org, userID: e.systemUserID(), setupUserID: e.systemUserID()}
	root, _, _ := strings.Cut(strings.ToLower(reference), ".")
	switch root {
	case "$label":
		value, ok := parser.customLabelValue(reference)
		return formulaStoredText(value), ok
	case "$profile":
		if strings.EqualFold(reference, "$Profile.Name") {
			value := parser.profileNameValue()
			return formulaStoredText(value), value.kind == formulaString
		}
	case "$organization":
		value, ok := EvaluateFieldDefaultGlobal(e.Org, storage.Field{Type: storage.FieldString, DefaultValue: reference, DefaultValueFromMetadata: true}, func() string { return "" })
		return value, ok && value.Kind != storage.ValueNull
	}
	return storage.Value{}, false
}

func formulaStoredText(value formulaValue) storage.Value {
	if value.kind != formulaString {
		return storage.NullValue()
	}
	return storage.StringValue(value.text)
}

// flowFormulaUnread names what Glade cannot read in a formula: a global variable without
// a reader, which the formula would take for an empty value, or the whole formula when
// it has no result although every operand has a value. action is set for an input of an
// action, whose formulas read more global variables than those of a subflow.
func (e *Engine) flowFormulaUnread(formula string, frame *flowFrame, action bool) (what string, fails bool) {
	if frame == nil || e.Org == nil {
		return "", false
	}
	tokens := tokenizeFormula(html.UnescapeString(formula))
	var operands []string
	for i, token := range tokens {
		if token.typ != formulaTokenIdent || i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && (tokens[i+1].text == "(" || tokens[i+1].text == ":") {
			continue
		}
		operands = append(operands, token.text)
		if neverRead(token.text) && !e.flowFormulaReads(token.text, frame, action) {
			return token.text, false
		}
	}
	for _, operand := range operands {
		// BLANKVALUE and ISBLANK would hide a value that only Glade lacks.
		if read := e.flowActionOperand(operand, frame); read.state == flowUnread {
			return read.what(), read.fails
		}
	}
	if _, ok := e.flowActionFormula(formula, frame); ok {
		return "", false
	}
	for _, operand := range operands {
		if value, ok := e.flowContextFormulaValue(operand, frame); !ok || value.Kind == storage.ValueNull || value.Kind == storage.ValueString && value.String == "" {
			return "", false
		}
	}
	return flowFormulaResource + formula, false
}

// flowActionOperand is a variable of a formula of an input that nothing has filled and whose
// default stands for a resource, or an output of an action that did not give it. It has no
// state for every other operand.
func (e *Engine) flowActionOperand(operand string, frame *flowFrame) flowRead {
	root, _, dotted := strings.Cut(operand, ".")
	key := flowFrameKey(operand)
	value := frame.scalars[key]
	_, _, _, stands := flowStoodFor(value)
	unfilled := frame.variables[key].UnreadReference != "" && !frame.assigned[key] && (value.Kind == "" || value.Kind == storage.ValueNull)
	if !stands && !unfilled && (!dotted || frame.failed[flowFrameKey(root)] == "") {
		return flowRead{}
	}
	read := e.flowReadReference("", operand, storage.Record{}, storage.ObjectDefinition{}, frame, false)
	if read.state == flowUnread {
		if value, known := e.flowActionGlobal(read.resource, frame); known {
			return flowReadOf(value)
		}
	}
	return read
}

// flowFormulaReads reports a global variable that the formulas of a flow read, or those of
// the inputs of an action.
func (e *Engine) flowFormulaReads(reference string, frame *flowFrame, action bool) bool {
	root, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(reference)), ".")
	switch root {
	case "$permission", "$objecttype":
		return true
	case "$setup":
		parser := formulaParser{org: e.Org, setupUserID: e.systemUserID()}
		_, ok := parser.setupFieldValue(reference)
		return ok
	case "$organization":
		if !action {
			return false
		}
	}
	if !action {
		_, known := e.flowGlobalValue(reference)
		return known
	}
	_, known := e.flowActionGlobal(reference, frame)
	return known
}

// flowActionInputsError is the error for the first input of a standard action that Glade
// cannot read, or fallback.
func (e *Engine) flowActionInputsError(flow string, action storage.FlowAction, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame, fallback error) error {
	for _, input := range action.Inputs {
		what, _ := e.flowActionInputWhat(input, record, definition, frame)
		if err := flowActionInputUnread(action.Name, flow, input.Name, what); err != nil {
			return flowActionUnreadOf(err)
		}
	}
	return fallback
}

// FlowInputUnread is an input of an Apex action that is null in a flow of a save, because
// Glade cannot read its value.
type FlowInputUnread struct{ Action, Input, What string }

// FlowActionInputsUnread lists the inputs of the Apex actions of a flow that Glade cannot
// give, for a record with a value in every field. It asks the function that the save asks,
// and lists a global variable, a formula without a reader and a default that the loader
// did not understand, not what depends on the
// records of a save. A formula must have no result for an empty record either.
func FlowActionInputsUnread(org *storage.OrgState, definition storage.ObjectDefinition, rule storage.FlowRule) []FlowInputUnread {
	engine := &Engine{Org: org}
	frameOf := func(record storage.Record) *flowFrame {
		frame := newFlowFrame()
		frame.flow, frame.apiVersion, frame.textTemplates = rule.Name, rule.APIVersion, cloneFlowTextTemplates(rule.TextTemplates)
		flowCoreSeedScalarDefaults(rule.Variables, frame)
		seedFlowFrame(engine, &record, frame)
		return frame
	}
	record := flowSampleRecord(definition)
	full, empty := frameOf(record), frameOf(storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{}})
	var out []FlowInputUnread
	seen := make(map[FlowInputUnread]bool)
	visitFlowActions(rule, func(action storage.FlowAction) {
		if !strings.EqualFold(strings.TrimSpace(action.ActionType), "apex") && strings.TrimSpace(action.ActionType) != "" {
			return
		}
		for _, input := range action.Inputs {
			what, _ := engine.flowActionInputWhat(input, record, definition, full)
			if formula, whole := strings.CutPrefix(what, flowFormulaResource); whole {
				if _, ok := engine.flowActionFormula(formula, empty); ok {
					continue
				}
			} else if resource, _, _ := strings.Cut(what, " ("); !strings.HasPrefix(what, "the default of ") && !neverRead(resource) || strings.EqualFold(resource, "$Profile.Name") {
				if what = engine.flowSetupMissing(input, full); what == "" {
					continue
				}
			}
			if one := (FlowInputUnread{Action: action.Name, Input: input.Name, What: what}); !seen[one] {
				seen[one] = true
				out = append(out, one)
			}
		}
	})
	return out
}

// flowSetupMissing names a field of $Setup in an input that the org does not have. The
// readers take it for empty.
func (e *Engine) flowSetupMissing(input storage.WorkflowFieldUpdate, frame *flowFrame) string {
	missing := func(reference string) bool {
		parts := strings.Split(strings.TrimSpace(reference), ".")
		if len(parts) != 3 || !strings.EqualFold(parts[0], "$Setup") {
			return false
		}
		name, ok := storage.ResolveObjectName(*e.Org, parts[1])
		if ok {
			_, ok = storage.ResolveFieldName(e.Org.Objects[name].Definition, e.Org.Namespace, parts[2])
		}
		return !ok
	}
	references := []string{input.UnreadReference, input.SourceField}
	for _, token := range tokenizeFormula(html.UnescapeString(input.Formula)) {
		if token.typ == formulaTokenIdent {
			references = append(references, token.text)
		}
	}
	for _, reference := range references {
		if missing(reference) {
			return strings.TrimSpace(reference)
		}
		if variable := frame.variables[flowFrameKey(reference)]; missing(variable.UnreadReference) {
			return variable.UnreadReference + " (the default of " + variable.Name + ")"
		}
	}
	return ""
}

// visitFlowActions visits each action of a flow, in every branch, fault path and loop.
func visitFlowActions(rule storage.FlowRule, visit func(storage.FlowAction)) {
	actions := func(list []storage.FlowAction) {
		for _, action := range list {
			visit(action)
		}
	}
	var walk func([]storage.FlowStep)
	branches := func(list []storage.FlowBranch) {
		for _, branch := range list {
			actions(branch.Actions)
			walk(branch.Steps)
		}
	}
	walk = func(steps []storage.FlowStep) {
		for _, step := range steps {
			if step.Kind == "action" {
				visit(step.Action)
			}
			walk(step.FaultBranch)
			walk(step.Loop.Steps)
			branches(step.Branches)
		}
	}
	actions(rule.Actions)
	branches(rule.Branches)
	walk(rule.Steps)
	for _, steps := range rule.StepTargets {
		walk(steps)
	}
	for _, path := range rule.Paths {
		walk(path.Steps)
	}
}
