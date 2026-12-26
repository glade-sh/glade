package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
)

func TestDMLExceptionRetainsRowsWithMatchingPricebookText(t *testing.T) {
	const message = dml.WorkOrderLinePricebookError
	failure := dml.Result{
		Error:  message,
		Errors: []dml.Error{{Message: message, StatusCode: "FIELD_INTEGRITY_EXCEPTION", Fields: []string{"PricebookEntryId"}}},
	}
	for _, object := range []string{"Account", "WorkOrderLineItem"} {
		t.Run(object, func(t *testing.T) {
			details := dmlExceptionErrorDetailsForOperation("insert", []dml.Result{failure, failure}, []string{object, object})
			if len(details.Coll.GetList()) != 2 {
				t.Fatalf("got %d failed rows, want 2", len(details.Coll.GetList()))
			}
			if index := details.Coll.GetList()[1].Fields["index"].Int; index != 1 {
				t.Fatalf("second failure has row index %d, want 1", index)
			}
		})
	}
}
