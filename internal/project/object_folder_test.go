package project

import (
	"path/filepath"
	"testing"
)

// NATIVE object_folder internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func TestObjectFolder(t *testing.T) {
	for path, want := range map[string]string{
		"app/objects/A__c/fields/T__c.field-meta.xml":               "app/objects/A__c",
		"app/objects/A__c/fields/group/T__c.field-meta.xml":         "app/objects/A__c",
		"app/objects/A__c/fields/fields/T__c.field-meta.xml":        "app/objects/A__c",
		"app/objects/A__c/T__c.field-meta.xml":                      "app/objects/A__c",
		"app/objects/A__c/Fields/T__c.field-meta.xml":               "app/objects/A__c",
		"app/objects/A__c/A__c.object-meta.xml":                     "app/objects/A__c",
		"app/objects/sales/A__c/fields/T__c.field-meta.xml":         "app/objects/sales/A__c",
		"app/objects/fields/A__c/recordTypes/R.recordType-meta.xml": "app/objects/fields/A__c",
		"app/objects/A__c.object":                                   "",
		"app/other/fields/T__c.field-meta.xml":                      "",
	} {
		if got := ObjectFolder(filepath.FromSlash(path)); got != filepath.FromSlash(want) {
			t.Errorf("ObjectFolder(%q) = %q, want %q", path, got, want)
		}
	}
}
