package soql

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// The original re_order_default and soql_filter_order captures used two
// name-index orders for covered projections with at least three leading
// literals. The g2p_soql_prefix selectivity probe also observed an ascending
// range scan for a short prefix after inserting unrelated records.
func singleNameLike(condition *Condition, objectName, field string) bool {
	if condition == nil || condition.Not || len(condition.Or) > 0 || len(condition.And) > 0 {
		return false
	}
	if !strings.EqualFold(condition.Op, "LIKE") || condition.Subquery != nil || condition.Formula != nil || condition.Value.Kind != storage.ValueString {
		return false
	}
	name := condition.Field
	if qualifier, unqualified, ok := strings.Cut(name, "."); ok && strings.EqualFold(qualifier, objectName) {
		name = unqualified
	}
	return strings.EqualFold(name, field)
}

// The historical covering-index captures used plain ASCII prefixes. An escape
// or a non-ASCII collation element in the first three positions does not
// establish that order (g2p_soql_prefix, escaped and Unicode controls).
func coveringNamePrefix(pattern string) bool {
	if len(pattern) < 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		c := pattern[i]
		if c >= 0x80 || c == '\\' || c == '%' || c == '_' {
			return false
		}
	}
	return true
}

// A sole trailing wildcard makes the observed match count the size of the
// whole prefix range, including ranges containing escaped literal wildcards.
func fullNameRange(pattern string) bool {
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			if i+1 < len(pattern) && strings.IndexByte(`\%_`, pattern[i+1]) >= 0 {
				i++
			}
		case '%', '_':
			return i > 0 && i == len(pattern)-1 && pattern[i] == '%'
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

// nameRangeOrder uses the local counts for a pure prefix. Salesforce
// publishes a standard-index selectivity threshold of 30% of the first
// million rows plus 15% of the rest, capped at one million matches.
// https://developer.salesforce.com/blogs/engineering/2013/07/maximizing-the-performance-of-force-com-soql-reports-and-list-views
func nameRangeOrder(query Query, objectName, field string, candidates, matched int, context ExecutionContext, fallback []OrderSpec) []OrderSpec {
	if len(query.Order) != 0 || matched < 2 || !singleNameLike(query.Where, objectName, field) {
		return fallback
	}
	if !fullNameRange(query.Where.Value.String) {
		return fallback
	}
	const million = 1_000_000
	first := min(int64(candidates), million)
	rest := int64(candidates) - first
	// Compare in hundredths of a record to retain the fractional threshold
	// for small populations.
	threshold := min(30*first+15*rest, 100*million)
	if 100*int64(matched) >= threshold {
		// The broad committed prefixes in g2p_rest_prefix used a table scan.
		// An Apex transaction's visible rows can omit the committed population.
		// Isolated saved tests also observed an Id scan for a broad
		// three-literal Account range (g2p_soql_prefix/org.tsv:1444).
		if context.CommittedQueryPopulation || (context.IsolatedTestQuery &&
			strings.EqualFold(objectName, "Account") && len(query.Where.Value.String) == 4) {
			return nil
		}
		return fallback
	}
	if query.Offset != 0 {
		return fallback
	}
	// A selective, covered Account range can stop after LIMIT rows from the
	// same name index. The anonymous submission-sequence capture observes
	// the field-ordered prefix of that scan for both one and two literals.
	if query.HasLimit && query.Limit < matched {
		if !strings.EqualFold(objectName, "Account") || len(query.ChildQueries) != 0 || len(query.Typeofs) != 0 || !accountNameIndexCoversFields(query.Fields) {
			return fallback
		}
	}
	return []OrderSpec{{Field: field}}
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
	const field = "Name"
	if singleNameLike(query.Where, objectName, field) {
		if !coveringNamePrefix(query.Where.Value.String) {
			return query.Order
		}
		// The index covers Name and the row Id. A prefix query that reads
		// record contents (e.g. Account.Description) retains the base order.
		if !accountNameIndexCoversFields(query.Fields) {
			return query.Order
		}
		return []OrderSpec{{Field: field}}
	}
	return query.Order
}

// The Account name index covers both the Name field and the row Id.
func accountNameIndexCoversFields(fields []string) bool {
	for _, selected := range fields {
		if qualifier, name, qualified := strings.Cut(selected, "."); qualified && strings.EqualFold(qualifier, "Account") {
			selected = name
		}
		if !strings.EqualFold(selected, "Name") && !strings.EqualFold(selected, "Id") {
			return false
		}
	}
	return true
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

func (q Query) singleParentLookup(matches int) bool {
	return matches == 1 && q.Where != nil && q.Where.Op == "=" && !q.Where.Not &&
		len(q.Where.And) == 0 && len(q.Where.Or) == 0
}

// defaultChildOrder is the order of a child subquery without ORDER BY. Only
// Contact with a LastName prefix LIKE was captured.
func defaultChildOrder(query Query, childObjectName string) []OrderSpec {
	if len(query.Order) > 0 || !strings.EqualFold(childObjectName, "Contact") {
		return query.Order
	}
	const field = "LastName"
	if singleNameLike(query.Where, childObjectName, field) {
		if coveringNamePrefix(query.Where.Value.String) {
			return []OrderSpec{{Field: field, Desc: true}}
		}
	}
	return query.Order
}
