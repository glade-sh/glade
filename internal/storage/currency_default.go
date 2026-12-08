package storage

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// CurrencyType supplies the active choices for generated currency picklists.
// Its corporate choice is a describe default. DML resolves a user's currency
// independently through CurrencyDefaultForField.
func currencyTypeChoices(org *OrgState) []PicklistValue {
	records := org.Objects["CurrencyType"].Records
	if len(records) == 0 {
		return nil
	}
	isoCodes, _ := standardDescribeFieldForName("CurrencyType", "IsoCode")
	byCode := make(map[string]PicklistValue)
	for _, row := range records {
		iso, _ := row.GetField("IsoCode")
		active, _ := row.GetField("IsActive")
		code := iso.String
		if !active.Boolean || code == "" {
			continue
		}
		label := code
		for _, entry := range isoCodes.PicklistValues {
			if entry.Value == code && entry.Label != "" {
				label = strings.TrimPrefix(entry.Label, code+" - ")
				break
			}
		}
		corporate, _ := row.GetField("IsCorporate")
		byCode[code] = PicklistValue{
			Value: code, Label: label, Active: true, Default: corporate.Boolean || byCode[code].Default, CatalogSynthesized: true,
		}
	}
	choices := slices.Collect(maps.Values(byCode))
	slices.SortFunc(choices, func(a, b PicklistValue) int { return cmp.Compare(a.Value, b.Value) })
	return choices
}

// RefreshGeneratedCurrencyChoices publishes choices after an import or schema
// refresh has finished restoring CurrencyType rows, in any object order.
func RefreshGeneratedCurrencyChoices(org *OrgState) {
	if !org.HasFeatureReadOnly("MultiCurrency") {
		return
	}
	choices := currencyTypeChoices(org)
	for name, obj := range org.Objects {
		if canonicalizeCurrencyField(&obj.Definition) {
			org.Objects[name] = obj
			org.ClearRuntimeSchemaStamp()
		}
		if !hasGeneratedCurrencyFacets(name) {
			continue
		}
		const key = "CurrencyIsoCode"
		field, ok := obj.Definition.Fields[key]
		if !ok {
			continue
		}
		if field.Type != FieldPicklist || !FieldFlagValue(field.DefaultedOnCreate, false) || hasStoredCurrencyChoices(field) || slices.Equal(field.PicklistValues, choices) {
			continue
		}
		obj.Definition.Fields = maps.Clone(obj.Definition.Fields)
		field.PicklistValues = slices.Clone(choices)
		obj.Definition.Fields[key] = field
		org.Objects[name] = obj
		org.ClearRuntimeSchemaStamp()
	}
}

// CurrencyFieldForDescribe resolves a generated picklist against the current
// org, including definitions saved before currency facets were persisted.
func (org *OrgState) CurrencyFieldForDescribe(objectName string, field Field) Field {
	if !strings.EqualFold(field.APIName, "CurrencyIsoCode") || !hasGeneratedCurrencyFacets(objectName) ||
		field.Type != FieldPicklist || !FieldFlagValue(field.DefaultedOnCreate, false) || !org.HasFeatureReadOnly("MultiCurrency") {
		return field
	}
	return currencyFieldWithDescribeFacets(field, objectName, currencyTypeChoices(org))
}

func currencyFieldWithDescribeFacets(field Field, objectName string, choices []PicklistValue) Field {
	editable := objectName != "FinanceTransaction"
	if field.Nillable == nil {
		field.Nillable = BoolFlag(editable)
	}
	if field.Createable == nil {
		field.Createable = BoolFlag(true)
	}
	if field.Updateable == nil {
		field.Updateable = BoolFlag(editable)
	}
	if !hasStoredCurrencyChoices(field) {
		field.PicklistValues = choices
	}
	return field
}

// CurrencyDefaultForField resolves the platform currency default only for an
// enabled multi-currency org. It does not default arbitrary currency amounts.
func CurrencyDefaultForField(org *OrgState, userID ID, field Field) (Value, bool) {
	if org == nil || !strings.EqualFold(field.APIName, "CurrencyIsoCode") {
		return Value{}, false
	}
	if !org.HasFeature("MultiCurrency") {
		return Value{}, false
	}
	if _, user, ok := LookupRecordByID(org.Objects["User"].Records, userID); ok {
		if value, ok := user.GetField("DefaultCurrencyIsoCode"); ok && value.Kind == ValueString && strings.TrimSpace(value.String) != "" {
			return value, true
		}
	}
	for _, record := range org.Objects["CurrencyType"].Records {
		corporate, _ := record.GetField("IsCorporate")
		code, _ := record.GetField("IsoCode")
		if corporate.Kind == ValueBoolean && corporate.Boolean && code.Kind == ValueString && strings.TrimSpace(code.String) != "" {
			return code, true
		}
	}
	return Value{}, false
}
