package dml

import (
	"errors"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

const serviceTerritoryMemberObject materializedDMLObject = "ServiceTerritoryMember"
const serviceTerritoryObject materializedDMLObject = "ServiceTerritory"

func (e *Engine) validateSavedMemberTerritoryInsert(definition storage.ObjectDefinition, record storage.Record) error {
	if materializedDMLObject(record.Object) == serviceTerritoryMemberObject && missingInsertField(record, "ServiceResourceId") {
		id := fieldServiceReference(record, "ServiceTerritoryId")
		if _, parent, found := storage.LookupRecordByID(e.Org.Objects[string(serviceTerritoryObject)].Records, id); found && !parent.System.IsDeleted {
			active, _ := parent.GetField("IsActive")
			if !active.Boolean {
				// Field input errors precede the inactive territory.
				// NATIVE saved_territory_member_field_order/org.tsv:2-10 istest 62,67,68.
				// NATIVE saved_territory_member_field_errors/org.tsv:2-19 istest 62,67,68.
				if err := e.savedMemberFieldInputError(definition, record); err != nil {
					return err
				}
				return dmlErrorf("INVALID_FIELD", []string{"ServiceTerritoryId"}, "This Service Territory is inactive. You can only add members to active service territories.")
			}
		}
	}
	return nil
}

// savedMemberFieldInputError reports the first of a coordinate out of range, a
// lookup id of the wrong object type and a value outside a restricted
// picklist. Each check reads only the object definition. A TerritoryType value
// outside its codes precedes a Latitude error and an OperatingHoursId type
// error; every other pairing keeps the order above. The lookup check reports
// the first bad lookup by field name, so OperatingHoursId wins over
// TravelModeId and the type error then precedes both.
// NATIVE saved_territory_member_field_errors/org.tsv:11-13 istest 62,67,68.
// NATIVE saved_territory_member_type_precedence/org.tsv:2-7 istest 62,67,68.
func (e *Engine) savedMemberFieldInputError(definition storage.ObjectDefinition, record storage.Record) error {
	typeErr := documentedRestrictedPicklistError(definition, record, "TerritoryType")
	coordinate := standardAddressCoordinateError(definition, record)
	var lookup error
	var typed *flowCreateReferenceTypeError
	if errors.As(e.flowCreateReferenceTypeCheck(definition, record), &typed) && typed.code == "FIELD_INTEGRITY_EXCEPTION" {
		lookup = dmlErrorf(typed.code, []string{typed.field}, "%s: id value of incorrect type: %s", typed.label, typed.value)
	}
	if typeErr != nil && (strings.EqualFold(dmlErrorField(coordinate), "Latitude") || strings.EqualFold(dmlErrorField(lookup), "OperatingHoursId")) {
		return typeErr
	}
	if coordinate != nil {
		return coordinate
	}
	if lookup != nil {
		return lookup
	}
	return documentedRestrictedPicklistError(definition, record, "")
}

// dmlErrorField names the single field of a DML error, or "" for none.
func dmlErrorField(err error) string {
	var failure dmlError
	if errors.As(err, &failure) && len(failure.fields) == 1 {
		return failure.fields[0]
	}
	return ""
}

// standardAddressCoordinateError applies the latitude (90) and longitude (180)
// bounds to the components of a standard Address field named <prefix>Address.
func standardAddressCoordinateError(definition storage.ObjectDefinition, record storage.Record) error {
	compounds := make([]string, 0)
	for name, field := range definition.Fields {
		if field.Type == storage.FieldAddress && strings.HasSuffix(name, "Address") {
			compounds = append(compounds, name)
		}
	}
	sort.Strings(compounds)
	for _, compound := range compounds {
		prefix := strings.TrimSuffix(compound, "Address")
		for _, bound := range []struct {
			suffix string
			limit  int64
		}{{"Latitude", 90}, {"Longitude", 180}} {
			name := prefix + bound.suffix
			if _, known := definition.Fields[name]; !known {
				continue
			}
			value, _ := record.GetField(name)
			if text, outside := customAddressOutsideRange(value, bound.limit); outside {
				return dmlErrorf("NUMBER_OUTSIDE_VALID_RANGE", []string{name}, "%s: value outside of valid range on numeric field: %s", customAddressComponentLabel(definition, name), text)
			}
		}
	}
	return nil
}

// documentedRestrictedPicklistValues fills value sets the describe catalog
// omits. Field Service Developer Guide, ServiceTerritoryMember.TerritoryType:
// P (Primary), R (Relocation), S (Secondary).
var documentedRestrictedPicklistValues = map[string]map[string][]string{
	"serviceterritorymember": {"territorytype": {"P", "R", "S"}},
}

// documentedRestrictedPicklistError rejects a value outside a restricted
// picklist. It uses the catalog values, or the documented set when the catalog
// has none, and skips a field with neither. A non-empty only limits the check
// to that field.
func documentedRestrictedPicklistError(definition storage.ObjectDefinition, record storage.Record, only string) error {
	names := make([]string, 0, len(record.Fields))
	for name := range record.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		field, known := definition.Fields[name]
		value := record.Fields[name]
		if only != "" && !strings.EqualFold(name, only) {
			continue
		}
		if !known || !field.RestrictedPicklist || field.Type != storage.FieldPicklist || value.Kind != storage.ValueString || strings.TrimSpace(value.String) == "" {
			continue
		}
		allowed := make([]string, 0, len(field.PicklistValues))
		for _, option := range field.PicklistValues {
			if option.Active && option.Value != "" {
				allowed = append(allowed, option.Value)
			}
		}
		if len(field.PicklistValues) == 0 {
			allowed = documentedRestrictedPicklistValues[strings.ToLower(definition.APIName)][strings.ToLower(name)]
		}
		if len(allowed) == 0 {
			continue
		}
		matched := false
		for _, option := range allowed {
			matched = matched || strings.EqualFold(option, value.String)
		}
		if !matched {
			return labeledRestrictedPicklistValueError(name, field, value.String)
		}
	}
	return nil
}
