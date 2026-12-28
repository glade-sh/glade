package vm

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// restSOAPTypes are the REST names of the SOAP types soapTypeForStorageField
// gives.
var restSOAPTypes = map[string]string{
	"ID": "tns:ID", "STRING": "xsd:string", "BOOLEAN": "xsd:boolean", "INTEGER": "xsd:int", "DOUBLE": "xsd:double",
	"DATE": "xsd:date", "DATETIME": "xsd:dateTime", "TIME": "xsd:time", "BASE64BINARY": "xsd:base64Binary", "ADDRESS": "urn:address",
}

// RESTFieldFacets are the type and sizes a REST describe gives a field, by the
// rules of the Apex describe.
// NATIVE describe_rest_knowledge/org.tsv
func RESTFieldFacets(field storage.Field) (restType, soapType string, length, byteLength int) {
	// NATIVE cmdt_describe_flags/org.tsv: a metadata relationship to an entity
	// or field is a STRING of length 255.
	if fieldReferencesNamedMetadata(field) {
		return "string", "xsd:string", 255, 765
	}
	restType = restFieldType(field)
	soapType = restSOAPTypes[soapTypeForStorageField(field)]
	switch restType {
	case "location":
		soapType = "urn:location"
	case "anyType":
		soapType = "xsd:anyType"
	}
	// An Id is 18 characters whatever the metadata says.
	if field.Type == storage.FieldID || field.Type == storage.FieldReference {
		return restType, soapType, 18, 18
	}
	return restType, soapType, describeFieldLength(field), describeFieldByteLength(field)
}

// restFieldType is the REST name of a field's type. The stored type decides;
// the display type only tells the kinds of one stored type apart.
func restFieldType(field storage.Field) string {
	display := strings.ToLower(field.DisplayType)
	switch field.Type {
	case storage.FieldString:
		switch display {
		case "textarea", "email", "phone", "url", "encryptedstring", "combobox", "base64":
			return display
		case "richtextarea":
			return "textarea"
		}
		return "string"
	case storage.FieldDecimal:
		switch display {
		case "currency", "percent":
			return display
		case "integer":
			return "int"
		}
		return "double"
	case storage.FieldCalculated:
		switch display {
		case "boolean", "currency", "percent", "double", "date", "datetime", "time":
			return display
		case "integer":
			return "int"
		}
		return "string"
	case storage.FieldInteger:
		return "int"
	case storage.FieldBlob:
		return "base64"
	case storage.FieldAny:
		if display == "anytype" {
			return "anyType"
		}
	}
	return strings.ToLower(string(field.Type))
}

// SummaryResultField returns the field a roll-up summary describes as: the
// number a COUNT gives, or the field a SUM, MIN or MAX reads. Any other field
// is returned as it is.
func SummaryResultField(org *storage.OrgState, field storage.Field) storage.Field {
	if field.Type != storage.FieldSummary {
		return field
	}
	// NATIVE describe_rest_rollup/org.tsv. COUNT and SUM of a number are double.
	out := field
	out.Type, out.DisplayType, out.Length = storage.FieldDecimal, "DOUBLE", 0
	object, name, _ := strings.Cut(field.SummarizedField, ".")
	if org == nil || strings.EqualFold(field.SummaryOperation, "count") {
		return out
	}
	objectName, ok := storage.ResolveObjectName(*org, object)
	if !ok {
		return out
	}
	definition := org.Objects[objectName].Definition
	if resolved, ok := storage.ResolveFieldName(definition, org.Namespace, name); ok {
		source := definition.Fields[resolved]
		out.Type, out.DisplayType, out.Precision, out.Scale = source.Type, source.DisplayType, source.Precision, source.Scale
	}
	return out
}
