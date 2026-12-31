package dml

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// ruleKind names the rules whose criteria ruleSubject compares.
type ruleKind string

const (
	workflowRule     ruleKind = "workflow"
	assignmentRule   ruleKind = "assignment"
	autoResponseRule ruleKind = "auto-response"
	duplicateRule    ruleKind = "duplicate"
	sharingRule      ruleKind = "sharing"
)

// captured reports whether the comparison of a field has captured rows for the
// kind of rule. Without one the rule keeps the comparison that it had, that of
// the flow filters: kinds of rule do differ, see sharingRule.
func (r ruleSubject) captured(name string) bool {
	switch r.kind {
	case workflowRule, assignmentRule:
		return true
	case autoResponseRule:
		// Which entry answered cannot be seen in a saved test. Rules of Lead
		// had this comparison before, rules of Case did not.
		return strings.EqualFold(r.definition.APIName, "Lead")
	case duplicateRule, sharingRule:
		field, ok := storage.ResolveFieldName(r.definition, r.namespace(), name)
		return ok && r.definition.Fields[field].Type == storage.FieldString
	}
	return false
}

// ruleSubject is a record that the criteria of a rule are asked about. It is
// the only comparison for workflow, assignment, auto-response, duplicate and
// sharing rules.
//
// A rule value is a comma separated list; quotes hold a comma that belongs to
// an element. A record matches a list if it matches one element. notEqual and
// notContain are the opposite of equals and contains.
//
//   - Text ignores letter case, but not in a sharing rule, and outer spaces. No value is an empty text:
//     equals "" finds it, contains "" and startsWith "" find every record.
//   - A picklist equals its value or its label; contains and startsWith look
//     at the value.
//   - A multi-select picklist equals one element as a whole. includes wants one
//     of the elements, excludes one element that is not selected.
//   - Numbers, dates and times: no value sorts below every bound. A bound for a
//     date/time is in the zone of the user, a day alone is its midnight.
//   - A checkbox without a value is not checked. IsClosed and IsWon follow the status
//     of the record (storage.WithStatusFlags); see checkboxAsBefore for the exceptions.
//   - A field of a parent, as Account.Name in a rule of Case, compares the
//     parent's; a record without that parent does not match.
//   - A formula field compares its result. RecordTypeId compares the label of
//     the record type, OwnerId, CreatedById and LastModifiedById the name.
//
// Formulas of rules do respect letter case; they are not compared here.
//
// NATIVE rule_criteria/org.tsv istest 50.0,62.0 workflow, Case and Lead assignment
// NATIVE rule_criteria/fields.tsv istest 62.0 workflow
// NATIVE rule_criteria/rules.tsv 62.0 assignment, duplicate (istest), sharing (rest);
// case.* holds RecordTypeId and date/time in an assignment rule
// NATIVE automation_residual_paths/org.tsv 62.0,67.0 Lead assignment
type ruleSubject struct {
	kind       ruleKind
	org        *storage.OrgState
	userID     storage.ID
	record     storage.Record
	definition storage.ObjectDefinition
}

// match answers the criteria of a rule. An empty filter asks for all of them.
// supported is false for criteria that Glade cannot compare.
func (r ruleSubject) match(items []storage.WorkflowCriteriaItem, filter string) (matched, supported bool) {
	if len(items) == 0 {
		return true, true
	}
	r.record = storage.WithStatusFlags(r.org, r.record)
	matches := make([]bool, len(items))
	for i, item := range items {
		match, ok := r.criterion(item)
		if !ok {
			return false, false
		}
		matches[i] = match
	}
	return evaluateLookupFilterLogic(filter, matches)
}

