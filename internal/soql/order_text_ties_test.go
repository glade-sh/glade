package soql

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// textTieNames is the captured seven-row shape: Id order b B a A SERVICE
// Service service.
var textTieNames = []string{"b", "B", "a", "A", "SERVICE", "Service", "service"}

// textTieOrg holds one Account per name, Ids in list order. Every row also
// carries the name in BillingCity, Probe_Text__c and the email, phone and url
// fields Probe_Email__c, Phone and Website, NumberOfEmployees as the
// case-folded group, and Industry as a picklist value equal to the folded
// name.
func textTieOrg(names []string) storage.OrgState {
	org := storage.NewOrgState()
	industries := map[string]bool{}
	var options []storage.PicklistValue
	for _, name := range names {
		if folded := strings.ToLower(name); !industries[folded] {
			industries[folded] = true
			options = append(options, storage.PicklistValue{Value: folded})
		}
	}
	definition := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{
		"Id":                {APIName: "Id", Type: storage.FieldID},
		"Name":              {APIName: "Name", Type: storage.FieldString},
		"BillingCity":       {APIName: "BillingCity", Type: storage.FieldString},
		"Probe_Text__c":     {APIName: "Probe_Text__c", Type: storage.FieldString},
		"Probe_Email__c":    {APIName: "Probe_Email__c", Type: storage.FieldString, DisplayType: "EMAIL"},
		"Phone":             {APIName: "Phone", Type: storage.FieldString, DisplayType: "PHONE"},
		"Website":           {APIName: "Website", Type: storage.FieldString, DisplayType: "URL"},
		"NumberOfEmployees": {APIName: "NumberOfEmployees", Type: storage.FieldInteger},
		"Industry":          {APIName: "Industry", Type: storage.FieldPicklist, PicklistValues: options},
	}}
	state := storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{}}
	groups := map[string]int64{}
	for i, name := range names {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		folded := strings.ToLower(name)
		if _, ok := groups[folded]; !ok {
			groups[folded] = int64(len(groups))
		}
		fields := map[string]storage.Value{
			"Name":              storage.StringValue(name),
			"BillingCity":       storage.StringValue(name),
			"Probe_Text__c":     storage.StringValue(name),
			"Probe_Email__c":    storage.StringValue(name),
			"Phone":             storage.StringValue(name),
			"Website":           storage.StringValue(name),
			"NumberOfEmployees": storage.IntegerValue(groups[folded]),
			"Industry":          storage.StringValue(folded),
		}
		if name == "" {
			fields["BillingCity"] = storage.NullValue()
		}
		state.Records[id] = storage.Record{ID: id, Object: "Account", Fields: fields}
	}
	org.Objects["Account"] = state
	return org
}

