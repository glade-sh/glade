package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dbmanager"
	"github.com/glade-sh/glade/internal/storage"
)

func TestDBManagerFileFieldRoundTrip(t *testing.T) {
	org := dbManagerTestOrg()
	const id = "001000000000001"
	const field = "Data__c"
	path := serverTestDataPath + "/glade/db-manager/objects/Account/records/" + id
	raw := strings.Repeat("\x00\xffaGk=\r\n", 1<<15)
	accounts := org.Objects["Account"]
	accounts.Definition.Fields[field] = storage.Field{APIName: field, Type: storage.FieldBlob}
	accounts.Records[id].Fields[field] = storage.BlobValue(raw)
	server := New(&org)
	defer server.Close()
	response := httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	var row dbmanager.RecordRow
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &row) != nil {
		t.Fatalf("read HTTP %d", response.Code)
	}
	body, err := json.Marshal(dbmanager.MutationPayload{Fields: map[string]dbmanager.FieldInput{field: {Value: row.Fields[field]}}})
	if err != nil {
		t.Fatal(err)
	}
	update := httptest.NewRecorder()
	server.ServeHTTP(update, httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(body)))
	if update.Code != http.StatusOK {
		t.Fatalf("edit HTTP %d", update.Code)
	}
	got := org.Objects["Account"].Records[id].Fields[field]
	if got.Kind != storage.ValueBlob || got.String != raw {
		t.Errorf("editor changed file bytes from %d to %d", len(raw), len(got.String))
	}
}

func TestDBManagerBinaryEditorScript(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is required for the editor script: %v", err)
	}
	app, err := dbmanager.Assets.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source, _, found := strings.Cut(string(app), "boot().catch(")
	if !found {
		t.Fatal("cannot isolate the editor from startup")
	}
	script := `const document={getElementById:()=>({dataset:{},addEventListener(){}})};` + source + `
const field = {name:"Data__c", control:"textarea"};
for (const encoded of [true,false]) {
    const value = encoded ? {base64:"/wCA"} : "aGk=";
    const html = renderFieldControl(field,value,true);
    const encoding = html.includes('data-encoding="base64"') ? 'base64' : '';
    const element = {value:html.match(/<textarea[^>]*>([^<]*)<\/textarea>/)[1],dataset:{encoding}};
    const row = {dataset:{dirty:"true"},querySelector:()=>element};
    const payload = fieldInputPayload(field,row);
    if (JSON.stringify(payload.value)!==JSON.stringify(value)) throw new Error("file editor changed the field");
    if (encoded && !html.includes("File bytes (base64)")) throw new Error("missing encoding label");
}`
	if out, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("editor: %v %s", err, out)
	}
}
