package storage

import "strings"

type standardApexSchema map[string]map[string]map[string]ApexSchemaFieldObservation

// ApexSchemaFieldObservation is a projection of a saved Apex test. Each
// optional value covers only the observed surface and source version.
type ApexSchemaFieldObservation struct {
	Present           *bool
	Createable        *bool
	NamePointing      *bool
	ReferenceTo       []string
	RelationshipOrder *struct{ Value *int64 }
	Access            *bool
	InlineQuery       *bool
	DynamicQuery      *bool
	Field             *Field
}

// StandardApexSchemaFields returns the read-only native observations for an
// object's saved-test route at the requested source API.
func StandardApexSchemaFields(object, api string) map[string]ApexSchemaFieldObservation {
	if api == "" {
		return nil
	}
	return loadStandardFeatureDescribes().ApexSchema[strings.ToLower(object)][api]
}

// MessagingLookupSchemaFields returns the membership and successful dynamic
// queries captured in a Developer org with LiveAgent and LiveMessage enabled.
func MessagingLookupSchemaFields(object, api string) map[string]ApexSchemaFieldObservation {
	return loadStandardFeatureDescribes().MessagingLookupSchema[strings.ToLower(object)][api]
}

// StandardApexSchemaDescribeField supplies the catalog definition for a field
// whose presence was captured but whose runtime definition lacks that field.
func StandardApexSchemaDescribeField(object, name string, observed ApexSchemaFieldObservation) (Field, bool) {
	if observed.Field != nil {
		return *observed.Field, true
	}
	if observed.Present == nil || !*observed.Present {
		return Field{}, false
	}
	field, found := standardDescribeFieldForName(object, name)
	if !found {
		return Field{}, false
	}
	return describeField(field), true
}