// textTieRun runs query and returns name#position for each row, position
// being the row's place in Id order.
func textTieRun(t *testing.T, org storage.OrgState, names []string, locale, query string) string {
	t.Helper()
	var inList []string
	for i := range names {
		inList = append(inList, fmt.Sprintf("'001%012d'", i+1))
	}
	query = strings.ReplaceAll(query, ":ids", "("+strings.Join(inList, ",")+")")
	parsed, err := Parse(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	result, err := ExecuteWithCacheAndContext(org, parsed, nil, ExecutionContext{Locale: locale})
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	var out []string
	for _, record := range result.Records {
		var position int
		fmt.Sscanf(string(record.ID)[3:], "%d", &position)
		name := names[position-1]
		if name == "" {
			name = "null"
		}
		out = append(out, fmt.Sprintf("%s#%d", name, position))
	}
	return strings.Join(out, "|")
}

// The rule is the conjunction of: (1) one explicit ORDER BY key, (2) a stored
// text field, (3) an English or unset collation, (4) no WHERE or one Id IN
// list, (5) no FOR UPDATE, ALL ROWS or other read clause. Each case below
// varies one condition from the captured shape. The native orders are the
// API 68 rows; the stable orders are merge-base behavior, kept where no row
// exists.
//
// NATIVE soql-order-text-ties internal/apextest/testdata/conformance/soql_order_text_ties/single/org.tsv:5 istest 68.0
// NATIVE soql-order-text-ties internal/apextest/testdata/conformance/soql_order_text_ties/single/org.tsv:7 anonymous 68.0
// NATIVE soql-order-text-ties-edge internal/apextest/testdata/conformance/soql_order_text_ties/edge/org.tsv:3 istest 68.0
// NATIVE soql-order-text-ties-phone-url internal/apextest/testdata/conformance/soql_order_text_ties/widening/org.tsv:2 istest 68.0
func TestTextTieOrderConditions(t *testing.T) {
	const (
		nativeAsc  = "A#4|a#3|b#1|B#2|service#7|SERVICE#5|Service#6"
		nativeDesc = "Service#6|service#7|SERVICE#5|B#2|b#1|A#4|a#3"
		stableAsc  = "a#3|A#4|b#1|B#2|SERVICE#5|Service#6|service#7"
		stableDesc = "SERVICE#5|Service#6|service#7|b#1|B#2|a#3|A#4"
	)
	org := textTieOrg(textTieNames)
	cases := []struct {
		name, locale, query, want string
	}{
		// The captured shape, each direction, with and without WHERE.
		{"idInAsc", "en_US", "SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name", nativeAsc},
		{"idInDesc", "en_US", "SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC", nativeDesc},
		{"noWhereAsc", "en_US", "SELECT Id FROM Account ORDER BY Name", nativeAsc},
		{"nullsLastAsc", "en_US", "SELECT Id FROM Account ORDER BY Name ASC NULLS LAST", nativeAsc},
		{"otherTextField", "en_US", "SELECT Id FROM Account ORDER BY BillingCity DESC", nativeDesc},
		{"customTextField", "en_US", "SELECT Id FROM Account ORDER BY Probe_Text__c", nativeAsc},
		{"emailField", "en_US", "SELECT Id FROM Account WHERE Id IN :ids ORDER BY Probe_Email__c DESC", nativeDesc},
		{"unsetLocale", "", "SELECT Id FROM Account ORDER BY Name", nativeAsc},
		// Windows: LIMIT 3 over seven rows is the bounded heap, LIMIT 4 the
		// quicksort, and OFFSET breaks ties by Id in the key's direction.
		{"limit3", "en_US", "SELECT Id FROM Account ORDER BY Name LIMIT 3", "A#4|a#3|B#2"},
		{"limit3Desc", "en_US", "SELECT Id FROM Account ORDER BY Name DESC LIMIT 3", "SERVICE#5|Service#6|service#7"},
		{"limit4", "en_US", "SELECT Id FROM Account ORDER BY Name LIMIT 4", "A#4|a#3|b#1|B#2"},
		{"limit2Offset1", "en_US", "SELECT Id FROM Account ORDER BY Name LIMIT 2 OFFSET 1", "A#4|b#1"},
		{"limit2Offset1Desc", "en_US", "SELECT Id FROM Account ORDER BY Name DESC LIMIT 2 OFFSET 1", "Service#6|SERVICE#5"},
		{"offset2Desc", "en_US", "SELECT Id FROM Account ORDER BY Name DESC OFFSET 2", "SERVICE#5|B#2|b#1|A#4|a#3"},
		// (1) more than one ORDER BY key.
		{"twoKeys", "en_US", "SELECT Id FROM Account ORDER BY Name, BillingCity", stableAsc},
		// (2) a key that is not a stored text field.
		{"integerKey", "en_US", "SELECT Id FROM Account ORDER BY NumberOfEmployees DESC", "SERVICE#5|Service#6|service#7|a#3|A#4|b#1|B#2"},
		{"picklistKey", "en_US", "SELECT Id FROM Account ORDER BY Industry", "b#1|B#2|a#3|A#4|SERVICE#5|Service#6|service#7"},
		// (2) a text field whose display type is phone or url. Salesforce
		// sorts these case-sensitively (widening/org.tsv:2); that is not
		// modeled here, so they keep the merge-base stable order.
		{"phoneKey", "en_US", "SELECT Id FROM Account WHERE Id IN :ids ORDER BY Phone", stableAsc},
		{"phoneKeyDesc", "en_US", "SELECT Id FROM Account ORDER BY Phone DESC", stableDesc},
		{"urlKey", "en_US", "SELECT Id FROM Account WHERE Id IN :ids ORDER BY Website", stableAsc},
		{"urlKeyLimit", "en_US", "SELECT Id FROM Account ORDER BY Website LIMIT 3", "a#3|A#4|b#1"},
		{"urlKeyOffset", "en_US", "SELECT Id FROM Account ORDER BY Website DESC LIMIT 2 OFFSET 1", "Service#6|service#7"},
		// (3) a tailored collation.
		{"rootLocale", "de_DE", "SELECT Id FROM Account ORDER BY Name", textTieRootLocaleAsc},
		// (4) a WHERE clause other than one Id IN list.
		{"whereLike", "en_US", "SELECT Id FROM Account WHERE Name LIKE '%' ORDER BY Name", stableAsc},
		{"whereIdInAnd", "en_US", "SELECT Id FROM Account WHERE Id IN :ids AND BillingCity != null ORDER BY Name DESC", stableDesc},
		{"whereNotIdIn", "en_US", "SELECT Id FROM Account WHERE Id NOT IN ('001000000000099') ORDER BY Name", stableAsc},
		// (5) clauses that change how rows are read.
		{"forUpdate", "en_US", "SELECT Id FROM Account ORDER BY Name FOR UPDATE", stableAsc},
		{"allRows", "en_US", "SELECT Id FROM Account ORDER BY Name ALL ROWS", stableAsc},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := textTieRun(t, org, textTieNames, tc.locale, tc.query); got != tc.want {
				t.Errorf("%s\n got  %s\n want %s", tc.query, got, tc.want)
			}
		})
	}
}

