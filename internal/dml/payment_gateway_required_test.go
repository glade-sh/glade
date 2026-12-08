package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPaymentGatewayInsertReportsProviderField(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "PaymentGateway")
	engine := NewEngine(&org)
	result := engine.Insert([]storage.Record{{Object: "PaymentGateway", Fields: map[string]storage.Value{
		"PaymentGatewayName": storage.StringValue("Gateway"), "Status": storage.StringValue("Active"),
	}}})[0]
	if result.Success || result.StatusCode != "REQUIRED_FIELD_MISSING" || result.Error != "Required fields are missing: [PaymentGatewayProviderId]" || !slices.Equal(result.Fields, []string{"PaymentGatewayProviderId"}) {
		t.Errorf("insert gateway: %+v", result)
	}
}

func TestPaymentGatewayInsertRequiresMerchantCredential(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "PaymentGateway")
	storage.EnsureStandardObject(&org, "PaymentGatewayProvider")
	storage.EnsureStandardObject(&org, "NamedCredential")
	engine := NewEngine(&org)
	ids := make(map[string]storage.ID)
	for _, name := range []string{"PaymentGatewayProvider", "NamedCredential"} {
		id, err := engine.IDs.Next(name)
		if err != nil {
			t.Fatal(err)
		}
		object := org.Objects[name]
		object.PutRecord(id, storage.Record{ID: id, Object: name})
		org.Objects[name] = object
		ids[name] = id
	}
	gateway := storage.Record{Object: "PaymentGateway", Fields: map[string]storage.Value{
		"PaymentGatewayName":       storage.StringValue("Gateway"),
		"Status":                   storage.StringValue("Active"),
		"PaymentGatewayProviderId": storage.IDValue(ids["PaymentGatewayProvider"]),
		"MerchantCredentialId":     storage.NullValue(),
	}}
	result := engine.Insert([]storage.Record{gateway})[0]
	if result.Success || result.StatusCode != "REQUIRED_FIELD_MISSING" ||
		result.Error != "Required fields are missing: [MerchantCredentialId]" ||
		!slices.Equal(result.Fields, []string{"MerchantCredentialId"}) {
		t.Errorf("insert with a null merchant credential: %+v", result)
	}
	delete(gateway.Fields, "MerchantCredentialId")
	omitted := engine.Insert([]storage.Record{gateway})[0]
	if omitted.Success || omitted.StatusCode != result.StatusCode ||
		omitted.Error != result.Error || !slices.Equal(omitted.Fields, result.Fields) {
		t.Errorf("insert with an omitted merchant credential: %+v", omitted)
	}
	gateway.Fields["MerchantCredentialId"] = storage.IDValue(ids["NamedCredential"])
	if valid := engine.Insert([]storage.Record{gateway})[0]; !valid.Success {
		t.Errorf("insert with a merchant credential: %+v", valid)
	}
	missingProvider, err := engine.IDs.Next("PaymentGatewayProvider")
	if err != nil {
		t.Fatal(err)
	}
	gateway.Fields["PaymentGatewayProviderId"] = storage.IDValue(missingProvider)
	withoutNull := engine.Insert([]storage.Record{gateway})[0]
	gateway.Fields["MerchantCredentialId"] = storage.NullValue()
	withNull := engine.Insert([]storage.Record{gateway})[0]
	delete(gateway.Fields, "MerchantCredentialId")
	omitted = engine.Insert([]storage.Record{gateway})[0]
	for _, result := range []Result{withNull, omitted} {
		if withoutNull.Success || result.Success || result.StatusCode != withoutNull.StatusCode ||
			result.Error != withoutNull.Error || !slices.Equal(result.Fields, withoutNull.Fields) {
			t.Errorf("invalid provider diagnostics: with credential %+v, missing credential %+v", withoutNull, result)
		}
	}
}
