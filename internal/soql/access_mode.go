package soql

import (
	"errors"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/storage"
)

// SecurityEnforcedRemovedMessage is the error for WITH SECURITY_ENFORCED from
// API 67, in a top-level or a child query.
const SecurityEnforcedRemovedMessage = "WITH SECURITY_ENFORCED is no longer supported, use WITH USER_MODE instead."

// ErrSemiJoinAccessMode marks a syntax error that Apex reports with the same
// text for an inline and a dynamic query.
var ErrSemiJoinAccessMode = errors.New("soql: access mode in a semi-join")

// RESTSyntaxError carries the position and text a REST query reports for a
// syntax error. Salesforce points one character before an unexpected token.
// Apex callers keep the wrapped error.
type RESTSyntaxError struct {
	Offset  int
	Message string
	Err     error
}

func (e *RESTSyntaxError) Error() string { return e.Err.Error() }
func (e *RESTSyntaxError) Unwrap() error { return e.Err }

// SecurityEnforcedOffset returns the byte offset of the first WITH
// SECURITY_ENFORCED in the query and its child queries. REST never allows it.
func SecurityEnforcedOffset(query Query) (int, bool) {
	for _, item := range query.ChildQueries {
		if offset, ok := SecurityEnforcedOffset(item.Query); ok {
			return offset, true
		}
	}
	return query.SecurityModeOffset, strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED")
}

// AccessModeError returns the native error for an access mode the query may
// not use at the source API version, or an empty string. Salesforce reads a
// query in order: the object, each selected field and child query, the
// semi-joins, the access mode, then the filter and the later clauses. The second
// result is the part it reads before the mode. An unknown name there is reported in its place.
// NATIVE soql_nested_access_mode/org.tsv anonymous and istest 50.0-68.0
// NATIVE soql_access_mode_order/org.tsv anonymous 50.0-68.0
func AccessModeError(query Query, apiVersion string) (string, Query) {
	removed := apexversion.Enabled(apiVersion, apexversion.SecureDefaults)
	mode, before := query.childAccessMode()
	switch {
	case mode == "" && (!removed || !strings.EqualFold(query.SecurityMode, "SECURITY_ENFORCED")):
		return "", Query{}
	case mode == "":
		return SecurityEnforcedRemovedMessage, query.selection()
	case removed && mode == "SECURITY_ENFORCED":
		return SecurityEnforcedRemovedMessage, before
	}
	return "WITH " + mode + " clause is only supported on top-level queries", before
}

// childAccessMode finds the first child query with an access mode and returns
// the part of the query up to it.
func (query Query) childAccessMode() (string, Query) {
	for i, item := range query.ChildQueries {
		mode, before := item.Query.childAccessMode()
		if mode == "" {
			mode, before = strings.ToUpper(item.Query.SecurityMode), item.Query.selection()
		}
		if mode == "" {
			continue
		}
		return mode, query.selectionUpTo(i, before)
	}
	return "", Query{}
}

// selectionUpTo keeps the object and the select list up to the child query at
// the index, of which it keeps the given part.
func (query Query) selectionUpTo(child int, before Query) Query {
	part, item := query.selection(), query.ChildQueries[child]
	part.Where = nil
	part.Fields = part.Fields[:min(item.After, len(part.Fields))]
	part.Typeofs = slices.DeleteFunc(slices.Clone(part.Typeofs), func(spec TypeofSpec) bool { return spec.After > item.After })
	item.Query = before
	part.ChildQueries = append(slices.Clone(part.ChildQueries[:child]), item)
	return part
}

// selection keeps what Salesforce reads before an access mode: the object, the
// select list with its child queries, and the semi-joins.
func (query Query) selection() Query {
	children := slices.Clone(query.ChildQueries)
	for i := range children {
		children[i].Query = children[i].Query.selection()
	}
	part := Query{Object: query.Object, Fields: query.Fields, ChildQueries: children, Typeofs: query.Typeofs,
		Aggregates: query.Aggregates, Count: query.Count, TimeZoneID: query.TimeZoneID, selectFieldOffsets: query.selectFieldOffsets,
		fromRelationships: query.fromRelationships, ApexChildRelationshipAPI: query.ApexChildRelationshipAPI, ExplicitOnlyFields: query.ExplicitOnlyFields, selectionOnly: true}
	if joins, ok := SemiJoins(query.Where); ok {
		part.Where = &joins
	}
	return part
}

// SemiJoins returns the semi-joins and anti-joins of a filter without its other
// conditions and without the filters inside each join.
func SemiJoins(where *Condition) (Condition, bool) {
	if !where.HasSemiAntiJoin() {
		return Condition{}, false
	}
	if where.Subquery != nil {
		join, inner := *where, where.Subquery.selection()
		join.Subquery = &inner
		return join, true
	}
	part := Condition{Parenthesized: where.Parenthesized, SourceAnd: where.SourceAnd, Not: where.Not}
	for _, list := range []struct {
		from []Condition
		to   *[]Condition
	}{{where.And, &part.And}, {where.Or, &part.Or}} {
		for i := range list.from {
			if join, ok := SemiJoins(&list.from[i]); ok {
				*list.to = append(*list.to, join)
			}
		}
	}
	return part, true
}

// MissingPackageObject checks the FROM names before runtime field access checks.
func (q Query) MissingPackageObject(org storage.OrgState) bool {
	missing := func(name string) bool {
		if storage.StripAnyNamespaceToken(name) == name {
			return false
		}
		_, ok := storage.ResolveVisibleObjectName(org, name)
		return !ok
	}
	if missing(q.Object) {
		return true
	}
	if !q.Where.HasSemiAntiJoin() {
		return false
	}
	joins, _, _ := semiAntiConditions(q.Where)
	for _, join := range joins {
		if missing(join.Subquery.Object) {
			return true
		}
	}
	return false
}

// ValidateSelectionReferences reports the first unknown name in the order
// Salesforce reads a query: the select list, then the semi-joins. It leaves the
// other conditions and the later clauses to ValidateReferences.
// NATIVE soql_access_mode_order/org.tsv dSemiSelect, dSemiAfterWhere anonymous 50.0-68.0
func ValidateSelectionReferences(org storage.OrgState, objectName string, definition storage.ObjectDefinition, query Query, mode string) error {
	part := query.selection()
	joins := part.Where
	part.Where = nil
	if err := validateQueryReferences(org, definition, part, mode); err != nil || joins == nil {
		return err
	}
	part.Where = joins
	if err := validateSemiAntiJoinReferences(org, objectName, part, definition); err != nil {
		return err
	}
	return validateQueryReferences(org, definition, part, mode)
}
