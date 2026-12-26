package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMetadataLayoutRetrieveBuildsLocalLayoutShape(t *testing.T) {
	org := storage.NewOrgState()
	org.Objects["Case"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "Case",
		Fields: map[string]storage.Field{
			"Subject": {APIName: "Subject", Type: storage.FieldString},
			"Status":  {APIName: "Status", Type: storage.FieldPicklist},
		},
	}}
	if err := resource.LoadLayoutMetadata(&org, []string{"layouts/Case-Case Layout.layout-meta.xml"}, func(string) ([]byte, error) {
		return []byte(`<Layout xmlns="http://soap.sforce.com/2006/04/metadata"><layoutSections><label>Case details</label><style>OneColumn</style><layoutColumns><layoutItems><field>Subject</field><behavior>Required</behavior></layoutItems><layoutItems><field>Status</field><behavior>Edit</behavior></layoutItems></layoutColumns></layoutSections></Layout>`), nil
	}); err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)

	got, err := machine.metadataRetrieve([]Value{
		{Kind: ValueObject, Type: "Metadata.MetadataType", Text: "Layout"},
		List(String("Case-Case Layout")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != ValueList || len(got.Coll.GetList()) != 1 || got.Coll.GetList()[0].Type != "Metadata.Layout" {
		t.Fatalf("layout result = %#v", got)
	}
	sections := got.Coll.GetList()[0].Fields["layoutSections"]
	if sections.Kind != ValueList || len(sections.Coll.GetList()) != 1 {
		t.Fatalf("layout sections = %#v", sections)
	}
	columns := sections.Coll.GetList()[0].Fields["layoutColumns"]
	items := columns.Coll.GetList()[0].Fields["layoutItems"]
	if columns.Kind != ValueList || len(columns.Coll.GetList()) != 1 || items.Kind != ValueList || len(items.Coll.GetList()) != 2 {
		t.Fatalf("layout columns/items = %#v", sections)
	}
	if got.Coll.GetList()[0].Fields["fullName"].Text != "Case-Case Layout" || items.Coll.GetList()[0].Fields["field"].Text != "Subject" || items.Coll.GetList()[1].Fields["field"].Text != "Status" {
		t.Fatalf("declared layout order/full name lost: %#v", got)
	}
}