func (r ruleSubject) criterion(item storage.WorkflowCriteriaItem) (matched, supported bool) {
	item.Field = strings.TrimSpace(item.Field)
	if owner, name, ok := strings.Cut(item.Field, "."); ok && owner != "$User" {
		if lookup, ok := r.parentLookup(owner); ok && (r.kind == workflowRule || r.kind == assignmentRule) {
			parent, found := r.parent(lookup, owner)
			if !found {
				// Without a parent neither equals nor notEqual is true.
				return false, true
			}
			item.Field = name
			return parent.criterion(item)
		}
		item.Field = name // The object of the rule under another name, as Activity.
	}
	if r.captured(item.Field) && !r.checkboxAsBefore(item.Field) {
		if value, field, ok := r.value(item.Field); ok {
			operation := strings.ToLower(strings.TrimSpace(item.Operation))
			elements, err := lookupFilterLiteralValues(storage.Field{}, item.Value)
			if err != nil {
				return false, false
			}
			if matched, ok := r.compare(operation, value, field, elements); ok {
				return matched, true
			}
		}
	}
	if r.kind == sharingRule {
		return false, false // No access without a captured row.
	}
	// A kind of rule, a type of field or an operator without a captured row.
	return evaluateWorkflowCriteria(item, r.record, r.definition, r.namespace())
}

// checkboxAsBefore reports a checkbox whose value Glade does not know: a standard one
// that it never sets, and IsClosed or IsWon under a status that nothing describes. The
// shared comparison answers for it as release 0.5.4 did.
func (r ruleSubject) checkboxAsBefore(name string) bool {
	name, ok := storage.ResolveFieldName(r.definition, r.namespace(), name)
	return ok && r.definition.Fields[name].Type == storage.FieldBoolean &&
		(checkboxAnswersAsBefore(r.definition, name) || storage.StatusFlagUnknown(r.record, name))
}

// parentLookup is the field that leads to a parent of the type owner: Account.Name
// in a rule of Case goes through AccountId.
func (r ruleSubject) parentLookup(owner string) (string, bool) {
	if r.org == nil || strings.EqualFold(owner, r.definition.APIName) {
		return "", false
	}
	found := ""
	for name, field := range r.definition.Fields {
		if len(field.ReferenceTo) != 1 || !strings.EqualFold(field.ReferenceTo[0], owner) {
			continue
		}
		if strings.EqualFold(name, owner+"Id") {
			return name, true
		}
		if found != "" {
			found = "?"
			continue
		}
		found = name
	}
	return found, found != "" && found != "?"
}

func (r ruleSubject) parent(lookup, owner string) (ruleSubject, bool) {
	name, ok := storage.ResolveObjectName(*r.org, owner)
	if !ok {
		return ruleSubject{}, false
	}
	value, _ := formulaRecordField(r.record, lookup)
	_, record, ok := storage.LookupRecordByID(r.org.Objects[name].Records, idFromStorageValue(value))
	r.record, r.definition = record, r.org.Objects[name].Definition
	return r, ok && !record.System.IsDeleted
}

func (r ruleSubject) namespace() string {
	if r.org == nil {
		return ""
	}
	return r.org.Namespace
}

// value reads the field of a criterion. The type of the field that it returns
// is the type to compare as.
func (r ruleSubject) value(name string) (storage.Value, storage.Field, bool) {
	text := storage.Field{Type: storage.FieldString}
	if user, ok := strings.CutPrefix(name, storage.RuleUserPrefix); ok {
		return r.userValue(user)
	}
	name, ok := storage.ResolveFieldName(r.definition, r.namespace(), name)
	if !ok || name == "" {
		return storage.Value{}, storage.Field{}, false
	}
	field := r.definition.Fields[name]
	value, present := formulaRecordField(r.record, name)
	if r.record.ExplicitNulls[name] {
		value, present = storage.NullValue(), true
	}
	id := func(system storage.ID) storage.ID {
		if present {
			return idFromStorageValue(value)
		}
		return system
	}
	switch strings.ToLower(name) {
	case "recordtypeid":
		for _, recordType := range r.definition.RecordTypes {
			if recordType.ID != "" && storage.IDsEqual(recordType.ID, id("")) {
				return storage.StringValue(recordType.Name), text, true
			}
		}
		return storage.NullValue(), text, true
	case "ownerid":
		return r.nameOf(id(r.record.System.OwnerID)), text, true
	case "createdbyid":
		return r.nameOf(id(r.record.System.CreatedByID)), text, true
	case "lastmodifiedbyid":
		return r.nameOf(id(r.record.System.LastModifiedByID)), text, true
	case "createddate", "lastmodifieddate":
		stamp := r.record.System.CreatedDate
		if strings.EqualFold(name, "LastModifiedDate") {
			stamp = r.record.System.LastModifiedDate
		}
		if !present && stamp != "" {
			value, present = storage.DateTimeValue(stamp), true
		}
	}
	if field.Type == storage.FieldCalculated || field.Type == storage.FieldSummary {
		value, present = summaryRecordFieldValue(r.org, r.definition, r.record, name)
		switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
		case "DOUBLE", "DECIMAL", "CURRENCY", "PERCENT", "INTEGER":
			field = storage.Field{Type: storage.FieldDecimal}
		case "DATE":
			field = storage.Field{Type: storage.FieldDate}
		case "DATETIME":
			field = storage.Field{Type: storage.FieldDateTime}
		case "BOOLEAN":
			field = storage.Field{Type: storage.FieldBoolean}
		case "STRING", "TEXT":
			field = text
		default:
			return storage.Value{}, storage.Field{}, false
		}
	}
	if !present {
		value = storage.NullValue()
	}
	return value, field, true
}

