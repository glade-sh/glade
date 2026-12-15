package soql

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const currencyLiteralDir = "../apextest/testdata/conformance/soql_currency_literal/"

const currencyLiteralVersionsDir = "../apextest/testdata/conformance/soql_currency_literal_versions/"

// Native rows: soql_currency_literal/org.tsv, istest route, saved class API
// 50.0–68.0 (org-reported). First run: one active currency (USD); dynamic SOQL
// compares an ISO-code currency literal as its amount. Second run (ccy62x
// rows): a MultiCurrency org seeded with USD corporate and EUR at a
// non-1:1 rate; those rows agree for raw and converted comparison once
// the direction the third run confirms is applied, so they assert the
// behavior both readings share. Third run (ccy3 rows): convertCurrency
// read back 1 corporate USD = 1.2 EUR and the discriminating pairs show
// native converts both sides to the corporate currency before comparing,
// with the bare-number controls returning the raw rows. See
// RUN-FACTS.txt for all three captures and the corrected direction.
func TestDynamicCurrencyLiteralRowsMatchNative(t *testing.T) {
	cases := []struct {
		id, isoQuery, bareQuery string
	}{
		{id: "ccy62_negative_literal",
			isoQuery: "SELECT Id FROM Account WHERE Name = 'glade-ccy-neg' AND AnnualRevenue < USD-500"},
		{id: "ccy62_positive_literal",
			isoQuery: "SELECT Id FROM Account WHERE Name = 'glade-ccy-pos' AND AnnualRevenue > USD5000"},
		{id: "ccy62_raw_number_control",
			isoQuery: "SELECT Id FROM Account WHERE Name = 'glade-ccy-raw' AND AnnualRevenue > 5000"},
		{id: "ccy62x_bare_numeric",
			isoQuery: "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'bare-%' AND AnnualRevenue > 5000"},
		{id: "ccy62x_iso_threshold",
			isoQuery: "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'iso-%' AND AnnualRevenue > USD5000"},
		{id: "ccy62x_signed_iso",
			isoQuery: "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'sign-%' AND AnnualRevenue < EUR-100"},
		{id: "ccy3_account_eur_pair",
			isoQuery:  "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'acct-eur-%' AND AnnualRevenue > USD5000",
			bareQuery: "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'acct-eur-%' AND AnnualRevenue > 5000"},
		{id: "ccy3_account_signed_pair",
			isoQuery:  "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'acct-usd-%' AND AnnualRevenue < EUR-100",
			bareQuery: "SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name LIKE 'acct-usd-%' AND AnnualRevenue < -100"},
		{id: "ccy3_opportunity_eur_pair",
			isoQuery:  "SELECT Name, CurrencyIsoCode, Amount FROM Opportunity WHERE Name LIKE 'opp-eur-%' AND Amount > USD5000",
			bareQuery: "SELECT Name, CurrencyIsoCode, Amount FROM Opportunity WHERE Name LIKE 'opp-eur-%' AND Amount > 5000"},
		{id: "ccy3_opportunity_signed_pair",
			isoQuery:  "SELECT Name, CurrencyIsoCode, Amount FROM Opportunity WHERE Name LIKE 'opp-usd-%' AND Amount < EUR-100",
			bareQuery: "SELECT Name, CurrencyIsoCode, Amount FROM Opportunity WHERE Name LIKE 'opp-usd-%' AND Amount < -100"},
	}
	file, err := os.Open(currencyLiteralDir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = -1
	nativeByAPI := map[string]map[string][2]string{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		id, api, outcome := record[0], record[1], record[4]
		known := false
		for _, tc := range cases {
			if tc.id == id {
				known = true
			}
		}
		if !known {
			continue
		}
		if nativeByAPI[api] == nil {
			nativeByAPI[api] = map[string][2]string{}
		}
		if _, exists := nativeByAPI[api][id]; exists {
			t.Fatalf("duplicate native row for %s at API %s", id, api)
		}
		if iso, bare, split := strings.Cut(outcome, "|BARE_ROWS="); split {
			nativeByAPI[api][id] = [2]string{iso, bare}
		} else {
			nativeByAPI[api][id] = [2]string{outcome, ""}
		}
	}

	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	account.Fields = copyFields(account.Fields)
	account.Fields["CurrencyIsoCode"] = storage.Field{APIName: "CurrencyIsoCode", Type: storage.FieldString}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-neg"), "AnnualRevenue": storage.DecimalValue("-400")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-pos"), "AnnualRevenue": storage.DecimalValue("6000")}},
		"001000000000003": {ID: "001000000000003", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-raw"), "AnnualRevenue": storage.DecimalValue("6000")}},
		"001000000000004": {ID: "001000000000004", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("bare-usd"), "CurrencyIsoCode": storage.StringValue("USD"), "AnnualRevenue": storage.DecimalValue("4600")}},
		"001000000000005": {ID: "001000000000005", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("bare-eur"), "CurrencyIsoCode": storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("4400")}},
		"001000000000006": {ID: "001000000000006", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("iso-usd"), "CurrencyIsoCode": storage.StringValue("USD"), "AnnualRevenue": storage.DecimalValue("4600")}},
		"001000000000007": {ID: "001000000000007", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("iso-eur"), "CurrencyIsoCode": storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("4400")}},
		"001000000000008": {ID: "001000000000008", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("sign-usd"), "CurrencyIsoCode": storage.StringValue("USD"), "AnnualRevenue": storage.DecimalValue("-115")}},
		"001000000000009": {ID: "001000000000009", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("sign-eur"), "CurrencyIsoCode": storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("-40")}},
		"001000000000010": {ID: "001000000000010", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("acct-eur-4500"), "CurrencyIsoCode": storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("4500")}},
		"001000000000011": {ID: "001000000000011", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("acct-eur-5500"), "CurrencyIsoCode": storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("5500")}},
		"001000000000012": {ID: "001000000000012", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("acct-usd-n90"), "CurrencyIsoCode": storage.StringValue("USD"), "AnnualRevenue": storage.DecimalValue("-90")}},
		"001000000000013": {ID: "001000000000013", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("acct-usd-n110"), "CurrencyIsoCode": storage.StringValue("USD"), "AnnualRevenue": storage.DecimalValue("-110")}},
	}}
	opportunity, ok := storage.StandardObjectDefinition("Opportunity")
	if !ok {
		t.Fatal("missing Opportunity")
	}
	opportunity.Fields = copyFields(opportunity.Fields)
	opportunity.Fields["CurrencyIsoCode"] = storage.Field{APIName: "CurrencyIsoCode", Type: storage.FieldString}
	org.Objects["Opportunity"] = storage.ObjectState{Definition: opportunity, Records: map[storage.ID]storage.Record{
		"006000000000001": {ID: "006000000000001", Object: "Opportunity", Fields: map[string]storage.Value{"Name": storage.StringValue("opp-eur-4500"), "CurrencyIsoCode": storage.StringValue("EUR"), "Amount": storage.DecimalValue("4500.00")}},
		"006000000000002": {ID: "006000000000002", Object: "Opportunity", Fields: map[string]storage.Value{"Name": storage.StringValue("opp-eur-5500"), "CurrencyIsoCode": storage.StringValue("EUR"), "Amount": storage.DecimalValue("5500.00")}},
		"006000000000003": {ID: "006000000000003", Object: "Opportunity", Fields: map[string]storage.Value{"Name": storage.StringValue("opp-usd-n90"), "CurrencyIsoCode": storage.StringValue("USD"), "Amount": storage.DecimalValue("-90.00")}},
		"006000000000004": {ID: "006000000000004", Object: "Opportunity", Fields: map[string]storage.Value{"Name": storage.StringValue("opp-usd-n110"), "CurrencyIsoCode": storage.StringValue("USD"), "Amount": storage.DecimalValue("-110.00")}},
	}}
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"), "IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true)}},
			"01L000000000002": {ID: "01L000000000002", Object: "CurrencyType", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("EUR"), "ConversionRate": storage.DecimalValue("1.2"), "IsCorporate": storage.BooleanValue(false), "IsActive": storage.BooleanValue(true)}},
		},
	}

	if len(nativeByAPI) != 19 {
		t.Fatalf("expected 19 native API versions, found %d", len(nativeByAPI))
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			native := nativeByAPI[api]
			if len(native) != len(cases) {
				t.Fatalf("expected the captured rows for API %s, found %d of %d", api, len(native), len(cases))
			}
			org.APIVersion = api
			runCurrencyLiteralRows(t, org, cases, native)
		})
	}
}

