package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestLocalLabelBeforeLanguage(t *testing.T) {
	for _, own := range []string{"", "workshop"} {
		org := storage.NewOrgState()
		org.Namespace = own
		org.Metadata.Labels = []storage.LabelMetadata{
			{Name: "Title", Namespace: "garden", Language: "fr", Value: "Package"},
			{Name: "Title", Namespace: own, Language: "en_US", Value: "Local"},
		}
		machine := New(nil)
		machine.SetOrg(&org)
		machine.executionUser = Object("User")
		machine.executionUser.Fields["LanguageLocaleKey"] = String("fr")
		program, err := CompileAnonymous(`
			System.assertEquals('Local', Label.Title);
			System.assertEquals('Local', System.Label.get(null, 'Title'));
			System.assertEquals('Local', System.Label.get('', 'Title', 'fr'));
			System.assertEquals(false, System.Label.translationExists('', 'Title', 'fr'));
			System.assertEquals('Package', Label.garden.Title);
		`)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := machine.Execute(program); err != nil {
			t.Errorf("own=%q: %v", own, err)
		}
		if got := machine.resolveLabelMergeExpressions("{!$Label.Title}/{!$Label.garden.Title}"); got != "Local/Package" {
			t.Errorf("own=%q: merged %q", own, got)
		}
	}
}

// The labels of a run have one index, and a changed list is read again.
func TestLabelLookupsShareOneIndex(t *testing.T) {
	org := storage.NewOrgState()
	org.Metadata.Labels = []storage.LabelMetadata{
		{Name: "Other", Value: "Other"}, {Name: "Title", Value: "First"},
	}
	org.RuntimeSchemaStamp = "stamped"
	org.RuntimeGenerationID() // Clones share it once it exists.
	sibling := org.CloneObjectsShallow(0)
	read := func(org *storage.OrgState) string {
		machine := New(nil)
		machine.Org = org
		value, _ := machine.lookupLabel("Label.title")
		return value.Text
	}
	if got := read(&org); got != "First" {
		t.Fatalf("label = %q", got)
	}
	if _, kept := sibling.LoadRuntimeGenerationCache(labelIndexCache); !kept {
		t.Error("the clone of the org has no label index")
	}
	sibling.Metadata.Labels = []storage.LabelMetadata{{Name: "Title", Value: "Second"}}
	if got := read(&sibling); got != "Second" {
		t.Errorf("label of the changed list = %q", got)
	}
	if got := read(&org); got != "First" {
		t.Errorf("label after the change of a clone = %q", got)
	}
}
