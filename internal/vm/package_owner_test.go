package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPackageTriggerOwner(t *testing.T) {
	org := storage.NewOrgState()
	for _, name := range []string{"Item__c", "lib__Item__c"} {
		org.Objects[name] = storage.NewObjectState(storage.ObjectDefinition{APIName: name, DeploymentOrdinal: 1})
	}
	for _, caller := range []string{"", "lib"} {
		machine := New(nil)
		machine.SetOrg(&org)
		machine.currentNamespace = caller
		for _, ns := range []string{"", "lib"} {
			if err := machine.RegisterTrigger(Trigger{Name: ns + "Guard", Namespace: ns, Object: "Item__c", Timing: "before", Operation: "insert"}); err != nil {
				t.Fatal(err)
			}
		}
		for name, ns := range map[string]string{"Item__c": "", "lib__Item__c": "lib"} {
			got := machine.triggersForOperation(name, "before", "insert")
			if len(got) != 1 || got[0].Namespace != ns {
				t.Errorf("caller %q, table %s: triggers = %+v", caller, name, got)
			}
		}
	}
}

func TestPackageLabelOwnerBeforeLanguage(t *testing.T) {
	for _, ns := range []string{"", "own"} {
		org := storage.NewOrgState()
		org.Namespace = ns
		org.Metadata.Labels = []storage.LabelMetadata{
			{Name: "Greeting", Namespace: "lib", Language: "fr", Value: "foreign"},
			{Name: "Greeting", Namespace: ns, Language: "en_US", Value: "local"},
		}
		machine := New(nil)
		machine.SetOrg(&org)
		machine.executionUser = Object("User")
		machine.executionUser.Fields["LanguageLocaleKey"] = String("fr")
		for _, prefix := range []string{"", "c", "lib"} {
			want := "local"
			if prefix == "lib" {
				want = "foreign"
			}
			if value, ok := machine.resolveLabelMethodValue(prefix, "Greeting", "fr"); !ok || value != want {
				t.Errorf("%s/%s get = %q, %t", ns, prefix, value, ok)
			}
			if got := machine.labelTranslationExists(prefix, "Greeting", "fr"); got != (prefix == "lib") {
				t.Errorf("%s/%s exists = %t", ns, prefix, got)
			}
		}
		if value, ok := machine.lookupLabel("Label.Greeting"); !ok || value.Text != "local" {
			t.Errorf("%s current language = %q, %t", ns, value.Text, ok)
		}
	}
}

func TestPackageFieldOwnerConversion(t *testing.T) {
	org := storage.NewOrgState()
	definition := storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{}}
	for _, key := range []string{"one__Code__c", "two__Code__c"} {
		definition.Fields[key] = storage.Field{APIName: key, Type: storage.FieldString}
	}
	org.Objects["Account"] = storage.NewObjectState(definition)
	machine := New(nil)
	machine.SetOrg(&org)
	row := Object("Account")
	machine.setExplicitSObjectFieldValue(&row, "one__Code__c", String("a"))
	if _, got, ok := machine.sObjectTwinAwareFieldValue(row, "two__Code__c"); ok {
		t.Errorf("unwritten column returned %+v", got)
	}
	machine.setExplicitSObjectFieldValue(&row, "two__Code__c", String("b"))
	record, err := machine.convertSObjectRecord(&row, true)
	if err != nil {
		t.Fatal(err)
	}
	if record.Fields["one__Code__c"].String != "a" || record.Fields["two__Code__c"].String != "b" {
		t.Errorf("stored columns = %+v", record.Fields)
	}
	machine.setExplicitSObjectFieldValue(&row, "one__Code__c", Null)
	record, err = machine.convertSObjectRecord(&row, true)
	if err != nil {
		t.Fatal(err)
	}
	if !record.HasExplicitNull("one__Code__c") || record.Fields["two__Code__c"].String != "b" {
		t.Errorf("stored columns = %+v, nulls = %v", record.Fields, record.ExplicitNulls)
	}
}

func TestPackageLabelOwnerMissingOrUntranslated(t *testing.T) {
	for _, ns := range []string{"", "own"} {
		org := storage.NewOrgState()
		org.Namespace = ns
		org.Metadata.Labels = []storage.LabelMetadata{{Name: "Greeting", Namespace: "lib", Language: "en_US", Value: "Hello"}}
		org.Metadata.ManagedLabelNamespaces = []string{"lib"}
		machine := New(nil)
		machine.SetOrg(&org)
		machine.executionUser = Object("User")
		machine.executionUser.Fields["LanguageLocaleKey"] = String("fr")
		for _, prefix := range []string{"", "c", ns} {
			if got, ok := machine.resolveLabelMethodValue(prefix, "Greeting", "en_US"); ok {
				t.Errorf("local %q/%q = %q", ns, prefix, got)
			}
			if machine.labelTranslationExists(prefix, "Greeting", "en_US") {
				t.Errorf("local translation %q/%q", ns, prefix)
			}
		}
		if got, ok := machine.lookupLabel("Label.Greeting"); ok {
			t.Errorf("unqualified label = %q", got.Text)
		}
		if got, ok := machine.lookupLabel("Label.lib.Greeting"); !ok || got.Text != "Hello" {
			t.Errorf("current language = %q", got.Text)
		}
		if got, ok := machine.resolveLabelMethodValue("lib", "Greeting", "de"); !ok || got != "Hello" {
			t.Errorf("requested language = %q", got)
		}
		if got, ok := machine.resolveLabelMethodValue("lib", "Other", "de"); !ok || got != "Other" {
			t.Errorf("managed fallback = %q", got)
		}
	}
}

func TestPackageLabelUsesCallingClassNamespace(t *testing.T) {
	org := storage.NewOrgState()
	org.Metadata.Labels = []storage.LabelMetadata{
		{Name: "Greeting", Language: "en_US", Value: "local"},
		{Name: "Greeting", Namespace: "lib", Language: "en_US", Value: "package"},
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod.SourceContextBound = true
	machine.currentMethod.Namespace = "lib"
	if got, ok := machine.lookupLabel("Label.Greeting"); !ok || got.Text != "package" {
		t.Errorf("class label = %q", got.Text)
	}
	if got, ok := machine.resolveLabelMethodValue("c", "Greeting", "en_US"); !ok || got != "package" {
		t.Errorf("class label.get = %q", got)
	}
}
