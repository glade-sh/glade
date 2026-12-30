package storage

import (
	"maps"
	"slices"
	"strings"
)

// IsClosed of a Case or a Task, and IsClosed and IsWon of an Opportunity, follow
// Status or StageName. A stored flag can be stale: older saves could omit it.
// The functions here answer from the status. known is false when the status is
// empty or one that nothing describes; then the flag says nothing either way.

// StatusValue is one value of a standard value set that decides IsClosed and IsWon.
type StatusValue struct {
	Set    string `json:"set"`
	Value  string `json:"value"`
	Closed bool   `json:"closed,omitempty"`
	Won    bool   `json:"won,omitempty"`
}

// projectStatus finds a value in a value set of the project.
func projectStatus(org OrgState, set, value string) (StatusValue, bool) {
	for _, status := range org.Metadata.StatusValues {
		if strings.EqualFold(status.Set, set) && strings.EqualFold(status.Value, value) {
			return status, true
		}
	}
	return StatusValue{}, false
}

// CaseStatusClosed reads the stored CaseStatus rows, else the closed values of
// the project's standard value set CaseStatus, else the standard statuses.
func CaseStatusClosed(org OrgState, status string) (closed, known bool) {
	if row, found := statusRow(org, "CaseStatus", status); found {
		return statusRowFlag(row, "IsClosed"), true
	}
	listed := func(values ...string) bool {
		return slices.ContainsFunc(values, func(value string) bool { return strings.EqualFold(value, status) })
	}
	if set := org.Metadata.CaseClosedStatuses; len(set) != 0 {
		return listed(set...), true
	}
	if listed("Closed") {
		return true, true
	}
	return false, listed("New", "Working", "Escalated", "On Hold")
}

// TaskStatusClosed reads the project's value set TaskStatus, else the stored TaskStatus rows, else the standard statuses.
func TaskStatusClosed(org OrgState, status string) (closed, known bool) {
	if value, found := projectStatus(org, "TaskStatus", status); found {
		return value.Closed, true
	}
	if row, found := statusRow(org, "TaskStatus", status); found {
		return statusRowFlag(row, "IsClosed"), true
	}
	switch strings.ToLower(status) {
	case "completed":
		return true, true
	case "not started", "in progress", "waiting on someone else", "deferred":
		return false, true
	}
	return false, false
}

// OpportunityStageFlags reads the project's value set OpportunityStage, else the stored OpportunityStage rows, else the standard
// stages.
func OpportunityStageFlags(org OrgState, stage string) (closed, won, known bool) {
	stage = strings.TrimSpace(stage)
	if value, found := projectStatus(org, "OpportunityStage", stage); found {
		return value.Closed, value.Won, true
	}
	if row, found := statusRow(org, "OpportunityStage", stage); found {
		return statusRowFlag(row, "IsClosed"), statusRowFlag(row, "IsWon"), true
	}
	switch strings.ToLower(stage) {
	case "closed won":
		return true, true, true
	case "closed lost":
		return true, false, true
	case "prospecting", "qualification", "needs analysis", "value proposition", "id. decision makers",
		"perception analysis", "proposal/price quote", "negotiation/review":
		return false, false, true
	}
	return false, false, false
}

func statusRow(org OrgState, object, status string) (Record, bool) {
	for _, row := range org.Objects[object].Records {
		for _, name := range []string{"MasterLabel", "ApiName"} {
			if value, ok := row.GetField(name); ok && value.Kind == ValueString && strings.EqualFold(value.String, status) {
				return row, true
			}
		}
	}
	return Record{}, false
}

func statusRowFlag(row Record, field string) bool {
	value, ok := row.GetField(field)
	return ok && value.Kind == ValueBoolean && value.Boolean
}

// statusFlagUnknownMark follows a field name in a record that is being compared.
// No field of an object can carry this name.
const statusFlagUnknownMark = "\x00unknown status"

// StatusFlagUnknown reports a flag that WithStatusFlags could not answer. A
// comparison then treats the stored value as release 0.5.4 did.
func StatusFlagUnknown(record Record, field string) bool {
	_, unknown := record.Fields[field+statusFlagUnknownMark]
	return unknown
}

// WithStatusFlags returns the record as a comparison has to read it: a copy whose
// IsClosed and IsWon follow the status. The copy is for comparing only and must
// not be saved. A record of any other object is returned as it is.
func WithStatusFlags(org *OrgState, record Record) Record {
	return withStatusFlags(org, record, true, true)
}