// Native rows: soql_currency_literal_versions/org.tsv, istest route,
// saved-class APIs 61.0 and 62.0, one fresh MultiCurrency scratch org
// (deleted and verified gone after the run). The dynamic ISO-code currency
// literal runs IDENTICALLY at both versions of the 61->62 boundary: the
// negative literal USD-500 returns ROWS=0 at 61.0 too, so the parser keeps
// no version key at 62 (the Winter '25 release-note bullet names no
// saved-class version gate, and the native 61.0 side accepts the form).
// The identity check is the guard: a later capture whose 61.0 rows differ
// from its 62.0 rows breaks it and forces the version key. The static
// inline compile rejection at both APIs is replayed by
// TestInlineCurrencyLiteralIsRejectedAtCompile in internal/sema.
func TestDynamicCurrencyLiteralBothSidesMatchNative(t *testing.T) {
	cases := []struct{ id, query string }{
		{id: "ccy_negative_literal", query: "SELECT Id FROM Account WHERE Name = 'glade-ccy-neg' AND AnnualRevenue < USD-500"},
		{id: "ccy_positive_literal", query: "SELECT Id FROM Account WHERE Name = 'glade-ccy-pos' AND AnnualRevenue > USD5000"},
		{id: "ccy_raw_number_control", query: "SELECT Id FROM Account WHERE Name = 'glade-ccy-raw' AND AnnualRevenue > 5000"},
	}
	file, err := os.Open(currencyLiteralVersionsDir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	observed := map[string]map[string]string{}
	shape := map[string]string{}
	staticInline := map[string]string{}
	for _, row := range rows[1:] {
		id, api, outcome := row[0], row[1], row[5]
		_, marker, found := strings.Cut(outcome, "Assertion Failed: CCY_OBS|")
		if !found {
			if id == "ccy_static_inline" {
				staticInline[api] = outcome
			}
			continue
		}
		parts := strings.Split(marker, "|")
		if len(parts) != 2 {
			t.Fatalf("row %s at %s: unexpected outcome %q", id, api, outcome)
		}
		if parts[0] == "active_currencies" {
			shape[api] = parts[1]
			continue
		}
		if observed[id] == nil {
			observed[id] = map[string]string{}
		}
		observed[id][api] = parts[1]
	}
	var apis []string
	for version := 50; version <= 68; version++ {
		apis = append(apis, strconv.Itoa(version)+".0")
	}
	if len(shape) != len(apis) || len(staticInline) != len(apis) {
		t.Fatalf("incomplete native matrix: org shape=%q, inline compile=%q", shape, staticInline)
	}
	for _, api := range apis {
		if shape[api] == "" || shape[api] != shape["61.0"] {
			t.Fatalf("the org shape rows must pin the same currencies at every API: %q", shape)
		}
		if staticInline[api] == "" || staticInline[api] != staticInline["61.0"] {
			t.Fatalf("the static inline rows must pin the same compile answer at every API: %q", staticInline)
		}
	}
	if !strings.HasPrefix(shape["61.0"], "RATES=USD:1.000000:true:true") {
		t.Fatalf("org shape rows changed: %q", shape["61.0"])
	}
	if len(observed) != len(cases) {
		t.Fatalf("expected a row pair per case, found %d cases", len(observed))
	}
	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	account.Fields = copyFields(account.Fields)
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-neg"), "AnnualRevenue": storage.DecimalValue("-400")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-pos"), "AnnualRevenue": storage.DecimalValue("6000")}},
		"001000000000003": {ID: "001000000000003", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("glade-ccy-raw"), "AnnualRevenue": storage.DecimalValue("6000")}},
	}}
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"), "IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true)}},
		},
	}
	for _, tc := range cases {
		pair := observed[tc.id]
		if len(pair) != len(apis) {
			t.Fatalf("case %s: expected one row per API, found %q", tc.id, pair)
		}
		for _, api := range apis {
			if pair[api] == "" || pair[api] != pair["61.0"] {
				t.Fatalf("case %s: native rows differ at API %s and API 61.0 (%q vs %q)", tc.id, api, pair[api], pair["61.0"])
			}
			t.Run(tc.id+"/"+api, func(t *testing.T) {
				want := strings.TrimPrefix(pair[api], "ROWS=")
				if _, err := strconv.Atoi(want); err != nil {
					t.Fatalf("case %s: native outcome %q: %v", tc.id, pair[api], err)
				}
				org.APIVersion = api
				result, err := ParseAndExecute(org, tc.query)
				if err != nil {
					t.Fatalf("dynamic currency literal query failed: %v", err)
				}
				if strconv.Itoa(result.Rows) != want {
					t.Fatalf("query %q returned %d rows, native returned %s at API %s", tc.query, result.Rows, want, api)
				}
			})
		}
	}
}

