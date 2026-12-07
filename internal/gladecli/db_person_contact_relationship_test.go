package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestRunDBPersonContactRelationshipMatchesBase(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [PersonAccounts]\n")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), "public class Probe {}")
	dbPath := filepath.Join(root, "org.sqlite")
	var stderr bytes.Buffer
	if code := Run(context.Background(), []string{"db", "inspect", "--project", root, "--db", dbPath}, &bytes.Buffer{}, &stderr); code != 0 {
		t.Fatalf("db inspect exit code = %d: %s", code, stderr.String())
	}
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}

	// The base applies PersonAccounts once and writes two entries. A second
	// shape pass for permission seeding must not add another entry.
	const want = 2
	count := 0
	for _, relation := range org.Objects["Account"].Definition.Relations {
		if relation.Field == "PersonContactId" && relation.ParentRelationship == "PersonContact" {
			count++
		}
	}
	if count != want {
		t.Errorf("persisted Account.PersonContact relationship count = %d, want %d", count, want)
	}

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/lightning/wire/createRecord", strings.NewReader(`{"apiName":"Account","fields":{"Name":"Probe"}}`))
	server.New(&org).ServeHTTP(response, request)
	var envelope struct {
		Data *struct {
			Relationships []struct {
				Field string `json:"field"`
			} `json:"childRelationships"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); response.Code != http.StatusOK || err != nil || envelope.Data == nil {
		t.Fatalf("LDS createRecord response = %d: %s (%v)", response.Code, response.Body.String(), err)
	}
	count = 0
	for _, relation := range envelope.Data.Relationships {
		if relation.Field == "PersonContactId" {
			count++
		}
	}
	if count != want {
		t.Errorf("LDS Account.PersonContact relationship count = %d, want %d", count, want)
	}
}
