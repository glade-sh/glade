package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPaymentGatewayInsertResolvesCaseVariantProvider(t *testing.T) {
	const provider storage.ID = "0cJ000000000001"
	const credential storage.ID = "0XA000000000001"

	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "PaymentGateway")
	org.Objects["paymentgatewayprovider"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "PaymentGatewayProvider"},
		Records:    map[storage.ID]storage.Record{provider: {ID: provider, Object: "PaymentGatewayProvider"}},
	}
	org.Objects["NamedCredential"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "NamedCredential"},
		Records:    map[storage.ID]storage.Record{credential: {ID: credential, Object: "NamedCredential"}},
	}

	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{
		Object: "PaymentGateway",
		Fields: map[string]storage.Value{
			"PaymentGatewayName":       storage.StringValue("Gateway"),
			"Status":                   storage.StringValue("Active"),
			"PaymentGatewayProviderId": storage.IDValue(provider),
			"MerchantCredentialId":     storage.IDValue(credential),
		},
	}})
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("insert with existing provider = %#v", results)
	}
}

func TestPaymentGatewayInsertResolvesCaseVariantMerchantCredential(t *testing.T) {
	const credential storage.ID = "0XA000000000001"

	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "PaymentGateway")
	org.Objects["namedcredential"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "NamedCredential"},
		Records:    map[storage.ID]storage.Record{credential: {ID: credential, Object: "NamedCredential"}},
	}

	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{
		Object: "PaymentGateway",
		Fields: map[string]storage.Value{
			"PaymentGatewayName":   storage.StringValue("Gateway"),
			"Status":               storage.StringValue("Active"),
			"MerchantCredentialId": storage.IDValue(credential),
		},
	}})
	if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
		t.Fatalf("insert with existing credential and no provider = %#v", results)
	}
	failure := results[0].Errors[0]
	if failure.StatusCode != "REQUIRED_FIELD_MISSING" ||
		failure.Message != "Required fields are missing: [PaymentGatewayProviderId]" ||
		len(failure.Fields) != 1 || failure.Fields[0] != "PaymentGatewayProviderId" {
		t.Fatalf("insert error = %#v", failure)
	}
}

// Native partial insert and insert-side upsert report the wrong credential
// type before the missing provider across API 50–68.
func TestPaymentGatewayInsertRejectsWrongTypeMerchantWithoutProvider(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "PaymentGateway")
	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{
		Object: "PaymentGateway",
		Fields: map[string]storage.Value{
			"PaymentGatewayName":   storage.StringValue("Gateway"),
			"Status":               storage.StringValue("Active"),
			"MerchantCredentialId": storage.IDValue("001000000008751"),
		},
	}})
	if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
		t.Fatalf("insert with wrong-type credential and no provider = %#v", results)
	}
	failure := results[0].Errors[0]
	if failure.StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		failure.Message != "Named Credential ID: id value of incorrect type: 001000000008751AAA" ||
		len(failure.Fields) != 1 || failure.Fields[0] != "MerchantCredentialId" {
		t.Fatalf("insert error = %#v", failure)
	}
}

// Native partial and throwing inserts report the missing business fields first
// across API 50–68 when the gateway has neither lookup.
func TestPaymentGatewayInsertRequiresBusinessFieldsBeforeMissingLookups(t *testing.T) {
	for _, test := range []struct {
		name   string
		fields map[string]storage.Value
		want   []string
	}{
		{"missing name", map[string]storage.Value{"Status": storage.StringValue("Active")}, []string{"PaymentGatewayName"}},
		{"missing status", map[string]storage.Value{"PaymentGatewayName": storage.StringValue("Gateway")}, []string{"Status"}},
		{"missing both", nil, []string{"PaymentGatewayName", "Status"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, "PaymentGateway")
			engine := NewEngine(&org)
			results := engine.Insert([]storage.Record{{Object: "PaymentGateway", Fields: test.fields}})
			if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
				t.Fatalf("insert with missing business fields and lookups = %#v", results)
			}
			failure := results[0].Errors[0]
			if failure.StatusCode != "REQUIRED_FIELD_MISSING" ||
				!slices.Equal(failure.Fields, test.want) ||
				failure.Message != "Required fields are missing: ["+strings.Join(test.want, ", ")+"]" {
				t.Fatalf("insert error = %#v, want missing fields %v", failure, test.want)
			}
		})
	}
}
