package server

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// restQueryErrorText is the message of a query rejection, without the local
// "soql:" prefix of the Go error. A bare "unexpected token" message is what
// Apex shows; no row gives it for REST, so such a rejection keeps its text.
func restQueryErrorText(err error) string {
	var issue *soql.QueryError
	if errors.As(err, &issue) && issue.Message != "" && !strings.HasPrefix(issue.Message, "unexpected token: ") {
		return issue.Message
	}
	return err.Error()
}

// writeRESTQueryRejection reports a query rejection that names no missing column.
// NATIVE g2p_rest_query org.tsv typeof-reject-nonpoly, agg-custom-group rest 62.0-68.0
func writeRESTQueryRejection(w http.ResponseWriter, queryText string, err error, invalidField serverErrorKind) {
	kind, message := errMalformedQuery, restQueryErrorText(err)
	var issue *soql.QueryError
	if errors.As(err, &issue) {
		if issue.InvalidField {
			kind = invalidField
		}
		if issue.GroupField != "" {
			if offset, ok := soql.QueryClauseFieldOffset(queryText, "GROUP", issue.GroupField); ok {
				message = restQueryErrorAt(queryText, offset, message)
			}
		}
	}
	writeSalesforceError(w, kind, message)
}

// rejectUnlabeledToLabel refuses an aliased toLabel of a person's or group's
// Name, or of the Name of a custom object. Neither has translations.
// NATIVE g2p_rest_query org.tsv custom-owner-alias rest 62.0-68.0
func rejectUnlabeledToLabel(w http.ResponseWriter, org storage.OrgState, query soql.Query) bool {
	for _, field := range query.Fields {
		function, columns := soql.FieldFunctionColumns(field)
		if function != "TOLABEL" || len(columns) != 1 || columns[0].Nested || !soql.FieldFunctionAliased(field) {
			continue
		}
		if unlabeledNameColumn(org, query.Object, columns[0].Name) {
			writeSalesforceError(w, errMalformedQuery, "only picklist fields, field history, or platform entity fields (or Record Type Name, Description in the SELECT list) support translation")
			return true
		}
	}
	return false
}

func unlabeledNameColumn(org storage.OrgState, objectName, path string) bool {
	current, ok := storage.ResolveObjectName(org, objectName)
	if !ok {
		return false
	}
	parts := strings.Split(path, ".")
	if len(parts) > 1 && strings.EqualFold(parts[0], current) {
		parts = parts[1:]
	}
	if !strings.EqualFold(parts[len(parts)-1], "Name") {
		return false
	}
	for i, relationship := range parts[:len(parts)-1] {
		if i == len(parts)-2 {
			switch strings.ToLower(relationship) {
			case "owner", "createdby", "lastmodifiedby":
				return true
			}
		}
		next := ""
		for _, relation := range org.Objects[current].Definition.Relations {
			if strings.EqualFold(relation.ParentRelationship, relationship) && len(relation.ParentObjects) == 1 {
				next, _ = storage.ResolveObjectName(org, relation.ParentObjects[0])
			}
		}
		if next == "" {
			return false
		}
		current = next
	}
	return len(parts) > 1 && (current == "User" || current == "Group") || strings.HasSuffix(strings.ToLower(current), "__c")
}

// restAggregateAliasedID reports a count aliased Id. Salesforce writes Id as
// text, so the count breaks the response after the first record's attributes.
// NATIVE g2p_rest_query org.tsv aggalias-id rest 62.0-68.0
func restAggregateAliasedID(query soql.Query, version string) bool {
	if capturedRESTMajor(version) == 0 {
		return false
	}
	for _, aggregate := range query.Aggregates {
		if aggregate.Alias == "Id" && (strings.EqualFold(aggregate.Func, "COUNT") || strings.EqualFold(aggregate.Func, "COUNT_DISTINCT")) {
			return true
		}
	}
	return false
}

func writeRESTAggregateIDFailure(w http.ResponseWriter, rows int) bool {
	if rows == 0 {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"totalSize":` + strconv.Itoa(rows) + `,"done":true,"records":[{"attributes":{"type":"AggregateResult"}}]}` +
		`[{"message":"class java.lang.Integer cannot be cast to class java.lang.String (java.lang.Integer and java.lang.String are in module java.base of loader 'bootstrap')","errorCode":"JSON_PARSER_ERROR"}]`))
	return true
}
