package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDeclaredType(t *testing.T) {
	machine := overloadMachine(t, overloadFamily+`
class Desk : OvBase
static Desk.make(Object)
Desk.read(String)
`)
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Account", Fields: map[string]storage.Field{
		"Id": {APIName: "Id", Type: storage.FieldID}, "Name": {APIName: "Name", Type: storage.FieldString},
	}}}
	org.Objects["Contact"] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: "Contact", Fields: map[string]storage.Field{
		"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
		"Desk__c":   {APIName: "Desk__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Desk__r"},
		"Paid__c":   {APIName: "Paid__c", Type: storage.FieldBoolean},
	}}}
	machine.SetOrg(&org)
	locals := map[string]string{
		"text": "String", "whole": "Integer", "far": "Long", "exact": "Decimal", "rough": "Double", "any": "Object", "id": "Id",
		"base": "OvBase", "sub": "OvSub", "seat": "Desk", "contact": "Contact", "accounts": "List<Account>", "records": "List<SObject>",
		"byId": "Map<Id, Account>", "wideById": "Map<Id, SObject>",
		"named": "Map<String, OvBase>", "ids": "Set<Id>",
	}
	for name, typ := range locals {
		machine.Globals[name], machine.VarTypes[name] = Null, typ
	}
	for expression, want := range map[string]string{
		"null": "null", "'a'": "String", "1": "Integer", "1L": "Long", "1.5": "Decimal", "true": "Boolean",
		"text": "String", "any": "Object", "sub": "OvSub",
		"(Object) text": "Object", "(OvBase) sub": "OvBase", "(String) null": "String",
		"whole + far": "Long", "whole + exact": "Decimal", "text + whole": "String", "whole > 1": "Boolean", "!true": "Boolean", "-whole": "Integer",
		"accounts[0]": "Account", "accounts.get(0)": "Account", "records[0]": "SObject", "named.get('k')": "OvBase", "named.values()": "List<OvBase>",
		"named.keySet()": "Set<String>", "ids.contains(id)": "Boolean", "accounts.size()": "Integer",
		"contact.AccountId": "Id", "contact.Desk__c": "Id", "contact.Paid__c": "Boolean", "contact.Account.Name": "String", "accounts[0].Id": "Id",
		"seat.told(any)": "String", "Desk.make(any)": "String", "seat.told(text)": "String", "new OvSub()": "OvSub", "new List<Account>()": "List<Account>",
		"text.length()": "Integer", "String.valueOf(any)": "String", "UserInfo.getProfileId()": "",
		"contact.clone()": "Contact", "accounts[0].clone(false, true)": "Account", "records[0].clone()": "SObject",
		"[FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]": "List<List<SObject>>", "[FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]": "List<SObject>",
		"[SELECT COUNT() FROM Account]": "Integer", "[SELECT COUNT(Id) c FROM Account]": "List<AggregateResult>", "[SELECT Id FROM Account]": "List<Account>",
		"Account.SObjectType": "Schema.SObjectType", "Schema.Account.SObjectType": "Schema.SObjectType", "Schema.Account.Name": "Schema.SObjectField",
		"Schema.SObjectType.Account": "Schema.DescribeSObjectResult", "Schema.SObjectType.Account.fields.Name": "Schema.DescribeFieldResult",
		// overload_by_expression: what a read, a copy or a platform method gives.
		"contact.clone(false, true, false, false)": "Contact", "((SObject) contact).clone()": "SObject", "contact?.clone()": "Contact",
		"accounts.clone()": "List<Account>", "accounts.deepClone()[0]": "Account", "records.deepClone()": "List<SObject>", "accounts.iterator().next()": "Account",
		"byId.get(id)": "Account", "byId.put(id, null)": "Account", "byId.remove(id)": "Account", "byId.values()": "List<Account>", "wideById.get(id)": "SObject", "wideById.values()": "List<SObject>",
		"Database.query(text)": "List<SObject>", "Database.query(text)[0]": "SObject", "Database.countQuery(text)": "Integer",
		"JSON.deserialize(text, Contact.class)": "Object", "(Contact) JSON.deserialize(text, Contact.class)": "Contact", "JSON.deserializeUntyped(text)": "Object",
		"contact.get(text)": "Object", "contact.getSObject(text)": "SObject", "contact.getSObjects(text)": "List<SObject>", "contact.Account": "Account",
		"[SELECT Id FROM Account LIMIT 1][0]": "Account", "[SELECT Id FROM Account LIMIT 1].Id": "Id", "[SELECT COUNT(Id) c FROM Account][0]": "AggregateResult",
		"Contact.class": "Type", "Type.forName(text)": "Type", "Type.forName(text).newInstance()": "Object",
		"true ? accounts[0] : records[0]": "SObject", "records[0] ?? accounts[0]": "SObject", "(true ? records : accounts)[0]": "SObject", "(true ? accounts : records)[0]": "Account",
		// Two types that accept each other leave the first one.
		"true ? sub : base": "OvBase", "true ? base : sub": "OvBase", "true ? whole : far": "Long", "true ? sub : any": "Object",
		"true ? id : text": "Id", "true ? text : id": "String", "true ? exact : rough": "Decimal", "true ? rough : exact": "Double",
		"true ? accounts : records": "List<Account>", "true ? records : accounts": "List<SObject>", "true ? null : sub": "OvSub", "sub ?? base": "OvBase",
	} {
		program, err := CompileAnonymous("return " + expression + ";")
		if err != nil {
			t.Fatalf("%s: %v", expression, err)
		}
		if got := machine.declaredType(&program.Instructions[0].Expr, runningLocals{machine}); got != want {
			t.Errorf("%s: %q, want %q", expression, got, want)
		}
	}
}
