package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// An Apex REST method that returns the refusal of its delete names no record
// that the caller cannot read.
func TestApexRESTRefusedDeleteNamesOnlyReadableRecords(t *testing.T) {
	root := t.TempDir()
	write := func(path, content string) { writeServerTestFile(t, filepath.Join(root, path), content) }
	object := func(name, label, sharing string) {
		write("force-app/main/default/objects/"+name+"/"+name+".object-meta.xml", `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+label+`</label><pluralLabel>`+label+`s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>`+sharing+`</sharingModel></CustomObject>`)
	}
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	object("Keep__c", "Keep", "ReadWrite")
	object("Held__c", "Held", "Private")
	write("force-app/main/default/objects/Held__c/fields/Keep__c.field-meta.xml", `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Keep__c</fullName><label>Keep</label><type>Lookup</type><referenceTo>Keep__c</referenceTo><relationshipName>Holds</relationshipName><deleteConstraint>Restrict</deleteConstraint></CustomField>`)
	write("force-app/main/default/classes/HeldRest.cls", `@RestResource(urlMapping='/held') global with sharing class HeldRest {
@HttpGet global static String refusal() {
  Keep__c parent = [SELECT Id FROM Keep__c LIMIT 1];
  return Database.delete(parent, false).getErrors()[0].getMessage();
}
}`)
	write("force-app/main/default/classes/HeldRest.cls-meta.xml", `<ApexClass><apiVersion>62.0</apiVersion></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(index)
	var profile storage.ID
	for id, row := range org.Objects["Profile"].Records {
		if storage.ProfileName(row) == "Standard User" {
			profile = id
		}
	}
	const actor, parent, child = storage.ID("005000000000777AAA"), storage.ID("a00000000000001AAA"), storage.ID("a01000000000001AAA")
	put := func(name string, record storage.Record) {
		state := org.Objects[name]
		record.Object = name
		state.PutRecord(record.ID, record)
		org.Objects[name] = state
		storage.RebuildObjectIndexes(&org, name)
	}
	put("User", storage.Record{ID: actor, Fields: map[string]storage.Value{"ProfileId": storage.IDValue(profile), "IsActive": storage.BooleanValue(true), "Username": storage.StringValue("held@example.com")}})
	put("Keep__c", storage.Record{ID: parent, System: storage.SystemFields{OwnerID: actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("kept")}})
	put("Held__c", storage.Record{ID: child, System: storage.SystemFields{OwnerID: defaultLocalUserID}, Fields: map[string]storage.Value{"Name": storage.StringValue("secret"), "Keep__c": storage.IDValue(parent)}})
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	if err := handler.SetProjectIndex(index); err != nil {
		t.Fatal(err)
	}
	get := func(user storage.ID) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/services/apexrest/held", nil)
		if user != "" {
			req.Header.Set("X-GLADE-User-Id", string(user))
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	if rec := get(""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("administrator: HTTP %d, %s", rec.Code, rec.Body)
	}
	rec := get(actor)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "secret") || !strings.Contains(rec.Body.String(), "cannot delete") {
		t.Errorf("caller: HTTP %d, %s", rec.Code, rec.Body)
	}
}
