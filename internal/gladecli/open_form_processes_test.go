package gladecli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dbmanager"
)

// gladeProcesses runs real glade processes on one project and database.
type gladeProcesses struct {
	t              *testing.T
	root, db, home string
}

func (p *gladeProcesses) start(args ...string) *exec.Cmd {
	p.t.Helper()
	binary, err := os.Executable()
	if err != nil {
		p.t.Fatal(err)
	}
	command := exec.Command(binary, append(args, "--db", p.db, "--project", p.root)...)
	command.Dir = p.root
	command.Env = append(os.Environ(), gladeCLITestBinaryEnv+"=1", "HOME="+p.home)
	return command
}

func (p *gladeProcesses) run(args ...string) {
	p.t.Helper()
	if out, err := p.start(args...).CombinedOutput(); err != nil {
		p.t.Fatalf("glade %s: %v\n%s", args[0], err, out)
	}
}

func (p *gladeProcesses) wantName(id, name string) {
	p.t.Helper()
	p.run("exec", fmt.Sprintf("System.assertEquals('%s', [SELECT Name FROM Account WHERE Id = '%s'].Name);", name, id), "--dry-run")
}

// gladeListener is a glade process that serves HTTP.
type gladeListener struct {
	command            *exec.Cmd
	Origin, Capability string
}

func (p *gladeProcesses) listen(args ...string) *gladeListener {
	p.t.Helper()
	listener := &gladeListener{command: p.start(args...)}
	output, err := listener.command.StdoutPipe()
	if err != nil {
		p.t.Fatal(err)
	}
	var problems strings.Builder
	listener.command.Stderr = &problems
	if err := listener.command.Start(); err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(listener.stop)
	for lines := bufio.NewScanner(output); lines.Scan(); {
		file, found := strings.CutPrefix(lines.Text(), "Owner credentials  ")
		if !found {
			continue
		}
		data, err := os.ReadFile(file)
		if err == nil {
			err = json.Unmarshal(data, listener)
		}
		if err != nil {
			p.t.Fatal(err)
		}
		go func() { _, _ = io.Copy(io.Discard, output) }()
		return listener
	}
	listener.stop()
	p.t.Fatalf("glade %s did not start:\n%s", strings.Join(args, " "), problems.String())
	return nil
}

func (l *gladeListener) stop() {
	if l.command.ProcessState == nil {
		_ = l.command.Process.Kill()
		_ = l.command.Wait()
	}
}

func (l *gladeListener) request(t *testing.T, method, path, body string) string {
	t.Helper()
	request, err := http.NewRequest(method, l.Origin+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Glade-Capability", l.Capability)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode >= 300 {
		t.Fatalf("%s %s = HTTP %d: %s %v", method, path, response.StatusCode, data, err)
	}
	return string(data)
}

// openPage runs the script of the database manager in node. The page is a form
// with one field, Name, that every innerHTML draws anew. It is told what the
// user does and answers with what the user then sees.
type openPage struct {
	t      *testing.T
	input  io.Writer
	output *bufio.Scanner
}

type pageView struct {
	Open  bool   // the form is still open
	Typed string // what the field shows
	Error string
}

func (p *openPage) do(action, value string) pageView {
	p.t.Helper()
	data, err := json.Marshal([]string{action, value})
	if err != nil {
		p.t.Fatal(err)
	}
	if _, err := fmt.Fprintf(p.input, "%s\n", data); err != nil {
		p.t.Fatal(err)
	}
	var view pageView
	if !p.output.Scan() {
		p.t.Fatalf("the page ended at %s: %v", action, p.output.Err())
	}
	if err := json.Unmarshal(p.output.Bytes(), &view); err != nil {
		p.t.Fatalf("%s: %s", action, p.output.Text())
	}
	return view
}

func startOpenPage(t *testing.T, listener *gladeListener) *openPage {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is required for the editor script: %v", err)
	}
	app, err := dbmanager.Assets.ReadFile("web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source, _, ok := strings.Cut(string(app), "boot().catch(")
	if !ok {
		t.Fatal("missing editor startup")
	}
	_, after, _ := strings.Cut(listener.request(t, http.MethodGet, "/db", ""), `data-generation="`)
	generation, _, _ := strings.Cut(after, `"`)
	script := filepath.Join(t.TempDir(), "page.cjs")
	writeTestFile(t, script, `
let [,, origin, capability, pageGeneration] = process.argv;
class Fields {
    constructor(page) {
        this.page = page;
        this.input = {value: String(state.editing.record.fields.Name), dataset: {}};
        this.row = {dataset: {fieldRow: "Name"}, querySelector: () => this.input};
    }
    querySelectorAll() { return [this.row]; }
    querySelector(selector) { return selector.includes('"Name"') ? this.row : null; }
    replaceWith(other) { this.page.fields = other; }
}
const page = {
    dataset: {generation: pageGeneration}, fields: null,
    addEventListener() {},
    set innerHTML(html) { this.fields = html.includes("dbm-field-list") ? new Fields(this) : null; },
    querySelector(selector) {
        if (!this.fields) return null;
        return selector.startsWith(".dbm-") ? this.fields : this.fields.querySelector(selector);
    }
};
const document = {getElementById: () => page};
const window = {};
const location = {origin};
const browserFetch = globalThis.fetch;
const signedIn = (url, options = {}) => browserFetch(origin + url, {...options, headers: {...options.headers, "X-Glade-Capability": capability}});
const fetch = signedIn;
`+source+`
const act = {
    async open(id) { await selectObject("Account"); await openEditDrawer(id); },
    async type(value) { page.fields.input.value = value; page.fields.row.dataset.dirty = "true"; },
    async save() { await saveDrawer(); },
    async delete(id) { await deleteSelectedRecord(id); },
    async signIn(value) { capability = value; }
};
require("node:readline").createInterface({input: process.stdin}).on("line", async (line) => {
    const [action, value] = JSON.parse(line);
    let problem = "";
    try { await act[action](value); } catch (error) { problem = error.stack; }
    console.log(JSON.stringify({Open: Boolean(state.editing && page.fields), Typed: page.fields?.input.value || "", Error: state.error || problem}));
});
`)
	command := exec.Command(node, script, listener.Origin, listener.Capability, generation)
	command.Stderr = os.Stderr
	input, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = input.Close()
		_ = command.Process.Kill()
		_ = command.Wait()
	})
	return &openPage{t: t, input: input, output: bufio.NewScanner(output)}
}