// textTieRootLocaleAsc is the merge-base de_DE order: the root collation
// puts lowercase before uppercase at the tertiary level.
const textTieRootLocaleAsc = "a#3|A#4|b#1|B#2|service#7|Service#6|SERVICE#5"

// Row counts: one row, two tied rows, and under seven rows (the insertion
// sort) keep Id order, which is also the stable order. Seven equal rows with
// LIMIT 3 still go through the bounded heap.
//
// NATIVE soql-order-text-ties internal/apextest/testdata/conformance/soql_order_text_ties/single/org.tsv:5 istest 68.0
// NATIVE soql-order-text-ties-edge internal/apextest/testdata/conformance/soql_order_text_ties/edge/org.tsv:3 istest 68.0
func TestTextTieOrderRowCounts(t *testing.T) {
	cases := []struct {
		names       []string
		query, want string
	}{
		{[]string{"a"}, "SELECT Id FROM Account ORDER BY Name DESC", "a#1"},
		{[]string{"a", "A"}, "SELECT Id FROM Account ORDER BY Name DESC", "a#1|A#2"},
		{[]string{"A", "a"}, "SELECT Id FROM Account ORDER BY Name", "A#1|a#2"},
		{[]string{"SERVICE", "Service", "service"}, "SELECT Id FROM Account ORDER BY Name DESC", "SERVICE#1|Service#2|service#3"},
		{[]string{"k", "K", "k", "K"}, "SELECT Id FROM Account ORDER BY Name DESC LIMIT 3", "k#1|K#2|k#3"},
		{[]string{"m", "m", "m", "m", "m", "m", "m"}, "SELECT Id FROM Account ORDER BY Name LIMIT 3", "m#2|m#3|m#1"},
		{[]string{"a", "A", "b", "B", "c", "C", "d"}, "SELECT Id FROM Account ORDER BY Name LIMIT 2", "A#2|a#1"},
		{[]string{"a", "A", "b", "B", "c", "C", "d"}, "SELECT Id FROM Account ORDER BY Name", "a#1|A#2|b#3|B#4|c#5|C#6|d#7"},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.names, ",")+"/"+tc.query, func(t *testing.T) {
			if got := textTieRun(t, textTieOrg(tc.names), tc.names, "en_US", tc.query); got != tc.want {
				t.Errorf("got  %s\nwant %s", got, tc.want)
			}
		})
	}
}

// Nulls sort first by default in both directions and take part in the same
// server sort: twelve BillingCity values, three of them null, queried through
// an Id IN list with the default and the explicit NULLS clauses.
//
// NATIVE soql-order-text-ties-matrix internal/apextest/testdata/conformance/soql_order_text_ties/matrix/org.tsv:4 istest 67.0
func TestTextTieOrderNulls(t *testing.T) {
	variants := []string{"q", "Q", "r", "R", "s", "S", "sS", "Ss"}
	var names []string
	for i := 0; i < 12; i++ {
		names = append(names, variants[(i*5+2)%len(variants)])
	}
	names[1], names[6], names[9] = "", "", ""
	org := textTieOrg(names)
	cases := []struct{ query, want string }{
		{"SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity", "null#2|null#7|null#10|Q#12|Q#4|r#9|R#6|r#1|s#11|s#3|S#8|sS#5"},
		{"SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity DESC", "null#2|null#7|null#10|sS#5|s#11|s#3|S#8|r#1|R#6|r#9|Q#4|Q#12"},
		{"SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity NULLS FIRST", "null#2|null#7|null#10|Q#12|Q#4|r#9|R#6|r#1|s#11|s#3|S#8|sS#5"},
		{"SELECT Id FROM Account WHERE Id IN :ids ORDER BY BillingCity DESC NULLS LAST", "sS#5|s#3|s#11|S#8|r#1|r#9|R#6|Q#12|Q#4|null#10|null#7|null#2"},
	}
	for _, tc := range cases {
		if got := textTieRun(t, org, names, "en_US", tc.query); got != tc.want {
			t.Errorf("%s\n got  %s\n want %s", tc.query, got, tc.want)
		}
	}
}
