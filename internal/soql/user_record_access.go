package soql

import (
	"errors"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// UserRecordAccessProjectionError validates the restricted projection surface
// exposed by the record-access pseudo-parent, independently of ordinary lookups.
func UserRecordAccessProjectionError(parentObject, remainder string) error {
	message := ""
	if !storage.SupportsUserRecordAccessRelationship(parentObject) {
		message = MissingRelationshipMessage("UserRecordAccess", "field path")
	} else if _, ok := storage.UserRecordAccessRelationshipField(remainder); ok {
		return nil
	} else if strings.EqualFold(remainder, "Id") || strings.EqualFold(remainder, "RecordId") || strings.EqualFold(remainder, "UserId") {
		message = "Can select only a Has*Access field, and MaxAccessLevel"
	} else {
		message = MissingColumnMessage(remainder, "UserRecordAccess")
	}
	return queryError(message, message)
}

// projectedRecordID exposes the target Id on direct access results.
// The underlying records keep separate keys for each user.
func projectedRecordID(definition storage.ObjectDefinition, record storage.Record) storage.ID {
	if definition.APIName == "UserRecordAccess" {
		if target := record.Fields["RecordId"]; target.Kind == storage.ValueID {
			return target.ID
		}
	}
	return record.ID
}

func userRecordAccessSegment(field string) int {
	parts := strings.Split(field, ".")
	for i, part := range parts[:len(parts)-1] {
		if strings.EqualFold(part, "UserRecordAccess") {
			return i
		}
	}
	return -1
}

// SelectsUserRecordAccess reports whether q or a child query selects a field of
// the UserRecordAccess pseudo-parent.
func (q Query) SelectsUserRecordAccess() bool {
	return slices.ContainsFunc(q.Fields, func(field string) bool { return userRecordAccessSegment(field) >= 0 }) ||
		slices.ContainsFunc(q.ChildQueries, func(child ChildQuery) bool { return child.Query.SelectsUserRecordAccess() })
}

// SavedUserRecordAccessIDError returns the explicit Id diagnostic for a saved
// Apex SYSTEM_MODE lookup that names both its user and its target records.
func SavedUserRecordAccessIDError(query Query) string {
	if query.SecurityMode != "SYSTEM_MODE" || !strings.EqualFold(query.Object, "UserRecordAccess") ||
		query.ForView || query.ForReference || query.ForUpdate {
		return ""
	}
	var id, recordID bool
	for _, field := range query.Fields {
		switch strings.ToLower(field) {
		case "id":
			id = true
		case "recordid":
			recordID = true
		default:
			if _, ok := storage.UserRecordAccessRelationshipField(field); !ok {
				return ""
			}
		}
	}
	if id && recordID {
		return "Can select only RecordId, a Has*Access field, and MaxAccessLevel"
	}
	return ""
}

// UserRecordAccessQueryError rejects clauses unavailable on the pseudo-parent.
// Direct query filter operands are validated after bind expansion.
func UserRecordAccessQueryError(query Query) error {
	if strings.EqualFold(query.Object, "UserRecordAccess") {
		return nil
	}
	failure := func(clause string) error {
		message := "You cannot " + clause + " UserRecordAccess when used in a relationship"
		return queryError(message, message)
	}
	var conditionUses func(*Condition) bool
	conditionUses = func(condition *Condition) bool {
		if condition == nil {
			return false
		}
		if userRecordAccessSegment(condition.Field) >= 0 {
			return true
		}
		for i := range condition.And {
			if conditionUses(&condition.And[i]) {
				return true
			}
		}
		for i := range condition.Or {
			if conditionUses(&condition.Or[i]) {
				return true
			}
		}
		return false
	}
	if conditionUses(query.Where) {
		return failure("filter on")
	}
	for _, field := range query.GroupBy {
		if userRecordAccessSegment(field) >= 0 {
			return failure("group by")
		}
	}
	for _, order := range query.Order {
		if userRecordAccessSegment(order.Field) >= 0 {
			return failure("order by")
		}
	}
	return nil
}

// Validate the expanded filter operands. The malformed ID text in the native
// capture is a RecordId. UserId may name the local actor in an unseeded org.
func validateDirectUserRecordAccessFilters(query Query) error {
	if query.Where == nil {
		return nil
	}
	recordIDOnly := len(query.Fields) == 1 && userRecordAccessDirectField(query.Fields[0]) == "recordid"
	if message := userRecordAccessFilterMessage(query.Where, recordIDOnly); message != "" {
		return &QueryError{Message: message, Err: errors.New(message)}
	}
	return nil
}

func userRecordAccessDirectField(field string) string {
	return strings.TrimPrefix(strings.ToLower(field), "userrecordaccess.")
}

const invalidAccessFilter = "Can filter on only UserId = [single ID], either RecordId = [single ID] or RecordId IN [list of IDs], and Has*Access = true"

func userRecordAccessFilterMessage(condition *Condition, recordIDOnly bool) string {
	for i := range condition.And {
		if message := userRecordAccessFilterMessage(&condition.And[i], recordIDOnly); message != "" {
			return message
		}
	}
	for i := range condition.Or {
		if message := userRecordAccessFilterMessage(&condition.Or[i], recordIDOnly); message != "" {
			return message
		}
	}
	field := userRecordAccessDirectField(condition.Field)
	if field != "userid" && field != "recordid" {
		return ""
	}
	values := condition.Values
	switch {
	case !condition.Not && condition.Op == "=":
		values = []storage.Value{condition.Value}
	case !condition.Not && field == "recordid" && condition.Op == "IN" && condition.Subquery == nil:
	default:
		return invalidAccessFilter
	}
	for _, value := range values {
		if value.Kind != storage.ValueID && value.Kind != storage.ValueString {
			return invalidAccessFilter
		}
		if field == "recordid" && storage.ValidateID(idFromValue(value)) != nil {
			if recordIDOnly {
				return "Where clause must contain Has*Access = true when selecting only RecordId"
			}
			return invalidAccessFilter
		}
	}
	return ""
}

func validateUserRecordAccessProjection(org storage.OrgState, definition storage.ObjectDefinition, field string) (bool, error) {
	if userRecordAccessSegment(field) < 0 {
		return false, nil
	}
	if base, ok := stripQualifiedCurrentObjectField(org, definition, field); ok {
		field = base
	}
	segment, remainder, ok := strings.Cut(field, ".")
	if !ok {
		return false, nil
	}
	if strings.EqualFold(segment, "UserRecordAccess") {
		return true, UserRecordAccessProjectionError(definition.APIName, remainder)
	}
	for _, relation := range matchingParentRelations(&org, definition, segment) {
		for _, parent := range relation.ParentObjects {
			parentOrg, canonical, found := orgWithLazyStandardObject(org, parent)
			if !found {
				continue
			}
			if handled, err := validateUserRecordAccessProjection(parentOrg, parentOrg.Objects[canonical].Definition, remainder); handled {
				return true, err
			}
		}
	}
	return false, nil
}

func userRecordAccessProjectionValue(org storage.OrgState, record storage.Record, field string, context ExecutionContext) (string, storage.Value, bool) {
	index := userRecordAccessSegment(field)
	if index < 0 {
		return "", storage.Value{}, false
	}
	parts := strings.Split(field, ".")
	current := record
	for i, relationship := range parts[:index] {
		_, parent, ok := parentRelationshipRecord(org, current, relationship)
		if !ok {
			return strings.Join(parts[:i+1], "."), storage.NullValue(), true
		}
		current = parent
	}
	leaf, ok := storage.UserRecordAccessRelationshipField(strings.Join(parts[index+1:], "."))
	if !ok {
		return "", storage.Value{}, false
	}
	parts[index] = "UserRecordAccess"
	parts[index+1] = leaf.APIName
	key := strings.Join(parts, ".")
	if context.UserRecordAccess == nil {
		return key, storage.NullValue(), true
	}
	accessFn := context.UserRecordAccess
	if index > 0 && context.NestedUserRecordAccess != nil {
		accessFn = context.NestedUserRecordAccess
	}
	access := accessFn(current.Object, callbackRecord(current.Object, current))
	value, ok := access.GetField(leaf.APIName)
	if !ok {
		value = storage.NullValue()
	}
	return key, value.Clone(), true
}

// UserRecordAccessOperandError checks expanded predicates in source order.
// NATIVE record_access_limit, record_access_predicates, record_access_disjoint.
// An oversized dynamic list still filters rows but does not supply the lookup
// IDs. A later small operand can supply them. Inline queries reject a second
// operand before binding (record_access_overflow).
func UserRecordAccessOperandError(query Query, inline bool) string {
	var selected, oversized, accessFilter bool
	var visit func(*Condition) string
	visit = func(c *Condition) string {
		if c == nil || c.Not {
			return ""
		}
		if len(c.Or) != 0 {
			if _, named := UserRecordAccessRecordIDs(c); named {
				return invalidAccessFilter
			}
			return ""
		}
		for i := range c.And {
			if message := visit(&c.And[i]); message != "" {
				return message
			}
		}
		field := userRecordAccessDirectField(c.Field)
		if field != "recordid" {
			if f, ok := storage.UserRecordAccessRelationshipField(field); ok && f.Type == storage.FieldBoolean {
				accessFilter = true
			}
			return ""
		}
		ids, named := UserRecordAccessRecordIDs(c)
		if !named {
			return ""
		}
		if selected || inline && oversized {
			return invalidAccessFilter
		}
		if len(ids) > 200 {
			oversized = true
		} else {
			selected = true
		}
		return ""
	}
	if message := visit(query.Where); message != "" {
		return message
	}
	if oversized && !selected {
		return "Number of records exceeds limit: 200"
	}
	if selected && accessFilter && len(query.Fields) > 1 {
		return "Cannot filter on a Has*Access field when selecting a result field in addition to RecordId"
	}
	return ""
}

// UserRecordAccessRecordIDs returns the Ids that the RecordId filter of a direct
// UserRecordAccess query names. It reports false when a row for another record
// could still match, and for an operand that is not a plain Id.
func UserRecordAccessRecordIDs(where *Condition) ([]storage.ID, bool) {
	switch {
	case where == nil || where.Not:
		return nil, false
	case len(where.And) != 0:
		for i := range where.And {
			// Every condition of an AND must match, so one that names Ids will do.
			if ids, named := UserRecordAccessRecordIDs(&where.And[i]); named {
				return ids, true
			}
		}
		return nil, false
	case len(where.Or) != 0:
		var all []storage.ID
		for i := range where.Or {
			ids, named := UserRecordAccessRecordIDs(&where.Or[i])
			if !named {
				return nil, false
			}
			all = append(all, ids...)
		}
		return all, true
	}
	if userRecordAccessDirectField(where.Field) != "recordid" || where.Formula != nil || where.Range || where.Subquery != nil {
		return nil, false
	}
	values := where.Values
	switch where.Op {
	case "=":
		values = []storage.Value{where.Value}
	case "IN":
	default:
		return nil, false
	}
	ids := make([]storage.ID, 0, len(values))
	for _, value := range values {
		id := idFromValue(value)
		if storage.ValidateID(id) != nil {
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}
