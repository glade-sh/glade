package gladecli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Object API names are case-insensitive with one canonical spelling, so
// storage keeps BusinessLicenseApplication under one key. Each case enters
// state through a storage boundary (database open, snapshot restore, project
// build, fixture import, shape or schema refresh) and then reads one key.
func TestBusinessLicenseApplicationCanonicalKey(t *testing.T) {
	const (
		name        = "BusinessLicenseApplication"
		projectName = "businesslicenseapplication"
		savedID     = storage.ID("0f0000000000001")
		noteField   = `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ProjectNote__c</fullName><label>Project Note</label><type>Text</type><length>80</length></CustomField>`
		ruleXML     = `<DuplicateRule xmlns="http://soap.sforce.com/2006/04/metadata"><isActive>true</isActive><actionOnInsert>Block</actionOnInsert></DuplicateRule>`
	)
	projectField := func(t *testing.T, root, object string) {
		t.Helper()
		writeTestFile(t, filepath.Join(root, "force-app/main/default/objects", object, "fields/ProjectNote__c.field-meta.xml"), noteField)
	}
	load := func(t *testing.T, path string) storage.OrgState {
		t.Helper()
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		org, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		return org
	}
	// requireOneKey fails when any definition or cursor uses another spelling.
	requireOneKey := func(t *testing.T, org storage.OrgState) {
		t.Helper()
		for key := range org.Objects {
			if key != name && strings.EqualFold(key, name) {
				t.Fatalf("object stored under a second key %s", key)
			}
		}
		for key := range org.IDSequences {
			if key != name && strings.EqualFold(key, name) {
				t.Fatalf("ID cursor stored under a second key %s", key)
			}
		}
		for id, record := range org.Objects[name].Records {
			if record.Object != name {
				t.Fatalf("row %s names object %s", id, record.Object)
			}
		}
	}
	// saveLegacy writes the database an older release left behind: the
	// project definition under its source spelling, and optionally catalog
	// state under the canonical key.
	saveLegacy := func(t *testing.T, root, path string, edit func(org *storage.OrgState, catalog *storage.ObjectState) bool) {
		t.Helper()
		store, org, err := openDBStore(nil, path, root)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		installed := org.Objects[name]
		installed.Definition.APIName = projectName
		for i := range installed.Definition.DuplicateRules {
			installed.Definition.DuplicateRules[i].ProjectSourceOwned = false
		}
		delete(org.Objects, name)
		org.Objects[projectName] = installed
		baseline := storage.NewOrgState()
		storage.EnsureStandardObject(&baseline, name)
		catalog := baseline.Objects[name]
		if edit(&org, &catalog) {
			org.Objects[name] = catalog
		}
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
	}
	nextID := func(t *testing.T, org storage.OrgState, after uint64) storage.ID {
		t.Helper()
		generator := storage.NewIDGenerator(map[string]string{name: org.Objects[name].Definition.KeyPrefix})
		generator.Sequences[name] = after
		id, err := generator.Next(name)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	standalone := func(t *testing.T, seeds ...string) string {
		t.Helper()
		root := t.TempDir()
		t.Chdir(root)
		path := filepath.Join(root, "org.sqlite")
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Save(storageBaseline()); err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		for i, seed := range seeds {
			file := filepath.Join(root, "seed"+string(rune('a'+i))+".json")
			writeTestFile(t, file, seed)
			if err := runDB(t.Context(), []string{"seed", "--db", path, file}, io.Discard, io.Discard); err != nil {
				t.Fatal(err)
			}
		}
		return path
	}
	describes := func(t *testing.T, path string) {
		t.Helper()
		const body = "System.assertNotEquals(null, Schema.getGlobalDescribe().get('BusinessLicenseApplication'));"
		if err := runExec(t.Context(), []string{"--db", path, "--dry-run", "--json", body}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name string
		run  func(t *testing.T)
	}{
		{"legacy rows under the canonical key beside a lowercase project definition", func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			projectField(t, root, projectName)
			path := filepath.Join(root, "org.sqlite")
			saveLegacy(t, root, path, func(_ *storage.OrgState, catalog *storage.ObjectState) bool {
				catalog.PutRecord(savedID, storage.Record{ID: savedID, Object: name})
				return true
			})
			run := dbUpgradeRunner(t, root, path)
			for range 2 {
				var result struct{ Records []struct{ ID string } }
				decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id, ProjectNote__c FROM "+name), "db query", &result)
				if len(result.Records) != 1 || result.Records[0].ID != string(savedID) {
					t.Fatalf("query lost the legacy row: %+v", result)
				}
			}
			store, org, err := openDBStore(nil, path, root)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			requireOneKey(t, org)
			if _, installed := org.Objects[name].Definition.Fields["ProjectNote__c"]; !installed {
				t.Fatal("the merged object lost the project field")
			}
			engine := dml.NewEngine(&org)
			results := engine.Delete([]storage.Record{{ID: savedID, Object: name}})
			if len(results) != 1 || !results[0].Success {
				t.Fatalf("DML could not reach the legacy row: %+v", results)
			}
		}},
		{"canonical cursor at 42 then seed", func(t *testing.T) {
			for _, source := range []string{"saved", "imported"} {
				t.Run(source, func(t *testing.T) {
					root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
					projectField(t, root, projectName)
					path := filepath.Join(root, "org.sqlite")
					saveLegacy(t, root, path, func(org *storage.OrgState, _ *storage.ObjectState) bool {
						if source == "saved" {
							org.IDSequences[name] = 42
						}
						org.IDSequences[projectName] = 7
						return false
					})
					seed := filepath.Join(root, "seed.json")
					cursor := ""
					if source == "imported" {
						cursor = `"idSequences":{"` + name + `":42},`
					}
					writeTestFile(t, seed, `{`+cursor+`"objects":[{"name":"`+name+`","records":[{}]}]}`)
					dbUpgradeRunner(t, root, path)("seed", seed)
					org := load(t, path)
					requireOneKey(t, org)
					// A saved cursor continues. An imported cursor is a floor
					// applied after allocation, as for every other object.
					wantSlot, wantCursor := uint64(43), uint64(43)
					if source == "imported" {
						wantSlot, wantCursor = 8, 42
					}
					if got := org.IDSequences[name]; got != wantCursor {
						t.Fatalf("ID cursor = %d, want %d", got, wantCursor)
					}
					if _, exists := org.Objects[name].Records[nextID(t, org, wantSlot-1)]; !exists || len(org.Objects[name].Records) != 1 {
						t.Fatalf("seed did not allocate slot %d: %v", wantSlot, org.Objects[name].Records)
					}
				})
			}
		}},
		{"deleted legacy duplicate rule then refresh", func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			projectField(t, root, projectName)
			rule := filepath.Join(root, "force-app/main/default/duplicateRules", name+".LegacyRule.duplicateRule-meta.xml")
			writeTestFile(t, rule, ruleXML)
			path := filepath.Join(root, "org.sqlite")
			saveLegacy(t, root, path, func(org *storage.OrgState, _ *storage.ObjectState) bool {
				rules := org.Objects[projectName].Definition.DuplicateRules
				if len(rules) != 1 || rules[0].ID == "" || rules[0].ProjectSourceOwned {
					t.Fatalf("expected one legacy project rule with a setup record: %+v", rules)
				}
				return false
			})
			if err := os.Remove(rule); err != nil {
				t.Fatal(err)
			}
			projectField(t, root, "Account")
			store, org, err := openDBStore(nil, path, root)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			requireOneKey(t, org)
			if rules := org.Objects[name].Definition.DuplicateRules; len(rules) != 0 {
				t.Fatalf("refresh kept the deleted legacy rule: %+v", rules)
			}
		}},
		{"Health Cloud project with a Flow-materialized application then a metadata add", func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [HealthCloudAddOn]\n")
			source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
			if err != nil {
				t.Fatal(err)
			}
			flow := strings.Replace(string(source), "<object>Account</object>", "<object>"+name+"</object>", 1)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Application_Check.flow-meta.xml"), flow)
			path := filepath.Join(root, "org.sqlite")
			check := func(available bool) {
				t.Helper()
				store, org, err := openDBStore(nil, path, root)
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				saved, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				for _, state := range []storage.OrgState{org, saved} {
					requireOneKey(t, state)
					if got := state.AllowsStandardObject(name); got != available {
						t.Fatalf("application availability = %t, want %t", got, available)
					}
					if len(state.Objects[name].Definition.FlowRules) == 0 {
						t.Fatal("refresh discarded the Flow on the application")
					}
				}
			}
			fingerprint := func() string {
				t.Helper()
				_, binding, _, err := projectOrgAndDBBinding(root)
				if err != nil {
					t.Fatal(err)
				}
				return binding.SchemaFingerprint
			}
			check(false)
			before := fingerprint()
			projectField(t, root, "Account")
			if fingerprint() == before {
				t.Fatal("the added field did not change the schema fingerprint")
			}
			check(false)
			projectField(t, root, projectName)
			check(true)
			if _, installed := load(t, path).Objects[name].Definition.Fields["ProjectNote__c"]; !installed {
				t.Fatal("refresh did not install the declared application field")
			}
		}},
		{"standalone seeded application with MultiCurrency", func(t *testing.T) {
			path := standalone(t, `{"org":{"features":["MultiCurrency"]},"objects":[{"name":"`+name+`","records":[{"id":"`+string(savedID)+`"}]}]}`)
			describes(t, path)
			org := load(t, path)
			requireOneKey(t, org)
			if _, exists := org.Objects[name].Records[savedID]; !exists {
				t.Fatal("seed lost the application row")
			}
		}},
		{"spread shaped only by EnableSetPasswordInApi", func(t *testing.T) {
			org := storage.NewOrgState()
			org.OrgID = storage.DefaultOrgID
			org.EnableStandardSpreadSource()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, "EnableSetPasswordInApi"})
			if org.AllowsStandardObject(name) {
				t.Fatal("an unrelated feature exposed the application to routes")
			}
			before := len(org.Objects)
			if definition, ok := storage.StandardSpreadObjectDefinition(&org, name); !ok || definition.APIName != name {
				t.Fatalf("spread read returned %q, %t for the retained catalog definition", definition.APIName, ok)
			}
			if len(org.Objects) != before {
				t.Fatal("spread read changed the catalog inventory")
			}
			requireOneKey(t, org)
		}},
		{"refresh preserving canonical rows", func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			path := filepath.Join(root, "org.sqlite")
			run := dbUpgradeRunner(t, root, path)
			seed := filepath.Join(root, "seed.json")
			writeTestFile(t, seed, `{"objects":[{"name":"`+name+`","records":[{"id":"`+string(savedID)+`"}]}]}`)
			run("seed", seed)
			// The project then declares the object under another spelling.
			projectField(t, root, projectName)
			run("inspect")
			for _, reopen := range []func() storage.OrgState{
				func() storage.OrgState { return load(t, path) },
				func() storage.OrgState {
					store, org, err := openDBStore(nil, path, root)
					if err != nil {
						t.Fatal(err)
					}
					defer store.Close()
					return org
				},
			} {
				org := reopen()
				requireOneKey(t, org)
				if _, exists := org.Objects[name].Records[savedID]; !exists {
					t.Fatal("refresh dropped the saved row")
				}
				if _, installed := org.Objects[name].Definition.Fields["ProjectNote__c"]; !installed {
					t.Fatal("refresh did not install the project field")
				}
			}
		}},
		{"last row deleted with the cursor present", func(t *testing.T) {
			root := execStandardOrgProject(t, "org:\n  features: [PublicSectorAccess]\n")
			projectField(t, root, projectName)
			path := filepath.Join(root, "org.sqlite")
			saveLegacy(t, root, path, func(org *storage.OrgState, catalog *storage.ObjectState) bool {
				catalog.PutRecord(savedID, storage.Record{ID: savedID, Object: name})
				org.IDSequences[name] = 42
				return true
			})
			store, org, err := openDBStore(nil, path, root)
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			before := org.Clone()
			engine := dml.NewEngine(&org)
			if results := engine.Delete([]storage.Record{{ID: savedID, Object: name}}); len(results) != 1 || !results[0].Success {
				t.Fatalf("delete of the last row failed: %+v", results)
			}
			resolved, ok := storage.ResolveObjectName(org, name)
			if !ok || resolved != name || org.IDSequences[resolved] != 42 {
				t.Fatalf("lookup after the last delete = %q with cursor %d, want %s at 42", resolved, org.IDSequences[resolved], name)
			}
			// DML allocates from the cursor of the key it resolves.
			engine = dml.NewEngine(&org)
			if _, err := engine.IDs.Next(resolved); err != nil || engine.IDs.Sequences[resolved] != 43 {
				t.Fatalf("DML cursor after the last delete = %d, %v, want 43", engine.IDs.Sequences[resolved], err)
			}
			org.IDSequences[resolved] = engine.IDs.Sequences[resolved]
			if err := store.SaveDelta(before, org); err != nil {
				t.Fatalf("delta save after the key migration: %v", err)
			}
			requireOneKey(t, load(t, path))
		}},
		{"empty seeded application definition then HealthCloudAddOn", func(t *testing.T) {
			path := standalone(t,
				`{"objects":[{"name":"`+name+`","records":[]}]}`,
				`{"org":{"features":["HealthCloudAddOn"]}}`)
			org := load(t, path)
			requireOneKey(t, org)
			if _, exists := org.Objects[name]; !exists {
				t.Fatal("the feature-only fixture deleted the seeded definition")
			}
			describes(t, path)
		}},
		{"spread retaining only the lowercase definition", func(t *testing.T) {
			legacy := func() storage.OrgState {
				org := storage.NewOrgState()
				org.OrgID = storage.DefaultOrgID
				org.Objects[projectName] = storage.ObjectState{
					Definition: storage.ObjectDefinition{
						APIName: projectName,
						Fields:  map[string]storage.Field{"ProjectNote__c": {APIName: "ProjectNote__c", Type: storage.FieldString}},
					},
					Records: map[storage.ID]storage.Record{},
				}
				org.EnableStandardSpreadSource()
				return org
			}
			check := func(t *testing.T, org storage.OrgState) {
				t.Helper()
				requireOneKey(t, org)
				for _, spelling := range []string{name, projectName} {
					if resolved, ok := storage.ResolveObjectName(org, spelling); !ok || resolved != name {
						t.Fatalf("lookup of %s = %q, want %s", spelling, resolved, name)
					}
				}
				// Readers of the completed spread take an installed object
				// from the org, and it is the project definition.
				if _, installed := org.Objects[name].Definition.Fields["ProjectNote__c"]; !installed {
					t.Fatal("the spread holds catalog schema in place of the installed definition")
				}
				if _, owed := storage.LazyStandardObjectName(&org, name); owed {
					t.Fatal("the spread still owes a catalog definition")
				}
			}
			t.Run("shape refresh", func(t *testing.T) {
				org := legacy()
				storage.ApplyProjectOrgShape(&org, []string{"PublicSectorAccess"})
				check(t, org)
			})
			t.Run("snapshot restore", func(t *testing.T) {
				data, err := json.Marshal(legacy())
				if err != nil {
					t.Fatal(err)
				}
				var org storage.OrgState
				if err := json.Unmarshal(data, &org); err != nil {
					t.Fatal(err)
				}
				check(t, org)
			})
		}},
	} {
		t.Run(tc.name, tc.run)
	}
}
