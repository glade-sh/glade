package storage

// featureInsertDefault records a standard picklist that Salesforce fills on
// insert when the org carries a feature set. Only isolated native captures
// belong here (docs/native-evidence/standard_recordtype_picklist_default).
type featureInsertDefault struct {
	object, field string
	features      []string
	value         string
	otherValues   []string
}

var featureInsertDefaults = []featureInsertDefault{
	// UnitOfMeasure.Type is required and has no values in a plain Developer
	// org. HealthCloudAddOn alone (Enterprise) gives it the single value
	// Custom, defaulted on create; PublicSectorAccess alone gives it Period
	// (default) and Not Applicable. Both at API 62.0 and 67.0.
	{"UnitOfMeasure", "Type", []string{"HealthCloud"}, "Custom", nil},
	{"UnitOfMeasure", "Type", []string{"PublicSectorAccess"}, "Period", []string{"Not Applicable"}},
}

// FeatureInsertDefault returns the captured insert default for a standard
// field under the org's features. A field whose feature sets both match, or
// that no capture covers, has none (the combination is not captured).
func FeatureInsertDefault(org *OrgState, object, field string) (Value, bool) {
	rule := featureDefaultForField(org, object, field)
	if rule == nil {
		return Value{}, false
	}
	return StringValue(rule.value), true
}

// FeatureDefaultedPicklist projects the same org-specific picklist that supplies
// the insert default. Explicit field metadata keeps its configured values.
func FeatureDefaultedPicklist(org *OrgState, object string, field Field) Field {
	rule := featureDefaultForField(org, object, field.APIName)
	if rule == nil || field.DefaultValue != "" || field.DefaultValueFromMetadata || field.PicklistValuesConfigured {
		return field
	}
	// DefaultValueForField reads the default picklist entry directly.
	field.DefaultedOnCreate = BoolFlag(true)
	field.PicklistValues = []PicklistValue{{Value: rule.value, Active: true, Default: true}}
	for _, value := range rule.otherValues {
		field.PicklistValues = append(field.PicklistValues, PicklistValue{Value: value, Active: true})
	}
	return field
}

func featureDefaultForField(org *OrgState, object, field string) *featureInsertDefault {
	// Insert defaults run for every field of every inserted record; most
	// objects have no entry, so reject them before any feature lookup.
	if org == nil || len(object) != len("UnitOfMeasure") || !stringsEqualFold(object, "UnitOfMeasure") {
		return nil
	}
	var found *featureInsertDefault
	for i := range featureInsertDefaults {
		entry := &featureInsertDefaults[i]
		if !stringsEqualFold(entry.object, object) || !stringsEqualFold(entry.field, field) {
			continue
		}
		enabled := true
		for _, feature := range entry.features {
			if !org.HasFeature(feature) {
				enabled = false
				break
			}
		}
		if !enabled {
			continue
		}
		if found != nil {
			return nil
		}
		found = entry
	}
	return found
}
