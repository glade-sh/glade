package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// Visualforce Remote Objects save as the data API does: with the triggers.
func TestRemoteObjectSavesRunTriggers(t *testing.T) {
	needsApexInSaves(t)
	host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(
		apexSource("GuardAccount", "trigger", `trigger GuardAccount on Account (before insert, before update, before delete) {
			for (Account a : Trigger.isDelete ? Trigger.old : Trigger.new) {
				if (a.Name == 'refused' || Trigger.isDelete && a.Description == 'keep') { a.addError('Rejected'); }
				else if (!Trigger.isDelete) { a.Description = UserInfo.getUserId(); }
			}
		}`), map[string]string{
			"pages/Objects.page":          `<apex:page><apex:remoteObjects><apex:remoteObjectModel name="Account" fields="Id,Name,Description"/></apex:remoteObjects></apex:page>`,
			"pages/Objects.page-meta.xml": `<ApexPage><apiVersion>62.0</apiVersion><label>Objects</label></ApexPage>`,
		}))
	configureVisualforceTestPrincipal(t, host.handler)
	first := httptest.NewRecorder()
	host.handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/apex/Objects", nil))
	send := func(operation, name, id string) visualforce.RemoteObjectCRUDResult {
		t.Helper()
		body := fmt.Sprintf(`{"operation":%q,"objectName":"Account","fields":{"Name":%q},"ids":[%q],"viewState":%q,"csrf":%q}`, operation, name, id,
			extractHTMLInput(first.Body.String(), visualforce.ViewStateFormFieldName()), extractHTMLInput(first.Body.String(), "__vf_csrf"))
		req := httptest.NewRequest(http.MethodPost, "/apex/Objects/remoteObjects", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		host.handler.ServeHTTP(rec, req)
		var result visualforce.RemoteObjectCRUDResult
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatalf("%s = HTTP %d, %.300s", operation, rec.Code, rec.Body.String())
		}
		return result
	}
	refused := func(operation string, result visualforce.RemoteObjectCRUDResult) {
		t.Helper()
		if result.Success || len(result.Errors) != 1 || !strings.Contains(result.Errors[0].Message, "Rejected") {
			t.Errorf("%s of a refused record = %+v", operation, result)
		}
	}
	refused("create", send("create", "refused", ""))
	if n := len(host.handler.Org.Objects["Account"].Records); n != 0 {
		t.Fatalf("%d records after a refused create", n)
	}
	made := send("create", "first", "")
	if !made.Success || len(made.IDs) != 1 {
		t.Fatalf("create = %+v", made)
	}
	id := made.IDs[0]
	row := func() storage.Record { return host.handler.Org.Objects["Account"].Records[storage.ID(id)] }
	if got := row().Fields["Description"].String; !storage.IDsEqual(storage.ID(got), visualforceTestPrincipalID) {
		t.Errorf("the trigger ran as %q", got)
	}
	refused("update", send("update", "refused", id))
	if result := send("update", "second", id); !result.Success || row().Fields["Name"].String != "second" {
		t.Errorf("update = %+v", result)
	}
	row().Fields["Description"] = storage.StringValue("keep")
	refused("delete", send("delete", "", id))
	row().Fields["Description"] = storage.StringValue("")
	if result := send("delete", "", id); !result.Success || !row().System.IsDeleted {
		t.Errorf("delete = %+v", result)
	}
}
