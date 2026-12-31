package dml

import (
	"errors"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// FlowActionRefusal is an input that Salesforce refuses before the Apex method
// runs, with the status of the refused save and the text of the fault. Of
// several records only the ones in Records have a wrong input, each with its own
// text; the others go on (NATIVE flow_action_inputs wId_idText_mix, wId_text_n3
// istest 62.0). Without Records the whole call is refused.
type FlowActionRefusal struct {
	Code, Detail string
	Records      map[storage.ID]string
	// InterviewStart marks an action of an interview that Apex started.
	InterviewStart bool
}

func (r *FlowActionRefusal) Error() string { return r.Detail }

// InterviewStartApexFault is the marker of flowActionError.
func (r *FlowActionRefusal) InterviewStartApexFault() bool { return r.InterviewStart }

// flowActionGenericFault is the text of a number that does not fit the Integer or
// Long of an input (NATIVE flow_action_inputs Integer_fraction, fault_Long_fraction
// istest 62.0).
const flowActionGenericFault = "An error occurred. Try again, or contact Salesforce Customer Support and provide this error ID: 0-0 (0)"

// flowActionErrorOf is the part of a shared call's error that concerns one of its
// records.
func flowActionErrorOf(err error, record storage.ID) error {
	var refusal *FlowActionRefusal
	if !errors.As(err, &refusal) || len(refusal.Records) == 0 {
		return err
	}
	detail, refused := refusal.Records[record]
	if !refused {
		return nil
	}
	own := *refusal
	own.Detail = detail
	return &own
}

// flowActionParticipants are the interviews that a shared call's error fails.
func flowActionParticipants(err error, requests []FlowActionRequest) []FlowActionRequest {
	var failed []FlowActionRequest
	for _, request := range requests {
		if flowActionErrorOf(err, request.Record.ID) != nil {
			failed = append(failed, request)
		}
	}
	return failed
}

// FlowDateText is a Date as text in a flow, in the locale of the user
// (NATIVE flow_action_inputs String_date istest 62.0).
func FlowDateText(org *storage.OrgState, user storage.ID, date time.Time) string {
	return flowDateText(date, flowUserLocale(org, user))
}

// FlowNumberText is a number as text in a flow, with the marks of the user's
// locale (NATIVE flow_action_inputs String_big, String_litBig istest 62.0).
func FlowNumberText(org *storage.OrgState, user storage.ID, plain string) string {
	return flowNumberText(plain, flowUserLocale(org, user))
}

// flowActionReader reads for an action what the values above do not hold, such as
// $Flow.FaultMessage, $User or a parent over several lookups. A value that Glade
// cannot read is reported by FlowActionContext.Unread.
func (e *Engine) flowActionReader(frame *flowFrame) func(string, string) (storage.Value, bool) {
	return func(marked, source string) (storage.Value, bool) {
		record, definition := e.flowActionRecord(frame)
		read := e.flowReadReference(marked, source, record, definition, frame, false)
		if read.state == flowUnread {
			return e.flowActionGlobal(read.resource, frame)
		}
		if read.state == flowUnsaid && neverRead(source) {
			return e.flowActionGlobal(source, frame)
		}
		return read.value, read.state == flowKnown
	}
}

// flowActionRecord is the record that started the flow, with its definition.
func (e *Engine) flowActionRecord(frame *flowFrame) (record storage.Record, definition storage.ObjectDefinition) {
	record = frame.records[flowFrameKey("$Record")]
	if e.Org != nil {
		if name, found := storage.ResolveObjectName(*e.Org, record.Object); found {
			definition = e.Org.Objects[name].Definition
		}
	}
	return record, definition
}

// FlowVersion is the API version of the flow that calls the action, or empty.
func (c FlowActionContext) FlowVersion() string {
	if c.frame == nil {
		return ""
	}
	return c.frame.apiVersion
}

// EmptyInput reports a reference to a list or a record that nothing has filled: a
// variable without a value or a Get Records without a result. An action receives
// null for it (NATIVE flow_action_inputs IdList_emptyVar, AccountList_none,
// Account_emptyVar, Account_none istest 62.0). A list that the caller of the
// interview gave stays a list.
func (c FlowActionContext) EmptyInput(reference string) bool {
	if c.frame == nil {
		return false
	}
	key := flowFrameKey(reference)
	record, isRecord := c.Records[key]
	if !isRecord {
		record, isRecord = c.LookupOutputs[key]
	}
	if isRecord && !strings.EqualFold(c.frame.variables[key].DataType, "Apex") && !flowApexRecord(record) {
		return record.ID == "" && len(record.Fields) == 0 && len(record.ExplicitNulls) == 0
	}
	if variable, declared := c.frame.variables[key]; declared {
		return variable.IsCollection && !variable.IsInput && !c.frame.assigned[key] &&
			len(c.frame.scalars[key].List) == 0 && len(c.frame.collections[key]) == 0
	}
	rows, looked := c.LookupCollections[key]
	return looked && len(rows) == 0
}
