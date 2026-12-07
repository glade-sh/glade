package dml

import (
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestRefundLinePaymentInsertChecksCaseVariantRefundStatus(t *testing.T) {
	const paymentID storage.ID = "0aQ000000000001"
	const refundID storage.ID = "0cb000000000001"

	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "RefundLinePayment")
	org.Objects["Payment"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Payment"},
		Records:    map[storage.ID]storage.Record{paymentID: {ID: paymentID, Object: "Payment"}},
	}
	org.Objects["refund"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Refund"},
		Records: map[storage.ID]storage.Record{refundID: {
			ID: refundID, Object: "Refund",
			Fields: map[string]storage.Value{"Status": storage.StringValue("Canceled")},
		}},
	}
	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{
		Object: "RefundLinePayment",
		Fields: map[string]storage.Value{
			"PaymentId":        storage.IDValue(paymentID),
			"RefundId":         storage.IDValue(refundID),
			"Amount":           storage.IntegerValue(1),
			"Type":             storage.StringValue("Applied"),
			"HasBeenUnapplied": storage.StringValue("No"),
		},
	}})
	if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
		t.Fatalf("insert with canceled refund = %#v", results)
	}
	failure := results[0].Errors[0]
	if failure.StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		failure.Message != "The refund's status must be processed" || len(failure.Fields) != 0 {
		t.Fatalf("insert error = %#v", failure)
	}
}

func TestPaymentInsertRejectsSalesforceModeWithCaseVariantField(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Payment")

	payment := org.Objects["Payment"]
	payment.Definition = payment.Definition.Clone()
	payment.Definition.Metadata = nil
	payment.Definition.Fields["processingmode"] = payment.Definition.Fields["ProcessingMode"]
	delete(payment.Definition.Fields, "ProcessingMode")
	org.Objects["Payment"] = payment

	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{
		Object: "Payment",
		Fields: map[string]storage.Value{
			"processingmode": storage.StringValue("Salesforce"),
			"Amount":         storage.IntegerValue(7),
			"Status":         storage.StringValue("Draft"),
			"Type":           storage.StringValue("Sale"),
		},
	}})
	if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
		t.Fatalf("insert with Salesforce processing mode = %#v", results)
	}
	failure := results[0].Errors[0]
	if failure.StatusCode != "INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST" ||
		failure.Message != "Salesforce is an invalid value for Processing Mode." ||
		len(failure.Fields) != 1 || failure.Fields[0] != "ProcessingMode" {
		t.Fatalf("insert error = %#v", failure)
	}
}

func TestPaymentInsertAcceptsCaptureWithCaseVariantType(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Payment")
	storage.EnsureStandardObject(&org, "PaymentAuthorization")

	payment := org.Objects["Payment"]
	payment.Definition = payment.Definition.Clone()
	payment.Definition.Metadata = nil
	payment.Definition.Fields["type"] = payment.Definition.Fields["Type"]
	delete(payment.Definition.Fields, "Type")
	org.Objects["Payment"] = payment

	engine := NewEngine(&org)
	authorization := engine.Insert([]storage.Record{{
		Object: "PaymentAuthorization",
		Fields: map[string]storage.Value{
			"Amount":         storage.IntegerValue(7),
			"Status":         storage.StringValue("Draft"),
			"ProcessingMode": storage.StringValue("External"),
		},
	}})
	if len(authorization) != 1 || !authorization[0].Success {
		t.Fatalf("insert authorization = %#v", authorization)
	}

	results := engine.Insert([]storage.Record{{
		Object: "Payment",
		Fields: map[string]storage.Value{
			"Type":                   storage.StringValue("Capture"),
			"PaymentAuthorizationId": storage.IDValue(authorization[0].ID),
			"Amount":                 storage.IntegerValue(7),
			"Status":                 storage.StringValue("Draft"),
			"ProcessingMode":         storage.StringValue("External"),
		},
	}})
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("insert capture with authorization = %#v", results)
	}
}

func TestAlternativePaymentMethodInsertRejectsInvalidCaseVariantStatusAtAPI51(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "AlternativePaymentMethod")

	method := org.Objects["AlternativePaymentMethod"]
	method.Definition = method.Definition.Clone()
	method.Definition.Metadata = nil
	method.Definition.Fields["status"] = method.Definition.Fields["Status"]
	delete(method.Definition.Fields, "Status")
	org.Objects["AlternativePaymentMethod"] = method

	engine := NewEngine(&org)
	engine.ApexSourceVersion = "51.0"
	results := engine.Insert([]storage.Record{{
		Object: "AlternativePaymentMethod",
		Fields: map[string]storage.Value{
			"Status":         storage.StringValue("Apricot Lantern"),
			"ProcessingMode": storage.StringValue("Salesforce"),
		},
	}})
	if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
		t.Fatalf("insert with invalid status = %#v", results)
	}
	failure := results[0].Errors[0]
	if failure.StatusCode != "INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST" ||
		failure.Message != "Status: bad value for restricted picklist field: Apricot Lantern" ||
		len(failure.Fields) != 1 || failure.Fields[0] != "Status" {
		t.Fatalf("insert error = %#v", failure)
	}
}

