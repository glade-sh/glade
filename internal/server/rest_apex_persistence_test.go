package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestApexRestCreatedParentChildNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "rest_created_parent_child")
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tsv := csv.NewReader(f)
	tsv.Comma = '\t'
	rows, err := tsv.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	const class = "ProbeCreateEndpoint"
	source, err := os.ReadFile(filepath.Join(fixture, "project", "force-app", "main", "default", "classes", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"Parent row A", "Parent row B"}
	cases := []string{"restFirst", "restSecond"}
	for _, version := range []string{"62.0", "67.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			store, reader, org, post := setupApexRestPersistenceRoute(t, version, class, "/services/apexrest/SyntheticCreate/", string(source))
			for i, name := range names {
				var wantStatus int
				var wantNames []string
				for _, row := range rows {
					if row[0] != version || row[1] != cases[i] {
						continue
					}
					status, err := strconv.Atoi(row[2])
					if err != nil {
						t.Fatal(err)
					}
					wantStatus = status
					for j, key := range []string{"A", "B"} {
						if strings.Contains(row[3], "|"+key+"=1,1|") {
							wantNames = append(wantNames, names[j])
						}
					}
					break
				}
				if wantStatus == 0 || len(wantNames) != i+1 {
					t.Fatalf("missing native result for %s at %s", cases[i], version)
				}
				body, err := json.Marshal(map[string]string{"name": name})
				if err != nil {
					t.Fatal(err)
				}
				rec := post(string(body))
				if rec.Code != wantStatus {
					t.Fatalf("POST %q = HTTP %d, native HTTP %d: %s", name, rec.Code, wantStatus, rec.Body.String())
				}
				persisted, err := reader.Load()
				if err != nil {
					t.Fatal(err)
				}
				assertApexRestCreatedPairs(t, persisted, wantNames)
			}

			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			assertSalesforceError(t, post(`{"name":"Uncommitted parent"}`), http.StatusInternalServerError, "SERVER_ERROR", "")
			assertApexRestCreatedPairs(t, *org, names)
			persisted, err := reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			assertApexRestCreatedPairs(t, persisted, names)
		})
	}
}

func TestApexRestDispatchPreservesIndependentSQLiteUpdate(t *testing.T) {
	_, reader, _, post := setupApexRestPersistence(t, "67.0")
	if rec := post("Original parent"); rec.Code != http.StatusCreated {
		t.Fatalf("seed POST = HTTP %d: %s", rec.Code, rec.Body.String())
	}

	before, err := reader.Load()
	if err != nil {
		t.Fatal(err)
	}
	after := before.Clone()
	accounts := after.Objects["Account"]
	const renamed = "Independently renamed parent"
	for id, record := range accounts.Records {
		record.Fields["Name"] = storage.StringValue(renamed)
		accounts.PutRecord(id, record)
	}
	after.Objects["Account"] = accounts
	if err := reader.SaveDelta(before, after); err != nil {
		t.Fatal(err)
	}

	const created = "New parent"
	if rec := post(created); rec.Code != http.StatusCreated {
		t.Fatalf("POST after external update = HTTP %d: %s", rec.Code, rec.Body.String())
	}
	persisted, err := reader.Load()
	if err != nil {
		t.Fatal(err)
	}
	assertApexRestCreatedPairs(t, persisted, []string{renamed, created})
}

func TestApexRestDispatchRejectsIndependentlyDeletedParent(t *testing.T) {
	for _, deletion := range []string{"hard", "soft"} {
		t.Run(deletion, func(t *testing.T) {
			_, reader, _, post := setupApexRestPersistence(t, "67.0")
			if rec := post("Existing parent"); rec.Code != http.StatusCreated {
				t.Fatalf("seed POST = HTTP %d: %s", rec.Code, rec.Body.String())
			}
			before, err := reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			after := before.Clone()
			accounts := after.Objects["Account"]
			var parentID storage.ID
			for id, parent := range accounts.Records {
				parentID = id
				if deletion == "hard" {
					accounts.DeleteRecord(id)
				} else {
					parent.System.IsDeleted = true
					accounts.PutRecord(id, parent)
				}
			}
			after.Objects["Account"] = accounts
			if err := reader.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}

			assertSalesforceError(t, post(string(parentID)+"/child"), http.StatusInternalServerError, "SERVER_ERROR", "concurrent SQLite write")
			persisted, err := reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			if !persisted.PersistedFieldsIdentical(after) {
				t.Fatal("rejected child POST changed independently persisted state")
			}
		})
	}
}

