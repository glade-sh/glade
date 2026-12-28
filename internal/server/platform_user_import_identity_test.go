package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func resetImportedUserLimits(t *testing.T, s *Server) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset/limits", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("reset limits returned HTTP %d", rec.Code)
	}
}

func checkImportedSubscriber(t *testing.T, want storage.ID, setup func(*testing.T, *Server) *Server) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../apextest/testdata/conformance/event_trigger_exceptions_c4/project")); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/triggers/C4EvtTrig.trigger"), `
trigger C4EvtTrig on C4Evt__e (after insert) {
    insert new Account(Name=String.valueOf(UserInfo.getUserId()), Description=String.valueOf(UserInfo.getProfileId()));
}`)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			for _, api := range []string{"62.0", "67.0"} {
				t.Run(api, func(t *testing.T) {
					base := toolingEventSubscriberServer(t, root, api)
					defer base.Close()
					s := setup(t, base)
					const query = "SELECT Id,ProfileId FROM User WHERE UserType='AutomatedProcess' AND Name='Automated Process'"
					users := neighborRESTQueryRows(t, s, "/services/data/v"+api, "query", query)
					if len(users) != 1 {
						t.Fatalf("got %d event principals", len(users))
					}
					id, _ := users[0]["Id"].(string)
					profile, _ := users[0]["ProfileId"].(string)
					requireRecordProbeAnonymousSuccess(t, s, api, "EventBus.publish(new C4Evt__e(Note__c='check'));")
					accounts := s.Org.Objects["Account"].Records
					if len(accounts) != 1 {
						t.Fatalf("got %d subscriber writes", len(accounts))
					}
					for _, r := range accounts {
						if !storage.IDsEqual(storage.ID(id), want) || !storage.IDsEqual(storage.ID(r.Fields["Name"].String), want) {
							t.Error("wrong projected or actual event principal")
						}
						if profile == "" || !storage.IDsEqual(storage.ID(r.Fields["Description"].String), storage.ID(profile)) {
							t.Error("trigger lost the projected profile ID")
						}
					}
				})
			}
		})
	}
}

// The old seeder filled the missing name on the first automated user.
// NATIVE aliases g2p_rest_query/org.tsv:1275 query 67.0
// NATIVE event principal test-late-jobs/org.tsv:75-76 istest 50.0,58.0,59.0,62.0,67.0,68.0
func TestLegacyCleanAliasEventPrincipal(t *testing.T) {
	checkImportedSubscriber(t, "005000000000lo1", func(t *testing.T, base *Server) *Server {
		org := base.Org.Clone()
		storage.EnsureDeterministicPlatformData(&org)
		users := org.Objects["User"]
		const clean = "005000000000031"
		row := users.Records["005000000000lo1"].Clone()
		row.ID = clean
		row.Fields["Alias"] = storage.StringValue("autocln")
		users.PutRecord(clean, row)
		org.Objects["User"] = users
		s := reopenPlatformStore(t, org)
		if err := s.SetProjectIndex(*base.Index); err != nil {
			t.Fatal(err)
		}
		const query = "SELECT Id,Name FROM User WHERE UserType='AutomatedProcess' AND Alias='autocln'"
		rows := neighborRESTQueryRows(t, s, "/services/data/v67.0", "query", query)
		if len(rows) != 1 || rows[0]["Name"] != "Data.com Clean" {
			t.Error("legacy cleaning user kept the generated process name")
		} else if id, _ := rows[0]["Id"].(string); !storage.IDsEqual(storage.ID(id), clean) {
			t.Error("lost the imported cleaning identity")
		}
		return s
	})
}

// NATIVE shared profile g2p_rest_query/org.tsv:1313 query 67.0
// Local contract: Tooling delivers the user projected by the host.
func TestFixtureEventSubscriberProfile(t *testing.T) {
	checkImportedSubscriber(t, "005000000000032", func(t *testing.T, s *Server) *Server {
		postImportedRows(t, s, "merge", storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{
			importedPlatformRow("005000000000032", "Automated Process"),
		}})
		resetImportedUserLimits(t, s)
		return s
	})
}

// NATIVE platform pair rest-query-projection/org.tsv:94,101 query/queryAll 67.0
func TestUnnamedPlatformImportsAfterRestart(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	var rows []storage.FixtureRecord
	for _, id := range []storage.ID{"005000000000031", "005000000000032"} {
		rows = append(rows, storage.FixtureRecord{ID: id, Fields: map[string]storage.Value{
			"UserType": storage.StringValue("AutomatedProcess"),
		}})
	}
	s := restartWithPlatformRows(t, org, rows...)
	const q = "SELECT Name, Profile.Name FROM User WHERE UserType='AutomatedProcess' ORDER BY Name"
	for _, route := range []string{"query", "queryAll"} {
		got := neighborRESTQueryRows(t, s, "/services/data/v67.0", route, q)
		if len(got) != 2 || got[0]["Name"] != "Automated Process" || got[1]["Name"] != "Data.com Clean" {
			t.Errorf("%s returned %d rows instead of the platform pair", route, len(got))
		}
		for _, user := range got {
			if p, ok := user["Profile"]; !ok || p != nil {
				t.Error("expected null profile relationship")
			}
		}
	}
	for _, row := range rows {
		saved := s.Org.Objects["User"].Records[row.ID]
		if saved.ID != row.ID || saved.Fields["Name"].String != "" || saved.Fields["Alias"].String != "" {
			t.Error("lost or relabeled an unidentified import")
		}
	}
}

func TestFixtureProcessLoginAfterReset(t *testing.T) {
	for _, mode := range []string{"merge", "replace"} {
		t.Run(mode, func(t *testing.T) {
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			s := New(&org)
			defer s.Close()
			const process = "005000000000032"
			postImportedRows(t, s, mode, storage.FixtureObject{Name: "User", Records: []storage.FixtureRecord{
				importedPlatformRow(process, "Automated Process"),
			}})
			resetImportedUserLimits(t, s)
			const path = "/services/data/v67.0"
			users := neighborRESTQueryRows(t, s, path, "query", "SELECT Id FROM User WHERE UserType='AutomatedProcess'")
			logins := neighborRESTQueryRows(t, s, path, "query", "SELECT UserId FROM UserLogin")
			found := false
			for _, login := range logins {
				id, _ := login["UserId"].(string)
				if !storage.IDsEqual(storage.ID(id), process) {
					continue
				}
				for _, user := range users {
					key, _ := user["Id"].(string)
					found = found || storage.IDsEqual(storage.ID(key), process)
				}
			}
			if !found {
				t.Error("generated login does not reference the imported event principal")
			}
			if _, ok := s.Org.Objects["User"].Records[process].GetField("ProfileId"); ok {
				t.Error("login repair filled an omitted field in the fixture")
			}
		})
	}
}
