package server

import (
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A shared Contact opens its Account for reading and nothing more: the Account
// cannot be changed or deleted, and its other records stay closed.
// NATIVE ../apextest/testdata/conformance/implicit_sharing/org.tsv ShContactTest userRead, removed istest 50.0, 62.0, 67.0, 68.0
func TestSharedContactOpensItsAccountForReading(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	org := f.s.Org
	put := func(object string, id, owner storage.ID, fields map[string]storage.Value) {
		storage.EnsureStandardObject(org, object)
		state := org.Objects[object]
		if !strings.HasSuffix(object, "Share") {
			state.Definition.SharingModel = "Private"
		}
		state.PutRecord(id, storage.Record{Object: object, ID: id, System: storage.SystemFields{OwnerID: owner}, Fields: fields})
		org.Objects[object] = state
		storage.RebuildObjectIndexes(org, object)
	}
	const lender, other, lent, sibling, matter, share = "001000000000041", "001000000000042", "003000000000041", "003000000000042", "500000000000041", "03s000000000041"
	text, id := storage.StringValue, func(id string) storage.Value { return storage.IDValue(storage.ID(id)) }
	put("Account", lender, defaultLocalUserID, map[string]storage.Value{"Name": text("Lender")})
	put("Account", other, defaultLocalUserID, map[string]storage.Value{"Name": text("Other")})
	put("Contact", lent, defaultLocalUserID, map[string]storage.Value{"LastName": text("Lent"), "AccountId": id(lender)})
	put("Contact", sibling, defaultLocalUserID, map[string]storage.Value{"LastName": text("Sibling"), "AccountId": id(lender)})
	put("Case", matter, defaultLocalUserID, map[string]storage.Value{"Subject": text("Matter"), "AccountId": id(lender)})
	query := func(soql string) []map[string]any {
		t.Helper()
		w := f.request("GET", "query?q="+url.QueryEscape(soql), "")
		var page struct{ Records []map[string]any }
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil {
			t.Fatalf("%s: HTTP %d %s", soql, w.Code, w.Body)
		}
		return page.Records
	}
	closed := func(when string) {
		t.Helper()
		if rows := query("SELECT Id FROM Account"); len(rows) != 0 {
			t.Errorf("%s the share: %v", when, rows)
		}
		if w := f.request("GET", "sobjects/Account/"+lender, ""); w.Code < 400 {
			t.Errorf("%s the share: HTTP %d %s", when, w.Code, w.Body)
		}
	}
	closed("before")
	put("ContactShare", share, "", map[string]storage.Value{"ContactId": id(lent), "UserOrGroupId": id(string(f.actor)), "ContactAccessLevel": text("Read"), "RowCause": text("Manual")})

	rows := query("SELECT Name, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess, UserRecordAccess.HasDeleteAccess, UserRecordAccess.MaxAccessLevel, (SELECT LastName FROM Contacts), (SELECT Id FROM Cases) FROM Account")
	if len(rows) != 1 || rows[0]["Name"] != "Lender" {
		t.Fatalf("Accounts: %v", rows)
	}
	row, _ := json.Marshal(rows[0])
	for _, flag := range []string{`HasReadAccess":true`, `HasEditAccess":false`, `HasDeleteAccess":false`, `MaxAccessLevel":"Read"`} {
		if !strings.Contains(string(row), flag) {
			t.Errorf("access to the Account without %s: %s", flag, row)
		}
	}
	if children, _ := json.Marshal([]any{rows[0]["Contacts"], rows[0]["Cases"]}); !strings.Contains(string(children), "Lent") || strings.Contains(string(children), "Sibling") || strings.Contains(string(children), matter) {
		t.Errorf("children of the Account: %s", children)
	}
	if rows := query("SELECT LastName FROM Contact"); len(rows) != 1 || rows[0]["LastName"] != "Lent" {
		t.Errorf("Contacts: %v", rows)
	}
	if rows := query("SELECT Id FROM Case"); len(rows) != 0 {
		t.Errorf("Cases: %v", rows)
	}
	for _, tc := range []struct {
		method, path, body string
		ok                 bool
	}{
		{"GET", "sobjects/Account/" + lender, "", true},
		{"PATCH", "sobjects/Account/" + lender, `{"Name":"Changed"}`, false},
		{"DELETE", "sobjects/Account/" + lender, "", false},
		{"GET", "sobjects/Account/" + other, "", false},
		{"GET", "sobjects/Contact/" + sibling, "", false},
		{"GET", "sobjects/Case/" + matter, "", false},
	} {
		if w := f.request(tc.method, tc.path, tc.body); (w.Code < 400) != tc.ok {
			t.Errorf("%s %s: HTTP %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
	if row := org.Objects["Account"].Records[lender]; row.System.IsDeleted || row.Fields["Name"].String != "Lender" {
		t.Errorf("the Account changed: %+v", row)
	}
	state := org.Objects["ContactShare"]
	removed := state.Records[share].Clone()
	removed.System.IsDeleted = true
	state.PutRecord(share, removed)
	org.Objects["ContactShare"] = state
	storage.RebuildObjectIndexes(org, "ContactShare")
	closed("after")
}
