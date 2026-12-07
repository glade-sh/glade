package storage

import (
	"reflect"
	"testing"
)

// The setting-only shape was not captured. Its describes retain the base list.
func TestKnowledgePicklistSettingOnlyKeepsCatalog(t *testing.T) {
	for _, object := range []string{"ListView", "ListViewChart", "Macro", "ObjectPermissions", "RecordType", "UserListView", "WebLink"} {
		d := ObjectDefinition{APIName: object}
		EnsureStandardObjectFieldsForFeatures(&d, []string{"KnowledgeEnabled"})
		for _, field := range d.Fields {
			if !StandardFeaturePicklistField(object, field.APIName) {
				continue
			}
			got := StandardFeaturePicklistDescribeValues(d, field, field.PicklistValues)
			if !reflect.DeepEqual(got, field.PicklistValues) {
				t.Errorf("%s.%s setting-only projection differs from base", object, field.APIName)
			}
		}
	}
}
