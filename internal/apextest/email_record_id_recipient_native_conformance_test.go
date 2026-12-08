package apextest

import "testing"

func TestEmailRecordIDRecipientNativeConformance(t *testing.T) {
	runEmailNativeRows(t, "email-record-id-recipient-version-gate", 40)
}
