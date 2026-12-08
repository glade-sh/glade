package storage

import (
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

type standardApexSchema map[string]map[string]map[string]ApexSchemaFieldObservation

// ApexSchemaFieldObservation is a projection of a saved Apex test. Each
// optional value covers only the observed surface and source version.
type ApexSchemaFieldObservation struct {
	Stored              bool // A lookup value was successfully inserted and queried.
	Input               *ApexInputFieldFacets
	Accessible          *bool
	Present             *bool
	Createable          *bool
	NamePointing        *bool
	SearchPrefilterable *bool
	ReferenceTo         []string
	RelationshipOrder   *struct{ Value *int64 }
	Access              *bool
	InlineQuery         *bool
	DynamicQuery        *bool
	DefaultQueryError   string
	DefaultCountError   *struct{ Type, Message string }
	ObjectPermissions   map[string]bool
	Field               *Field
}

// ApexInputFieldFacets records the properties named Apex uses to identify
// required inputs when building a new record from a field map.
type ApexInputFieldFacets struct {
	DisplayType                             string
	Createable, Nillable, DefaultedOnCreate bool
	Updateable, CheckboxDefault             *bool
}

func (f *ApexInputFieldFacets) Apply(field *Field) {
	if f == nil {
		return
	}
	field.DisplayType = f.DisplayType
	field.Createable = &f.Createable
	if f.Updateable != nil {
		field.Updateable = f.Updateable
	}
	field.Nillable = &f.Nillable
	if !field.DefaultValueFromMetadata {
		field.DefaultedOnCreate = &f.DefaultedOnCreate
		if f.CheckboxDefault != nil {
			field.Type = FieldBoolean
			field.DefaultValue = strconv.FormatBool(*f.CheckboxDefault)
		}
	}
}

// SavedApexSchemaFields returns only the observations for the saved-test
// caller's org shape and Apex class version.
func (org *OrgState) SavedApexSchemaFields(object, api string) map[string]ApexSchemaFieldObservation {
	if org.HasFeature(project.PlainDeveloperObjectShape) {
		return StandardApexSchemaFields(object, api)
	}
	if org.MessagingLookupShape() {
		return MessagingLookupSchemaFields(object, api)
	}
	return nil
}

// MessagingLookupShape identifies the Developer org configuration used by the lookup probes.
func (org *OrgState) MessagingLookupShape() bool {
	return org != nil && org.Namespace == "" && org.HasFeature("LiveMessageEnabled") && org.HasFeature("LiveAgentEnabled") &&
		org.HasFeature(project.StandardFieldEditionDeveloper)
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

// SavedFeedParentTargets is the read-only ordered reference list from saved
// Apex in a plain Developer org, including targets outside global describe.
func SavedFeedParentTargets(api string) []string {
	return loadStandardFeatureDescribes().FeedParentTargets[api]
}

func SavedObjectCreateDenied(object, api string) bool {
	return loadStandardFeatureDescribes().SavedObjectCreateDenied[strings.ToLower(object)][api]
}

// StoredLookupField returns the supplemental type for a lookup the probe persisted.
func (observation ApexSchemaFieldObservation) StoredLookupField() *Field {
	if observation.Stored {
		return observation.Field
	}
	return nil
}
