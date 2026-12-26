package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Raw app and module edits are visible alongside the administrator's measured inventory.
func TestPlainGlobalInventoryRawWrites(t *testing.T) {
	for shape, features := range map[string][]string{
		"P": {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape},
		"E": {project.StandardFieldEditionEnterprise},
		"R": {project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, "EnableSetPasswordInApi", "LightningExperience"},
	} {
		t.Run(shape, func(t *testing.T) {
			org := storage.NewOrgState()
			org.APIVersion = "67.0"
			storage.ApplyProjectOrgShape(&org, features)
			storage.EnsureStandardObject(&org, "Account")
			storage.EnsureStandardObject(&org, "Contact")
			storage.EnsureStandardObject(&org, "FeedSignal")
			storage.EnsureDeterministicPlatformData(&org)
			run := func(source string) *VM {
				t.Helper()
				machine := New(nil)
				machine.EnableLocalDescribeAliases()
				machine.SetOrg(&org)
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: org.APIVersion})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = machine.Execute(program); err != nil {
					t.Fatal(err)
				}
				return machine
			}
			machine := run(`
Schema.getAppDescribe('app').get('account').object = 'Contact';
System.assertEquals('Contact', String.valueOf(Schema.getAppDescribe('app').get('account')));
System.assertEquals('Contact', String.valueOf(Schema.getGlobalDescribe().get('account')));
Schema.getAppDescribe('app').get('account').object = 'Account';
Schema.SObjectType signal = Schema.getGlobalDescribe().get('feedsignal');
System.assertEquals('FeedSignal', String.valueOf(signal));
Schema.getAppDescribe('app').get('feedsignal').object = 'Contact';
System.assertEquals('Contact', String.valueOf(signal));
System.assertEquals('Contact', Schema.getGlobalDescribe().get('feedsignal').object);
Schema.getAppDescribe('app').get('feedsignal').object = 'feedSignal';
System.assertEquals('FeedSignal', String.valueOf(signal));
System.assertEquals('FeedSignal', String.valueOf(Schema.getGlobalDescribe().get('feedsignal')));
System.assertEquals('feedSignal', String.valueOf(Schema.getAppDescribe('app').get('feedsignal')));
System.assert(Schema.getGlobalDescribe().keySet().contains('customreporttype'));
System.assertEquals('Account', String.valueOf(Schema.getGlobalDescribe().get(' Account ')));
System.assert(Schema.getGlobalDescribe().containsKey(' Account '));
Integer sizeBefore = Schema.getGlobalDescribe().keySet().size();
Schema.getAppDescribe('app').put('private', Account.SObjectType);
System.assertEquals(sizeBefore + 1, Schema.getGlobalDescribe().keySet().size());
System.assertEquals('Account', String.valueOf(Schema.getGlobalDescribe().get('private')));
Schema.getModuleDescribe('module').put('private', Contact.SObjectType);
System.assertEquals('Contact', String.valueOf(Schema.getGlobalDescribe().get('private')));
Schema.getModuleDescribe('module').remove('account');
System.assertEquals(null, Schema.getGlobalDescribe().get('account'));
System.assertEquals(sizeBefore, Schema.getGlobalDescribe().keySet().size());
`)
			raw := machine.schemaGlobalDescribe()
			if _, _, err := machine.callValueMember("", raw, "put", []Value{String("invalid"), String("not a type token")}, &Result{}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.coerceAssignable("Map<String,Schema.SObjectType>", machine.globalDescribeMapValue()); err == nil {
				t.Fatal("typed binding accepted an invalid value written through the raw map")
			}
			org.Objects["Widget__c"] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: "Widget__c"})
			if shape == "P" {
				// global_describe_changeevent_full: the deployed plain Developer inventory.
				run(`System.assert(Schema.getGlobalDescribe().keySet().contains('collabtemplatemetricchangeevent'));`)
			}
			// Both alias routes must retain the edited token on the first global lookup.
			for _, route := range []string{"getAppDescribe", "getModuleDescribe"} {
				run(fmt.Sprintf(`
Schema.%s('alias').get('widget__c').object = 'Account';
Map<String,Schema.SObjectType> g = Schema.getGlobalDescribe();
System.assert(g.keySet().contains('widget__c'));
System.assertEquals('Account', g.get('widget__c').object);
System.assertEquals(false, g.keySet().contains('absent__c'));
`, route))
			}
		})
	}
}

func TestPlainGlobalInventoryAddedFeatures(t *testing.T) {
	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape})
	storage.EnsureDeterministicPlatformData(&org)
	machine := New(nil)
	machine.SetOrg(&org)
	containsCapturedToken := func() bool {
		_, found := machine.globalDescribeMapValue().Coll.GetMap()[mapKey(String("customreporttype"))]
		return found
	}
	if !containsCapturedToken() {
		t.Fatal("plain Developer did not expose its measured inventory")
	}
	storage.ApplyOrgShape(&org, []string{"Communities"})
	machine.SetOrg(&org)
	if containsCapturedToken() {
		t.Fatal("unmeasured Communities shape still exposes the plain Developer inventory")
	}
}
