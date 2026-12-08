package apextest

import "testing"

func TestEmailRowTransactionsNativeConformance(t *testing.T) {
	runNamedObservationNativeConformance(t, "email_row_transactions", "EmailRowTransactionProbe", conformanceAPIs50Through68()...)
}