// Another process saves while a form of glade db ui is open. Its record is
// replaced only after the user has read what it holds, and what the user typed
// stays in the form until it is saved, also when glade db ui starts again.
func TestOpenFormBesideOtherProcesses(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	p := &gladeProcesses{t: t, root: root, db: filepath.Join(root, "org.sqlite"), home: t.TempDir()}
	p.run("exec", "insert new Account(Name = 'First');")

	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := free.Addr().String()
	_ = free.Close()
	ui := p.listen("db", "ui", "--no-open", "--addr", address)
	rest := p.listen("server", "--addr", "127.0.0.1:0")
	account := func() string {
		t.Helper()
		var found struct{ Records []struct{ ID string } }
		reply := rest.request(t, http.MethodGet, foreignCommitREST+"query?q="+url.QueryEscape("SELECT Id FROM Account"), "")
		if err := json.Unmarshal([]byte(reply), &found); err != nil || len(found.Records) != 1 {
			t.Fatalf("Accounts: %s", reply)
		}
		return found.Records[0].ID
	}
	id := account()
	page := startOpenPage(t, ui)
	edit := func(value string) {
		t.Helper()
		if view := page.do("open", id); !view.Open || view.Error != "" {
			t.Fatalf("open form: %+v", view)
		}
		page.do("type", value)
	}
	refused := func(view pageView, typed string, reasons ...string) {
		t.Helper()
		if !view.Open || view.Typed != typed {
			t.Fatalf("the refused save lost %q: %+v", typed, view)
		}
		for _, reason := range reasons {
			if !strings.Contains(view.Error, reason) {
				t.Fatalf("the refused save does not say %q: %+v", reason, view)
			}
		}
	}
	saved := func(name string) {
		t.Helper()
		if view := page.do("save", ""); view.Open || view.Error != "" {
			t.Fatalf("save: %+v", view)
		}
		p.wantName(id, name)
	}

	edit("Beside another record")
	p.run("exec", "insert new Contact(LastName = 'Unrelated');")
	saved("Beside another record")

	edit("Mine over exec")
	p.run("exec", "Account a = [SELECT Id FROM Account]; a.Name = 'From exec'; update a;")
	refused(page.do("save", ""), "Mine over exec", `is now "From exec"`)
	p.wantName(id, "From exec")
	saved("Mine over exec")

	edit("Mine over the server")
	rest.request(t, http.MethodPatch, foreignCommitREST+"sobjects/Account/"+id, `{"Name":"From the server"}`)
	refused(page.do("save", ""), "Mine over the server", `is now "From the server"`)
	p.wantName(id, "From the server")
	saved("Mine over the server")

	edit("Typed before a delete")
	p.run("exec", "Account a = [SELECT Id FROM Account]; a.Name = 'Still wanted'; update a;")
	refused(page.do("delete", id), "Typed before a delete", `is now "Still wanted"`)
	p.wantName(id, "Still wanted")

	// glade db ui stops while the form is open.
	edit("Typed before a restart")
	ui.stop()
	refused(page.do("save", ""), "Typed before a restart", "")
	p.run("exec", "Account a = [SELECT Id FROM Account]; a.Name = 'During the restart'; update a;")
	ui = p.listen("db", "ui", "--no-open", "--addr", address)
	refused(page.do("save", ""), "Typed before a restart", "sign-in link")
	page.do("signIn", ui.Capability)
	refused(page.do("save", ""), "Typed before a restart", `is now "During the restart"`)
	p.wantName(id, "During the restart")
	saved("Typed before a restart")

	// After a reset the ID can belong to another record.
	edit("For the earlier org")
	p.run("db", "reset")
	p.run("exec", "insert new Account(Name = 'New org');")
	if account() != id {
		t.Fatal("the new Account has another ID, so this test proves nothing")
	}
	refused(page.do("save", ""), "For the earlier org", "The database was replaced", "copy what you typed")
	refused(page.do("delete", id), "For the earlier org", "The database was replaced")
	p.wantName(id, "New org")

	// A form of the new org outlives a restart like any other.
	page = startOpenPage(t, ui)
	edit("Typed after the reset")
	ui.stop()
	ui = p.listen("db", "ui", "--no-open", "--addr", address)
	page.do("signIn", ui.Capability)
	saved("Typed after the reset")
}
