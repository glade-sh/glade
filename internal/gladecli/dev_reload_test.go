package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/watch"
)

// devReloadProject is a project that changes while its dev server runs. The
// package beside it is loaded only when glade.yml names it.
type devReloadProject struct {
	t     *testing.T
	root  string
	files map[string]string
}

func reloadMeta(kind, body string) string {
	return `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">` + body + `</` + kind + `>`
}

func reloadObject(label string) string {
	return reloadMeta("CustomObject", "<label>"+label+"</label><pluralLabel>"+label+"s</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel>")
}

func reloadText(name string, length int) string {
	return reloadMeta("CustomField", fmt.Sprintf("<fullName>%s</fullName><label>%s</label><type>Text</type><length>%d</length>", name, name, length))
}

func reloadLabels(labels map[string]string) string {
	body := ""
	for _, name := range slices.Sorted(maps.Keys(labels)) {
		body += "<labels><fullName>" + name + "</fullName><language>en_US</language><protected>false</protected><shortDescription>" + name + "</shortDescription><value>" + labels[name] + "</value></labels>"
	}
	return reloadMeta("CustomLabels", body)
}

func reloadConf(value string) string {
	return reloadMeta("CustomMetadata", `<label>Row</label><protected>false</protected><values><field>Value__c</field><value xsi:type="xsd:string">`+value+`</value></values>`)
}

// reloadStates are project states by name, each complete.
func reloadStates() map[string]map[string]string {
	const base = "force-app/main/default/"
	grants := func(fields ...string) string {
		body := ""
		for _, field := range fields {
			body += "<fieldPermissions><editable>true</editable><field>" + field + "</field><readable>true</readable></fieldPermissions>"
		}
		return reloadMeta("Profile", body)
	}
	first := map[string]string{
		"glade.yml": "project:\n  managedPackageDependencies: []\n",
		base + "objects/Item__c/Item__c.object-meta.xml":          reloadObject("Item"),
		base + "objects/Item__c/fields/Note__c.field-meta.xml":    reloadText("Note__c", 20),
		base + "objects/Conf__mdt/Conf__mdt.object-meta.xml":      reloadMeta("CustomObject", "<label>Conf</label><pluralLabel>Confs</pluralLabel><visibility>Public</visibility>"),
		base + "objects/Conf__mdt/fields/Value__c.field-meta.xml": reloadText("Value__c", 40),
		base + "customMetadata/Conf.One.md-meta.xml":              reloadConf("first"),
		base + "labels/CustomLabels.labels-meta.xml":              reloadLabels(map[string]string{"Greeting": "hello"}),
		base + "profiles/Admin.profile-meta.xml":                  grants("Item__c.Note__c"),
		base + "classes/Unrelated.cls":                            "public class Unrelated {}",
		base + "classes/Unrelated.cls-meta.xml":                   reloadMeta("ApexClass", "<apiVersion>62.0</apiVersion><status>Active</status>"),
	}
	object := maps.Clone(first)
	object[base+"objects/Extra__c/Extra__c.object-meta.xml"] = reloadObject("Extra")
	object[base+"objects/Extra__c/fields/Code__c.field-meta.xml"] = reloadText("Code__c", 10)
	object[base+"objects/Item__c/fields/Size__c.field-meta.xml"] = reloadText("Size__c", 10)
	object[base+"profiles/Admin.profile-meta.xml"] = grants("Item__c.Note__c", "Item__c.Size__c", "Extra__c.Code__c")

	// Nothing here changes the structure of the schema.
	facets := maps.Clone(first)
	facets[base+"objects/Item__c/Item__c.object-meta.xml"] = reloadObject("Thing")
	facets[base+"objects/Item__c/fields/Note__c.field-meta.xml"] = reloadText("Note__c", 5)
	facets[base+"objects/Item__c/validationRules/NotBad.validationRule-meta.xml"] = reloadMeta("ValidationRule", "<fullName>NotBad</fullName><active>true</active><errorConditionFormula>Note__c = 'bad'</errorConditionFormula><errorMessage>bad note</errorMessage>")
	facets[base+"labels/CustomLabels.labels-meta.xml"] = reloadLabels(map[string]string{"Greeting": "good day", "Added": "new"})
	facets[base+"customMetadata/Conf.One.md-meta.xml"] = reloadConf("second")
	facets[base+"customMetadata/Conf.Added.md-meta.xml"] = reloadConf("added")

	packaged := maps.Clone(first)
	packaged["glade.yml"] = "project:\n  managedPackageDependencies: [\"pkg:../package\"]\n"
	return map[string]map[string]string{"first": first, "object and field": object, "facets": facets, "package": packaged}
}

