package server

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE user_describe_field_soql/org.tsv:132-141 saved and anonymous.
// A single request can enter a class at an older version and return.
func TestUserDescribeSourceVersion(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeServerTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	class := filepath.Join(root, "force-app/main/default/classes/FieldCount.cls")
	writeServerTestFile(t, class, `public class FieldCount { public static Integer size(){return Schema.SObjectType.User.fields.getMap().size();} }`)
	writeServerTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>50.0</apiVersion><status>Active</status></ApexClass>")
	// NATIVE user_describe_locale/org.tsv:2-9, same names after changing both settings.
	for _, locale := range []string{"default", "en_GB"} {
		handler := observationProjectServer(t, root)
		if locale != "default" {
			users := handler.Org.Objects["User"]
			user := users.Records[storage.DefaultUserID].Clone()
			user.Fields["LocaleSidKey"] = storage.StringValue(locale)
			user.Fields["LanguageLocaleKey"] = storage.StringValue("fr")
			users.PutRecord(user.ID, user)
			handler.Org.Objects["User"] = users
		}
		const body = `Integer before=Schema.SObjectType.User.fields.getMap().size();
 Integer older=FieldCount.size();
 System.assert(false,before+'/'+older+'/'+Schema.SObjectType.User.fields.getMap().size());`
		for api, want := range map[string]string{"62.0": "184/174/184", "67.0": "191/174/191", "68.0": "191/174/191"} {
			for _, route := range []string{"anonymous", "apex-soap"} {
				t.Run(locale+"/"+route+"/"+api, func(t *testing.T) {
					if locale != "default" {
						const settings = `System.assert(false, UserInfo.getLocale()+'/'+UserInfo.getLanguage());`
						if stage, value := executeAnonymousObservation(t, handler, route, api, settings); stage != "exception" || value != "System.AssertException: Assertion Failed: en_GB/fr" {
							t.Fatalf("wrong user settings: %s %s", stage, value)
						}
					}
					if stage, value := executeAnonymousObservation(t, handler, route, api, body); stage != "exception" || value != "System.AssertException: Assertion Failed: "+want {
						t.Fatalf("%s %s, want %s", stage, value, want)
					}
				})
			}
		}
	}
}