// The parser preserves the ISO code and the signed amount of a currency
// literal through the AST; bare numbers keep no ISO.
func TestParsePreservesCurrencyLiteralISO(t *testing.T) {
	for _, tc := range []struct {
		query, iso, amount string
	}{
		{"SELECT Id FROM Account WHERE AnnualRevenue > USD5000", "USD", "5000"},
		{"SELECT Id FROM Account WHERE AnnualRevenue < USD-500", "USD", "-500"},
		{"SELECT Id FROM Account WHERE AnnualRevenue < EUR-100", "EUR", "-100"},
	} {
		t.Run(tc.iso+"/"+tc.amount, func(t *testing.T) {
			query, err := Parse(tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if query.Where == nil || query.Where.CurrencyISO != tc.iso {
				t.Fatalf("parsed ISO = %q, want %q", conditionCurrencyISO(query.Where), tc.iso)
			}
			if query.Where.Value.Kind != storage.ValueDecimal || query.Where.Value.Decimal != tc.amount {
				t.Fatalf("parsed value = %#v, want decimal %q", query.Where.Value, tc.amount)
			}
		})
	}
	query, err := Parse("SELECT Id FROM Account WHERE AnnualRevenue > 5000")
	if err != nil {
		t.Fatal(err)
	}
	if iso := conditionCurrencyISO(query.Where); iso != "" {
		t.Fatalf("bare number comparison carries ISO %q", iso)
	}
}

func conditionCurrencyISO(condition *Condition) string {
	if condition == nil {
		return ""
	}
	return condition.CurrencyISO
}

func TestCurrencyLiteralWithBareIDLength(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"AnnualRevenue": storage.DecimalValue("100000000000")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"AnnualRevenue": storage.DecimalValue("100000000000000")}},
	}}
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
				"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"),
				"IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true),
			}},
		},
	}
	checkAmounts := func(t *testing.T) {
		for _, tc := range []struct {
			predicate string
			wantID    storage.ID
		}{
			{"= USD100000000000", "001000000000001"},
			{"= USD100000000000000", "001000000000002"},
			{"IN (USD100000000000)", "001000000000001"},
			{"NOT IN (USD100000000000)", "001000000000002"},
			{"IN (USD1, USD100000000000000)", "001000000000002"},
			{"NOT IN (USD1, USD100000000000000)", "001000000000001"},
		} {
			t.Run(tc.predicate, func(t *testing.T) {
				result, err := ParseAndExecute(org, "SELECT Id FROM Account WHERE AnnualRevenue "+tc.predicate)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Records) != 1 || result.Records[0].ID != tc.wantID {
					t.Fatalf("expected the matching record, got %d rows", result.Rows)
				}
			})
		}
	}
	t.Run("scan", checkAmounts)
	t.Run("index", func(t *testing.T) {
		object := org.Objects["Account"]
		object.Definition.Indexes = []storage.IndexDefinition{
			{Name: "Account.AnnualRevenue", Object: "Account", Fields: []string{"AnnualRevenue"}},
		}
		org.Objects["Account"] = object
		storage.RebuildIndexes(&org)
		if ids, indexed := storage.LookupIndex(org.Objects["Account"], "AnnualRevenue", storage.DecimalValue("100000000000")); !indexed || len(ids) != 1 {
			t.Fatal("expected a populated AnnualRevenue index")
		}
		checkAmounts(t)
	})
}