func TestApexRestDispatchRecoversFromIndependentSQLiteInsert(t *testing.T) {
	for _, tc := range []struct {
		name         string
		saveSequence bool
		longID       bool
	}{
		{name: "with saved sequence", saveSequence: true},
		{name: "without saved sequence"},
		{name: "imported 18-character ID", longID: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, reader, org, post := setupApexRestPersistence(t, "67.0")
			before, err := reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			after := before.Clone()
			generator := storage.NewRuntimeIDGeneratorForOrg(&after)
			id, err := generator.Next("Account")
			if err != nil {
				t.Fatal(err)
			}
			if tc.longID {
				id = storage.ID(storage.ID18(string(id)))
			}
			accounts := after.Objects["Account"]
			accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
				"Name": storage.StringValue("Independent parent"),
			}})
			after.Objects["Account"] = accounts
			if tc.saveSequence {
				after.IDSequences["Account"] = generator.Sequences["Account"]
			}
			if err := reader.SaveDelta(before, after); err != nil {
				t.Fatal(err)
			}

			assertSalesforceError(t, post("Conflicting parent"), http.StatusInternalServerError, "SERVER_ERROR", "concurrent SQLite write")
			if len(org.Objects["Contact"].Records) != 0 || org.IDSequences["Contact"] != 0 {
				t.Fatal("failed POST published its child or consumed a child ID")
			}
			persisted, err := reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			if !persisted.PersistedFieldsIdentical(after) {
				t.Fatal("failed POST changed independently persisted state")
			}

			if rec := post("New parent"); rec.Code != http.StatusCreated {
				t.Fatalf("POST after collision = HTTP %d: %s", rec.Code, rec.Body.String())
			}
			persisted, err = reader.Load()
			if err != nil {
				t.Fatal(err)
			}
			accounts = persisted.Objects["Account"]
			if got := accounts.Records[id].Fields["Name"].String; got != "Independent parent" {
				t.Fatalf("independent Account Name = %q", got)
			}
			accounts.DeleteRecord(id)
			persisted.Objects["Account"] = accounts
			assertApexRestCreatedPairs(t, persisted, []string{"New parent"})
		})
	}
}

func setupApexRestPersistence(t *testing.T, version string) (*storage.SQLiteStore, *storage.SQLiteStore, *storage.OrgState, func(string) *httptest.ResponseRecorder) {
	t.Helper()
	return setupApexRestPersistenceRoute(t, version, "CreateRows", "/services/apexrest/CreateRows/", `@RestResource(urlMapping='/CreateRows/*')
global class CreateRows {
    @HttpPost
    global static void create() {
        String name = RestContext.request.requestBody.toString();
        Id parentId;
        if (name.endsWith('/child')) {
            Id requestedId = (Id) name.substringBefore('/');
            Account parent = [SELECT Id FROM Account WHERE Id = :requestedId];
            parentId = parent.Id;
        } else {
            Account parent = new Account(Name = name);
            insert parent;
            parentId = parent.Id;
        }
        insert new Contact(LastName = 'Child row', AccountId = parentId);
        RestContext.response.statusCode = 201;
    }
}`)
}

func setupApexRestPersistenceRoute(t *testing.T, version, class, route, source string) (*storage.SQLiteStore, *storage.SQLiteStore, *storage.OrgState, func(string) *httptest.ResponseRecorder) {
	t.Helper()
	root := t.TempDir()
	writeLightningFixtureFile(t, filepath.Join(root, "sfdx-project.json"),
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+version+`"}`)
	classPath := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeLightningFixtureFile(t, classPath, source)
	writeLightningFixtureFile(t, classPath+"-meta.xml",
		`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+version+`</apiVersion><status>Active</status></ApexClass>`)
	proj, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(t.TempDir(), "glade.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	org := testOrg()
	org.APIVersion = version
	addContactChildForCompositeTreeTest(&org)
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	handler := NewWithStore(&org, store)
	handler.SetProjectIndex(typesys.Build(proj, schema.Schema{}))

	reader, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reader.Close() })
	post := func(name string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, route, strings.NewReader(name))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(rec, req)
		return rec
	}
	return store, reader, &org, post
}

func assertApexRestCreatedPairs(t *testing.T, org storage.OrgState, names []string) {
	t.Helper()
	accounts := org.Objects["Account"].Records
	contacts := org.Objects["Contact"].Records
	if len(accounts) != len(names) || len(contacts) != len(names) {
		t.Fatalf("got %d Accounts and %d Contacts, want %d of each", len(accounts), len(contacts), len(names))
	}
	children := make(map[storage.ID]int)
	for _, contact := range contacts {
		if got := contact.Fields["LastName"].String; got != "Child row" {
			t.Fatalf("Contact LastName = %q, want Child row", got)
		}
		children[contact.Fields["AccountId"].ID]++
	}
	parents := make(map[string]int)
	for id, account := range accounts {
		name := account.Fields["Name"].String
		parents[name]++
		if got := children[id]; got != 1 {
			t.Fatalf("Account %q has %d linked Contacts, want 1", name, got)
		}
	}
	for _, name := range names {
		if got := parents[name]; got != 1 {
			t.Fatalf("got %d Accounts named %q, want 1", got, name)
		}
	}
}
