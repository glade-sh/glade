package storage

// VisitStandardStubRequiredInsertFields visits captured insert requirements
// missing from stub-only standard definitions. Full catalog definitions already
// have a required-field policy, including any object-specific defaults.
func VisitStandardStubRequiredInsertFields(objectName string, visit func(string)) {
	if !standardSObjectStubHasFieldsExact(objectName) {
		return
	}
	if _, hasFullDefinition := standardObjectCatalogEntryForName(objectName); hasFullDefinition {
		return
	}
	describe, found, err := lookupStandardDescribeFieldsV2(objectName)
	if err != nil || !found {
		return
	}
	for _, field := range describe.Fields {
		// Picklist describe flags can omit insert defaults. Keep their
		// existing runtime rules unless an insert observation establishes one.
		switch field.Type {
		case "picklist", "multipicklist", "combobox":
			continue
		}
		if FieldFlagValue(field.Createable, false) && !FieldFlagValue(field.Nillable, true) &&
			!FieldFlagValue(field.DefaultedOnCreate, true) && field.DefaultValue == nil &&
			field.DefaultValueFormula == nil && !field.Calculated && !FieldFlagValue(field.DeprecatedAndHidden, false) {
			visit(field.Name)
		}
	}
}