// Long ISO amounts that also spell a bare ID keep their decimal reading when
// the compared value is numeric but the field is not a direct currency field
// declaration: a qualified field, a parent path, and a grouped HAVING
// aggregate. Results match the pre-ID-guard behavior at 9ac0d7e264.
func TestCurrencyLiteralWithBareIDLengthOnQualifiedParentAndHaving(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	contact, ok := storage.StandardObjectDefinition("Contact")
	if !ok {
		t.Fatal("missing Contact")
	}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("eleven"), "AnnualRevenue": storage.DecimalValue("100000000000")}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("fourteen"), "AnnualRevenue": storage.DecimalValue("100000000000000")}},
	}}
	org.Objects["Contact"] = storage.ObjectState{Definition: contact, Records: map[storage.ID]storage.Record{
		"003000000000001": {ID: "003000000000001", Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("eleven"), "AccountId": storage.IDValue("001000000000001")}},
		"003000000000002": {ID: "003000000000002", Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("fourteen"), "AccountId": storage.IDValue("001000000000002")}},
	}}
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
				"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"),
				"IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true),
			}},
		},
	}
	predicates := []struct{ predicate, want string }{
		{"= USD100000000000", "eleven"},
		{"IN (USD100000000000)", "eleven"},
		{"NOT IN (USD100000000000)", "fourteen"},
		{"= USD100000000000000", "fourteen"},
		{"IN (USD100000000000000)", "fourteen"},
		{"NOT IN (USD100000000000000)", "eleven"},
		{"IN (USD1, USD100000000000000)", "fourteen"},
		{"NOT IN (USD1, USD100000000000000)", "eleven"},
	}
	for _, shape := range []struct{ name, query, field string }{
		{"qualified", "SELECT Name FROM Account WHERE Account.AnnualRevenue ", "Name"},
		{"parent", "SELECT LastName FROM Contact WHERE Account.AnnualRevenue ", "LastName"},
		{"having", "SELECT Name FROM Account GROUP BY Name HAVING MAX(AnnualRevenue) ", "Name"},
	} {
		for _, tc := range predicates {
			t.Run(shape.name+"/"+tc.predicate, func(t *testing.T) {
				result, err := ParseAndExecute(org, shape.query+tc.predicate)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Records) != 1 || result.Records[0].Fields[shape.field].String != tc.want {
					t.Fatalf("expected only %q, got %d rows", tc.want, len(result.Records))
				}
			})
		}
	}
	// The ID reading survives where the compared value is an ID.
	for _, tc := range []struct{ query, want string }{
		{"SELECT LastName FROM Contact WHERE Account.Id = 001000000000002", "fourteen"},
		{"SELECT LastName FROM Contact WHERE AccountId IN (001000000000002)", "fourteen"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			result, err := ParseAndExecute(org, tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Records) != 1 || result.Records[0].Fields["LastName"].String != tc.want {
				t.Fatalf("expected only %q, got %d rows", tc.want, len(result.Records))
			}
		})
	}
}

