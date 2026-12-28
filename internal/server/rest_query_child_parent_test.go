package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A child row has the shape of a top-level row: parent paths and TYPEOF are
// nested objects, whatever the outer SELECT lists.
func TestRESTQuerySubqueryParentsNest(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	const account, contact = "001000000000071AAA", "003000000000071AAA"
	put := func(object, id string, fields map[string]storage.Value) {
		storage.EnsureStandardObject(&org, object)
		state := org.Objects[object]
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields,
			System: storage.SystemFields{OwnerID: storage.DefaultUserID}})
		org.Objects[object] = state
	}
	put("Account", account, map[string]storage.Value{"Name": storage.StringValue("Outer"), "Phone": storage.StringValue("1")})
	put("Contact", contact, map[string]storage.Value{"LastName": storage.StringValue("Kid"), "AccountId": storage.IDValue(account)})
	put("Case", "500000000000071AAA", map[string]storage.Value{"ContactId": storage.IDValue(contact), "AccountId": storage.IDValue(account)})
	put("Event", "00U000000000071AAA", map[string]storage.Value{"WhoId": storage.IDValue(contact), "WhatId": storage.IDValue(account)})
	h := New(&org)
	t.Cleanup(func() { h.Close() })

	first := func(value any, relationship string) map[string]any {
		t.Helper()
		nested, _ := value.(map[string]any)[relationship].(map[string]any)
		records, _ := nested["records"].([]any)
		if len(records) != 1 {
			t.Fatalf("%s: %v", relationship, value)
		}
		return records[0].(map[string]any)
	}
	query := func(version, soql string) any {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+version+"/query?q="+url.QueryEscape(soql), nil))
		var page struct{ Records []any }
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &page) != nil || len(page.Records) != 1 {
			t.Fatalf("%s: HTTP %d %s", soql, rec.Code, rec.Body)
		}
		return page.Records[0]
	}
	parent := func(row map[string]any, relationship, kind, field, want string) {
		t.Helper()
		nested, _ := row[relationship].(map[string]any)
		attributes, _ := nested["attributes"].(map[string]any)
		if nested[field] != want || attributes["type"] != kind || row[relationship+"."+field] != nil || row["Id"] != nil {
			t.Errorf("%s.%s of %s: %v", relationship, field, kind, row)
		}
	}
	for _, version := range []string{"62.0", "67.0"} {
		for _, outer := range []string{"Name", "Name, Owner.Name"} {
			row := query(version, "SELECT "+outer+", (SELECT Account.Name FROM Contacts) FROM Account")
			parent(first(row, "Contacts"), "Account", "Account", "Name", "Outer")
		}
		row := query(version, "SELECT Account.Name, (SELECT TYPEOF What WHEN Account THEN Phone END FROM Events) FROM Contact")
		parent(first(row, "Events"), "What", "Account", "Phone", "1")
	}
	row := query("67.0", "SELECT Name, (SELECT LastName, (SELECT Account.Name FROM Cases) FROM Contacts) FROM Account")
	parent(first(first(row, "Contacts"), "Cases"), "Account", "Account", "Name", "Outer")
}
