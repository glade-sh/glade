package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const financeTransactionPath = "/services/data/v67.0/sobjects/FinanceTransaction"

func financeTransactionPUOrg(t *testing.T) storage.OrgState {
	t.Helper()
	const profile = "../apextest/testdata/conformance/standard_describe_profiles/profiles/PU.json"
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, profile))
	return org
}

func readFinanceTransactionResponse(t *testing.T, handler *Server, suffix string, payload any) {
	t.Helper()
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, financeTransactionPath+suffix, nil))
	if res.Code != http.StatusOK {
		t.Fatalf("GET %s%s status = %d, want 200", financeTransactionPath, suffix, res.Code)
	}
	if err := json.Unmarshal(res.Body.Bytes(), payload); err != nil {
		t.Fatal(err)
	}
}

func TestFinanceTransactionPUDefaultValues(t *testing.T) {
	org := financeTransactionPUOrg(t)
	handler := New(&org)
	defer handler.Close()

	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, financeTransactionPath+"/defaultValues", nil))
	assertSalesforceError(t, res, http.StatusNotFound, "NOT_FOUND", "unknown object")

	storage.EnsureStandardObject(&org, "FinanceTransaction")
	var loaded struct {
		DefaultValues map[string]any
	}
	readFinanceTransactionResponse(t, handler, "/defaultValues", &loaded)
	if loaded.DefaultValues == nil {
		t.Fatal("loaded FinanceTransaction is missing its defaultValues map")
	}
	// The PU describe advertises USD as its default choice even though the
	// defaultValues resource leaves the execution user's currency unresolved.
	field := readRESTCurrencyField(t, handler, financeTransactionPath+"/describe")
	choices, _ := field["picklistValues"].([]any)
	if len(choices) != 1 {
		t.Fatalf("currency describe choices = %v, want the PU default USD", choices)
	}
	choice, _ := choices[0].(map[string]any)
	if choice["value"] != "USD" || choice["label"] != "U.S. Dollar" || choice["active"] != true || choice["defaultValue"] != true {
		t.Errorf("currency choice = %v, want the active default U.S. Dollar", choice)
	}
	if value, found := loaded.DefaultValues["CurrencyIsoCode"]; found {
		t.Errorf("loaded FinanceTransaction has a static currency default %v", value)
	}
}

func TestFinanceTransactionPUUnassignedKeyPrefix(t *testing.T) {
	org := financeTransactionPUOrg(t)
	storage.EnsureStandardObject(&org, "FinanceTransaction")
	object := org.Objects["FinanceTransaction"]
	// The stored definition has an unassigned prefix and the sparse
	// generated field written by earlier MultiCurrency seeds.
	object.Definition = object.Definition.Clone()
	object.Definition.KeyPrefix = ""
	object.Definition.Fields["CurrencyIsoCode"] = storage.Field{
		APIName: "CurrencyIsoCode", Type: storage.FieldPicklist, DisplayType: "PICKLIST", DefaultedOnCreate: storage.BoolFlag(true),
	}
	org.Objects["FinanceTransaction"] = object

	handler := New(&org)
	defer handler.Close()
	var describe struct {
		KeyPrefix *string
		Fields    []struct {
			Name                             string
			Nillable, Createable, Updateable *bool
		}
	}
	var resource struct{ ObjectDescribe struct{ KeyPrefix *string } }
	readFinanceTransactionResponse(t, handler, "/describe", &describe)
	readFinanceTransactionResponse(t, handler, "", &resource)
	// Currency access follows the object definition even without a key prefix.
	var found bool
	for _, field := range describe.Fields {
		if field.Name == "CurrencyIsoCode" {
			found = true
			if field.Nillable == nil || *field.Nillable || field.Createable == nil || !*field.Createable || field.Updateable == nil || *field.Updateable {
				t.Error("CurrencyIsoCode must be non-nillable, createable and read-only on update")
			}
		}
	}
	if !found {
		t.Error("describe omitted CurrencyIsoCode")
	}
	for route, prefix := range map[string]*string{
		"describe":        describe.KeyPrefix,
		"object resource": resource.ObjectDescribe.KeyPrefix,
	} {
		if prefix == nil {
			t.Errorf("%s is missing keyPrefix", route)
		} else if *prefix != "" {
			t.Errorf("%s keyPrefix = %q, want the stored empty prefix", route, *prefix)
		}
	}
}

func TestFinanceTransactionPUDescribeKeepsFoldedCurrencyField(t *testing.T) {
	for _, duplicate := range []bool{false, true} {
		name := "folded"
		if duplicate {
			name = "generated_and_saved"
		}
		t.Run(name, func(t *testing.T) {
			org := financeTransactionPUOrg(t)
			const name = "FinanceTransaction"
			storage.EnsureStandardObject(&org, name)
			object := org.Objects[name]
			object.Definition = object.Definition.Clone()
			if !duplicate {
				delete(object.Definition.Fields, "CurrencyIsoCode")
			}
			object.Definition.Fields["currencyisocode"] = storage.Field{
				APIName: "CurrencyIsoCode", Type: storage.FieldPicklist, DisplayType: "PICKLIST",
				PicklistValues: []storage.PicklistValue{{Value: "EUR", Label: "Euro", Active: true, Default: true}},
			}
			org.Objects[name] = object
			storage.ApplyOrgShapeToObject(&org, name)
			handler := New(&org)
			defer handler.Close()
			type picklistEntry struct {
				Value, Label         string
				Active, DefaultValue bool
			}
			var result struct {
				Fields []struct {
					Name           string
					PicklistValues []picklistEntry
				}
			}
			readFinanceTransactionResponse(t, handler, "/describe", &result)
			count := 0
			want := picklistEntry{Value: "EUR", Label: "Euro", Active: true, DefaultValue: true}
			for _, field := range result.Fields {
				if strings.EqualFold(field.Name, "CurrencyIsoCode") {
					count++
					if field.Name != "CurrencyIsoCode" || len(field.PicklistValues) != 1 || field.PicklistValues[0] != want {
						t.Errorf("described currency field = %+v, want CurrencyIsoCode with saved EUR entry", field)
					}
				}
			}
			if count != 1 {
				t.Errorf("describe returned %d currency fields, want 1", count)
			}
		})
	}
}