// WithReadStatusFlags corrects the flags that a record already holds, for a
// record that a flow reads and may save again. It adds no field.
func WithReadStatusFlags(org *OrgState, record Record) Record {
	return withStatusFlags(org, record, false, false)
}

// WithPriorStatusFlags is WithStatusFlags for the values before a save. A flow can
// copy them into a record, so the copy carries no mark.
func WithPriorStatusFlags(org *OrgState, record Record) Record {
	out := WithStatusFlags(org, record)
	for _, name := range []string{"IsClosed", "IsWon"} {
		if StatusFlagUnknown(out, name) { // out has its own map of fields.
			delete(out.Fields, name+statusFlagUnknownMark)
		}
	}
	return out
}

// StatusFlagNamed reports that a field name is one of the flags that follow a status.
func StatusFlagNamed(field string) bool {
	field = StripAnyNamespaceToken(strings.TrimSpace(field))
	return strings.EqualFold(field, "IsClosed") || strings.EqualFold(field, "IsWon")
}

// WithStatusFlagsBeforeSave is WithStatusFlags for a flow that runs before the save of
// a case or a task: the flag is still that of the stored record, and false for a new
// one. An opportunity has the flags of the new stage, as in release 0.5.4.
//
// NATIVE the task rows of task_status_rollup_proof_test.go: a before trigger sees
// the old flag.
func WithStatusFlagsBeforeSave(org *OrgState, record Record, prior *Record) Record {
	if org == nil || !strings.EqualFold(record.Object, "Case") && !strings.EqualFold(record.Object, "Task") {
		return WithStatusFlags(org, record)
	}
	fields := maps.Clone(record.Fields)
	if fields == nil {
		fields = make(map[string]Value)
	}
	nulls := maps.Clone(record.ExplicitNulls)
	delete(nulls, "IsClosed")
	fields["IsClosed"] = BooleanValue(false)
	if prior != nil {
		before := WithStatusFlags(org, *prior)
		fields["IsClosed"] = before.Fields["IsClosed"]
		if StatusFlagUnknown(before, "IsClosed") {
			fields["IsClosed"+statusFlagUnknownMark] = BooleanValue(true)
		}
	}
	record.Fields, record.ExplicitNulls = fields, nulls
	return record
}

// WithStoredStatusFlags supplies the flags to validation and storage after
// before-save processing. Unknown statuses retain their stored values.
func WithStoredStatusFlags(org *OrgState, record Record) Record {
	return withStatusFlags(org, record, true, false)
}

func withStatusFlags(org *OrgState, record Record, populate, comparing bool) Record {
	if org == nil {
		return record
	}
	statusField := "Status"
	var names []string
	var values []bool
	var known bool
	switch {
	case strings.EqualFold(record.Object, "Case"), strings.EqualFold(record.Object, "Task"):
		names = []string{"IsClosed"}
	case strings.EqualFold(record.Object, "Opportunity"):
		statusField, names = "StageName", []string{"IsClosed", "IsWon"}
	default:
		return record
	}
	status := ""
	if value, ok := record.GetField(statusField); ok && value.Kind == ValueString && !record.HasExplicitNull(statusField) {
		status = value.String
	}
	if status != "" {
		var closed, won bool
		switch {
		case strings.EqualFold(record.Object, "Case"):
			closed, known = CaseStatusClosed(*org, status)
		case strings.EqualFold(record.Object, "Task"):
			closed, known = TaskStatusClosed(*org, status)
		default:
			closed, won, known = OpportunityStageFlags(*org, status)
		}
		values = []bool{closed, won}
	}
	if !known && !comparing {
		return record
	}
	fields, nulls := record.Fields, record.ExplicitNulls
	copied := false
	for i, name := range names {
		if known {
			old, held := fields[name]
			if !held && !populate || held && old.Kind == ValueBoolean && old.Boolean == values[i] && !nulls[name] {
				continue
			}
		}
		if !copied {
			fields, nulls = maps.Clone(fields), maps.Clone(nulls)
			if fields == nil {
				fields = make(map[string]Value)
			}
			copied = true
		}
		_, held := fields[name]
		switch {
		case known:
			fields[name] = BooleanValue(values[i])
			delete(nulls, name)
		case !known && comparing:
			// The field has to be in the copy, so that a reader of it keeps
			// this record and its mark.
			if !held {
				fields[name] = NullValue()
			}
			fields[name+statusFlagUnknownMark] = BooleanValue(true)
		}
	}
	record.Fields, record.ExplicitNulls = fields, nulls
	return record
}
