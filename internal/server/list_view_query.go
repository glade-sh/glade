package server

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// A list view describes each filter twice, as a condition and in SOQL.
// NATIVE describe_rest_list_view/filters.tsv.
type listViewCondition struct {
	tree map[string]any
	text string
}

func joinViewConditions(parts []listViewCondition, conjunction string) listViewCondition {
	if len(parts) == 1 {
		return parts[0]
	}
	nodes := make([]map[string]any, 0, len(parts))
	terms := make([]string, len(parts))
	for i, part := range parts {
		terms[i] = part.text
		if part.tree["conjunction"] == conjunction {
			nodes = append(nodes, part.tree["conditions"].([]map[string]any)...)
			continue
		}
		nodes = append(nodes, part.tree)
		if part.tree["conjunction"] != nil {
			terms[i] = "(" + part.text + ")"
		}
	}
	return listViewCondition{
		tree: map[string]any{"conditions": nodes, "conjunction": conjunction},
		text: strings.Join(terms, " "+strings.ToUpper(conjunction)+" "),
	}
}

var listViewNumber = regexp.MustCompile(`^[+-]?[0-9]+([.][0-9]+)?$`)

var listViewRelativeDate = regexp.MustCompile(`^[A-Z][A-Z_]*(:[0-9]+)?$`)

