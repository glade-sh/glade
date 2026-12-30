package dml

import (
	"html"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The first omission explains all subsequent refusals in this interview.
// Subflows share the flag, including when a fault connector resumes the caller.
func (f *flowFrame) passOver(part string) {
	if f == nil || part == "" || f.incomplete() != "" {
		return
	}
	if f.passedOver == nil {
		f.passedOver = new(string)
	}
	*f.passedOver = part
	if f.flow != "" {
		*f.passedOver += " of flow " + f.flow
	}
}

func (f *flowFrame) incomplete() string {
	if f == nil || f.passedOver == nil {
		return ""
	}
	return *f.passedOver
}

// A save can run one rule for every row before running the next rule.
func (e *Engine) flowSave(id storage.ID) *string {
	if e.flowSaves == nil {
		e.flowSaves = make(map[storage.ID]*string)
	}
	if e.flowSaves[id] == nil {
		e.flowSaves[id] = new(string)
	}
	return e.flowSaves[id]
}

func (use flowUse) refuseEmpty(filter, part string) error {
	return dmlErrorf("CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY", nil, "dml: the %s element %s of flow %s filters by %s (Glade passed over %s). An incomplete flow cannot use an empty filter value here.", use.kind, use.name, use.flow, filter, part)
}

// emptyFlowFilter checks the value at the time of the query. Literals have
// neither a reference nor a formula. A formula can produce nonempty text
// even when an operand was empty.
func (e *Engine) emptyFlowFilter(item storage.WorkflowCriteriaItem, read flowRead, record storage.Record, definition storage.ObjectDefinition, frame *flowFrame) string {
	if flowFilterOperator(item.Operation) == "null" || read.fails {
		return ""
	}
	reference := strings.TrimSpace(item.UnreadReference + item.SourceField)
	empty := func(r flowRead) bool {
		if r.state == flowKnown {
			if r.value.Kind == storage.ValueList {
				return len(r.value.List) == 0
			}
			return flowEmptyValue(r.value)
		}
		return r.state == flowNull || r.state == flowUnsaid || r.state == flowUnread && r.note == "" && !r.fails
	}
	var seen map[string]bool
	var operand func(string) bool
	operand = func(name string) bool {
		key := flowFrameKey(name)
		if template, ok := frame.textTemplates[key]; ok {
			if seen[key] {
				return false
			}
			if seen == nil {
				seen = make(map[string]bool)
			}
			seen[key] = true
			for _, field := range storage.FlowMergeNames(template) {
				if operand(field) {
					return true
				}
			}
		}
		if list, ok := frame.flowCollection(name); ok {
			return len(list) == 0
		}
		return empty(e.flowReadReference("", name, record, definition, frame, false))
	}
	if item.Formula != "" {
		tokens := tokenizeFormula(html.UnescapeString(item.Formula))
		for i, t := range tokens {
			if t.typ != formulaTokenIdent || i+1 < len(tokens) && tokens[i+1].typ == formulaTokenSymbol && tokens[i+1].text == "(" {
				continue
			}
			switch strings.ToLower(t.text) {
			case "true", "false":
				continue
			}
			if strings.EqualFold(t.text, "null") || operand(t.text) {
				return flowFormulaResource + item.Formula
			}
		}
		if read.state == flowNull || read.state == flowKnown && empty(read) {
			return flowFormulaResource + item.Formula
		}
		return ""
	}
	if reference != "" {
		if _, ok := frame.textTemplates[flowFrameKey(reference)]; ok && operand(reference) {
			return reference
		}
		if records, ok := frame.flowCollection(reference); ok {
			if len(records) == 0 {
				return reference
			}
			return ""
		}
		if empty(read) {
			return reference
		}
	}
	for _, name := range storage.FlowMergeNames(item.Value) {
		if operand(name) {
			return name
		}
	}
	return ""
}

// SkippedBeforeFlow identifies the first applicable flow suppressed by a
// multi-record Update Records. Use the ordinary entry test without running it.
func (e *Engine) SkippedBeforeFlow(row storage.Record) string {
	name, _ := storage.ResolveObjectName(*e.Org, row.Object)
	def := e.Org.Objects[name].Definition
	for _, rule := range sortedFlowRules(def.FlowRules) {
		if activeFlowForTrigger(rule, "RecordBeforeSave") {
			if matches, known := e.evaluateFlowRuleMatch(rule, row, def); matches || !known {
				return "before-save flow " + rule.Name
			}
		}
	}
	return ""
}

// BeforeSaveFlow returns the first omission for this row. Inserts still lack
// an Id here. The caller associates the reason with the successful write.
func (e *Engine) BeforeSaveFlow(record *storage.Record) (string, error) {
	if e == nil || e.Org == nil {
		return "", nil
	}
	previous := e.beforeFlow
	defer func() { e.beforeFlow = previous }()
	var part string
	e.beforeFlow = &part
	err := e.applyBeforeSaveFlowFieldUpdates(record)
	return part, err
}

// ContinueFlowSave carries the before-save result across the write, even
// when the host uses a separate engine for after-save automation.
func (e *Engine) ContinueFlowSave(id storage.ID, part string) {
	if part != "" && id != "" {
		*e.flowSave(id) = part
	}
}

func (e *Engine) flowRuleSave(rule storage.FlowRule, id storage.ID) *string {
	if activeFlowForTrigger(rule, "RecordBeforeSave") && e.beforeFlow != nil {
		return e.beforeFlow
	}
	if id == "" {
		return new(string)
	}
	return e.flowSave(id)
}

// A skipped condition or an unordered rule may have no step frame of its own.
func (e *Engine) noteFlowRule(rule storage.FlowRule, id storage.ID, part string) {
	if part == "" {
		return
	}
	f := flowFrame{flow: rule.Name, passedOver: e.flowRuleSave(rule, id)}
	f.passOver(part)
}
