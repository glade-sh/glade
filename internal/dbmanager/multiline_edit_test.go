package dbmanager

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMultilineFieldEdit(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is required for the editor script: %v", err)
	}
	app, err := Assets.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source, _, ok := strings.Cut(string(app), "boot().catch(")
	if !ok {
		t.Fatal("missing editor startup")
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.EnsureStandardObject(&org, "Account")
	const id = "001000000000001"
	const original = "a\nb"
	accounts := org.Objects["Account"]
	accounts.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Local"), "Description": storage.StringValue(original),
	}})
	org.Objects["Account"] = accounts
	manager := New(&org)
	detail, err := manager.ObjectDetail("Account")
	if err != nil {
		t.Fatal(err)
	}
	row, err := manager.RecordDetail("Account", id)
	if err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal([]any{detail.Fields, row.Fields["Description"]})
	if err != nil {
		t.Fatal(err)
	}
	script := `const document={getElementById:()=>({dataset:{},addEventListener(){}})};` + source + `
const [fields,original]=` + string(input) + `;
const field=fields.find(f=>f.name==="Description");
function append(field, text) {
    const html=renderFieldControl(field,text,true);
    const encoding=html.match(/data-encoding="([^"]+)"/)?.[1] || "";
    const area=html.match(/<textarea[^>]*>([^<]*)<\/textarea>/);
    const initial=area ? area[1].replace(/\r\n?/g,"\n").replace(/^\n/,"").replace(/\0/g,"\ufffd")
        : html.match(/value="([^"]*)"/)[1].replace(/[\r\n]/g,"");
    const element={value:initial+"c",dataset:{encoding}};
    return fieldInputPayload(field,{dataset:{dirty:"true"},querySelector:()=>element});
}
for (const text of [original,"\nfirst","a\r\nb","a\0b","a\\r\nb"]) {
    if (append({name:"Note",control:"text"},text).value!==text+"c") throw new Error("lost imported text");
}
process.stdout.write(JSON.stringify({fields:{Description:append(field,original)}}));`
	out, err := exec.Command(node, "-e", script).CombinedOutput()
	if err != nil {
		t.Fatalf("editor: %v %s", err, out)
	}
	var update MutationPayload
	if err := json.Unmarshal(out, &update); err != nil {
		t.Fatal(err)
	}
	if result := manager.UpdateRecord("Account", id, update); !result.Success {
		t.Fatalf("save: %s", result.StatusCode)
	}
	if got := org.Objects["Account"].Records[id].Fields["Description"].String; got != original+"c" {
		t.Errorf("edit stored %q", got)
	}
}

func TestMultilineFieldControls(t *testing.T) {
	for _, tc := range []struct {
		field storage.Field
		want  string
	}{
		{storage.Field{Type: storage.FieldString, DisplayType: "TextArea"}, "textarea"},
		{storage.Field{Type: storage.FieldString, LongTextArea: true}, "textarea"},
		{storage.Field{Type: storage.FieldString, DisplayType: "TEXTAREA", Createable: storage.BoolFlag(false), Updateable: storage.BoolFlag(false)}, "readonly"},
		{storage.Field{Type: storage.FieldString}, "text"},
	} {
		if got := fieldControl("Note__c", tc.field); got != tc.want {
			t.Errorf("control %s, want %s", got, tc.want)
		}
	}
}
