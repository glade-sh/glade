package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

func normalizeNameFields(objectName string, definition storage.ObjectDefinition, record *storage.Record) {
	if record == nil {
		return
	}
	if strings.EqualFold(objectName, "Contact") || strings.EqualFold(objectName, "Lead") {
		normalizeCompoundName(definition, record, "")
		return
	}
	normalizePersonAccountFields(objectName, definition, record)
}

func normalizeUserNameFields(objectName string, definition storage.ObjectDefinition, record *storage.Record) {
	if !strings.EqualFold(objectName, "User") {
		return
	}
	normalizeCompoundName(definition, record, "")
}

func normalizeCompoundName(definition storage.ObjectDefinition, record *storage.Record, middleName string) {
	if record.Fields == nil {
		record.Fields = make(map[string]storage.Value)
	}
	if _, ok := definition.Fields["Name"]; !ok {
		return
	}
	if _, ok := record.Fields["Name"]; ok && !hasNameComponentField(record.Fields) {
		return
	}
	givenNames := stringField(record.Fields, "FirstName")
	if middleName != "" {
		givenNames = strings.TrimSpace(givenNames + " " + middleName)
	}
	lastName := stringField(record.Fields, "LastName")
	switch {
	case givenNames != "" && lastName != "":
		record.Fields["Name"] = storage.StringValue(givenNames + " " + lastName)
	case lastName != "":
		record.Fields["Name"] = storage.StringValue(lastName)
	}
}

func hasNameComponentField(fields map[string]storage.Value) bool {
	_, hasFirst := fields["FirstName"]
	_, hasLast := fields["LastName"]
	return hasFirst || hasLast
}

func stringField(fields map[string]storage.Value, name string) string {
	value, ok := fields[name]
	if !ok || value.Kind != storage.ValueString {
		return ""
	}
	return strings.TrimSpace(value.String)
}
