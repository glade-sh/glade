package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Documented Salesforce formula function results (Formula Operators and
// Functions reference) evaluated through the record formula evaluator.
func TestFormulaFunctionDocumentedResults(t *testing.T) {
	definition := storage.ObjectDefinition{APIName: "FunctionProbe__c", Fields: map[string]storage.Field{
		"Name":     {APIName: "Name", Type: storage.FieldString},
		"Blank__c": {APIName: "Blank__c", Type: storage.FieldString},
		"Qty__c":   {APIName: "Qty__c", Type: storage.FieldDecimal},
	}}
	record := storage.Record{Object: definition.APIName, Fields: map[string]storage.Value{
		"Name": storage.StringValue("alpha beta"),
	}}
	tests := []struct {
		formula string
		display string
		kind    storage.ValueKind
		want    string
	}{
		{`ABS(-5)`, "DECIMAL", storage.ValueDecimal, "5"},
		{`FLOOR(3.7)`, "DECIMAL", storage.ValueDecimal, "3"},
		{`FLOOR(-3.2)`, "DECIMAL", storage.ValueDecimal, "-4"},
		{`CEILING(3.2)`, "DECIMAL", storage.ValueDecimal, "4"},
		{`ROUND(3.14159,2)`, "DECIMAL", storage.ValueDecimal, "3.14"},
		{`ROUND(2.5,0)`, "DECIMAL", storage.ValueDecimal, "3"},
		{`MOD(10,3)`, "DECIMAL", storage.ValueDecimal, "1"},
		{`SQRT(16)`, "DECIMAL", storage.ValueDecimal, "4"},
		{`POWER(2,10)`, "DECIMAL", storage.ValueDecimal, "1024"},
		{`MAX(1,5,3)`, "DECIMAL", storage.ValueDecimal, "5"},
		{`MIN(4,2,8)`, "DECIMAL", storage.ValueDecimal, "2"},
		{`LEN("abc")`, "DECIMAL", storage.ValueDecimal, "3"},
		{`VALUE("12.5")`, "DECIMAL", storage.ValueDecimal, "12.5"},
		{`DAY(DATE(2024,2,29))`, "DECIMAL", storage.ValueDecimal, "29"},
		{`MONTH(DATE(2024,2,29))`, "DECIMAL", storage.ValueDecimal, "2"},
		{`YEAR(DATE(2024,2,29))`, "DECIMAL", storage.ValueDecimal, "2024"},
		{`LEFT("abcdef",3)`, "STRING", storage.ValueString, "abc"},
		{`RIGHT("abcdef",2)`, "STRING", storage.ValueString, "ef"},
		{`MID("abcdef",2,3)`, "STRING", storage.ValueString, "bcd"},
		{`UPPER("aB")`, "STRING", storage.ValueString, "AB"},
		{`LOWER("aB")`, "STRING", storage.ValueString, "ab"},
		{`TRIM("  a b  ")`, "STRING", storage.ValueString, "a b"},
		{`SUBSTITUTE("a-b-c","-","+")`, "STRING", storage.ValueString, "a+b+c"},
		{`LPAD("5",3,"0")`, "STRING", storage.ValueString, "005"},
		{`RPAD("5",3,"0")`, "STRING", storage.ValueString, "500"},
		{`TEXT(5)`, "STRING", storage.ValueString, "5"},
		{`CASE(2,1,"one",2,"two","other")`, "STRING", storage.ValueString, "two"},
		{`CASE(9,1,"one",2,"two","other")`, "STRING", storage.ValueString, "other"},
		{`IF(CONTAINS(Name,"alp"),"y","n")`, "STRING", storage.ValueString, "y"},
		{`IF(BEGINS(Name,"beta"),"y","n")`, "STRING", storage.ValueString, "n"},
		{`BLANKVALUE(Blank__c,"fallback")`, "STRING", storage.ValueString, "fallback"},
		{`BLANKVALUE(Name,"fallback")`, "STRING", storage.ValueString, "alpha beta"},
		{`CONTAINS(Name,"ha b")`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`BEGINS(Name,"alpha")`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`ISBLANK(Blank__c)`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`ISBLANK(Name)`, "BOOLEAN", storage.ValueBoolean, "false"},
		{`ISNUMBER("12")`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`ISNUMBER("x")`, "BOOLEAN", storage.ValueBoolean, "false"},
		{`NOT(ISBLANK(Name))`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`AND(TRUE,FALSE)`, "BOOLEAN", storage.ValueBoolean, "false"},
		{`OR(FALSE,TRUE)`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`REGEX(Name,"alpha.*")`, "BOOLEAN", storage.ValueBoolean, "true"},
		{`REGEX(Name,"beta")`, "BOOLEAN", storage.ValueBoolean, "false"},
	}
	for _, tc := range tests {
		t.Run(tc.formula, func(t *testing.T) {
			field := storage.Field{APIName: "Out__c", Type: storage.FieldCalculated, DisplayType: tc.display, Formula: tc.formula}
			value, isNull, ok := EvaluateRecordFormulaValueInOrg(tc.formula, field, nil, definition, record)
			if !ok || isNull || value.Kind != tc.kind {
				t.Fatalf("value = %#v null=%v ok=%v", value, isNull, ok)
			}
			got := value.String
			switch tc.kind {
			case storage.ValueDecimal:
				got = value.Decimal
			case storage.ValueBoolean:
				got = "false"
				if value.Boolean {
					got = "true"
				}
			}
			if got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.formula, got, tc.want)
			}
		})
	}
}
