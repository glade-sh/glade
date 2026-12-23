package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// R5G2-21 captures both validations on an activated order and their order.
func validateOrderAndSellerClear(definition storage.ObjectDefinition, input, previous, final storage.Record) error {
	switch input.Object {
	case "Order":
		if input.HasExplicitNull("AccountId") && fieldServiceReference(final, "ContractId") == "" {
			failure := dmlError{code: "REQUIRED_FIELD_MISSING", message: orderAccountRequired}
			category := OrderStatusCategory(definition, previous)
			account, _ := previous.GetField("AccountId")
			if idFromStorageValue(account) != "" && strings.EqualFold(category, "Activated") {
				failure.additionalErrors = []Error{{
					StatusCode: "FIELD_INTEGRITY_EXCEPTION",
					Fields:     []string{"AccountId"},
					Message:    "You can't edit Account Name on activated orders.: Account ID",
				}}
			}
			return failure
		}
	case "Seller":
		if input.HasExplicitNull("PartyId") {
			account, _ := final.GetField("AccountId")
			if idFromStorageValue(account) == "" {
				return dmlErrorf("INVALID_INPUT", nil, sellerPartyRequired)
			}
		}
	}
	return nil
}
