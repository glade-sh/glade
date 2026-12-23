package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/soql"
)

type queryClause int

const (
	querySelect queryClause = iota
	queryWhere
	queryGroupBy
	queryOrderBy
)

const toLabelFieldMessage = "only picklist fields, field history, or platform entity fields (or Record Type Name, Description in the SELECT list) support translation"

// distanceColumnTypes gives the org's name of a column type, by lower-case
// metadata or describe type. DISTANCE names it for a column of a wrong type.
// A location has none.
var distanceColumnTypes = map[string]string{
	"autonumber": "AutoNumber", "boolean": "Boolean", "checkbox": "Boolean", "currency": "Currency",
	"date": "DateOnly", "datetime": "DateTime", "double": "Double", "email": "Email", "id": "EntityId",
	"longtextarea": "StringPlusClob", "lookup": "EntityId", "masterdetail": "EntityId",
	"multipicklist": "MultiEnum", "multiselectpicklist": "MultiEnum", "number": "Double", "percent": "Percent",
	"phone": "Phone", "picklist": "DynamicEnum", "reference": "EntityId", "string": "Text", "text": "Text",
	"textarea": "MultiLineText", "time": "TimeOnly", "url": "Url",
}

// queryFunctionProblem returns the problem of a query function whose columns
// all exist: a function its clause does not take, toLabel of a column without
// labels, a converted currency in an org with one currency, or DISTANCE of a
// column that is not a location. A selected toLabel or convertCurrency is
// checked only when it has an alias or, for toLabel, the query is grouped.
// start is the offset of the expression.
//
// NATIVE soql_function_columns internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func (c querySemanticsChecker) queryFunctionProblem(clause queryClause, objectName, expression string, ctx queryTextContext, start int, grouped bool) []diagnostic.Diagnostic {
	function, columns := soql.FieldFunctionColumns(expression)
	if function == "" || c.anonymousRoute {
		return nil
	}
	message := ""
	inner := soql.NestedFieldFunction(expression)
	aliased := soql.FieldFunctionAliased(expression)
	switch {
	case inner != "" && inner != "FORMAT" && (function == "TOLABEL" && clause != queryOrderBy && clause != queryGroupBy || function == "CONVERTCURRENCY" && clause == querySelect):
		message = "nested functional syntax can only be used in the following manner: date_function(convertTimezone(columnName)): " + inner
	case function == "FORMAT" && clause == querySelect && !grouped && soql.IsDateFunction(inner):
		message = "Date-aggregate functions can only be selected in grouped queries"
	case function == "FORMAT" && (clause == queryWhere || clause == queryOrderBy):
		message = "formatting is only supported in the SELECT list"
	case function == "CONVERTCURRENCY" && clause == queryWhere:
		message = "currency conversion is only supported in the SELECT list"
	case function == "CONVERTCURRENCY" && clause == queryOrderBy:
		message = "Invalid aggregate function: convertCurrency"
	case function == "TOLABEL" && clause == queryOrderBy:
		message = "Invalid aggregate function: toLabel"
	case function == "TOLABEL" && clause == queryGroupBy:
		message = "Only date aggregate functions are allowed as grouping expressions: toLabel"
	case (function == "CONVERTCURRENCY" || function == "FORMAT" && strings.EqualFold(inner, "CONVERTCURRENCY")) && aliased && c.customSchemaClosed:
		message = "currency conversion not supported in this organization"
	case function == "TOLABEL" && len(columns) == 1 && !columns[0].Nested && (clause == queryWhere || aliased || grouped):
		object, name, columnType := c.queryColumnType(objectName, columns[0].Name)
		recordTypeText := clause == querySelect && strings.EqualFold(object, "RecordType") && (strings.EqualFold(name, "Name") || strings.EqualFold(name, "Description"))
		column := distanceColumnTypes[columnType]
		if (column != "" || columnType == "location") && !strings.HasSuffix(column, "Enum") && !recordTypeText && !toLabelHistoryColumn(object, name) && !activitySubjectColumn(object, name) {
			message = toLabelFieldMessage
		}
	case function == "DISTANCE" && clause == queryWhere:
		for _, column := range columns {
			if _, _, columnType := c.queryColumnType(objectName, column.Name); distanceColumnTypes[columnType] != "" {
				message := "Invalid field type: ColumnType." + distanceColumnTypes[columnType] + ". The distance() function supports only fields of type geolocation."
				_, offset := ctx.functionColumn(column.Name, start)
				return []diagnostic.Diagnostic{c.deployedQueryProblem(ctx, ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", message), offset, message)}
			}
		}
	}
	if message == "" {
		return nil
	}
	return []diagnostic.Diagnostic{c.deployedQueryMessage(ctx, ctx.openingBracketDiagnostic("GLADESEMA_QUERY_CONTRACT", message))}
}

// toLabelHistoryColumn reports the columns of a history object that hold the
// changed field and its values.
func toLabelHistoryColumn(object, name string) bool {
	object = strings.ToLower(object)
	if !strings.HasSuffix(object, "history") {
		return false
	}
	switch strings.ToLower(name) {
	case "field", "oldvalue", "newvalue":
		return true
	}
	return false
}

// declaredCustomFieldNames lists the custom fields of the declared objects.
// Activity declares its fields for the activity objects.
func declaredCustomFieldNames(objects []schema.Object) map[string]bool {
	names := make(map[string]bool)
	for _, object := range objects {
		if object.WithheldFieldsOnly {
			continue
		}
		owners := []string{object.Name}
		if strings.EqualFold(object.Name, "Activity") {
			owners = append(owners, schema.ActivityFieldObjects...)
		}
		for _, field := range object.Fields {
			if !semaHasAPISuffixFold(field.Name, "__c") {
				continue
			}
			for _, owner := range owners {
				names[normalizeName(owner)+"."+normalizeName(field.Name)] = true
			}
		}
	}
	return names
}

func (c querySemanticsChecker) customFieldDeclared(objectName, fieldName string) bool {
	if object, ok := c.object(objectName); ok {
		objectName = object.Name
	}
	return c.declaredCustomFields[normalizeName(objectName)+"."+normalizeName(fieldName)]
}

// activitySubjectColumn reports the subject of an activity. It is a combobox:
// text with a list of values, which has labels.
func activitySubjectColumn(object, name string) bool {
	return strings.EqualFold(name, "Subject") && slices.Contains([]string{"task", "event", "openactivity", "activityhistory"}, strings.ToLower(object))
}

// queryColumnType returns the object, the name and the lower-case type of a
// column path. The type is empty when it is not certain: an undeclared custom
// field of an open schema gets a type from its use.
func (c querySemanticsChecker) queryColumnType(objectName, path string) (object, name, columnType string) {
	parts := strings.Split(path, ".")
	if len(parts) > 1 && c.apiNamesMatch(parts[0], objectName) {
		parts = parts[1:]
	}
	for _, relationship := range parts[:len(parts)-1] {
		_, target, ok := c.relationshipField(objectName, relationship)
		if !ok {
			return "", "", ""
		}
		objectName = target
	}
	name = parts[len(parts)-1]
	field, ok := c.field(objectName, name)
	if !ok || !c.customSchemaClosed && strings.HasSuffix(strings.ToLower(name), "__c") && !c.customFieldDeclared(objectName, field.Name) {
		return objectName, name, ""
	}
	return objectName, name, strings.ToLower(c.certainFieldType(objectName, field))
}
