package storage

import "strings"

// NamedApexReferenceObjectNames returns catalog reference targets whose source
// types are available in named Apex bodies but rejected by anonymous Apex.
// They remain outside KnownStandardObjectNames. Native observations live in
// apextest/testdata/conformance/reference_only_names at API 62 and 67.
func NamedApexReferenceObjectNames() []string {
	return []string{"FieldServiceMobileExtension"}
}

// ResolveNamedApexReferenceObjectName resolves an unqualified name without
// changing global standard-object registration or source-context visibility.
func ResolveNamedApexReferenceObjectName(name string) (string, bool) {
	if strings.EqualFold(strings.TrimSpace(name), "FieldServiceMobileExtension") {
		return "FieldServiceMobileExtension", true
	}
	return "", false
}

// NamedApexReferenceObjectDescribe returns the captured describe identity of a
// named-source reference object: the label, plural label and key prefix.
// Native describes also report no create, update, delete or read access. The
// field map holds NamedApexReferenceObjectFields only where the VM's sharing
// rule shows the object (reference_only_sharing).
func NamedApexReferenceObjectDescribe(name string) (label, pluralLabel, keyPrefix string, ok bool) {
	canonical, ok := ResolveNamedApexReferenceObjectName(name)
	if !ok {
		return "", "", "", false
	}
	switch canonical {
	case "FieldServiceMobileExtension":
		return "Field Service Mobile Extension", "Field Service Mobile Extensions", "1ME", true
	}
	return "", "", "", false
}

// NamedApexReferenceObjectFields returns the captured fields of a named-source
// reference object in native field map order
// (reference_only_sharing/fields-org.tsv, API 50.0-68.0). No field is readable
// or writable.
func NamedApexReferenceObjectFields(name string) []Field {
	if _, ok := ResolveNamedApexReferenceObjectName(name); !ok {
		return nil
	}
	fields := []Field{
		{APIName: "Id", Label: "Field Service Mobile Extension ID", Type: FieldID, Length: 18, IDLookup: true, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "IsDeleted", Label: "Deleted", Type: FieldBoolean, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(false), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "DeveloperName", Label: "Name", Type: FieldString, Length: 80, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(false)},
		{APIName: "Language", Label: "Master Language", Type: FieldPicklist, Length: 40, RestrictedPicklist: true, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(false), PicklistValues: namedApexReferenceLanguages()},
		{APIName: "MasterLabel", Label: "Label", Type: FieldString, Length: 80, IDLookup: true, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(false)},
		{APIName: "CreatedDate", Label: "Created Date", Type: FieldDateTime, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(false), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "CreatedById", Label: "Created By ID", Type: FieldReference, Length: 18, ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy", Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "LastModifiedDate", Label: "Last Modified Date", Type: FieldDateTime, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(false), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "LastModifiedById", Label: "Last Modified By ID", Type: FieldReference, Length: 18, ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy", Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "SystemModstamp", Label: "System Modstamp", Type: FieldDateTime, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(false), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(true), Nillable: BoolFlag(false)},
		{APIName: "FileName", Label: "File Name", Type: FieldString, Length: 255, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(false)},
		{APIName: "Description", Label: "Description", Type: FieldString, DisplayType: "TEXTAREA", Length: 255, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(true)},
		{APIName: "Version", Label: "Version", Type: FieldInteger, Digits: 9, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(true)},
		{APIName: "Size", Label: "Size", Type: FieldInteger, Digits: 9, Filterable: BoolFlag(true), Sortable: BoolFlag(true), Groupable: BoolFlag(true), Aggregatable: BoolFlag(true), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(true)},
		{APIName: "File", Label: "File", Type: FieldBlob, DisplayType: "BASE64", Filterable: BoolFlag(false), Sortable: BoolFlag(false), Groupable: BoolFlag(false), Aggregatable: BoolFlag(false), DefaultedOnCreate: BoolFlag(false), Nillable: BoolFlag(false)},
	}
	for i := range fields {
		fields[i].Accessible, fields[i].Createable, fields[i].Updateable = BoolFlag(false), BoolFlag(false), BoolFlag(false)
		fields[i].Permissionable = BoolFlag(false)
	}
	return fields
}

// NamedApexReferenceObjectDefinition returns the captured describe definition
// of a named-source reference object.
func NamedApexReferenceObjectDefinition(name string) (ObjectDefinition, bool) {
	canonical, ok := ResolveNamedApexReferenceObjectName(name)
	if !ok {
		return ObjectDefinition{}, false
	}
	label, plural, prefix, _ := NamedApexReferenceObjectDescribe(canonical)
	definition := ObjectDefinition{APIName: canonical, Label: label, PluralLabel: plural, KeyPrefix: prefix, Fields: make(map[string]Field)}
	for _, field := range NamedApexReferenceObjectFields(canonical) {
		definition.Fields[field.APIName] = field
	}
	return definition, true
}

func namedApexReferenceLanguages() []PicklistValue {
	return []PicklistValue{
		{Value: "en_US", Label: "English", Active: true},
		{Value: "de", Label: "German", Active: true},
		{Value: "es", Label: "Spanish", Active: true},
		{Value: "fr", Label: "French", Active: true},
		{Value: "it", Label: "Italian", Active: true},
		{Value: "ja", Label: "Japanese", Active: true},
		{Value: "sv", Label: "Swedish", Active: true},
		{Value: "ko", Label: "Korean", Active: true},
		{Value: "zh_TW", Label: "Chinese (Traditional)", Active: true},
		{Value: "zh_CN", Label: "Chinese (Simplified)", Active: true},
		{Value: "pt_BR", Label: "Portuguese (Brazil)", Active: true},
		{Value: "nl_NL", Label: "Dutch", Active: true},
		{Value: "da", Label: "Danish", Active: true},
		{Value: "th", Label: "Thai", Active: true},
		{Value: "fi", Label: "Finnish", Active: true},
		{Value: "ru", Label: "Russian", Active: true},
		{Value: "es_MX", Label: "Spanish (Mexico)", Active: true},
		{Value: "no", Label: "Norwegian", Active: true},
	}
}
