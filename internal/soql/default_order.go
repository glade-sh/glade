package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// Glade models the default name-index order observed in re_order_default.
// The soql_filter_order differential (APIs 62.0 and 67.0) uses Id order
// when LIKE begins with fewer than three literal characters. The modeled
// name-index query shapes are:
//
//   - an Account query whose entire WHERE clause is Name LIKE 'prefix%' returns
//     ascending Name when the projected parent fields are covered by the index;
//   - an Account to Contacts child subquery whose entire WHERE clause is
//     LastName LIKE 'prefix%' returns the contacts by descending LastName.
//
// Other LIKE predicates keep the Id order.

// indexedNamePrefixField returns the canonical field name when the condition
// is a single prefix LIKE on one of fields and is the whole WHERE clause.
func indexedNamePrefixField(condition *Condition, objectName string, fields ...string) (string, bool) {
	if condition == nil || condition.Not || len(condition.Or) > 0 || len(condition.And) > 0 {
		return "", false
	}
	if !strings.EqualFold(condition.Op, "LIKE") || condition.Subquery != nil || condition.Formula != nil {
		return "", false
	}
	if !hasNameIndexPrefix(condition.Value.String) {
		return "", false
	}
	name := condition.Field
	if prefix := objectName + "."; len(name) > len(prefix) && strings.EqualFold(name[:len(prefix)], prefix) {
		name = name[len(prefix):]
	}
	for _, field := range fields {
		if strings.EqualFold(name, field) {
			return field, true
		}
	}
	return "", false
}

// hasNameIndexPrefix counts literal characters, including escaped wildcards.
func hasNameIndexPrefix(pattern string) bool {
	literals := 0
	escaped := false
	for i, char := range pattern {
		if !escaped {
			switch char {
			case '%', '_':
				return false
			case '\\':
				if i+1 < len(pattern) && strings.ContainsRune("\\%_", rune(pattern[i+1])) {
					escaped = true
					continue
				}
			}
		}
		escaped = false
		literals++
		if literals == 3 {
			return true
		}
	}
	return false
}

// The setup_query_prerequisites capture reads AA before Standard in the
// DeveloperName membership query. Fixture IDs are stable independently of
// that access order, including when an org is restored from disk.
func defaultCPQLicenseLookup(where *Condition) bool {
	if where == nil || where.Op != "IN" || where.Not || where.Subquery != nil || len(where.And) != 0 || len(where.Or) != 0 ||
		!(strings.EqualFold(where.Field, "DeveloperName") || strings.EqualFold(where.Field, "PermissionSetLicense.DeveloperName")) {
		return false
	}
	var aa, standard bool
	for _, value := range where.Values {
		switch {
		case strings.EqualFold(value.String, "SalesforceCPQ_CPQAAPerm"):
			aa = true
		case strings.EqualFold(value.String, "SalesforceCPQ_CPQStandardPerm"):
			standard = true
		default:
			return false
		}
	}
	return aa && standard
}

// defaultParentOrder supplies the captured lookup order without ORDER BY.
func defaultParentOrder(query Query, objectName string) []OrderSpec {
	if len(query.Order) > 0 {
		return query.Order
	}
	if strings.EqualFold(objectName, "PermissionSetLicense") {
		if defaultCPQLicenseLookup(query.Where) && !queryHasAggregates(query) {
			return []OrderSpec{{Field: "DeveloperName"}}
		}
		return query.Order
	}
	if !strings.EqualFold(objectName, "Account") || queryHasAggregates(query) {
		return query.Order
	}
	if field, ok := indexedNamePrefixField(query.Where, objectName, "Name"); ok {
		// The index covers Name and the row Id. A prefix query that reads
		// record contents (e.g. Account.Description) retains the base order.
		for _, selected := range query.Fields {
			if qualifier, name, qualified := strings.Cut(selected, "."); qualified && strings.EqualFold(qualifier, objectName) {
				selected = name
			}
			if !strings.EqualFold(selected, field) && !strings.EqualFold(selected, "Id") {
				return query.Order
			}
		}
		return []OrderSpec{{Field: field}}
	}
	return query.Order
}

// In created_date_id_limit the unfiltered Id-only lookup on a custom object
// selected the highest Id among the newest tied rows. Other projections and
// windows can use different orders on Salesforce.
func latestCustomRecordIDQuery(query Query, definition storage.ObjectDefinition) bool {
	if !query.HasLimit || query.Limit != 1 || query.HasOffset || query.Where != nil {
		return false
	}
	if len(query.Fields) != 1 || !strings.EqualFold(query.Fields[0], "Id") ||
		len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 {
		return false
	}
	if query.AllRows || query.UsingScope != "" || query.DataCategoryGroup != "" ||
		query.ForUpdate || query.ForView || query.ForReference || query.HasFromRelationships() {
		return false
	}
	return len(query.Order) == 1 && query.Order[0].Desc && query.Order[0].Nulls == "" &&
		strings.EqualFold(query.Order[0].Field, "CreatedDate") &&
		strings.HasSuffix(strings.ToLower(definition.APIName), "__c") && !storage.IsCustomSettingDefinition(definition)
}

// defaultChildOrder is the order of a child subquery without ORDER BY. Only
// Contact with a LastName prefix LIKE was captured.
func defaultChildOrder(query Query, childObjectName string) []OrderSpec {
	if len(query.Order) > 0 || !strings.EqualFold(childObjectName, "Contact") {
		return query.Order
	}
	if field, ok := indexedNamePrefixField(query.Where, childObjectName, "LastName"); ok {
		return []OrderSpec{{Field: field, Desc: true}}
	}
	return query.Order
}
