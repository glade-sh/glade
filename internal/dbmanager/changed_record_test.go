package dbmanager

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// After a refusal the form shows what is saved now in every field that the user
// left alone, and keeps the others.
func TestChangedRecordRefreshesUntouchedFields(t *testing.T) {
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
	script := `
const row = (dirty) => ({dataset: {dirty}});
const rows = {Name: row("true"), Site: row(undefined), Phone: row(undefined)};
const page = {dataset: {generation: "7"}, addEventListener() {}, querySelector: (selector) => rows[selector.split('"')[1]]};
const document = {getElementById: () => page};
const window = {};
const location = {origin: "http://local"};
const saved = {id: "001000000000001", object: "Account", version: "2", fields: {Name: "theirs", Site: "<new>"}};
const fetch = async () => ({ok: true, text: async () => JSON.stringify(saved)});
` + source + `
const check = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
    const field = (name) => ({name, type: "string", control: "text", updateable: true});
    state.objectDetail = {name: "Account", fields: [field("Name"), field("Site"), field("Phone")]};
    state.editing = {mode: "edit", record: {id: saved.id, object: "Account", version: "1", fields: {Name: "stored", Site: "old", Phone: null}}};
    state.error = "Changed.";
    await showChangedRecord("Save");
    check(!rows.Name.outerHTML, "a typed value was replaced");
    check(rows.Site.outerHTML.includes('value="&lt;new&gt;"'), "an untouched field shows " + rows.Site.outerHTML);
    check(state.error.includes('Name is now "theirs"') && state.error.includes('Site is now "<new>"') && !state.error.includes("Phone"), state.error);
    check(state.fieldErrors.join() === "Name,Site", "marked " + state.fieldErrors);
    check(shownVersion(saved.id)["X-Glade-Record-Version"] === "2", "the next save does not follow the loaded state");
})().catch((error) => { console.error(error); process.exit(1); });`
	if out, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("editor: %v %s", err, out)
	}
}

func TestRecordVersionFollowsTheValues(t *testing.T) {
	version := func(name string, null, deleted bool) string {
		t.Helper()
		account := storage.NewObjectState(storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString}, "Site": {APIName: "Site", Type: storage.FieldString},
		}})
		record := storage.Record{ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue(name)}, System: storage.SystemFields{IsDeleted: deleted}}
		if null {
			record.ExplicitNulls = map[string]bool{"Site": true}
		}
		account.PutRecord(record.ID, record)
		row, err := New(&storage.OrgState{Objects: map[string]storage.ObjectState{"Account": account}}).RecordDetail("Account", string(record.ID))
		if err != nil || row.Version == "" {
			t.Fatalf("version %q, %v", row.Version, err)
		}
		return row.Version
	}
	first := version("A", false, false)
	if version("A", true, false) != first {
		t.Error("an empty field counts as a change")
	}
	if version("B", false, false) == first || version("A", false, true) == first {
		t.Error("a change keeps the version")
	}
}
