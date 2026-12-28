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