// An ISO-coded literal whose currency has no CurrencyType rate in the org
// is rejected at execution instead of silently comparing raw amounts.
func TestCurrencyLiteralWithoutRateIsRejected(t *testing.T) {
	org := storage.NewOrgState()
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("missing Account")
	}
	org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("rateless"), "AnnualRevenue": storage.DecimalValue("4400")}},
	}}
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"), "IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true)}},
		},
	}
	_, err := ParseAndExecute(org, "SELECT Id FROM Account WHERE Name = 'rateless' AND AnnualRevenue > EUR100")
	if err == nil {
		t.Fatal("expected a rejection for a currency literal without a CurrencyType rate")
	}
	if !strings.Contains(err.Error(), "EUR") {
		t.Fatalf("rejection does not name the ISO code: %v", err)
	}
}

func runCurrencyLiteralRows(t *testing.T, org storage.OrgState, cases []struct {
	id, isoQuery, bareQuery string
}, native map[string][2]string) {
	for _, tc := range cases {
		pair := native[tc.id]
		nativeISO, nativeBare := pair[0], pair[1]
		for _, side := range []struct {
			label, query, want string
		}{
			{"iso", tc.isoQuery, nativeISO},
			{"bare", tc.bareQuery, nativeBare},
		} {
			if side.query == "" {
				continue
			}
			t.Run(tc.id+"/"+side.label, func(t *testing.T) {
				body := strings.TrimPrefix(side.want, "ISO_ROWS=")
				body = strings.TrimPrefix(body, "ROWS=")
				rowsText, listPart, hasList := strings.Cut(body, "[")
				rows, err := strconv.Atoi(rowsText)
				if err != nil {
					t.Fatalf("row %s outcome %q: %v", tc.id, side.want, err)
				}
				result, err := ParseAndExecute(org, side.query)
				if err != nil {
					t.Fatalf("dynamic currency literal query failed: %v", err)
				}
				if result.Rows != rows {
					t.Fatalf("query %q returned %d rows, native returned %d", side.query, result.Rows, rows)
				}
				if !hasList {
					return
				}
				var parts []string
				for _, record := range result.Records {
					name, currency, amount := "?", "?", "?"
					if value, ok := record.Fields["Name"]; ok {
						name = value.String
					}
					if value, ok := record.Fields["CurrencyIsoCode"]; ok {
						currency = value.String
					}
					if value, ok := record.Fields["AnnualRevenue"]; ok {
						amount = value.Decimal
					}
					if value, ok := record.Fields["Amount"]; ok {
						amount = value.Decimal
					}
					parts = append(parts, name+":"+currency+":"+amount)
				}
				wantList := strings.TrimSuffix(listPart, "]")
				if got := strings.Join(parts, ","); got != wantList {
					t.Fatalf("query %q returned records %q, native returned %q", side.query, got, wantList)
				}
			})
		}
	}
}

