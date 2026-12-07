package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

func TestCustomMetadataLabelFieldProvider(t *testing.T) {
	object := schema.Object{Name: "Cfg__mdt", Fields: []schema.Field{{Name: "Enabled__c", Type: "Checkbox"}}}
	provider := newSemaSObjectFieldProvider("", object)
	for _, name := range []string{"MasterLabel", "Label"} {
		field, ok := provider.lookup(name)
		if !ok || field.Type != "Text" {
			t.Errorf("%s lookup = (%+v, %t), want a Text field", name, field, ok)
		}
	}
}
