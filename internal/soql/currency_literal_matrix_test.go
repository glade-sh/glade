package soql

import (
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const currencyLiteralMatrixFile = "testdata/currency_literal_matrix/base.tsv"

// currencyLiteralMatrixNotes names the only reasons a cell may differ from
// 9ac0d7e264. Each is an earlier release-review P1 on this slice.
var currencyLiteralMatrixNotes = map[string]string{
	// rest.findings: bare IDs with a three-letter uppercase prefix parsed as
	// currency, so ID-valued comparisons lost their rows. Id and reference
	// fields read the token as an ID.
	"ID-GUARD": "rest.findings P1: bare ID with a three-letter uppercase prefix reads as an ID on Id and reference fields",
}

// The differential matrix pins how a bare literal that spells both an ISO
// currency amount and a record ID is read on every predicate path.
//
// Cells: {scan, index} x {direct, qualified, parent via Contact, toLabel,
// HAVING on the grouped field, HAVING MAX} x {Text, Picklist, Currency,
// Number, Integer, Percent, Id, Reference} x {=, !=, IN, NOT IN, mixed IN,
// LIKE list} x {12, 15 digits}. Index cells cover the direct and qualified
// paths, the only ones that reach an index lookup.
//
// testdata/currency_literal_matrix/base.tsv holds one row per cell: the cell,
// its result at 9ac0d7e264, and, only where this tree must differ, the
// expected result and the note naming the P1 that requires it. The base
// column was written by running this test at 9ac0d7e264 with
// GLADE_CURRENCY_LITERAL_MATRIX_OUT set.
func TestCurrencyLiteralBareIDMatrixMatchesBase(t *testing.T) {
	results := currencyLiteralMatrixResults(t)
	if out := os.Getenv("GLADE_CURRENCY_LITERAL_MATRIX_OUT"); out != "" {
		var b strings.Builder
		for _, cell := range results {
			b.WriteString(cell[0] + "\t" + cell[1] + "\n")
		}
		if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	data, err := os.ReadFile(currencyLiteralMatrixFile)
	if err != nil {
		t.Fatal(err)
	}
	type expectation struct{ base, want, note string }
	expected := make(map[string]expectation)
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 {
			t.Fatalf("malformed matrix row %q", line)
		}
		row := expectation{base: parts[1], want: parts[1], note: parts[3]}
		if row.note != "" {
			if _, known := currencyLiteralMatrixNotes[row.note]; !known {
				t.Fatalf("cell %q differs from base for an unlisted reason %q", parts[0], row.note)
			}
			row.want = parts[2]
		} else if parts[2] != "" {
			t.Fatalf("cell %q differs from base without naming the P1 it closes", parts[0])
		}
		expected[parts[0]] = row
	}
	if len(expected) != len(results) {
		t.Fatalf("matrix has %d cells, %s pins %d", len(results), currencyLiteralMatrixFile, len(expected))
	}
	for _, cell := range results {
		row, ok := expected[cell[0]]
		if !ok {
			t.Errorf("cell %q is not pinned", cell[0])
			continue
		}
		if cell[1] != row.want {
			t.Errorf("cell %q returned %q, want %q (9ac0d7e264 returned %q)", cell[0], cell[1], row.want, row.base)
		}
	}
}

func currencyLiteralMatrixResults(t *testing.T) [][2]string {
	t.Helper()
	const token12, token15 = "USD100000000000", "USD100000000000000"
	labels := map[storage.ID]string{
		"USD100000000000": "A12", "001000000000002": "A15", "001000000000003": "A0",
		"003000000000001": "C12", "003000000000002": "C15", "003000000000003": "C0",
	}
	fields := []struct{ kind, name string }{
		{"Text", "Name"}, {"Picklist", "Type"}, {"Currency", "AnnualRevenue"}, {"Number", "Amount__c"},
		{"Integer", "NumberOfEmployees"}, {"Percent", "Percent__c"}, {"Id", "Id"}, {"Reference", "ParentId"},
	}
	newOrg := func(indexed bool) storage.OrgState {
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
		account.Fields["Amount__c"] = storage.Field{APIName: "Amount__c", Type: storage.FieldDecimal, DisplayType: "DOUBLE"}
		account.Fields["Percent__c"] = storage.Field{APIName: "Percent__c", Type: storage.FieldDecimal, DisplayType: "PERCENT"}
		if indexed {
			for _, field := range fields {
				account.Indexes = append(account.Indexes, storage.IndexDefinition{Name: "Account." + field.name, Object: "Account", Fields: []string{field.name}})
			}
		}
		accountRow := func(id storage.ID, text, amount string, count int64, parent storage.Value) storage.Record {
			return storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
				"Name": storage.StringValue(text), "Type": storage.StringValue(text),
				"AnnualRevenue": storage.DecimalValue(amount), "Amount__c": storage.DecimalValue(amount),
				"NumberOfEmployees": storage.IntegerValue(count), "Percent__c": storage.DecimalValue(amount),
				"ParentId": parent,
			}}
		}
		org.Objects["Account"] = storage.ObjectState{Definition: account, Records: map[storage.ID]storage.Record{
			"USD100000000000": accountRow("USD100000000000", token12, "100000000000", 100000000000, storage.IDValue("USD100000000000")),
			"001000000000002": accountRow("001000000000002", token15, "100000000000000", 100000000000000, storage.IDValue("001000000000003")),
			"001000000000003": accountRow("001000000000003", "other", "5", 5, storage.NullValue()),
		}}
		org.Objects["Contact"] = storage.ObjectState{Definition: contact, Records: map[storage.ID]storage.Record{
			"003000000000001": {ID: "003000000000001", Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("twelve"), "AccountId": storage.IDValue("USD100000000000")}},
			"003000000000002": {ID: "003000000000002", Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("fifteen"), "AccountId": storage.IDValue("001000000000002")}},
			"003000000000003": {ID: "003000000000003", Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue("other"), "AccountId": storage.IDValue("001000000000003")}},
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
	render := func(value storage.Value) string {
		switch value.Kind {
		case storage.ValueNull:
			return "null"
		case storage.ValueString:
			return value.String
		case storage.ValueDecimal:
			return value.Decimal
		case storage.ValueInteger:
			return strconv.FormatInt(value.Integer, 10)
		case storage.ValueID:
			return string(value.ID)
		}
		return "?"
	}
	run := func(org storage.OrgState, query, groupField string) string {
		result, err := ParseAndExecute(org, query)
		if err != nil {
			return "ERR"
		}
		rows := make([]string, 0, len(result.Records))
		for _, record := range result.Records {
			if groupField != "" {
				rows = append(rows, render(record.Fields[groupField]))
				continue
			}
			label, ok := labels[record.ID]
			if !ok {
				label = string(record.ID)
			}
			rows = append(rows, label)
		}
		sort.Strings(rows)
		if len(rows) == 0 {
			return "-"
		}
		return strings.Join(rows, ",")
	}
	paths := []struct {
		name    string
		indexed bool
		query   func(field string) (string, string)
	}{
		{"direct", true, func(field string) (string, string) { return "SELECT Id FROM Account WHERE " + field + " ", "" }},
		{"qualified", true, func(field string) (string, string) { return "SELECT Id FROM Account WHERE Account." + field + " ", "" }},
		{"parent", false, func(field string) (string, string) { return "SELECT Id FROM Contact WHERE Account." + field + " ", "" }},
		{"toLabel", false, func(field string) (string, string) {
			return "SELECT Id FROM Account WHERE toLabel(" + field + ") ", ""
		}},
		{"having", false, func(field string) (string, string) {
			return "SELECT " + field + ", COUNT(Id) FROM Account GROUP BY " + field + " HAVING " + field + " ", field
		}},
		{"havingMax", false, func(field string) (string, string) {
			return "SELECT Name, MAX(" + field + ") FROM Account GROUP BY Name HAVING MAX(" + field + ") ", "Name"
		}},
	}
	operators := []struct {
		name      string
		predicate func(token string) string
	}{
		{"=", func(token string) string { return "= " + token }},
		{"!=", func(token string) string { return "!= " + token }},
		{"IN", func(token string) string { return "IN (" + token + ")" }},
		{"NOT IN", func(token string) string { return "NOT IN (" + token + ")" }},
		{"IN mixed", func(token string) string { return "IN (USD1, " + token + ")" }},
		{"LIKE list", func(token string) string { return "LIKE ('never', " + token + ")" }},
	}
	orgs := map[bool]storage.OrgState{false: newOrg(false), true: newOrg(true)}
	if ids, indexed := storage.LookupIndex(orgs[true].Objects["Account"], "Name", storage.StringValue(token12)); !indexed || len(ids) != 1 {
		t.Fatal("expected a populated Name index")
	}
	var results [][2]string
	for _, indexed := range []bool{false, true} {
		mode := "scan"
		if indexed {
			mode = "index"
		}
		for _, path := range paths {
			if indexed && !path.indexed {
				continue
			}
			for _, field := range fields {
				for _, operator := range operators {
					for _, digits := range []struct{ name, token string }{{"12", token12}, {"15", token15}} {
						prefix, groupField := path.query(field.name)
						query := prefix + operator.predicate(digits.token)
						if groupField == "" {
							query += " ORDER BY Id"
						}
						cell := strings.Join([]string{mode, path.name, field.kind, operator.name, digits.name}, "/")
						results = append(results, [2]string{cell, run(orgs[indexed], query, groupField)})
					}
				}
			}
		}
	}
	return results
}