func (r ruleSubject) user() storage.Record {
	if r.org == nil {
		return storage.Record{}
	}
	id := r.userID
	if id == "" {
		id = storage.DefaultUserID
	}
	_, user, _ := storage.LookupRecordByID(r.org.Objects["User"].Records, id)
	return user
}

// userValue reads a field of the running user, ProfileId as the profile name.
func (r ruleSubject) userValue(name string) (storage.Value, storage.Field, bool) {
	user := r.user()
	if user.ID == "" {
		return storage.Value{}, storage.Field{}, false
	}
	subject := ruleSubject{kind: r.kind, org: r.org, userID: r.userID, record: user, definition: r.org.Objects["User"].Definition}
	if strings.EqualFold(name, "ProfileId") {
		value, _ := user.GetField("ProfileId")
		_, profile, _ := storage.LookupRecordByID(r.org.Objects["Profile"].Records, idFromStorageValue(value))
		return profile.Fields["Name"], storage.Field{Type: storage.FieldString}, profile.ID != ""
	}
	return subject.value(name)
}

// nameOf is the name of the user or the queue with the id.
func (r ruleSubject) nameOf(id storage.ID) storage.Value {
	if r.org == nil || id == "" {
		return storage.NullValue()
	}
	for _, object := range []string{"User", "Group"} {
		_, record, ok := storage.LookupRecordByID(r.org.Objects[object].Records, id)
		if !ok {
			continue
		}
		if name, ok := record.GetField("Name"); ok && name.String != "" {
			return name
		}
		first, _ := record.GetField("FirstName")
		last, _ := record.GetField("LastName")
		return storage.StringValue(strings.TrimSpace(first.String + " " + last.String))
	}
	return storage.NullValue()
}

func (r ruleSubject) zone() *time.Location {
	if name, ok := r.user().GetField("TimeZoneSidKey"); ok {
		if zone, err := storage.LoadTimeZone(name.String); err == nil {
			return zone
		}
	}
	return time.UTC
}

// compare reports ok=false for an operator or a rule value without a captured
// row for the type.
func (r ruleSubject) compare(operation string, value storage.Value, field storage.Field, elements []string) (matched, ok bool) {
	blank := value.Kind == storage.ValueNull || value.Kind == ""
	switch field.Type {
	case storage.FieldString:
		return ruleText(operation, workflowValueString(value), elements, r.kind == sharingRule)
	case storage.FieldPicklist:
		if operation == "equals" || operation == "notequal" {
			for _, element := range slices.Clone(elements) {
				for _, entry := range field.PicklistValues {
					if element != "" && strings.EqualFold(entry.Label, element) {
						elements = append(elements, entry.Value)
					}
				}
			}
		}
		return ruleText(operation, workflowValueString(value), elements, false)
	case storage.FieldMultiPicklist:
		return ruleSelection(operation, workflowValueString(value), elements)
	case storage.FieldInteger, storage.FieldDecimal:
		return ruleNumber(operation, blank, value, elements)
	case storage.FieldDate:
		actual, valid := parseFormulaDate(value.String)
		return ruleOrder(operation, elements, blank, func(element string) (int, bool) {
			bound, err := time.Parse("1/2/2006", element)
			return actual.Compare(bound), err == nil && (blank || valid)
		})
	case storage.FieldDateTime:
		actual, valid := storage.ParseDateTime(value.String)
		var zone *time.Location
		return ruleOrder(operation, elements, blank, func(element string) (int, bool) {
			if zone == nil {
				zone = r.zone()
			}
			for _, layout := range []string{"1/2/2006, 3:04 PM", "1/2/2006 3:04 PM", "1/2/2006"} {
				if bound, err := time.ParseInLocation(layout, element, zone); err == nil {
					return actual.Compare(bound), blank || valid
				}
			}
			return 0, false
		})
	case storage.FieldBoolean:
		if len(elements) != 1 || operation != "equals" && operation != "notequal" {
			return false, false
		}
		want, err := strconv.ParseBool(strings.ToLower(elements[0]))
		if err != nil {
			return false, false
		}
		return (want == (value.Kind == storage.ValueBoolean && value.Boolean)) == (operation == "equals"), true
	}
	return false, false
}

