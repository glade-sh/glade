package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func importedPlatformRow(id storage.ID, name string) storage.FixtureRecord {
	return storage.FixtureRecord{ID: id, Fields: map[string]storage.Value{
		"Name": storage.StringValue(name), "UserType": storage.StringValue("AutomatedProcess"),
	}}
}

func restartWithPlatformRows(t *testing.T, org storage.OrgState, rows ...storage.FixtureRecord) *Server {
	t.Helper()
	f := storage.NewFixture()
	f.Objects = []storage.FixtureObject{{Name: "User", Records: rows}}
	if err := storage.ApplyFixture(&org, f); err != nil {
		t.Fatal(err)
	}
	storage.EnsureDeterministicPlatformData(&org)
	return reopenPlatformStore(t, org)
}

func reopenPlatformStore(t *testing.T, org storage.OrgState) *Server {
	t.Helper()
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "restart.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&loaded, store)
	t.Cleanup(func() { s.Close() })
	return s
}

// NATIVE event principal test-late-jobs/org.tsv:75-76 istest 50.0,58.0,59.0,62.0,67.0,68.0
// NATIVE subscriber type event_trigger_exceptions_c4/anonymous.tsv:2-3 anonymous 62.0,67.0
func TestEventPrincipalAfterUserImport(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../apextest/testdata/conformance/event_trigger_exceptions_c4/project")); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/triggers/C4EvtTrig.trigger"), `
trigger C4EvtTrig on C4Evt__e (after insert) {
    insert new Account(Name=UserInfo.getName());
}`)
	for _, tier := range []string{"interpreter", "bound"} {
		t.Run(tier, func(t *testing.T) {
			defer vm.SetBoundTier(tier == "bound")()
			for _, api := range []string{"62.0", "67.0"} {
				for _, pair := range []bool{false, true} {
					label := "other"
					rows := []storage.FixtureRecord{importedPlatformRow("005000000000031", "Data.com Clean")}
					if pair {
						label = "both"
						rows = append(rows, importedPlatformRow("005000000000032", "Automated Process"))
					}
					t.Run(api+"/"+label, func(t *testing.T) {
						base := toolingEventSubscriberServer(t, root, api)
						defer base.Close()
						s := restartWithPlatformRows(t, *base.Org, rows...)
						if err := s.SetProjectIndex(*base.Index); err != nil {
							t.Fatal(err)
						}
						requireRecordProbeAnonymousSuccess(t, s, api, "EventBus.publish(new C4Evt__e(Note__c='check'));")
						accounts := s.Org.Objects["Account"].Records
						if len(accounts) != 1 {
							t.Fatalf("got %d subscriber writes", len(accounts))
						}
						for _, r := range accounts {
							if r.Fields["Name"].String != "Automated Process" {
								t.Error("event ran under the wrong principal")
							}
						}
					})
				}
			}
		})
	}
}

// NATIVE automated users rest-query-projection/org.tsv:66,73,80,87,94,101,108,115 query/queryAll 65.0-68.0
func TestReopenPlatformSeedFromPreviousOrg(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	// Earlier imports changed the org ID without rebinding the generated user.
	org.OrgID = storage.DefaultOrgID[:14] + "7"
	const imported = "005000000000032"
	f := storage.NewFixture()
	f.Objects = []storage.FixtureObject{{Name: "User", Records: []storage.FixtureRecord{importedPlatformRow(imported, "Automated Process")}}}
	if err := storage.ApplyFixture(&org, f); err != nil {
		t.Fatal(err)
	}
	// Open directly, without running the new platform seeder first.
	s := reopenPlatformStore(t, org)
	const query = "SELECT Name, Profile.Name FROM User WHERE UserType='AutomatedProcess' ORDER BY Name"
	for _, api := range []string{"65.0", "66.0", "67.0", "68.0"} {
		for _, route := range []string{"query", "queryAll"} {
			rows := neighborRESTQueryRows(t, s, "/services/data/v"+api, route, query)
			if len(rows) != 2 || rows[0]["Name"] != "Automated Process" || rows[1]["Name"] != "Data.com Clean" {
				t.Errorf("%s %s returned the wrong platform pair", api, route)
			}
		}
	}
}

// NATIVE profile IDs rest_api_version_routes/org.tsv:42-43,471,478 query/queryAll 65.0,68.0
func TestPartialPlatformProfilesAfterRestart(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	s := restartWithPlatformRows(t, org, importedPlatformRow("005000000000031", "Data.com Clean"), importedPlatformRow("005000000000032", "Automated Process"))
	const query = "SELECT ProfileId, Profile.Name FROM User WHERE UserType='AutomatedProcess'"
	for _, api := range []string{"65.0", "66.0", "67.0", "68.0"} {
		for _, route := range []string{"query", "queryAll"} {
			rows := neighborRESTQueryRows(t, s, "/services/data/v"+api, route, query)
			if len(rows) != 2 {
				t.Fatalf("got %d users", len(rows))
			}
			for _, row := range rows {
				id, _ := row["ProfileId"].(string)
				profile, ok := row["Profile"]
				if storage.ValidateID(storage.ID(id)) != nil || !ok || profile != nil {
					t.Errorf("%s %s missing profile ID or unexpected relationship", api, route)
				}
			}
		}
	}
}
