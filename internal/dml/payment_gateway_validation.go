package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// validatePaymentGatewayInsert checks invalid references before required fields.
// R5G2-8 reports each missing lookup separately, in provider order.
func (e *Engine) validatePaymentGatewayInsert(record storage.Record) error {
	const code = "REQUIRED_FIELD_MISSING"
	const providerField = "PaymentGatewayProviderId"
	const merchantField = "MerchantCredentialId"
	const providerMessage = "Required fields are missing: [PaymentGatewayProviderId]"
	const merchantMessage = "Required fields are missing: [MerchantCredentialId]"

	providerValue, _ := record.GetField(providerField)
	merchantValue, _ := record.GetField(merchantField)
	provider := idFromStorageValue(providerValue)
	merchant := idFromStorageValue(merchantValue)

	// R5G2-9 checks the provider before the credential, independently of
	// field order. A missing credential target also precedes an absent provider.
	if storage.ValidateID(provider) == nil {
		const target = "PaymentGatewayProvider"
		targetName, _ := storage.ResolveObjectName(*e.Org, target)
		_, parent, found := storage.LookupRecordByID(e.Org.Objects[targetName].Records, provider)
		if !found {
			if strings.HasPrefix(string(provider), storage.StandardKeyPrefix(target)) {
				return inaccessiblePaymentGatewayReference(provider)
			}
			return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{providerField},
				"Payment Gateway Provider ID: id value of incorrect type: %s", storage.ID18(string(provider)))
		}
		if parent.System.IsDeleted {
			return dmlErrorf("ENTITY_IS_DELETED", nil, "entity is deleted")
		}
	}
	if provider == "" {
		const target = "NamedCredential"
		if storage.ValidateID(merchant) == nil {
			if !strings.HasPrefix(string(merchant), storage.StandardKeyPrefix(target)) {
				return dmlErrorf("FIELD_INTEGRITY_EXCEPTION", []string{merchantField},
					"Named Credential ID: id value of incorrect type: %s", storage.ID18(string(merchant)))
			}
			targetName, _ := storage.ResolveObjectName(*e.Org, target)
			if _, _, found := storage.LookupRecordByID(e.Org.Objects[targetName].Records, merchant); !found {
				return inaccessiblePaymentGatewayReference(merchant)
			}
		}
	}

	var missing []string
	for _, name := range []string{"PaymentGatewayName", "Status"} {
		if value, present := record.GetField(name); !present || value.Kind == storage.ValueNull {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return dmlErrorf(code, missing, "Required fields are missing: [%s]", strings.Join(missing, ", "))
	}

	if provider == "" {
		failure := dmlError{code: code, fields: []string{providerField}, message: providerMessage}
		if merchant == "" {
			failure.additionalErrors = []Error{{StatusCode: code, Fields: []string{merchantField}, Message: merchantMessage}}
		}
		return failure
	}
	if merchant == "" {
		return dmlErrorf(code, []string{merchantField}, "%s", merchantMessage)
	}
	return nil
}

func inaccessiblePaymentGatewayReference(id storage.ID) error {
	return dmlErrorf("INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY", nil,
		"insufficient access rights on cross-reference id: %s", id[:15])
}
