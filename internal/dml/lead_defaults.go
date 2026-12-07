package dml

import (
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// LeadInsertFieldDefault applies the saved-record defaults shared by the engine
// and the Apex pipeline after schema defaults have been resolved.
func LeadInsertFieldDefault(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, field storage.Field, value storage.Value) storage.Value {
	switch field.APIName {
	case "Status":
		if org != nil && org.HasFeature(project.StandardFieldEditionDeveloper) &&
			value.Kind == storage.ValueString && value.String == "Open" && field.DefaultValue == "Open" && !field.PicklistValuesConfigured {
			// The catalog default is Enterprise's Open. An org-specific
			// record type can still supply its own default, including Open.
			field.DefaultValue = ""
			field.PicklistValues = nil
			if _, configured := storage.DefaultValueForRecordField(definition, record, field); !configured {
				return storage.StringValue("Open - Not Contacted")
			}
		}
	}
	return value
}
