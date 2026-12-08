package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestUserLocaleAliasOnlyUpdate(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, fields := range []string{"Id, Alias", "Id, Alias, LocaleSidKey"} {
			t.Run(api+"/"+fields, func(t *testing.T) {
				executeUserLocaleWrite(t, api, "nb_NO", `
					User row = [SELECT `+fields+` FROM User WHERE Id = :UserInfo.getUserId()];
					row.Alias = 'changed';
					update row;
					User saved = [SELECT Alias, LocaleSidKey FROM User WHERE Id = :row.Id];
					System.assertEquals('changed', saved.Alias);
					System.assertEquals('nb_NO', saved.LocaleSidKey);
				`)
			})
		}
	}
}

func TestUserLocaleExplicitWrites(t *testing.T) {
	for _, operation := range []string{"update", "upsert"} {
		for _, locale := range []string{"en_US", "nb_NO"} {
			t.Run(operation+"/"+locale, func(t *testing.T) {
				executeUserLocaleWrite(t, "67.0", locale, `
					User row = [SELECT Id, LocaleSidKey FROM User WHERE Id = :UserInfo.getUserId()];
					row.LocaleSidKey = 'nb_NO';
					try {
						`+operation+` row;
						System.assert(false, 'explicit locale write succeeded');
					} catch (DmlException e) {
						System.assertEquals('INVALID_OR_NULL_FOR_RESTRICTED_PICKLIST', String.valueOf(e.getDmlStatusCode(0)));
					}
					User saved = [SELECT LocaleSidKey FROM User WHERE Id = :row.Id];
					System.assertEquals('`+locale+`', saved.LocaleSidKey);
				`)
			})
		}
	}
}

func executeUserLocaleWrite(t *testing.T, api, locale, source string) {
	t.Helper()
	org := storage.NewOrgState()
	org.APIVersion = api
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "User")
	user := org.Objects["User"].Records[storage.DefaultUserID]
	user.Fields["LocaleSidKey"] = storage.StringValue(locale)
	machine := New(nil)
	machine.SetOrg(&org)
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}