func ruleText(operation, text string, elements []string, letterCase bool) (matched, ok bool) {
	fold := strings.ToLower
	if letterCase {
		fold = func(text string) string { return text }
	}
	text = fold(strings.TrimSpace(text))
	test := func(element string) bool { return text == element }
	switch operation {
	case "equals", "notequal":
	case "startswith":
		test = func(element string) bool { return strings.HasPrefix(text, element) }
	case "contains", "notcontain":
		test = func(element string) bool { return strings.Contains(text, element) }
	default:
		return false, false
	}
	found := slices.ContainsFunc(elements, func(element string) bool { return test(fold(element)) })
	return found != (operation == "notequal" || operation == "notcontain"), true
}

func ruleSelection(operation, text string, elements []string) (matched, ok bool) {
	elements = strings.FieldsFunc(strings.Join(elements, ";"), func(r rune) bool { return r == ';' })
	if len(elements) == 0 {
		elements = []string{""}
	}
	selected := strings.Split(strings.ToLower(text), ";")
	has := func(element string) bool {
		return slices.Contains(selected, strings.ToLower(strings.TrimSpace(element)))
	}
	switch operation {
	case "equals", "notequal":
		return ruleText(operation, text, elements, false)
	case "includes":
		return slices.ContainsFunc(elements, has), true
	case "excludes":
		return slices.ContainsFunc(elements, func(element string) bool { return !has(element) }), true
	}
	return false, false
}

func ruleNumber(operation string, blank bool, value storage.Value, elements []string) (matched, ok bool) {
	actual, valid := storedNumber(value)
	return ruleOrder(operation, elements, blank, func(element string) (int, bool) {
		bound, err := strconv.ParseFloat(strings.ReplaceAll(element, ",", ""), 64)
		return cmp.Compare(actual, bound), err == nil && (blank || valid)
	})
}

// ruleOrder compares a value with bounds. compare places the value against one
// bound and reports false for a bound, or a value, that it cannot read.
func ruleOrder(operation string, elements []string, blank bool, compare func(element string) (int, bool)) (matched, ok bool) {
	place := func(element string) (int, bool) {
		if element == "" {
			if blank {
				return 0, true
			}
			return 1, true
		}
		order, ok := compare(element)
		if blank {
			order = -1
		}
		return order, ok
	}
	if operation == "equals" || operation == "notequal" {
		for _, element := range elements {
			order, readable := place(element)
			ok = ok || readable
			matched = matched || readable && order == 0
		}
		return ok && matched != (operation == "notequal"), ok
	}
	if len(elements) != 1 || elements[0] == "" {
		return false, false
	}
	order, ok := place(elements[0])
	if !ok {
		return false, false
	}
	switch operation {
	case "greaterthan":
		return order > 0, true
	case "greaterorequal":
		return order >= 0, true
	case "lessthan":
		return order < 0, true
	case "lessorequal":
		return order <= 0, true
	}
	return false, false
}

func storedNumber(value storage.Value) (float64, bool) {
	switch value.Kind {
	case storage.ValueInteger:
		return float64(value.Integer), true
	case storage.ValueDecimal:
		number, err := strconv.ParseFloat(strings.TrimSpace(value.Decimal), 64)
		if err != nil {
			number, err = strconv.ParseFloat(strings.TrimSpace(value.String), 64)
		}
		return number, err == nil
	}
	return 0, false
}
