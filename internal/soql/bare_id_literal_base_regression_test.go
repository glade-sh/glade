package soql

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Validators that run before a comparison is evaluated see an ISO amount that
// also spells a record ID as its amount, exactly as at 9ac0d7e264
// (rest-r8.findings). A numeric FORMULA() accepts it at API 68.0.
func TestBareIDLengthCurrencyLiteralInNumericFormula(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	storage.EnsureStandardObject(&org, "Account")
	object := org.Objects["Account"]
	object.Records = map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("match"), "AnnualRevenue": storage.DecimalValue("99999999995"), "NumberOfEmployees": storage.IntegerValue(5),
		}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("other"), "AnnualRevenue": storage.DecimalValue("3"), "NumberOfEmployees": storage.IntegerValue(5),
		}},
	}
	org.Objects["Account"] = object
	result, err := ParseAndExecute(org, "SELECT Name FROM Account WHERE FORMULA('AnnualRevenue + NumberOfEmployees') = USD100000000000")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Records) != 1 || result.Records[0].Fields["Name"].String != "match" {
		t.Fatalf("expected only the matching record, got %d rows", len(result.Records))
	}
}

// An expanded LIKE list performs no currency conversion, so its items carry
// no ISO code: an ISO token without a CurrencyType rate returns no rows
// instead of a missing-rate error, and an ID-length amount in a negated list
// retains every row (rest-r8.findings; results match 9ac0d7e264).
func TestCurrencyLiteralInLikeListNeedsNoRate(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = append(org.Features, "MultiCurrency")
	storage.EnsureStandardObject(&org, "Account")
	object := org.Objects["Account"]
	object.Records = map[storage.ID]storage.Record{
		"001000000000001": {ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("one"), "AnnualRevenue": storage.DecimalValue("100000000000"),
		}},
		"001000000000002": {ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{
			"Name": storage.StringValue("two"), "AnnualRevenue": storage.DecimalValue("5"),
		}},
	}
	org.Objects["Account"] = object
	org.Objects["CurrencyType"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "CurrencyType"},
		Records: map[storage.ID]storage.Record{
			"01L000000000001": {ID: "01L000000000001", Object: "CurrencyType", Fields: map[string]storage.Value{
				"IsoCode": storage.StringValue("USD"), "ConversionRate": storage.DecimalValue("1"),
				"IsCorporate": storage.BooleanValue(true), "IsActive": storage.BooleanValue(true),
			}},
		},
	}
	for _, tc := range []struct {
		where string
		rows  int
	}{
		{"AnnualRevenue LIKE ('never', ZZZ5)", 0},
		{"AnnualRevenue LIKE ('never', USD100000000000)", 0},
		{"NOT AnnualRevenue LIKE ('never', ZZZ5)", 2},
		{"NOT AnnualRevenue LIKE ('never', USD100000000000)", 2},
		{"NOT AnnualRevenue LIKE ('never', USD100000000000000)", 2},
	} {
		t.Run(tc.where, func(t *testing.T) {
			result, err := ParseAndExecute(org, "SELECT Name FROM Account WHERE "+tc.where)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Records) != tc.rows {
				t.Fatalf("got %d rows, 9ac0d7e264 returned %d", len(result.Records), tc.rows)
			}
		})
	}
}
