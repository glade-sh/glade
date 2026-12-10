package storage

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// NATIVE testdata/whole_org_digest_facets/org.tsv records REST global describe,
// object describe, and Tooling FieldDefinition at APIs 50.0–68.0.
func TestWholeOrgDigestNativeFields(t *testing.T) {
	const path = "testdata/whole_org_digest_facets/org.tsv"
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, shape := range []struct {
		name     string
		features []string
	}{
		{"Developer", []string{project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape}},
		{"MultiCurrency", []string{"MultiCurrency"}},
		{"OrderManagement", []string{"OrderManagement", "OrderManagementEnabled"}},
	} {
		t.Run(shape.name, func(t *testing.T) {
			org := NewOrgState()
			for _, name := range []string{"Account", "Opportunity"} {
				EnsureStandardObject(&org, name)
			}
			ensureObject(&org, "DigestProbe__c", "", map[string]Field{
				"Amount__c": {APIName: "Amount__c", Type: FieldDecimal, DisplayType: "CURRENCY", Precision: 16, Scale: 2},
			})
			ApplyProjectOrgShape(&org, append([]string{project.StandardFieldEditionDeveloper}, shape.features...))
			// Exercise the same late materialization as a fixture import.
			if err := ApplyFixture(&org, Fixture{Objects: []FixtureObject{{Name: "FinanceTransaction"}}}); err != nil {
				t.Fatal(err)
			}
			financeCurrency := org.Objects["FinanceTransaction"].Definition.Fields["CurrencyIsoCode"]
			customCurrency := org.Objects["DigestProbe__c"].Definition.Fields["CurrencyIsoCode"]
			data, err := marshalSpreadBaseline(t, org)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(org.Objects["FinanceTransaction"].Definition.Fields["CurrencyIsoCode"], financeCurrency) ||
				!reflect.DeepEqual(org.Objects["DigestProbe__c"].Definition.Fields["CurrencyIsoCode"], customCurrency) {
				t.Fatal("marshaling the digest changed a stored currency field")
			}
			var digest struct{ Objects map[string]ObjectState }
			if err := json.Unmarshal(data, &digest); err != nil {
				t.Fatal(err)
			}
			checked := 0
			for i, row := range rows[1:] {
				if row[1] != shape.name {
					continue
				}
				checked++
				object, ok := digest.Objects[row[2]]
				if !ok {
					t.Errorf("%s:%d missing object %s", path, i+2, row[2])
					continue
				}
				field, present := object.Definition.Fields[row[3]]
				if present != (row[5] != "-") || present != (row[10] != "-") {
					t.Errorf("%s:%d %s.%s present=%t, native describe=%s FieldDefinition=%s", path, i+2, row[2], row[3], present, row[5], row[10])
					continue
				}
				if !present {
					continue
				}
				if !strings.EqualFold(field.DisplayType, row[5]) {
					t.Errorf("%s:%d %s.%s type=%s, want %s", path, i+2, row[2], row[3], field.DisplayType, row[5])
				}
				if field.Nillable == nil || strconv.FormatBool(*field.Nillable) != row[6] ||
					field.Createable == nil || strconv.FormatBool(*field.Createable) != row[7] ||
					field.Updateable == nil || strconv.FormatBool(*field.Updateable) != row[8] ||
					strconv.Itoa(len(field.PicklistValues)) != row[9] {
					t.Errorf("%s:%d %s.%s describe facets differ (API %s): want nillable=%s createable=%s updateable=%s picklist_count=%s", path, i+2, row[2], row[3], row[0], row[6], row[7], row[8], row[9])
				}
			}
			if checked != 19*9 {
				t.Fatalf("%d native field rows, want 9 at each of 19 API versions", checked)
			}
		})
	}
}

// The MultiCurrency describe marks each field createable at APIs 62, 67 and 68
// (testdata/whole_org_digest_facets/org.tsv:32-37, 41-46, 50-55). Changing
// that one stored facet must change the bytes used for the complete digest.
func TestWholeOrgDigestTracksFinanceFieldEdits(t *testing.T) {
	for _, name := range []string{"CurrencyIsoCode", "TotalAmountWithTax", "TransactionDate", "EffectiveDate"} {
		t.Run(name, func(t *testing.T) {
			org := NewOrgState()
			EnsureStandardObject(&org, "FinanceTransaction")
			ApplyProjectOrgShape(&org, []string{"MultiCurrency"})
			before, err := marshalSpreadBaseline(t, org)
			if err != nil {
				t.Fatal(err)
			}
			finance := org.Objects["FinanceTransaction"]
			field := finance.Definition.Fields[name]
			if field.Createable == nil || !*field.Createable {
				t.Fatalf("expected captured createable facet for FinanceTransaction.%s", name)
			}
			field.Createable = BoolFlag(false)
			finance.Definition.Fields = maps.Clone(finance.Definition.Fields)
			finance.Definition.Fields[name] = field
			org.Objects["FinanceTransaction"] = finance
			after, err := marshalSpreadBaseline(t, org)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(before, after) {
				t.Fatalf("whole-org digest missed the change to FinanceTransaction.%s", name)
			}
		})
	}
}

// A saved field can use a case-variant map key and explicit access flags.
// Hash its stored choices, including a configured empty picklist.
func TestWholeOrgDigestPreservesSavedCurrency(t *testing.T) {
	org := NewOrgState()
	EnsureStandardObject(&org, "FinanceTransaction")
	ApplyProjectOrgShape(&org, []string{"MultiCurrency"})
	obj := org.Objects["FinanceTransaction"]
	obj.Definition.Fields = maps.Clone(obj.Definition.Fields)
	field := obj.Definition.Fields["CurrencyIsoCode"]
	delete(obj.Definition.Fields, "CurrencyIsoCode")
	field.Nillable, field.Createable, field.Updateable = BoolFlag(true), BoolFlag(false), BoolFlag(true)
	for _, configuredEmpty := range []bool{false, true} {
		field.PicklistValuesConfigured = configuredEmpty
		field.PicklistValues = nil
		if !configuredEmpty {
			field.PicklistValues = []PicklistValue{{Value: "EUR", Label: "Euro", Active: true, Default: true}}
		}
		obj.Definition.Fields["currencyisocode"] = field
		org.Objects["FinanceTransaction"] = obj
		ApplyOrgShape(&org, []string{"MultiCurrency"})
		stored := org.Objects["FinanceTransaction"].Definition.Fields
		if _, duplicate := stored["currencyisocode"]; duplicate || !reflect.DeepEqual(stored["CurrencyIsoCode"], field) {
			t.Fatalf("shape reapplication lost saved currency facets or retained the folded key (configured empty %t)", configuredEmpty)
		}
		want, err := json.Marshal(org)
		if err != nil {
			t.Fatal(err)
		}
		got, err := marshalSpreadBaseline(t, org)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("digest changed saved currency metadata (configured empty %t)", configuredEmpty)
		}
	}
}