func listViewLiteral(kind, value string) (string, bool) {
	if value == "" {
		return "null", true
	}
	switch kind {
	case "boolean":
		switch strings.ToLower(value) {
		case "1", "true":
			return "true", true
		case "0", "false":
			return "false", true
		}
		return "", false
	case "double", "int", "percent", "currency":
		return value, listViewNumber.MatchString(value)
	case "date", "datetime":
		return value, listViewRelativeDate.MatchString(value)
	case "picklist", "string", "email", "phone", "url":
		value = strings.ReplaceAll(value, `\`, `\\`)
		return "'" + strings.ReplaceAll(value, "'", `\'`) + "'", true
	}
	return "", false
}

func listViewFilterCondition(key, kind string, filter listViewFilterXML) (listViewCondition, bool) {
	operator, symbol := filter.Operation, "="
	value := filter.Value
	switch operator {
	case "equals":
	case "notEqual":
		operator, symbol = "notEquals", "!="
	case "greaterThan":
		symbol = ">"
	case "lessThan":
		symbol = "<"
	case "greaterOrEqual":
		operator, symbol = "greaterThanOrEqualTo", ">="
	case "lessOrEqual":
		operator, symbol = "lessThanOrEqualTo", "<="
	case "contains", "notContain", "startsWith":
		if operator != "startsWith" {
			value = "%" + value
		}
		value += "%"
		if operator == "notContain" {
			operator = "notLike"
		} else {
			operator = "like"
		}
		symbol = "like"
	case "includes", "excludes":
		if kind != "multipicklist" || value == "" {
			return listViewCondition{}, false
		}
		values := strings.Split(value, ",")
		quoted := make([]string, len(values))
		for i, item := range values {
			if item == "" {
				return listViewCondition{}, false
			}
			quoted[i], _ = listViewLiteral("picklist", item)
		}
		return listViewCondition{
			tree: map[string]any{"field": key, "operator": operator, "values": values},
			text: key + " " + operator + " (" + strings.Join(quoted, ",") + ")",
		}, true
	default:
		return listViewCondition{}, false
	}
	values := []string{value}
	if kind == "picklist" && (operator == "equals" || operator == "notEquals") {
		values = strings.Split(value, ",")
	}
	var terms []listViewCondition
	for _, v := range values {
		literal, ok := listViewLiteral(kind, v)
		if !ok {
			return listViewCondition{}, false
		}
		text := key + " " + symbol + " " + literal
		if operator == "notLike" {
			text = "(NOT " + text + ")"
		}
		terms = append(terms, listViewCondition{
			tree: map[string]any{"field": key, "operator": operator, "values": []string{literal}},
			text: text,
		})
	}
	conjunction := "or"
	if operator == "notEquals" {
		conjunction = "and"
	}
	return joinViewConditions(terms, conjunction), true
}

func (s *Server) listViewWhere(def storage.ObjectDefinition, view listViewMetadata) (listViewCondition, bool) {
	conditions := make([]listViewCondition, 0, len(view.Filters))
	for _, filter := range view.Filters {
		key, ok := storage.ResolveFieldName(def, s.Org.Namespace, filter.Field)
		if !ok {
			return listViewCondition{}, false
		}
		kind, _, _, _ := vm.RESTFieldFacets(vm.SummaryResultField(s.Org, def.Fields[key]))
		condition, ok := listViewFilterCondition(key, kind, filter)
		if !ok {
			return listViewCondition{}, false
		}
		conditions = append(conditions, condition)
	}
	if view.FilterLogic == "" {
		return joinViewConditions(conditions, "and"), true
	}
	return listViewFilterLogic(view.FilterLogic, conditions)
}

// A booleanFilter numbers the filters from one. Parentheses group unlike
// conjunctions. Leave ambiguous or incomplete expressions on the old path.
func listViewFilterLogic(logic string, filters []listViewCondition) (listViewCondition, bool) {
	tokens := strings.Fields(strings.NewReplacer("(", " ( ", ")", " ) ").Replace(strings.ToLower(logic)))
	type group struct {
		parts []listViewCondition
		op    string
	}
	var stack []group
	var current group
	operand := true
	for _, token := range tokens {
		if operand {
			if token == "(" {
				stack = append(stack, current)
				current = group{}
				continue
			}
			i, err := strconv.Atoi(token)
			if err != nil || i < 1 || i > len(filters) {
				return listViewCondition{}, false
			}
			current.parts = append(current.parts, filters[i-1])
			operand = false
			continue
		}
		if token == ")" && len(stack) > 0 {
			term := joinViewConditions(current.parts, current.op)
			current = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			current.parts = append(current.parts, term)
			continue
		}
		if (token != "or" && token != "and") || (current.op != "" && token != current.op) {
			return listViewCondition{}, false
		}
		current.op = token
		operand = true
	}
	if operand || len(stack) > 0 {
		return listViewCondition{}, false
	}
	return joinViewConditions(current.parts, current.op), true
}

// NATIVE describe_rest_list_view/org.tsv. Project every select expression,
// including hidden keys. The first sort column and the Id break ties.
func (s *Server) listViewQuery(def storage.ObjectDefinition, version string, view listViewMetadata, columns []map[string]any) (map[string]any, bool) {
	scope := strings.ToLower(view.FilterScope)
	if scope == "" {
		scope = "everything"
	}
	if scope != "everything" && scope != "mine" {
		return nil, false
	}
	where, ok := s.listViewWhere(def, view)
	if !ok {
		return nil, false
	}
	selections := make([]string, len(columns))
	for i, column := range columns {
		selections[i] = column["selectListItem"].(string)
	}
	query := "SELECT " + strings.Join(selections, ", ") + " FROM " + def.APIName
	if scope == "mine" {
		query += " USING SCOPE " + scope
	}
	if where.text != "" {
		query += " WHERE " + where.text
	}
	nulls := "first"
	if canonicalRESTMajor(version) >= 66 {
		nulls = "last"
	}
	order := []string{columns[0]["fieldNameOrPath"].(string)}
	if order[0] != "Id" {
		order = append(order, "Id")
	}
	var orderBy []map[string]any
	var terms []string
	for _, path := range order {
		orderBy = append(orderBy, map[string]any{"fieldNameOrPath": path, "nullsPosition": nulls, "sortDirection": "ascending"})
		terms = append(terms, path+" ASC NULLS "+strings.ToUpper(nulls))
	}
	query += " ORDER BY " + strings.Join(terms, ", ")
	return map[string]any{
		"id": view.ID, "sobjectType": def.APIName, "columns": columns, "orderBy": orderBy, "query": query,
		"scope": scope, "scopeEntityId": nil, "relatedEntityId": nil, "whereCondition": where.tree,
	}, true
}
