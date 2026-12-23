package soql

import "strings"

// FunctionColumn is a column that a query function takes. Nested says it is
// inside a further function, as in FORMAT(MAX(Amount)).
type FunctionColumn struct {
	Name   string
	Nested bool
}

// FieldFunctionColumns returns the upper-case function of a SELECT, WHERE,
// GROUP BY or ORDER BY expression, such as DISTANCE or CALENDAR_YEAR, and the
// columns its arguments name. The function is empty for a plain column.
//
// NATIVE soql_function_columns internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func FieldFunctionColumns(expression string) (function string, columns []FunctionColumn) {
	parsed, ok := parseSelectFieldExpression(expression)
	if !ok {
		return "", nil
	}
	for _, arg := range parsed.Args {
		column := FunctionColumn{Name: strings.TrimSpace(arg)}
		for {
			open := strings.IndexByte(column.Name, '(')
			if open <= 0 || !strings.HasSuffix(column.Name, ")") {
				break
			}
			column = FunctionColumn{Name: strings.TrimSpace(column.Name[open+1 : len(column.Name)-1]), Nested: true}
		}
		// A literal, a bind and the numbers of GEOLOCATION are not columns.
		if column.Name != "" && !strings.ContainsAny(column.Name, "(,'\":") && !numericLiteral(column.Name) {
			columns = append(columns, column)
		}
	}
	return parsed.Func, columns
}

// FieldFunctionAliased reports a function expression of a SELECT list that has
// an alias.
func FieldFunctionAliased(expression string) bool {
	parsed, ok := parseSelectFieldExpression(expression)
	return ok && parsed.Alias != ""
}

// FieldFunctionTakesAggregate reports a function expression around an aggregate,
// such as FORMAT(MAX(Amount)): its query returns aggregate results.
func FieldFunctionTakesAggregate(expression string) bool {
	parsed, ok := parseSelectFieldExpression(expression)
	if !ok {
		return false
	}
	for _, arg := range parsed.Args {
		for {
			function, rest, call := strings.Cut(arg, "(")
			if !call {
				break
			}
			if isAggregateFunc(strings.TrimSpace(function)) {
				return true
			}
			arg = rest
		}
	}
	return false
}

// NestedFieldFunction returns the function, as the query writes it, that is the argument of a
// function expression, as MAX in FORMAT(MAX(Amount)).
func NestedFieldFunction(expression string) string {
	parsed, ok := parseSelectFieldExpression(expression)
	if !ok || len(parsed.Args) != 1 {
		return ""
	}
	function, _, call := strings.Cut(parsed.Args[0], "(")
	if !call {
		return ""
	}
	return strings.TrimSpace(function)
}

// IsDateFunction reports a function that takes a part of a date, such as
// CALENDAR_YEAR.
func IsDateFunction(name string) bool {
	switch strings.ToUpper(name) {
	case "CALENDAR_MONTH", "CALENDAR_QUARTER", "CALENDAR_YEAR", "DAY_IN_MONTH", "DAY_IN_WEEK", "DAY_IN_YEAR", "DAY_ONLY",
		"FISCAL_MONTH", "FISCAL_QUARTER", "FISCAL_YEAR", "HOUR_IN_DAY", "WEEK_IN_MONTH", "WEEK_IN_YEAR":
		return true
	}
	return false
}
