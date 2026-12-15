package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE ../apextest/testdata/conformance/standard_describe_profiles/P11/fls-delta.tsv:2,76
// The default and granted REST describes differ on AccountNumber at both APIs.
func TestEnterpriseAccountNumberRequiresAssignedReadGrant(t *testing.T) {
	const other storage.ID = "005000000000001AAA"
	t.Run("single user", func(t *testing.T) { checkAccountNumberGrant(t, "", other) })
	t.Run("18-character admin ID", func(t *testing.T) { checkAccountNumberGrant(t, "", storage.DefaultUserID, other) })
	t.Run("15-character admin ID", func(t *testing.T) { checkAccountNumberGrant(t, "", storage.ID(storage.DefaultUserID[:15]), other) })
	const id15 storage.ID = "005000000000bCd"
	id18 := storage.ID(storage.ID18(string(id15)))
	t.Run("stored 15 requested 18", func(t *testing.T) {
		checkAccountNumberGrant(t, id18, id15, storage.DefaultUserID)
	})
	t.Run("stored 18 requested 15", func(t *testing.T) {
		checkAccountNumberGrant(t, id15, id18, storage.DefaultUserID)
	})
}

func checkAccountNumberGrant(t *testing.T, requested, user storage.ID, others ...storage.ID) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	storage.EnsureStandardObject(&org, "Account")
	const set storage.ID = "0PS000000000001AAA"
	org.Objects["User"] = storage.ObjectState{Records: map[storage.ID]storage.Record{user: {ID: user, Object: "User"}}}
	for _, id := range others {
		org.Objects["User"].Records[id] = storage.Record{ID: id, Object: "User"}
	}
	org.Objects["FieldPermissions"] = storage.ObjectState{Records: map[storage.ID]storage.Record{"field": {Fields: map[string]storage.Value{
		"ParentId": storage.IDValue(set), "SObjectType": storage.StringValue("Account"), "Field": storage.StringValue("Account.AccountNumber"), "PermissionsRead": storage.BooleanValue(true),
	}}}}
	handler := New(&org)
	defer handler.Close()
	if requested != "" {
		// NATIVE ../lwc/compile/testdata/l13_salesforce.json:5089 records the 18-character module export.
		req := httptest.NewRequest("GET", "/lightning/shims/user/Id.js", nil)
		req.Header.Set("X-GLADE-User-Id", string(requested))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 200 || !strings.Contains(res.Body.String(), `export default "`+storage.ID18(string(user))+`"`) {
			t.Errorf("Lightning user shim returned status %d or an unexpected user", res.Code)
		}
	}
	for _, assigned := range []bool{false, true, false} {
		if assigned {
			org.Objects["PermissionSetAssignment"] = storage.ObjectState{Records: map[storage.ID]storage.Record{"assignment": {Fields: map[string]storage.Value{"AssigneeId": storage.IDValue(user), "PermissionSetId": storage.IDValue(set)}}}}
		} else {
			delete(org.Objects, "PermissionSetAssignment")
		}
		for _, api := range []string{"62.0", "67.0"} {
			res := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/services/data/v"+api+"/sobjects/Account/describe", nil)
			if requested != "" {
				req.Header.Set("X-GLADE-User-Id", string(requested))
			}
			handler.ServeHTTP(res, req)
			if res.Code != 200 {
				t.Fatalf("API %s returned %d", api, res.Code)
			}
			var payload struct{ Fields []struct{ Name string } }
			if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, f := range payload.Fields {
				if f.Name == "AccountNumber" {
					found = true
				}
			}
			if found != assigned {
				t.Errorf("API %s, assigned %t, AccountNumber present %t", api, assigned, found)
			}
		}
	}
}
