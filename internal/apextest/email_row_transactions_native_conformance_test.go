package apextest

import "testing"

func TestEmailRowTransactionsNativeConformance(t *testing.T) {
	runNamedObservationNativeConformance(t, "email_row_transactions", "EmailRowTransactionProbe",
		"50.0", "62.0", "66.0", "67.0", "68.0")
}
