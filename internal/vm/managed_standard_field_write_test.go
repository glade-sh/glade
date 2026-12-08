package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestManagedStandardFieldTwinWrites(t *testing.T) {
	for _, api := range []string{"67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{
				APIName: "Account",
				Fields: map[string]storage.Field{
					"Collide__c":      {APIName: "Collide__c", Type: storage.FieldString},
					"pkg__Collide__c": {APIName: "pkg__Collide__c", Type: storage.FieldString},
				},
			}}
			machine := New(nil)
			machine.SetOrg(&org)
			options := CompileOptions{APIVersion: api}
			methods := map[string]Method{}
			for name, source := range map[string]string{
				"writeBare":      "a.Collide__c = 'W';",
				"writeQualified": "a.pkg__Collide__c = 'W';",
			} {
				body, err := CompileAnonymousWithOptions(source, options)
				if err != nil {
					t.Fatal(err)
				}
				methods[name] = Method{Name: "AccountWrites." + name, ClassName: "AccountWrites", Namespace: "pkg",
					SourceContextBound: true, Access: "global", APIVersion: api, IsStatic: true,
					Params: []Param{{Name: "a", Type: "Account"}}, Program: body}
			}
			if err := machine.RegisterClass(Class{Name: "AccountWrites", Namespace: "pkg", Access: "global", Methods: methods}); err != nil {
				t.Fatal(err)
			}
			entry, err := CompileAnonymousWithOptions(`
Account a = new Account(Collide__c = 'sub');
a.put('pkg__Collide__c', 'pkg');
pkg.AccountWrites.writeBare(a);
System.assertEquals('sub', a.get('Collide__c'), 'subscriber after managed bare write');
System.assertEquals('W', a.get('pkg__Collide__c'));
a = new Account(Collide__c = 'sub', pkg__Collide__c = 'pkg');
pkg.AccountWrites.writeQualified(a);
System.assertEquals('sub', a.get('Collide__c'), 'subscriber after managed qualified write');
System.assertEquals('W', a.get('pkg__Collide__c'));
a.Collide__c = 'L';
System.assertEquals('L', a.get('Collide__c'));
System.assertEquals('W', a.get('pkg__Collide__c'), 'package after subscriber write');
`, options)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(entry); err != nil {
				t.Fatal(err)
			}
		})
	}
}
