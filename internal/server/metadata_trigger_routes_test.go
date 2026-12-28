package server

import (
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Transport controls for the same local deployment and save pipeline.
func TestMetadataDeployTriggerWriteRoutes(t *testing.T) {
	needsApexInSaves(t)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
			org := testOrg()
			s := deployServer(t, root, &org, nil)
			deployTriggers(t, s, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{
				"StampWrites": `trigger StampWrites on Account (before insert, before update) {
   for (Account a : Trigger.new) {
     if (a.Name == 'Blocked') a.addError('Blocked by trigger');
     a.Description=Trigger.isInsert ? 'created' : 'changed';
   }
 }`,
				"KeepAccounts": `trigger KeepAccounts on Account (before delete) {
   for(Account a: Trigger.old) a.addError('Keep this row');
 }`,
			})
			check := func(name, want string) storage.ID {
				t.Helper()
				for id, row := range org.Objects["Account"].Records {
					if row.Fields["Name"].String != name {
						continue
					}
					if row.Fields["Description"].String != want || row.System.IsDeleted {
						t.Errorf("%s: want %s on live row, got %q deleted=%t", name, want, row.Fields["Description"].String, row.System.IsDeleted)
					}
					return id
				}
				t.Fatalf("missing %s", name)
				return ""
			}
			post := func(method, path, body string, want int) {
				t.Helper()
				r := s.send(method, path, []byte(body), nil)
				if r.code != want {
					t.Errorf("%s %s: HTTP %d, want %d: %s", method, path, r.code, want, r.raw)
				}
			}
			base := gateBase("67")
			post("POST", base+"composite/sobjects", stagingInsertBody(true, "Rollback", "Blocked"), 200)
			if len(org.Objects["Account"].Records) != 0 {
				t.Fatal("atomic failure saved rows")
			}
			post("POST", base+"composite/sobjects", stagingInsertBody(false, "First", "Blocked", "Last"), 200)
			if len(org.Objects["Account"].Records) != 2 {
				t.Fatal("partial save lost a successful row or retained the failed row")
			}
			id := check("First", "created")
			check("Last", "created")
			post("PATCH", base+"sobjects/Account/"+string(id), `{"Name":"Changed"}`, 204)
			check("Changed", "changed")
			post("DELETE", base+"sobjects/Account/"+string(id), "", 400)
			check("Changed", "changed")
			post("PATCH", base+"sobjects/Account/External_Id__c/new", `{"Name":"Upserted"}`, 201)
			check("Upserted", "") // An upsert by external ID runs no trigger.
			post("PATCH", base+"sobjects/Account/External_Id__c/new", `{"Name":"Again"}`, 204)
			check("Again", "")
			post("POST", base+"composite/tree/Account", `{"records":[{"attributes":{"type":"Account","referenceId":"t1"},"Name":"Tree"}]}`, 201)
			check("Tree", "created")
			post("POST", base+"ui-api/records", `{"apiName":"Account","fields":{"Name":"UI"}}`, 201)
			check("UI", "created")
			post("POST", "/lightning/wire/createRecord", `{"apiName":"Account","fields":{"Name":"Wire"}}`, 200)
			wireID := check("Wire", "created")
			post("POST", "/lightning/wire/updateRecord", `{"fields":{"Id":"`+string(wireID)+`","Name":"Edited"}}`, 200)
			check("Edited", "changed")
			s.send("POST", "/lightning/wire/deleteRecord", []byte(`{"recordId":"`+string(wireID)+`"}`), nil)
			check("Edited", "changed")
			soap := partnerSOAPPost(s.server, partnerSOAPEnvelope(`<urn:upsert><urn:externalIDFieldName>External_Id__c</urn:externalIDFieldName><urn:sObjects xsi:type="sf:Account"><sf:type>Account</sf:type><sf:External_Id__c>other</sf:External_Id__c><sf:Name>Partner</sf:Name></urn:sObjects></urn:upsert>`))
			assertSOAPText(t, soap.Body.String(), "success", "true")
			check("Partner", "")
			for _, v2 := range []bool{false, true} {
				name := "BulkOne"
				if v2 {
					name = "BulkTwo"
				}
				results, ok := s.server.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", base+"jobs/ingest", nil), "insert", "Account", "", [][]string{{"Name"}, {name}}, v2, nil)
				if !ok || len(results) != 1 || !results[0].Success {
					t.Fatalf("bulk write failed: %+v", results)
				}
				check(name, "created")
			}
		})
	}
}
