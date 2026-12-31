package dbmanager

import (
	"os/exec"
	"strings"
	"testing"
)

// A refused save shows its message and field, and keeps what was typed. A
// saved one shows its notice.
func TestRefusedSaveKeepsTypedValues(t *testing.T) {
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
	// The page is a form with one field, drawn anew by every innerHTML.
	script := `
class Fields {
    constructor(page) {
        this.page = page;
        this.input = {value: "stored", dataset: {}};
        this.row = {dataset: {fieldRow: "Name"}, querySelector: () => this.input};
    }
    querySelectorAll() { return [this.row]; }
    replaceWith(other) { this.page.fields = other; }
}
const page = {
    dataset: {generation: "7"}, fields: null, html: "",
    addEventListener() {},
    set innerHTML(html) { this.html = html; this.fields = html.includes("dbm-field-list") ? new Fields(this) : null; },
    querySelector(selector) {
        const fields = this.fields;
        return !fields || selector === ".dbm-field-list" ? fields : {querySelector: () => fields.row};
    }
};
const document = {getElementById: () => page};
const window = {};
const location = {origin: "http://local"};
let sent, saves = false;
const fetch = async (url, options) => {
    if (saves) return {ok: true, text: async () => JSON.stringify(options.body ? {success: true, id: "001000000000001", notice: "One job waits"} : {objects: [{name: "Account"}], records: []})};
    sent = JSON.parse(options.body);
    return {ok: false, statusText: "Bad Request", text: async () => JSON.stringify([
        {errorCode: "FIELD_CUSTOM_VALIDATION_EXCEPTION", message: "Not this name", fields: ["Name"]}])};
};
` + source + `
const check = (ok, what) => { if (!ok) throw new Error(what); };
(async () => {
    state.selectedObject = "Account";
    state.objects = [{name: "Account"}];
    state.objectDetail = {name: "Account", fields: [{name: "Name", type: "string", control: "text", createable: true, updateable: true}]};
    state.editing = {mode: "edit", record: {id: "001000000000001", object: "Account", fields: {Name: "stored"}}};
    render();
    const typed = page.fields;
    typed.input.value = "typed";
    typed.row.dataset.dirty = "true";
    await saveDrawer();
    check(sent.fields.Name.value === "typed", "sent " + JSON.stringify(sent));
    check(page.html.includes("Not this name"), "message not shown");
    check(!page.html.includes("Saving"), "form still saving");
    check(page.fields === typed && typed.input.value === "typed" && typed.row.dataset.dirty === "true", "typed value lost");
    check(typed.row.dataset.error === "true", "field not marked");
    state.editing = {mode: "edit", record: state.editing.record};
    render();
    check(page.fields !== typed, "another edit shows the old values");
    page.fields.row.dataset.dirty = "true";
    saves = true;
    await saveDrawer();
    check(!state.editing && page.html.includes("One job waits"), "notice not shown");
})().catch((error) => { console.error(error); process.exit(1); });`
	if out, err := exec.Command(node, "-e", script).CombinedOutput(); err != nil {
		t.Fatalf("editor: %v %s", err, out)
	}
}