// Long ISO amounts that also spell a bare ID keep their decimal reading on
// indexed numeric fields that are not Currency: Number and Percent.
// The index must agree with the scan for =, IN, and NOT IN at the 12- and
// 15-digit amounts, and both match 9ac0d7e264.
// ID-typed fields keep reading the same token as an ID.
func TestCurrencyLiteralWithBareIDLengthOnIndexedNumberField(t *testing.T) {
	const twelve, fifteen = storage.ID("a00000000000001"), storage.ID("a00000000000002")
	newOrg := func(indexed bool) storage.OrgState {
		definition := storage.ObjectDefinition{
			APIName: "Widget__c",
			Fields: map[string]storage.Field{
				"Amount__c":  {APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE"},
				"Count__c":   {APIName: "Count__c", Type: storage.FieldInteger, DisplayType: "INT"},
				"Percent__c": {APIName: "Percent__c", Type: storage.FieldDecimal, DisplayType: "PERCENT"},
				"Token__c":   {APIName: "Token__c", Type: storage.FieldReference, ReferenceTo: []string{"Widget__c"}},
			},
		}
		if indexed {
			for _, field := range []string{"Amount__c", "Count__c", "Percent__c", "Token__c"} {
				definition.Indexes = append(definition.Indexes, storage.IndexDefinition{Name: "Widget." + field, Object: "Widget__c", Fields: []string{field}})
			}
		}
		org := storage.NewOrgState()
		org.Objects["Widget__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{
			twelve: {ID: twelve, Object: "Widget__c", Fields: map[string]storage.Value{
				"Amount__c": storage.DecimalValue("100000000000"), "Count__c": storage.IntegerValue(100000000000),
				"Percent__c": storage.DecimalValue("100000000000"), "Token__c": storage.IDValue("USD100000000000"),
			}},
			fifteen: {ID: fifteen, Object: "Widget__c", Fields: map[string]storage.Value{
				"Amount__c": storage.DecimalValue("100000000000000"), "Count__c": storage.IntegerValue(100000000000000),
				"Percent__c": storage.DecimalValue("100000000000000"), "Token__c": storage.IDValue("USD200000000000"),
			}},
		}}
		org.Objects["CurrencyType"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
			Records: map[storage.ID]storage.Record{
				"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
					"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"),
					"IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true),
				}},
			},
		}
		storage.RebuildIndexes(&org)
		return org
	}
	scanOrg, indexOrg := newOrg(false), newOrg(true)
	if ids, indexed := storage.LookupIndex(indexOrg.Objects["Widget__c"], "Amount__c", storage.DecimalValue("100000000000")); !indexed || len(ids) != 1 {
		t.Fatal("expected a populated Amount__c index")
	}
	rows := func(t *testing.T, org storage.OrgState, query string) string {
		t.Helper()
		result, err := ParseAndExecute(org, query)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, record := range result.Records {
			ids = append(ids, string(record.ID))
		}
		return strings.Join(ids, ",")
	}
	type predicateCase struct {
		predicate string
		want      storage.ID
	}
	// Count__c stays out of the comparison: an indexed Integer field looks a
	// decimal amount up by a decimal key, at 9ac0d7e264 and here alike. The
	// differential matrix pins those cells to the base.
	for _, field := range []string{"Amount__c", "Percent__c", "Token__c"} {
		cases := []predicateCase{
			{"= USD100000000000", twelve},
			{"= USD100000000000000", fifteen},
			{"IN (USD100000000000)", twelve},
			{"IN (USD100000000000000)", fifteen},
			{"IN (USD1, USD100000000000000)", fifteen},
			{"NOT IN (USD100000000000)", fifteen},
			{"NOT IN (USD100000000000000)", twelve},
		}
		if field == "Token__c" {
			// The ID control: the same tokens select rows by record ID.
			cases = []predicateCase{
				{"= USD100000000000", twelve},
				{"= USD200000000000", fifteen},
				{"IN (USD100000000000)", twelve},
				{"IN (USD200000000000)", fifteen},
				{"NOT IN (USD100000000000)", fifteen},
				{"NOT IN (USD200000000000)", twelve},
			}
		}
		for _, tc := range cases {
			t.Run(field+" "+tc.predicate, func(t *testing.T) {
				query := "SELECT Id FROM Widget__c WHERE " + field + " " + tc.predicate + " ORDER BY Id"
				scan, index := rows(t, scanOrg, query), rows(t, indexOrg, query)
				if scan != string(tc.want) {
					t.Fatalf("scan returned %q, 9ac0d7e264 returned %q", scan, tc.want)
				}
				if index != scan {
					t.Fatalf("index returned %q, scan returned %q", index, scan)
				}
			})
		}
	}
}

