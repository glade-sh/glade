package sema

import (
	"slices"
	"testing"
)

// NATIVE a_mul a_muld a_mulr a_div internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOperatorOperands(t *testing.T) {
	for _, test := range []struct {
		bind string
		want []string
	}{
		{":i * 2", nil}, {":2 * i", nil}, {":d * i", nil}, {":i / 2", nil}, {":i + 2 * d", nil}, {":i * a.NumberOfEmployees", nil},
		{":nope * 2", []string{"Variable does not exist: nope"}},
		{":i * nope", []string{"Variable does not exist: nope"}},
		{":2 * nope", []string{"Variable does not exist: nope"}},
		{":i / nope.x", []string{"Variable does not exist: nope"}},
		{":s * 2", []string{"Arithmetic expressions must use numeric arguments"}},
		{":2 * s", []string{"Arithmetic expressions must use numeric arguments"}},
		{":(i + 1) * nope", []string{"Variable does not exist: nope"}},
		{":-i * nope", []string{"Variable does not exist: nope"}},
		{":i << 1", nil}, {":i & 1 | 2", nil},
		{":s << 1", []string{"<< operation can only be applied to Integer or Long types"}},
		{":i | b", []string{"| operator can only be applied to Boolean expressions or to Integer or Long expressions"}},
		{":i / b", []string{"Arithmetic expressions must use numeric arguments"}},
	} {
		source := "public class Probe { void m(Integer i, Decimal d, String s, Boolean b, Account a) { List<Account> q = [SELECT Id FROM Account WHERE AnnualRevenue > " + test.bind + " AND Name = 'x']; } }"
		if got := queryBindMessages("Probe.cls", source); !slices.Equal(got, test.want) {
			t.Errorf("%s: %q, want %q", test.bind, got, test.want)
		}
	}
}

// NATIVE s_bindand s_bindcmp internal/apextest/testdata/conformance/soql_bind_operands/org.tsv saved 50.0, 62.0, 68.0
func TestSOQLBindLogicalOperands(t *testing.T) {
	for bind, want := range map[string][]string{
		":b && b": nil, ":b || !b": nil, ":i > 1": nil, ":i == 1 && b": nil, ":!b && b": nil, ":s == 'x'": nil,
		":b && nope":           {"Variable does not exist: nope"},
		":!nope":               {"Variable does not exist: nope"},
		":b && i":              {"Logical operator can only be applied to Boolean"},
		":s || b":              {"Logical operator can only be applied to Boolean"},
		":i /* c */ == 1 && b": nil, ":i > = 1": nil, ":a instanceof Account": nil, ":a === a": nil, ":!(a instanceof Account)": nil,
		":i === i":              {"Exact equality operator only allowed for reference types: Integer"},
		":s !== s":              {"Exact equality operator only allowed for reference types: String"},
		":i instanceof Account": {"Operation instanceof is always false since an instance of Integer is never an instance of Account"},
		":b < i":                {"Comparison arguments must be compatible types: Boolean, Integer"},
		":(b && )":              {"Unexpected token ')'."},
		":b && AND Name = 'x'":  {"Unexpected token 'AND'."},
		":i == s":               {"Comparison arguments must be compatible types: Integer, String"},
	} {
		source := "public class Probe { void m(Integer i, String s, Boolean b, Account a) { List<Account> q = [SELECT Id FROM Account WHERE IsDeleted = " + bind + " ORDER BY Id]; } }"
		if got := queryBindMessages("Probe.cls", source); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", bind, got, want)
		}
	}
}

// NATIVE a_eq_id a_ne_id a_eq_idstr a_eq_date a_eq_dttm a_eq_long a_eq_dbl a_eq_time a_eq_blob a_eq_sobj internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindExactEqualityOperands(t *testing.T) {
	for typeName, refused := range map[string]bool{"Id": true, "Date": true, "Datetime": true, "Long": true, "Double": true, "Time": true, "Blob": true, "SObject": false} {
		for _, operator := range []string{"===", "!=="} {
			var want []string
			if refused {
				want = []string{"Exact equality operator only allowed for reference types: " + typeName}
			}
			source := "public class Probe { void m(" + typeName + " x) { List<Account> q = [SELECT Id FROM Account WHERE IsDeleted = :x " + operator + " x]; } }"
			if got := queryBindMessages("Probe.cls", source); !slices.Equal(got, want) {
				t.Errorf("%s %s: %q, want %q", typeName, operator, got, want)
			}
		}
	}
}
