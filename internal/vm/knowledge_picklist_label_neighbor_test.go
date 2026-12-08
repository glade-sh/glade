package vm

import (
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

// Preserve the pre-overlay fallback in unspecified and configured shapes.
func TestKnowledgePicklistLabelFallbackNeighbors(t *testing.T) {
	for _, configured := range []bool{false, true} {
		t.Run(map[bool]string{false: "unspecified", true: "configured"}[configured], func(t *testing.T) {
			d := storage.ObjectDefinition{APIName: "RecordType"}
			storage.EnsureStandardObjectFieldsForFeatures(&d, []string{project.UnspecifiedStandardFieldShape})
			if configured {
				f := d.Fields["SobjectType"]
				f.PicklistValuesConfigured = true
				f.PicklistValues = []storage.PicklistValue{{Value: "Knowledge__kav", Active: true}}
				d.Fields["SobjectType"] = f
			}
			org := testDataOrg()
			org.Objects["RecordType"] = storage.ObjectState{Definition: d}
			m := New(nil)
			m.SetOrg(&org)
			program, err := CompileAnonymousWithOptions(`Integer seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.RecordType.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) if(e.getValue()=='Knowledge__kav'){System.assertEquals('Knowledge__kav',e.getLabel());seen++;} System.assertEquals(1,seen);`, CompileOptions{APIVersion: "68.0"})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = m.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