// Long ISO amounts that also spell a bare ID never match Text fields, with or
// without an index: the token reads as its amount, as at 9ac0d7e264, so = and
// IN return no rows and NOT IN retains the row whose text spells the token.
func TestCurrencyLiteralWithBareIDLengthOnTextField(t *testing.T) {
	const twelve, fifteen = storage.ID("a00000000000001"), storage.ID("a00000000000002")
	definition := storage.ObjectDefinition{
		APIName: "Widget__c",
		Fields: map[string]storage.Field{
			"Name":     {APIName: "Name", Type: storage.FieldString},
			"Code__c":  {APIName: "Code__c", Type: storage.FieldString},
			"Stage__c": {APIName: "Stage__c", Type: storage.FieldPicklist},
		},
		Indexes: []storage.IndexDefinition{{Name: "Widget.Name", Object: "Widget__c", Fields: []string{"Name"}}},
	}
	org := storage.NewOrgState()
	org.Objects["Widget__c"] = storage.ObjectState{Definition: definition, Records: map[storage.ID]storage.Record{
		twelve: {ID: twelve, Object: "Widget__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue("USD100000000000"), "Code__c": storage.StringValue("USD100000000000"), "Stage__c": storage.StringValue("USD100000000000"),
		}},
		fifteen: {ID: fifteen, Object: "Widget__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue("USD100000000000000"), "Code__c": storage.StringValue("USD100000000000000"), "Stage__c": storage.StringValue("USD100000000000000"),
		}},
	}}
	storage.RebuildIndexes(&org)
	if ids, indexed := storage.LookupIndex(org.Objects["Widget__c"], "Name", storage.StringValue("USD100000000000")); !indexed || len(ids) != 1 {
		t.Fatal("expected a populated Name index")
	}
	both := string(twelve) + "," + string(fifteen)
	for _, field := range []string{"Name", "Code__c", "Stage__c"} {
		for _, tc := range []struct{ predicate, want string }{
			{"= USD100000000000", ""},
			{"= USD100000000000000", ""},
			{"IN (USD100000000000)", ""},
			{"IN (USD100000000000000)", ""},
			{"IN (USD1, USD100000000000000)", ""},
			{"!= USD100000000000", both},
			{"NOT IN (USD100000000000)", both},
			{"NOT IN (USD100000000000000)", both},
			{"= 'USD100000000000'", string(twelve)},
			{"IN ('USD100000000000000')", string(fifteen)},
		} {
			t.Run(field+" "+tc.predicate, func(t *testing.T) {
				result, err := ParseAndExecute(org, "SELECT Id FROM Widget__c WHERE "+field+" "+tc.predicate+" ORDER BY Id")
				if err != nil {
					t.Fatal(err)
				}
				var ids []string
				for _, record := range result.Records {
					ids = append(ids, string(record.ID))
				}
				if got := strings.Join(ids, ","); got != tc.want {
					t.Fatalf("returned %q, 9ac0d7e264 returned %q", got, tc.want)
				}
			})
		}
	}
}

func TestCurrencyComparisonUsesSavedRecordFieldCase(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.ApplyOrgShape(&org, []string{"MultiCurrency"})
	rates := org.Objects["CurrencyType"]
	const eurID = "01L000000000002"
	rates.PutRecord(eurID, storage.Record{ID: eurID, Object: "CurrencyType", Fields: map[string]storage.Value{
		"IsoCode": storage.StringValue("EUR"), "ConversionRate": storage.DecimalValue("2"), "IsActive": storage.BooleanValue(true),
	}})
	org.Objects["CurrencyType"] = rates
	for _, key := range []string{"CurrencyIsoCode", "currencyisocode"} {
		t.Run(key, func(t *testing.T) {
			account := org.Objects["Account"]
			const id = "001000000000001"
			account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
				key: storage.StringValue("EUR"), "AnnualRevenue": storage.DecimalValue("150"),
			}})
			org.Objects["Account"] = account
			got, err := ParseAndExecute(org, "SELECT Id FROM Account WHERE AnnualRevenue >= USD100")
			if err != nil || got.Rows != 0 {
				t.Fatalf("EUR 150 at 2 EUR per USD matched %d rows, err=%v", got.Rows, err)
			}
		})
	}
}