func TestPaymentInsertValidationWithCaseVariantStorageKeys(t *testing.T) {
	const authorizationID storage.ID = "0Xc000000000001"
	const paymentID storage.ID = "0aQ000000000001"
	const refundID storage.ID = "0cb000000000001"
	payment := storage.Record{Object: "Payment", Fields: map[string]storage.Value{
		"Amount": storage.IntegerValue(7), "Status": storage.StringValue("Draft"),
		"ProcessingMode": storage.StringValue("External"), "Type": storage.StringValue("Sale"),
		"PaymentAuthorizationId": storage.IDValue(authorizationID),
	}}
	refund := storage.Record{Object: "Refund", Fields: map[string]storage.Value{
		"Amount": storage.IntegerValue(7), "Status": storage.StringValue("Pending"),
		"ProcessingMode": storage.StringValue("External"), "Type": storage.StringValue("Referenced"),
	}}
	line := storage.Record{Object: "RefundLinePayment", Fields: map[string]storage.Value{
		"PaymentId": storage.IDValue(paymentID), "RefundId": storage.IDValue(refundID),
		"Amount": storage.IntegerValue(1), "Type": storage.StringValue("Applied"),
		"HasBeenUnapplied": storage.StringValue("No"),
	}}

	for _, tc := range []struct {
		row           storage.Record
		lowerKey      string // Use the object map key when this is the object name.
		code, message string
		fields        []string
	}{
		{payment, "PaymentAuthorizationId", "INVALID_FIELD_FOR_INSERT_UPDATE", "Payment Authorization can exist only when Type is Capture", []string{"PaymentAuthorizationId"}},
		{refund, "ProcessingMode", "INVALID_STATUS", "Processing mode External does not support status value Pending.", []string{"Status"}},
		{refund, "Status", "INVALID_STATUS", "Processing mode External does not support status value Pending.", []string{"Status"}},
		{refund, "Refund", "INVALID_STATUS", "Processing mode External does not support status value Pending.", []string{"Status"}},
		{line, "RefundId", "FIELD_INTEGRITY_EXCEPTION", "The refund's status must be processed", nil},
	} {
		t.Run(tc.row.Object+"/"+tc.lowerKey, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureStandardObject(&org, tc.row.Object)
			obj := org.Objects[tc.row.Object]
			if tc.lowerKey == tc.row.Object {
				delete(org.Objects, tc.row.Object)
				org.Objects[strings.ToLower(tc.row.Object)] = obj
			} else {
				obj.Definition = obj.Definition.Clone()
				obj.Definition.Metadata = nil
				obj.Definition.Fields[strings.ToLower(tc.lowerKey)] = obj.Definition.Fields[tc.lowerKey]
				delete(obj.Definition.Fields, tc.lowerKey)
				org.Objects[tc.row.Object] = obj
			}
			seed := func(name string, id storage.ID, fields map[string]storage.Value) {
				org.Objects[name] = storage.ObjectState{
					Definition: storage.ObjectDefinition{APIName: name},
					Records:    map[storage.ID]storage.Record{id: {Object: name, ID: id, Fields: fields}},
				}
			}
			switch tc.row.Object {
			case "Payment":
				seed("PaymentAuthorization", authorizationID, nil)
			case "RefundLinePayment":
				seed("Payment", paymentID, nil)
				seed("Refund", refundID, map[string]storage.Value{"status": storage.StringValue("Canceled")})
			}
			engine := NewEngine(&org)
			for name, save := range map[string]func([]storage.Record) []Result{"insert": engine.Insert, "upsert": engine.Upsert} {
				t.Run(name, func(t *testing.T) {
					results := save([]storage.Record{tc.row})
					if len(results) != 1 || results[0].Success || len(results[0].Errors) != 1 {
						t.Fatalf("expected one failed row with one error, got %#v", results)
					}
					err := results[0].Errors[0]
					if err.StatusCode != tc.code || err.Message != tc.message || !slices.Equal(err.Fields, tc.fields) {
						t.Fatalf("unexpected diagnostic: %#v", err)
					}
				})
			}
		})
	}
}