func newDevReloadProject(t *testing.T, state string) *devReloadProject {
	t.Helper()
	workspace := t.TempDir()
	p := &devReloadProject{t: t, root: filepath.Join(workspace, "project"), files: map[string]string{}}
	writeTestFile(t, filepath.Join(p.root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	dependency := filepath.Join(workspace, "package")
	for name, body := range map[string]string{
		"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"pkg","sourceApiVersion":"62.0"}`,
		"force-app/main/default/objects/Thing__c/Thing__c.object-meta.xml": reloadObject("Thing"),
		"force-app/main/default/labels/CustomLabels.labels-meta.xml":       reloadLabels(map[string]string{"Shipped": "with the package"}),
	} {
		writeTestFile(t, filepath.Join(dependency, name), body)
	}
	p.write(reloadStates()[state])
	return p
}

// write brings the files to a state and returns what a watcher would see.
func (p *devReloadProject) write(next map[string]string) []watch.Change {
	p.t.Helper()
	var changes []watch.Change
	add := func(name string, op watch.ChangeOp) {
		path := filepath.Join(p.root, name)
		classified := watch.ClassifyPath(path)
		if !classified.Watchable {
			classified.Kind = watch.FileKindMetadata
		}
		changes = append(changes, watch.Change{Path: path, Op: op, Kind: classified.Kind, Name: classified.Name})
	}
	for name, body := range next {
		old, exists := p.files[name]
		if exists && old == body {
			continue
		}
		writeTestFile(p.t, filepath.Join(p.root, name), body)
		if exists {
			add(name, watch.ChangeModified)
		} else {
			add(name, watch.ChangeAdded)
		}
	}
	for name := range p.files {
		if _, kept := next[name]; !kept {
			if err := os.Remove(filepath.Join(p.root, name)); err != nil {
				p.t.Fatal(err)
			}
			add(name, watch.ChangeDeleted)
		}
	}
	p.files = maps.Clone(next)
	return changes
}

type devReloadRun struct {
	*devReloadProject
	handler interface {
		http.Handler
		devReloadServer
		Close() error
	}
	reloader *devReloader
	output   bytes.Buffer
}

// start does what glade dev lwc does at its start. An empty db keeps the
// records in memory.
func (p *devReloadProject) start(db string) *devReloadRun {
	p.t.Helper()
	state, err := loadDevProject(p.root, loadProjectIndex)
	if err != nil {
		p.t.Fatal(err)
	}
	if state.runtimeErr != nil {
		p.t.Fatal(state.runtimeErr)
	}
	run := &devReloadRun{devReloadProject: p, reloader: newDevReloader("glade dev lwc", "LWC", p.root, state)}
	if db == "" {
		org := devMemoryOrg(state.index)
		run.reloader.keepsMemory(org)
		if err := applyDevVFProjectDataFixtures(p.root, &org); err != nil {
			p.t.Fatal(err)
		}
		handler := server.NewWithSource(&org, state.source)
		configurePreviewServer(handler, false)
		handler.SetProjectRuntime(state.index, state.runtime, state.runtimeErr)
		run.handler = handler
	} else {
		run.reloader.dbPath = db
		loaded := &state
		handler, err := server.NewRestartingServer(func() (*server.Server, error) {
			state := loaded
			if loaded = nil; state == nil {
				again, err := loadDevProject(p.root, loadProjectIndex)
				if err != nil {
					return nil, err
				}
				state = &again
			}
			return startDevLWCDBServer(io.Discard, devLWCOptions{dbPath: db, root: p.root}, state, nil)
		})
		if err != nil {
			p.t.Fatal(err)
		}
		run.handler = handler
	}
	p.t.Cleanup(func() { _ = run.handler.Close() })
	return run
}

func (r *devReloadRun) call(method, path, body string) string {
	r.t.Helper()
	request := httptest.NewRequest(method, "/services/data/v62.0"+path, strings.NewReader(body))
	if body == "" {
		request = httptest.NewRequest(method, "/services/data/v62.0"+path, nil)
	}
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	r.handler.ServeHTTP(recorder, request)
	return fmt.Sprintf("%d %s", recorder.Code, strings.TrimSpace(recorder.Body.String()))
}

func (r *devReloadRun) query(text string) string {
	return r.call(http.MethodGet, "/query?q="+url.QueryEscape(text), "")
}

func (r *devReloadRun) anonymous(code string) string {
	return r.call(http.MethodGet, "/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(code), "")
}

func (r *devReloadRun) insert(object, body string) string {
	r.t.Helper()
	answer := r.call(http.MethodPost, "/sobjects/"+object, body)
	var created struct{ ID string }
	if _, text, _ := strings.Cut(answer, " "); json.Unmarshal([]byte(text), &created) != nil || created.ID == "" {
		r.t.Fatalf("insert %s = %s", object, answer)
	}
	return created.ID
}

var devReloadID = regexp.MustCompile(`\b[a-zA-Z0-9]{3}[0-9][a-zA-Z0-9]{11}(?:[A-Z0-9]{3})?\b`)

// answers reads the project's own objects, fields, rules, labels and metadata
// records, and those of the package.
func (r *devReloadRun) answers() map[string]string {
	thrown := func(expression string) string {
		return r.anonymous("throw new IllegalArgumentException('GOT ' + " + expression + ");")
	}
	out := map[string]string{
		"records":           r.query("SELECT Name, Note__c FROM Item__c ORDER BY Name"),
		"new object":        r.query("SELECT Name, Code__c FROM Extra__c"),
		"new field":         r.query("SELECT Name, Size__c FROM Item__c"),
		"new field in Apex": thrown("[SELECT Size__c FROM Item__c LIMIT 1].Size__c"),
		"object describe":   thrown("Schema.describeSObjects(new List<String>{'Item__c'})[0].getLabel()"),
		"field describe":    thrown("Item__c.Note__c.getDescribe().getLength()"),
		"rule":              r.call(http.MethodPost, "/sobjects/Item__c", `{"Name":"refused","Note__c":"bad"}`),
		"too long":          r.call(http.MethodPost, "/sobjects/Item__c", `{"Name":"long","Note__c":"123456789"}`),
		"label":             thrown("System.Label.Greeting"),
		"added label":       thrown("System.Label.get('', 'Added', 'en_US')"),
		"metadata records":  r.query("SELECT DeveloperName, Value__c FROM Conf__mdt ORDER BY DeveloperName"),
		"package object":    r.query("SELECT Name FROM pkg__Thing__c"),
		"package insert":    r.anonymous("SObject made = new pkg__Thing__c(Name = 'made'); insert made; throw new IllegalArgumentException('GOT ' + (made.Id != null));"),
		"package label":     thrown("System.Label.pkg.Shipped"),
	}
	// Leave the records as they were for the next step.
	r.anonymous("delete [SELECT Id FROM Item__c WHERE Name IN ('refused', 'long')];")
	for name, answer := range out {
		out[name] = devReloadID.ReplaceAllString(answer, "ID")
	}
	return out
}

func compareReload(t *testing.T, step string, live, cold map[string]string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(cold)) {
		if live[name] != cold[name] {
			t.Errorf("%s, %s\n after the reload %.400s\n after a start   %.400s", step, name, live[name], cold[name])
		}
	}
}

func TestDevReloadAnswersLikeAStart(t *testing.T) {
	states := reloadStates()
	distinct := map[string][]string{
		"object and field": {"new object", "new field", "new field in Apex"},
		"facets":           {"object describe", "field describe", "rule", "too long", "label", "added label", "metadata records"},
		"package":          {"package object", "package label"},
	}
	for _, kind := range []string{"memory", "database"} {
		t.Run(kind, func(t *testing.T) {
			db := func(p *devReloadProject) string {
				if kind == "memory" {
					return ""
				}
				return filepath.Join(filepath.Dir(p.root), "org.sqlite")
			}
			cold := map[string]map[string]string{}
			for state := range states {
				p := newDevReloadProject(t, state)
				run := p.start(db(p))
				run.insert("Item__c", `{"Name":"kept","Note__c":"abc"}`)
				cold[state] = run.answers()
			}
			for state, names := range distinct {
				for _, name := range names {
					if cold[state][name] == cold["first"][name] {
						t.Errorf("%s does not tell %q from the first state: %.200s", name, state, cold["first"][name])
					}
				}
			}
			for state := range distinct {
				for _, order := range [][]string{{"first", state, "first"}, {state, "first", state}} {
					p := newDevReloadProject(t, order[0])
					run := p.start(db(p))
					run.insert("Item__c", `{"Name":"kept","Note__c":"abc"}`)
					compareReload(t, "start with "+order[0], run.answers(), cold[order[0]])
					for _, next := range order[1:] {
						changes := p.write(states[next])
						run.output.Reset()
						run.reloader.reload(run.handler, &run.output, changes)
						if run.reloader.stale || !strings.HasPrefix(run.output.String(), "Reloaded LWC") {
							t.Fatalf("from %s to %s: %s", order[0], next, run.output.String())
						}
						step := "reload to " + next
						compareReload(t, step, run.answers(), cold[next])
						if kind == "database" {
							// A second process that starts on the same file.
							other := p.start(db(p))
							compareReload(t, step+" beside a new process", other.answers(), cold[next])
							_ = other.handler.Close()
						}
					}
				}
			}
		})
	}
}

// Opening a database that is up to date writes nothing, also after a change
// that only the definitions show.
func TestDevReloadLeavesTheDatabaseAtRest(t *testing.T) {
	p := newDevReloadProject(t, "first")
	db := filepath.Join(filepath.Dir(p.root), "org.sqlite")
	run := p.start(db)
	run.reloader.reload(run.handler, &run.output, p.write(reloadStates()["facets"]))
	watcher, _, err := openDBStore(io.Discard, db, p.root)
	if err != nil {
		t.Fatal(err)
	}
	defer watcher.Close()
	for range 2 {
		store, _, err := openDBStore(io.Discard, db, p.root)
		if err != nil {
			t.Fatal(err)
		}
		_ = store.Close()
	}
	if changed, _, err := watcher.ChangedSinceLoad(); err != nil || changed {
		t.Errorf("opening the database again wrote to it: %t, %v", changed, err)
	}
}

// An object that still has records does not disappear under them. The server
// says so, goes on, and follows when the records are gone.
func TestDevReloadSaysWhatItCannotLoad(t *testing.T) {
	states := reloadStates()
	for _, kind := range []string{"memory", "database"} {
		t.Run(kind, func(t *testing.T) {
			p := newDevReloadProject(t, "object and field")
			db := ""
			if kind == "database" {
				db = filepath.Join(filepath.Dir(p.root), "org.sqlite")
			}
			run := p.start(db)
			id := run.insert("Extra__c", `{"Name":"stays","Code__c":"x"}`)
			run.reloader.reload(run.handler, &run.output, p.write(states["first"]))
			for _, want := range []string{"Reloaded LWC", "not loaded", "Extra__c (1)"} {
				if !strings.Contains(run.output.String(), want) {
					t.Errorf("the terminal does not say %q: %s", want, run.output.String())
				}
			}
			if got := run.query("SELECT Name FROM Extra__c"); !strings.Contains(got, "stays") {
				t.Errorf("the record is gone: %s", got)
			}
			if page := run.page("/apex"); !strings.Contains(page, "Extra__c (1)") {
				t.Errorf("the page does not say it: %s", page)
			}
			if kind == "database" {
				// Put the object back.
				run.output.Reset()
				run.reloader.reload(run.handler, &run.output, p.write(states["object and field"]))
				if run.reloader.stale || strings.Contains(run.output.String(), "not loaded") || strings.Contains(run.page("/apex"), "Extra__c (1)") {
					t.Errorf("the notice stays: %s", run.output.String())
				}
				return
			}
			if got := run.call(http.MethodDelete, "/sobjects/Extra__c/"+id, ""); !strings.HasPrefix(got, "204") {
				t.Fatalf("delete = %s", got)
			}
			run.output.Reset()
			touched := maps.Clone(states["first"])
			touched["glade.yml"] += "\n"
			run.reloader.reload(run.handler, &run.output, p.write(touched))
			if run.reloader.stale || strings.Contains(run.page("/apex"), "Extra__c (1)") {
				t.Errorf("the notice stays: %s", run.output.String())
			}
			if got := run.query("SELECT Name FROM Extra__c"); !strings.HasPrefix(got, "400") {
				t.Errorf("the object is still there: %s", got)
			}
		})
	}
}

func (r *devReloadRun) page(path string) string {
	recorder := httptest.NewRecorder()
	r.handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder.Body.String()
}

func TestDevReloadNamesSetupThatNeedsARestart(t *testing.T) {
	r := &devReloader{command: "glade dev vf", kept: map[string]bool{}}
	change := func(path string, op watch.ChangeOp) watch.Change {
		return watch.Change{Path: path, Op: op, Kind: watch.FileKindMetadata}
	}
	for _, step := range []struct {
		db   string
		add  watch.Change
		want string
	}{
		{"", change("permissionsets/A.permissionset-meta.xml", watch.ChangeAdded), ""},
		{"", change("permissionsets/A.permissionset-meta.xml", watch.ChangeModified), "permission sets"},
		{"", change("networks/N.network-meta.xml", watch.ChangeAdded), "networks"},
		{"org.sqlite", change("permissionsets/A.permissionset-meta.xml", watch.ChangeAdded), "permission sets"},
		{"org.sqlite", change("labels/CustomLabels.labels-meta.xml", watch.ChangeModified), ""},
	} {
		r.dbPath = step.db
		if got := r.keptSetup(step.add); got != step.want {
			t.Errorf("%q %+v = %q, want %q", step.db, step.add, got, step.want)
		}
	}
	r.dbPath = ""
	r.kept["networks"], r.kept["roles"] = true, true
	if got := r.notice(); !strings.Contains(got, "networks and roles") || !strings.Contains(got, "restart glade dev vf") {
		t.Errorf("notice = %q", got)
	}
}

// The watcher follows the project: a save of glade.yml alone loads the package
// it names, and from then on a save in the package counts.
func TestDevWatchFollowsProjectConfiguration(t *testing.T) {
	p := newDevReloadProject(t, "first")
	run := p.start("")
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	output := make(devVFReloadOutput, 64)
	done := make(chan struct{})
	go func() {
		defer close(done)
		run.reloader.run(ctx, run.handler, output)
	}()
	t.Cleanup(func() { cancel(); <-done })
	// The watcher can start after the first save, so save until it answers.
	saveUntil := func(path, body, query, want string) {
		t.Helper()
		for {
			body += "\n"
			writeTestFile(t, path, body)
			select {
			case line := <-output:
				if !strings.HasPrefix(line, "Reloaded LWC") {
					t.Fatalf("save of %s: %s", filepath.Base(path), line)
				}
				if strings.Contains(run.anonymous(query), want) {
					return
				}
			case <-time.After(3 * watch.DefaultDebounce):
			case <-ctx.Done():
				t.Fatalf("a save of %s was not loaded: %s", filepath.Base(path), run.anonymous(query))
			}
		}
	}
	const label = "throw new IllegalArgumentException('GOT ' + System.Label.pkg.Shipped);"
	saveUntil(filepath.Join(p.root, "glade.yml"), reloadStates()["package"]["glade.yml"], label, "GOT with the package")
	saveUntil(filepath.Join(filepath.Dir(p.root), "package/force-app/main/default/labels/CustomLabels.labels-meta.xml"),
		reloadLabels(map[string]string{"Shipped": "from a later save"}), label, "GOT from a later save")
}

var _ devReloadServer = (*server.RestartingServer)(nil)

// A project that glade.yml redirects to another one does not run its code on
// the records of the first.
func TestDevReloadRefusesAnotherProject(t *testing.T) {
	for _, kind := range []string{"memory", "database"} {
		t.Run(kind, func(t *testing.T) {
			p := newDevReloadProject(t, "first")
			db := ""
			if kind == "database" {
				db = filepath.Join(filepath.Dir(p.root), "org.sqlite")
			}
			run := p.start(db)
			run.insert("Item__c", `{"Name":"kept","Note__c":"abc"}`)
			before := run.answers()
			writeTestFile(t, filepath.Join(p.root, "elsewhere/sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
			writeTestFile(t, filepath.Join(p.root, "elsewhere/force-app/main/default/classes/Unrelated.cls"), "public class Unrelated { public static void other() {} }")
			next := maps.Clone(p.files)
			next["glade.yml"] = "project:\n  root: elsewhere\n"
			run.reloader.reload(run.handler, &run.output, p.write(next))
			if got := run.output.String(); !strings.HasPrefix(got, "reload failed: ") || !strings.Contains(got, "another project") {
				t.Errorf("the terminal says %q", got)
			}
			if !strings.Contains(run.page("/apex"), "another project") {
				t.Error("the page does not say it")
			}
			compareReload(t, "after the refusal", run.answers(), before)
		})
	}
}

// A file that cannot be read is no removal: the last good version stays until
// the file is right again.
func TestDevReloadKeepsWhatABrokenFileHeld(t *testing.T) {
	const base = "force-app/main/default/"
	workflow := reloadMeta("Workflow", "<fieldUpdates><fullName>Mark</fullName><field>Note__c</field><literalValue>seen</literalValue><name>Mark</name><operation>Literal</operation></fieldUpdates><rules><fullName>MarkAll</fullName><actions><name>Mark</name><type>FieldUpdate</type></actions><active>true</active><formula>Name = 'flow me'</formula><triggerType>onCreateOnly</triggerType></rules>")
	for _, broken := range []string{
		base + "objects/Item__c/fields/Note__c.field-meta.xml", base + "customMetadata/Conf.One.md-meta.xml",
		base + "labels/CustomLabels.labels-meta.xml", base + "workflows/Item__c.workflow-meta.xml",
	} {
		for _, kind := range []string{"memory", "database"} {
			t.Run(kind+"/"+filepath.Base(broken), func(t *testing.T) {
				p := newDevReloadProject(t, "first")
				good := maps.Clone(p.files)
				good[base+"workflows/Item__c.workflow-meta.xml"] = workflow
				p.write(good)
				db := ""
				if kind == "database" {
					db = filepath.Join(filepath.Dir(p.root), "org.sqlite")
				}
				run := p.start(db)
				run.insert("Item__c", `{"Name":"kept","Note__c":"abc"}`)
				marked := func() string {
					id := run.insert("Item__c", `{"Name":"flow me"}`)
					defer run.call(http.MethodDelete, "/sobjects/Item__c/"+id, "")
					return devReloadID.ReplaceAllString(run.query("SELECT Note__c FROM Item__c WHERE Name = 'flow me'"), "ID")
				}
				before, wantMark := run.answers(), marked()
				if !strings.Contains(wantMark, "seen") {
					t.Fatalf("the workflow does not run: %s", wantMark)
				}
				bad := maps.Clone(good)
				bad[broken] = "<Broken"
				run.reloader.reload(run.handler, &run.output, p.write(bad))
				if got := run.output.String(); !strings.Contains(got, "reload failed") && !strings.Contains(got, "not loaded") {
					t.Errorf("the terminal says %q", got)
				}
				if page := run.page("/apex"); !strings.Contains(page, "data-glade-reload-notice") {
					t.Error("the page says nothing")
				}
				compareReload(t, "with the broken file", run.answers(), before)
				if got := marked(); got != wantMark {
					t.Errorf("the workflow gives %s, want %s", got, wantMark)
				}
				run.output.Reset()
				run.reloader.reload(run.handler, &run.output, p.write(good))
				if run.reloader.stale || strings.Contains(run.page("/apex"), "data-glade-reload-notice") {
					t.Errorf("after the correction: %s", run.output.String())
				}
				compareReload(t, "after the correction", run.answers(), before)
			})
		}
	}
}

func TestDevReloadIgnoresOnlyGeneratedFolders(t *testing.T) {
	root := t.TempDir()
	installed := filepath.Join(root, ".glade-deps/pkg")
	writeTestFile(t, filepath.Join(installed, "sfdx-project.json"), "{}")
	r := &devReloader{root: root, project: project.Project{Root: root, ManagedPackageDependencies: []project.ManagedPackageDependency{
		{Namespace: "pkg", SourceRoot: installed, Status: "loaded", Project: &project.Project{Root: installed}},
	}}}
	for path, want := range map[string]bool{
		filepath.Join(root, "force-app/classes/A.cls"):                            false,
		filepath.Join(installed, "force-app/labels/CustomLabels.labels-meta.xml"): false,
		filepath.Join(installed, ".glade-apex-1/A.cls"):                           true,
		filepath.Join(root, ".glade-apex-1/A.cls"):                                true,
		filepath.Join(root, ".glade/packages/A.cls"):                              true,
		filepath.Join(root, "node_modules/x/lwc/a/a.js"):                          true,
	} {
		if got := r.ignores(watch.Change{Path: path}); got != want {
			t.Errorf("ignores(%s) = %t, want %t", path, got, want)
		}
	}
}

// A file deleted between the load of a new configuration and the start of the
// watcher for its folders is not missed.
func TestDevWatchSeesADeletionWhileFoldersChange(t *testing.T) {
	p := newDevReloadProject(t, "first")
	label := filepath.Join(filepath.Dir(p.root), "package/force-app/main/default/labels/CustomLabels.labels-meta.xml")
	run := p.start("")
	own := filepath.Join(p.root, "force-app/main/default/labels/CustomLabels.labels-meta.xml")
	run.reloader.afterLoad = func() {
		if dependencies := len(run.handler.(*server.Server).Source.Project.ManagedPackageDependencies); dependencies == 0 {
			_ = os.Remove(own)
			_ = os.Remove(label)
		}
	}
	ctx, cancel := context.WithTimeout(t.Context(), devLWCReadyFileTimeout)
	output := make(devVFReloadOutput, 64)
	done := make(chan struct{})
	go func() {
		defer close(done)
		run.reloader.run(ctx, run.handler, output)
	}()
	t.Cleanup(func() { cancel(); <-done })
	body := reloadStates()["package"]["glade.yml"]
	for {
		writeTestFile(t, filepath.Join(p.root, "glade.yml"), body)
		body += "\n"
		select {
		case <-output:
			if strings.HasPrefix(run.query("SELECT Name FROM pkg__Thing__c"), "200") &&
				!strings.Contains(run.anonymous("throw new IllegalArgumentException('GOT ' + System.Label.get('', 'Greeting', 'en_US'));"), "GOT hello") &&
				!strings.Contains(run.anonymous("throw new IllegalArgumentException('GOT ' + System.Label.get('pkg', 'Shipped', 'en_US'));"), "GOT with the package") {
				return
			}
		case <-time.After(3 * watch.DefaultDebounce):
		case <-ctx.Done():
			t.Fatal("the deleted labels are still there")
		}
	}
}

// Another project can stand at the same path. A save of a class alone does not
// bring its code to the records of the first.
func TestDevReloadRefusesAReplacedFolder(t *testing.T) {
	for _, kind := range []string{"memory", "database"} {
		t.Run(kind, func(t *testing.T) {
			p := newDevReloadProject(t, "first")
			db := ""
			if kind == "database" {
				db = filepath.Join(filepath.Dir(p.root), "org.sqlite")
			}
			run := p.start(db)
			before := run.answers()
			if localProjectRootID(p.root) == "" {
				t.Skip("no folder identity on this system")
			}
			moved := p.root + "-first"
			if err := os.Rename(p.root, moved); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(p.root, os.DirFS(moved)); err != nil {
				t.Fatal(err)
			}
			next := maps.Clone(p.files)
			next["force-app/main/default/classes/Unrelated.cls"] = "public class Unrelated { public static String other() { return 'other'; } }"
			run.reloader.reload(run.handler, &run.output, p.write(next))
			if got := run.output.String(); !strings.HasPrefix(got, "reload failed: ") || !strings.Contains(got, "was replaced") {
				t.Errorf("the terminal says %q", got)
			}
			if got := run.anonymous("throw new IllegalArgumentException('GOT ' + Unrelated.other());"); strings.Contains(got, "GOT other") {
				t.Error("the code of the other folder runs")
			}
			compareReload(t, "after the refusal", run.answers(), before)
		})
	}
}

// A fixture can bring a class that the project does not have. It outlives a
// reload, and a new class of the project has its grants at once.
func TestDevReloadKeepsFixtureClasses(t *testing.T) {
	p := newDevReloadProject(t, "first")
	writeTestFile(t, filepath.Join(p.root, "data/classes.json"), `[{"attributes":{"type":"ApexClass","referenceId":"r"},"Name":"FixtureOnly"}]`)
	run := p.start("")
	count := func(query string) string {
		return run.anonymous("throw new IllegalArgumentException('GOT ' + Database.countQuery('" + strings.ReplaceAll(query, "'", `\'`) + "'));")
	}
	const fixture = "SELECT COUNT() FROM ApexClass WHERE Name = 'FixtureOnly'"
	if got := count(fixture); !strings.Contains(got, "GOT 1") {
		t.Fatalf("before the reload: %s", got)
	}
	next := maps.Clone(reloadStates()["facets"])
	next["force-app/main/default/classes/Fresh.cls"] = "public class Fresh {}"
	next["force-app/main/default/classes/Fresh.cls-meta.xml"] = reloadMeta("ApexClass", "<apiVersion>62.0</apiVersion><status>Active</status>")
	delete(next, "force-app/main/default/classes/Unrelated.cls")
	delete(next, "force-app/main/default/classes/Unrelated.cls-meta.xml")
	run.reloader.reload(run.handler, &run.output, p.write(next))
	if run.reloader.stale {
		t.Fatalf("reload: %s", run.output.String())
	}
	if got := count(fixture); !strings.Contains(got, "GOT 1") {
		t.Errorf("the class of the fixture: %s", got)
	}
	if got := count("SELECT COUNT() FROM ApexClass WHERE Name = 'Unrelated'"); !strings.Contains(got, "GOT 0") {
		t.Errorf("the removed class: %s", got)
	}
	grants := func(run *devReloadRun) string {
		return run.anonymous("Id fresh = [SELECT Id FROM ApexClass WHERE Name = 'Fresh'].Id; throw new IllegalArgumentException('GOT ' + [SELECT COUNT() FROM SetupEntityAccess WHERE SetupEntityId = :fresh]);")
	}
	if got, want := grants(run), grants(p.start("")); got != want || strings.Contains(want, "GOT 0") {
		t.Errorf("grants of the new class: %s, after a start %s", got, want)
	}
}
