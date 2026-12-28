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

func TestDBManagerLargeTextFileUpdate(t *testing.T) {
	org := dbManagerTestOrg()
	storage.EnsureStandardObject(&org, "Attachment")
	const id = "00P000000000001"
	raw := strings.Repeat("a", 3_099_998) + "\r\n"
	files := org.Objects["Attachment"]
	files.PutRecord(id, storage.Record{ID: id, Object: "Attachment", Fields: map[string]storage.Value{
		"Name":     storage.StringValue("lines.txt"),
		"ParentId": storage.IDValue("001000000000001"),
		"Body":     storage.BlobValue(raw),
	}})
	org.Objects["Attachment"] = files
	s := New(&org)
	defer s.Close()
	path := serverTestDataPath + "/glade/db-manager/objects/Attachment/records/" + id
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var row dbmanager.RecordRow
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &row) != nil || row.Fields["Body"] == nil {
		t.Fatalf("read file HTTP %d", rec.Code)
	}
	payload, err := json.Marshal(dbmanager.MutationPayload{Fields: map[string]dbmanager.FieldInput{
		"Body": {State: "value", Value: row.Fields["Body"]},
	}})
	if err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(payload)))
	if rec.Code != 200 {
		t.Fatalf("edit file HTTP %d with %d request bytes", rec.Code, len(payload))
	}
	if got := org.Objects["Attachment"].Records[id].Fields["Body"].String; got != raw {
		t.Errorf("file changed: got %d bytes", len(got))
	}
}

func TestDBManagerTextFileEdit(t *testing.T) {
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
		t.Fatal("editor startup not found")
	}
	org := dbManagerTestOrg()
	storage.EnsureStandardObject(&org, "Attachment")
	const id = "00P000000000001"
	const original = "a\r\nb"
	fixture := storage.NewFixture()
	fixture.Objects = []storage.FixtureObject{{Name: "Attachment", Records: []storage.FixtureRecord{{
		ID: id, Fields: map[string]storage.Value{
			"Name":     storage.StringValue("lines.txt"),
			"ParentId": storage.IDValue("001000000000001"),
			"Body":     storage.StringValue(original),
		},
	}}}}
	if err := storage.ApplyFixture(&org, fixture); err != nil {
		t.Fatal(err)
	}
	manager := dbmanager.New(&org)
	row, err := manager.RecordDetail("Attachment", id)
	if err != nil {
		t.Fatal(err)
	}
	value, err := json.Marshal(row.Fields["Body"])
	if err != nil || row.Fields["Body"] != original {
		t.Fatal("string-backed file did not reach the editor intact")
	}
	script := `const document={getElementById:()=>({dataset:{},addEventListener(){}})};` + source + `
const field={name:"Body",control:"textarea"};
const stored = ` + string(value) + `;
for (const text of [stored,"\nstart","a\0b","a\\r\r\nb","aGk=","snow ☃"]) {
    const html=renderFieldControl(field,text,true);
    const encoding=html.match(/data-encoding="([^"]+)"/)?.[1] || "";
    // HTML input preprocessing and the first newline rule for textarea.
    const initial=html.match(/<textarea[^>]*>([^<]*)<\/textarea>/)[1]
        .replace(/\r\n?/g,"\n").replace(/^\n/,"").replace(/\0/g,"\ufffd");
    const element={value:initial+"c",dataset:{encoding}};
    const row={dataset:{dirty:"true"},querySelector:()=>element};
    const payload=fieldInputPayload(field,row);
    if (payload.value!==text+"c") throw new Error("existing file bytes changed: "+JSON.stringify(text));
    if (text===stored) process.stdout.write(JSON.stringify({fields:{Body:payload}}));
}`
	out, err := exec.Command(node, "-e", script).CombinedOutput()
	if err != nil {
		t.Fatalf("editor: %v %s", err, out)
	}
	var update dbmanager.MutationPayload
	if err := json.Unmarshal(out, &update); err != nil {
		t.Fatal(err)
	}
	if result := manager.UpdateRecord("Attachment", id, update); !result.Success {
		t.Fatalf("save: %s", result.StatusCode)
	}
	if got := org.Objects["Attachment"].Records[id].Fields["Body"]; got.String != original+"c" {
		t.Error("appending text changed the stored line ending")
	}
}
