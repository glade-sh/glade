package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPolymorphicReadUsesStoredTarget(t *testing.T) {
	f := signedInServer(t, "Standard Platform User", "68.0", 1)
	org := f.s.Org
	for _, name := range []string{"Task", "Contact", "Lead", "Account", "Case"} {
		storage.EnsureStandardObject(org, name)
	}
	r := httptest.NewRequest("GET", f.base+"query", nil)
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	a := f.s.dataAccess(r)
	for name, want := range map[string]bool{"Task": true, "Contact": true, "Account": true, "Lead": false, "Case": false} {
		if a.Object(name, "isAccessible") != want {
			t.Fatalf("unexpected %s grant", name)
		}
	}
	put := func(name string, id storage.ID, fields map[string]storage.Value) {
		obj := org.Objects[name]
		obj.PutRecord(id, storage.Record{Object: name, ID: id, System: storage.SystemFields{OwnerID: f.actor}, Fields: fields})
		org.Objects[name] = obj
	}
	const contact, account, lead = "003000000000031", "001000000000031", "00Q000000000031"
	put("Contact", contact, map[string]storage.Value{"Name": storage.StringValue("Reader"), "LastName": storage.StringValue("Reader")})
	put("Account", account, map[string]storage.Value{"Name": storage.StringValue("Company")})
	put("Lead", lead, map[string]storage.Value{"Name": storage.StringValue("Withheld"), "LastName": storage.StringValue("Withheld")})
	for i, who := range []storage.ID{contact, lead} {
		put("Task", storage.ID(fmt.Sprintf("00T%012d", i+1)), map[string]storage.Value{"WhoId": storage.IDValue(who), "WhatId": storage.IDValue(account), "Subject": storage.StringValue("Activity")})
	}
	for _, tc := range []struct{ query, want string }{
		{"SELECT Who.Name FROM Task", "Reader"},
		{"SELECT What.Name FROM Task", "Company"},
		{"SELECT Subject FROM Task WHERE Who.Name = 'Reader'", "Activity"},
		{"SELECT TYPEOF Who WHEN Contact THEN LastName WHEN Lead THEN LastName END FROM Task", "Reader"},
	} {
		w := f.request("GET", "query?q="+url.QueryEscape(tc.query), "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.want) || strings.Contains(w.Body.String(), "Withheld") {
			t.Errorf("%s: HTTP %d, readable target=%t, denied target=%t", tc.query, w.Code, strings.Contains(w.Body.String(), tc.want), strings.Contains(w.Body.String(), "Withheld"))
		}
	}
	w := f.request("GET", "query?q="+url.QueryEscape("SELECT Subject FROM Task WHERE Who.Name = 'Withheld'"), "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"totalSize":0`) {
		t.Errorf("predicate on denied target: HTTP %d, expected no matches", w.Code)
	}
}

