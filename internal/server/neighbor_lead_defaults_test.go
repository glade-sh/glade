package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRESTLeadCreateDefaultsNative(t *testing.T) {
	// R5G3-47 captured a successful POST and SOQL read for both editions.
	for _, api := range neighborProfileLeadAPIs {
		for _, tc := range []struct {
			edition, feature, status string
		}{
			{"Developer", project.StandardFieldEditionDeveloper, "Open - Not Contacted"},
			{"Enterprise", project.StandardFieldEditionEnterprise, "Open"},
		} {
			t.Run(api+"/"+tc.edition, func(t *testing.T) {
				org := storage.NewOrgState()
				storage.EnsureDeterministicPlatformData(&org)
				storage.ApplyProjectOrgShape(&org, []string{tc.feature})
				storage.EnsureStandardObject(&org, "Lead")
				handler := New(&org)
				dataPath := "/services/data/v" + api
				req := httptest.NewRequest(http.MethodPost, dataPath+"/sobjects/Lead", strings.NewReader("{\"LastName\":\"New Lead\",\"Company\":\"Example\"}"))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				var result struct {
					ID string
				}
				if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &result) != nil || result.ID == "" {
					t.Fatalf("create returned status %d or lacked a record ID", rec.Code)
				}
				statement := fmt.Sprintf("SELECT Status,IsUnreadByOwner FROM Lead WHERE Id='%s'", result.ID)
				rows := neighborRESTQueryRows(t, handler, dataPath, "query", statement)
				if len(rows) != 1 || rows[0]["Status"] != tc.status || rows[0]["IsUnreadByOwner"] != true {
					t.Fatalf("expected one unread Lead with Status %q", tc.status)
				}
				source := "Lead row = new Lead(LastName='Apex Lead', Company='Example'); insert row;" +
					"row = [SELECT Status,IsUnreadByOwner FROM Lead WHERE Id = :row.Id];" +
					"System.assertEquals(true, row.IsUnreadByOwner);" +
					"System.assertEquals('" + tc.status + "', row.Status);"
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				machine.SetCurrentUser(handler.currentUser(nil, ""))
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
