package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestManagedDottedFieldBindingKeepsNamespaceTwinsSeparate(t *testing.T) {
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
	options := CompileOptions{APIVersion: "67.0"}
	methods := map[string]Method{}
	for name, source := range map[string]string{
		"readBare":    "return a.Collide__c;",
		"readFolded":  "return a.collide__c;",
		"writeBare":   "a.Collide__c = 'written';",
		"writeFolded": "a.collide__c = 'written';",
	} {
		body, err := CompileAnonymousWithOptions(source, options)
		if err != nil {
			t.Fatal(err)
		}
		method := Method{
			Name: "AccountFields." + name, ClassName: "AccountFields", Namespace: "pkg",
			SourceContextBound: true, Access: "global", APIVersion: options.APIVersion, IsStatic: true,
			Params: []Param{{Name: "a", Type: "Account"}}, Program: body,
		}
		if name == "readBare" || name == "readFolded" {
			method.ReturnType = "String"
		}
		methods[name] = method
	}
	if err := machine.RegisterClass(Class{Name: "AccountFields", Namespace: "pkg", Access: "global", Methods: methods}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		body string
	}{
		{"foldedRead", `
Account a = new Account(Collide__c = 'subscriber', pkg__Collide__c = 'package');
System.assertEquals('package', pkg.AccountFields.readBare(a));
System.assertEquals('package', pkg.AccountFields.readFolded(a));
`},
		{"emptyRead", `
Account a = new Account(Collide__c = 'subscriber');
System.assertEquals(null, pkg.AccountFields.readBare(a));
`},
		{"emptyWrite", `
Account a = new Account(Collide__c = 'subscriber');
pkg.AccountFields.writeBare(a);
System.assertEquals('subscriber', a.get('Collide__c'));
System.assertEquals('written', a.get('pkg__Collide__c'));
`},
		{"foldedWrite", `
Account a = new Account(Collide__c = 'subscriber');
pkg.AccountFields.writeFolded(a);
System.assertEquals('subscriber', a.get('Collide__c'));
System.assertEquals('written', a.get('pkg__Collide__c'));
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := CompileAnonymousWithOptions(tc.body, options)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(entry); err != nil {
				t.Fatal(err)
			}
		})
	}
}