func TestPrivateParentLookupVisits(t *testing.T) {
	const count = 10_000
	f := signedInServer(t, "Standard User", "68.0", count)
	org := f.s.Org
	child := org.Objects["Entry__c"]
	child.Definition = child.Definition.Clone()
	lookup := child.Definition.Fields["Visible__c"]
	lookup.Type, lookup.ReferenceTo, lookup.RelationshipName = storage.FieldReference, []string{"Account"}, "Visible__r"
	child.Definition.Fields["Visible__c"] = lookup
	child.Definition.Relations = append(child.Definition.Relations, storage.Relationship{Field: "Visible__c", ParentObjects: []string{"Account"}, ParentRelationship: "Visible__r"})
	parents := org.Objects["Account"]
	parents.Definition = parents.Definition.Clone()
	parents.Definition.SharingModel = "Private"
	n := 0
	for id, row := range child.Records {
		if id == f.hidden {
			continue
		}
		n++
		for k, owner := range []storage.ID{f.actor, defaultLocalUserID} {
			parent := storage.ID(fmt.Sprintf("001%012d", n+k*count))
			parents.PutRecord(parent, storage.Record{Object: "Account", ID: parent, System: storage.SystemFields{OwnerID: owner}, Fields: map[string]storage.Value{"Name": storage.StringValue("Private")}})
			row.Fields["Visible__c"] = storage.IDValue(parent)
		}
	}
	org.Objects["Account"], org.Objects["Entry__c"] = parents, child
	storage.RebuildObjectIndexes(org, "Account")
	storage.RebuildObjectIndexes(org, "Entry__c")
	before := storage.RecordIdentityVisitCount()
	w := f.request("GET", "query?q="+url.QueryEscape("SELECT Visible__r.Name FROM Entry__c"), "")
	visits := storage.RecordIdentityVisitCount() - before
	var page struct {
		TotalSize int
		Records   []map[string]any
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || page.TotalSize != count || len(page.Records) == 0 {
		t.Fatalf("HTTP %d, total %d, expected %d children", w.Code, page.TotalSize, count)
	}
	// NATIVE ../apextest/testdata/conformance/hidden_parent_access/rest.tsv: the
	// name of a hidden parent shows, another field is null, and without the name
	// the parent is null.
	for _, record := range page.Records {
		if parent, _ := record["Visible__r"].(map[string]any); parent["Name"] != "Private" {
			t.Fatalf("the name of a hidden parent: %v", record["Visible__r"])
		}
	}
	for query, check := range map[string]func(parent any) bool{
		"SELECT Visible__r.Name, Visible__r.OwnerId FROM Entry__c LIMIT 1": func(parent any) bool {
			fields, _ := parent.(map[string]any)
			owner, selected := fields["OwnerId"]
			return fields["Name"] == "Private" && selected && owner == nil
		},
		"SELECT Visible__r.OwnerId FROM Entry__c LIMIT 1": func(parent any) bool { return parent == nil },
	} {
		w := f.request("GET", "query?q="+url.QueryEscape(query), "")
		page.Records = nil
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || len(page.Records) != 1 {
			t.Fatalf("%s: HTTP %d %s", query, w.Code, w.Body)
		}
		if parent, selected := page.Records[0]["Visible__r"]; !selected || !check(parent) {
			t.Errorf("%s: %v", query, parent)
		}
	}
	t.Logf("%d identity key visits for %d children", visits, count)
	if visits >= count {
		t.Errorf("hidden parent IDs caused a table scan (%d key visits)", visits)
	}
}

func TestListPreferencesKeepOmittedColumns(t *testing.T) {
	f, _ := signedInParentFixture(t)
	admin := f
	admin.actor = ""
	const target = `"objectApiName":"Entry__c","listViewApiName":"Sample"`
	const save = "/lightning/wire/updateListPreferences"
	w := admin.request("POST", save, `{`+target+`,"columnWidths":{"Secret__c":87,"Name":112}}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"Secret__c":87`) {
		t.Fatal("width not stored")
	}
	for _, change := range []string{`"columnWrap":{"Name":true}`, `"columnWidths":{"Name":123}`} {
		w = f.request("POST", save, `{`+target+`,`+change+`}`)
		if w.Code != 200 || strings.Contains(w.Body.String(), "Secret__c") {
			t.Fatal("restricted response disclosed hidden width")
		}
		w = admin.request("POST", "/lightning/wire/getListPreferences", `{`+target+`}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"Secret__c":87`) || !strings.Contains(w.Body.String(), `"Name":true`) {
			t.Errorf("lost omitted preference after %s: %s", change, w.Body)
		}
	}
}

func TestListParentAlsoChild(t *testing.T) {
	f, id := signedInParentFixture(t)
	org := f.s.Org
	storage.EnsureStandardObject(org, "Contact")
	contacts := org.Objects["Contact"]
	const person = "003000000000031"
	contacts.PutRecord(person, storage.Record{Object: "Contact", ID: person, System: storage.SystemFields{OwnerID: f.actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("Reader"), "AccountId": storage.IDValue(id)}})
	org.Objects["Contact"] = contacts
	obj := org.Objects["Account"]
	obj.Definition = obj.Definition.Clone()
	obj.Definition.Fields["Primary_Contact__c"] = storage.Field{APIName: "Primary_Contact__c", Type: storage.FieldReference, RelationshipName: "Primary_Contact__r", ReferenceTo: []string{"Contact"}, Permissionable: storage.BoolFlag(false)}
	obj.Records[id].Fields["Primary_Contact__c"] = storage.IDValue(person)
	org.Objects["Account"] = obj
	f.s.Source.ListViews["Account"] = []listViewMetadata{{ObjectName: "Account", DeveloperName: "Sample", Label: "Sample", Columns: []string{"Name"}}}
	for _, field := range []string{"Email", "Account.Name"} {
		w := f.request("POST", "/lightning/wire/getListRecordsByName", `{"objectApiName":"Account","listViewApiName":"Sample","fields":["Account.Primary_Contact__r.`+field+`"]}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"Primary_Contact__r":{`) || field == "Email" && !strings.Contains(w.Body.String(), `"Email":{"displayValue":null,"value":null}`) || field == "Account.Name" && !strings.Contains(w.Body.String(), `"Parent"`) {
			t.Errorf("%s: HTTP %d %.280s", field, w.Code, w.Body)
		}
	}
	// A lookup loaded while rendering a page retains its supplied metadata.
	contacts.Definition = contacts.Definition.Clone()
	contacts.Definition.Relations = []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ChildRelationship: "Contacts"}}
	org.Objects["Contact"] = contacts
	admin := f
	admin.actor = ""
	for _, reader := range []signedInFixture{admin, f} {
		w := reader.request("POST", "/lightning/wire/getListRecordsByName", `{"objectApiName":"Account","listViewApiName":"Sample","fields":["Account.Primary_Contact__r.Email"]}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"childRelationships":[{"field":"AccountId","relationshipName":"Contacts"}]`) {
			t.Error("list parent lost supplied relationship metadata")
		}
	}
	// Returning to the page's object through a second lookup is still a parent read.
	obj.Definition.Relations = []storage.Relationship{{Field: "Primary_Contact__c", ParentObjects: []string{"Contact"}, ChildRelationship: "PrimaryAccounts__r"}}
	org.Objects["Account"] = obj
	for _, reader := range []signedInFixture{admin, f} {
		w := reader.request("POST", "/lightning/wire/getListRecordsByName", `{"objectApiName":"Account","listViewApiName":"Sample","fields":["Account.Primary_Contact__r.Account.Name"]}`)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"apiName":"Account","childRelationships":[{"field":"Primary_Contact__c","relationshipName":"PrimaryAccounts__r"}]`) {
			t.Error("lookup back to the page object lost its own relationships")
		}
	}
}

func TestObjectSearchSkipsRows(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	measure := func() float64 {
		return testing.AllocsPerRun(3, func() {
			w := f.request("GET", "/lightning/local/objects.json?q=acc", "")
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"apiName":"Account"`) {
				t.Fatalf("object search HTTP %d", w.Code)
			}
		})
	}
	empty := measure()
	obj := f.s.Org.Objects["Entry__c"]
	for i := range 10000 {
		id := storage.ID(fmt.Sprintf("a019%011d", i))
		obj.PutRecord(id, storage.Record{ID: id, Object: "Entry__c", System: storage.SystemFields{OwnerID: f.actor}, Fields: map[string]storage.Value{"Name": storage.StringValue("Other")}})
	}
	f.s.Org.Objects["Entry__c"] = obj
	large := measure()
	t.Logf("allocations before/after 10000 unrelated rows: %.0f / %.0f", empty, large)
	if large > empty+1000 {
		t.Errorf("search cost grew with unrelated rows by %.0f allocations", large-empty)
	}
}

func TestUnrestrictedRequestsSkipViews(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	for _, mode := range []string{"admin", "no permissions"} {
		r := httptest.NewRequest("GET", f.base+"sobjects", nil)
		if mode == "no permissions" {
			f.s.Source = SourceMetadata{}
			r.Header.Set("X-GLADE-User-Id", string(f.actor))
		}
		r = f.s.withRequestAccess(r)
		if f.s.dataAccess(r) != nil {
			t.Fatal("unexpected restriction")
		}
		before := storage.RecordIdentityVisitCount()
		n := testing.AllocsPerRun(100, func() {
			if f.s.readView(r) != f.s || f.s.listWireView(r, "getListRecordsByName", nil) != f.s {
				t.Fatal("made a view")
			}
		})
		visits := storage.RecordIdentityVisitCount() - before
		t.Logf("%s: %.0f allocations, %d identity key visits", mode, n, visits)
		if n != 0 || visits != 0 {
			t.Errorf("%s paid for a view", mode)
		}
	}
}

func TestListPageLoadsOnlyRequestedTables(t *testing.T) {
	f, _ := signedInParentFixture(t)
	storage.EnsureStandardObject(f.s.Org, "Contact")
	r := httptest.NewRequest("POST", "/lightning/wire/getListRecordsByName", nil)
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	view := f.s.listWireView(r, "getListRecordsByName", map[string]any{"objectApiName": "Account"})
	if n := len(view.Org.Objects); n != 1 || view.Org.Objects["Account"].Definition.APIName != "Account" {
		t.Fatalf("loaded %d definitions for one list", n)
	}
	for _, edge := range describeChildRelationships("Account", view.Org) {
		if edge["childSObject"] == "Contact" && edge["field"] == "AccountId" {
			return
		}
	}
	t.Fatal("lost the child relationship")
}
