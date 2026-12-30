package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

// foreignCommitServer is a server like the one glade server starts, beside
// commands that open the same database.
type foreignCommitServer struct {
	t        *testing.T
	root, db string
	handler  *server.RestartingServer
	starts   int
	failure  error // of the next start
}

func newForeignCommitServer(t *testing.T, files map[string]string) *foreignCommitServer {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	for name, content := range files {
		writeTestFile(t, filepath.Join(root, "force-app/main/default", name), content)
	}
	h := &foreignCommitServer{t: t, root: root, db: filepath.Join(root, "org.sqlite")}
	h.command("db", "inspect")
	return h.beside()
}

// beside starts another server on the same project and database.
func (h *foreignCommitServer) beside() *foreignCommitServer {
	h.t.Helper()
	other := &foreignCommitServer{t: h.t, root: h.root, db: h.db}
	handler, err := server.NewRestartingServer(func() (*server.Server, error) {
		other.starts++
		if other.failure != nil {
			return nil, other.failure
		}
		return startDBServer(io.Discard, other.db, other.root, func(srv *server.Server) error {
			srv.VisualforceHTMLUserID = storage.DefaultUserID
			index, err := loadIndex(other.root)
			if err != nil {
				return err
			}
			return srv.SetProjectIndex(index)
		})
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.t.Cleanup(func() { _ = handler.Close() })
	other.handler = handler
	return other
}

// command runs another glade process on the database.
func (h *foreignCommitServer) command(args ...string) {
	h.t.Helper()
	var stdout, stderr bytes.Buffer
	args = append(args, "--db", h.db, "--project", h.root)
	if code := Run(context.Background(), args, &stdout, &stderr); code != 0 {
		h.t.Fatalf("glade %s: exit %d\n%s%s", strings.Join(args[:2], " "), code, stdout.String(), stderr.String())
	}
}

func (h *foreignCommitServer) call(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	h.t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body == "" {
		request = httptest.NewRequest(method, target, nil)
	}
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

const foreignCommitREST = "/services/data/v65.0/"

func (h *foreignCommitServer) insert(object, body string) *httptest.ResponseRecorder {
	h.t.Helper()
	return h.call(h.handler, http.MethodPost, foreignCommitREST+"sobjects/"+object, body)
}

func (h *foreignCommitServer) mustInsert(object, body string) string {
	h.t.Helper()
	response := h.insert(object, body)
	if response.Code != http.StatusCreated {
		h.t.Fatalf("insert %s = HTTP %d: %s", object, response.Code, response.Body)
	}
	var created struct{ ID string }
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		h.t.Fatal(err)
	}
	return created.ID
}

func (h *foreignCommitServer) serverCount(where string) int {
	h.t.Helper()
	response := h.call(h.handler, http.MethodGet, foreignCommitREST+"query?q="+url.QueryEscape("SELECT Id FROM "+where), "")
	var result struct{ TotalSize *int }
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || result.TotalSize == nil {
		h.t.Fatalf("query %s = HTTP %d: %s", where, response.Code, response.Body)
	}
	return *result.TotalSize
}

func (h *foreignCommitServer) wantCount(want int, where string) {
	h.t.Helper()
	if got := h.serverCount(where); got != want {
		h.t.Errorf("the server finds %d rows of %s, want %d", got, where, want)
	}
	h.command("exec", fmt.Sprintf("System.assertEquals(%d, [SELECT COUNT() FROM %s]);", want, where), "--dry-run")
}

func (h *foreignCommitServer) wantRefusal(reason string) {
	h.t.Helper()
	response := h.insert("Account", `{"Name":"Refused"}`)
	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "Restart the server to go on") || !strings.Contains(response.Body.String(), reason) {
		h.t.Fatalf("insert after the change = HTTP %d: %s, want a refusal because %q", response.Code, response.Body, reason)
	}
	h.command("exec", "System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name = 'Refused']);", "--dry-run")
}

func TestServerContinuesAfterAnotherProcessWrites(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	h.mustInsert("Account", `{"Name":"Server one"}`)
	h.command("exec", `insert new Contact(LastName = 'Exec');
		Account a = [SELECT Id FROM Account WHERE Name = 'Server one']; a.Site = 'edited'; update a;
		insert new Account(Name = 'Exec account');`)
	h.wantCount(1, "Contact WHERE LastName = 'Exec'")
	h.wantCount(1, "Account WHERE Name = 'Server one' AND Site = 'edited'")
	h.mustInsert("Account", `{"Name":"Server two"}`)
	h.command("exec", "insert new Account(Name = 'Exec again');")
	h.mustInsert("Account", `{"Name":"Server three"}`)
	h.wantCount(5, "Account")
	h.wantCount(1, "Contact")
	if h.starts != 3 {
		t.Errorf("the server started %d times, want once and after each of two commits", h.starts)
	}
	h.beside().wantCount(5, "Account")
}

func TestServerStartsAgainAfterAReset(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	h.mustInsert("Account", `{"Name":"Before"}`)
	h.command("db", "reset")
	h.wantCount(0, "Account")
	h.mustInsert("Account", `{"Name":"After"}`)
	h.wantCount(1, "Account WHERE Name = 'After'")
}

func TestServerKeepsItsStateWhenItCannotStartAgain(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	h.mustInsert("Account", `{"Name":"Server"}`)
	h.command("exec", "insert new Account(Name = 'Exec');")
	h.failure = errors.New("the project is broken")
	if got := h.serverCount("Account"); got != 1 {
		t.Errorf("the server finds %d Accounts, want its own one", got)
	}
	h.wantRefusal("the project is broken")
	if h.starts != 2 {
		t.Errorf("the server tried to start %d times for one commit", h.starts-1)
	}
	h.command("exec", "System.assertEquals(2, [SELECT COUNT() FROM Account]);", "--dry-run")
	h.failure = nil
	h.command("exec", "insert new Account(Name = 'Exec again');")
	h.wantCount(3, "Account")
}

// An upload names its records by ID. A save beside it changes nothing about
// them. After a reset the ID can name another record.
func TestServerKeepsAnOpenBulkJobUntilAReset(t *testing.T) {
	for _, reset := range []bool{false, true} {
		t.Run(fmt.Sprintf("reset %t", reset), func(t *testing.T) { testOpenBulkJob(t, reset) })
	}
}

func testOpenBulkJob(t *testing.T, reset bool) {
	h := newForeignCommitServer(t, nil)
	id := h.mustInsert("Account", `{"Name":"Target"}`)
	created := h.call(h.handler, http.MethodPost, foreignCommitREST+"jobs/ingest", `{"object":"Account","operation":"update","contentType":"CSV","lineEnding":"LF"}`)
	var job struct{ ID string }
	if err := json.Unmarshal(created.Body.Bytes(), &job); err != nil || job.ID == "" {
		t.Fatalf("create job = HTTP %d: %s", created.Code, created.Body)
	}
	upload := httptest.NewRequest(http.MethodPut, foreignCommitREST+"jobs/ingest/"+job.ID+"/batches", strings.NewReader("Id,Site\n"+id+",bulk\n"))
	upload.Header.Set("Content-Type", "text/csv")
	recorder := httptest.NewRecorder()
	h.handler.ServeHTTP(recorder, upload)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("upload = HTTP %d: %s", recorder.Code, recorder.Body)
	}

	complete := func(handler http.Handler) *httptest.ResponseRecorder {
		return h.call(handler, http.MethodPatch, foreignCommitREST+"jobs/ingest/"+job.ID, `{"state":"UploadComplete"}`)
	}
	if !reset {
		h.command("exec", "insert new Contact(LastName = 'Beside the job');")
		if closed := complete(h.handler); closed.Code != http.StatusOK {
			t.Fatalf("close job = HTTP %d: %s", closed.Code, closed.Body)
		}
		h.command("exec", "System.assertEquals('bulk', [SELECT Site FROM Account WHERE Name = 'Target'].Site);", "--dry-run")
		return
	}
	h.command("db", "reset")
	h.command("exec", "insert new Account(Name = 'Replacement');")
	closed, unknown := complete(h.handler), complete(h.beside().handler)
	if closed.Code != http.StatusNotFound || closed.Code != unknown.Code || closed.Body.String() != unknown.Body.String() {
		t.Fatalf("close job = HTTP %d: %s, want the answer of a new server, HTTP %d: %s", closed.Code, closed.Body, unknown.Code, unknown.Body)
	}
	h.command("exec", "Account a = [SELECT Id, Name, Site FROM Account]; System.assertEquals('"+id+"', String.valueOf(a.Id).left("+fmt.Sprint(len(id))+")); System.assertEquals('Replacement', a.Name); System.assertEquals(null, a.Site);", "--dry-run")
}

func TestServerTakesAChangedProject(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	h.mustInsert("Account", `{"Name":"Before"}`)
	writeTestFile(t, filepath.Join(h.root, "force-app/main/default/objects/Account/fields/Later__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Later__c</fullName><label>Later</label><type>Text</type><length>20</length></CustomField>`)
	h.command("db", "inspect")
	h.mustInsert("Account", `{"Name":"After","Later__c":"known"}`)
	// The server must see the new field before any other process writes.
	if got := h.serverCount("Account WHERE Later__c = 'known'"); got != 1 {
		t.Fatalf("rows after reload = %d, want 1", got)
	}
	// Anonymous Apex needs a grant on the new optional Text field.
	h.command("exec", `PermissionSet grant = new PermissionSet(Name='ReadChanges', Label='Read changes');
		insert grant;
		insert new FieldPermissions(ParentId=grant.Id, SobjectType='Account', Field='Account.Later__c', PermissionsRead=true);
		insert new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=grant.Id);`)
	h.wantCount(1, "Account WHERE Later__c = 'known'")
}

const foreignCommitPageMeta = `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><label>%s</label></ApexPage>`

func TestServerKeepsWritesOfAPage(t *testing.T) {
	files := map[string]string{
		"classes/OnLoad.cls":          "public class OnLoad { public OnLoad() { } public void go() { insert new Account(Name = 'From the page'); } }",
		"classes/OnLoad.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><status>Active</status></ApexClass>`,
		"pages/OnLoad.page":           `<apex:page controller="OnLoad" action="{!go}">loaded</apex:page>`,
		"pages/OnLoad.page-meta.xml":  fmt.Sprintf(foreignCommitPageMeta, "OnLoad"),
		"classes/Quiet.cls":           "public class Quiet { public Integer total { get; set; } public Quiet() { total = [SELECT COUNT() FROM Account]; } }",
		"classes/Quiet.cls-meta.xml":  `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><status>Active</status></ApexClass>`,
		"pages/Quiet.page":            `<apex:page controller="Quiet">{!total}</apex:page>`,
		"pages/Quiet.page-meta.xml":   fmt.Sprintf(foreignCommitPageMeta, "Quiet"),
	}
	open := func(h *foreignCommitServer, page string) {
		t.Helper()
		if response := h.call(h.handler, http.MethodGet, "/apex/"+page, ""); response.Code != http.StatusOK {
			t.Fatalf("GET %s = HTTP %d: %s", page, response.Code, response.Body)
		}
	}
	t.Run("saved on GET", func(t *testing.T) {
		h := newForeignCommitServer(t, files)
		open(h, "OnLoad")
		h.command("exec", "insert new Contact(LastName = 'Exec');")
		if got := h.serverCount("Account WHERE Name = 'From the page'"); got != 1 {
			t.Errorf("a read dropped the record of the page: %d rows", got)
		}
		h.beside().wantCount(1, "Account WHERE Name = 'From the page'")
		h.mustInsert("Account", `{"Name":"After"}`)
		h.wantCount(1, "Contact WHERE LastName = 'Exec'")
	})
	t.Run("delta refers to the saved page record after a competing insert", func(t *testing.T) {
		files := maps.Clone(files)
		files["classes/LinkContact.cls"] = `@RestResource(urlMapping='/link/*')
			global class LinkContact {
				@HttpPost global static void link() {
					Account a = [SELECT Id FROM Account WHERE Name = 'From the page' LIMIT 1];
					insert new Contact(LastName = 'Child', AccountId = a.Id);
				}
			}`
		files["classes/LinkContact.cls-meta.xml"] = files["classes/OnLoad.cls-meta.xml"]
		h := newForeignCommitServer(t, files)
		open(h, "OnLoad")
		h.command("exec", "insert new Account(Name = 'Other parent');")
		reply := h.call(h.handler, http.MethodPost, "/services/apexrest/link/1", "{}")
		if reply.Code != http.StatusOK {
			t.Fatalf("link to a page record = HTTP %d: %s", reply.Code, reply.Body)
		}
		h.wantCount(1, "Contact WHERE Account.Name = 'From the page'")
		h.wantCount(0, "Contact WHERE Account.Name = 'Other parent'")
		h.command("exec", "System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name = 'Other parent']);", "--dry-run")
	})
	t.Run("kept by a later full save", func(t *testing.T) {
		h := newForeignCommitServer(t, files)
		open(h, "OnLoad")
		h.mustInsert("Account", `{"Name":"Saves everything"}`)
		h.command("exec", "insert new Contact(LastName = 'Exec');")
		h.mustInsert("Account", `{"Name":"After"}`)
		h.wantCount(3, "Account")
		h.wantCount(1, "Contact")
	})
	t.Run("page that only reads", func(t *testing.T) {
		h := newForeignCommitServer(t, files)
		open(h, "Quiet")
		h.command("exec", "insert new Contact(LastName = 'Exec');")
		h.mustInsert("Account", `{"Name":"After"}`)
		h.wantCount(1, "Contact")
	})
}

func TestServerKeepsLightningRecords(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	created := h.call(h.handler, http.MethodPost, "/lightning/wire/createRecord", `{"apiName":"Account","fields":{"Name":"From LDS"}}`)
	if created.Code != http.StatusOK {
		t.Fatalf("createRecord = HTTP %d: %s", created.Code, created.Body)
	}
	h.command("exec", "insert new Contact(LastName = 'Exec');")
	if got := h.serverCount("Account WHERE Name = 'From LDS'"); got != 1 {
		t.Errorf("a read dropped the Lightning record: %d rows", got)
	}
	h.beside().wantCount(1, "Account WHERE Name = 'From LDS'")
	h.mustInsert("Account", `{"Name":"After"}`)
	h.wantCount(1, "Contact WHERE LastName = 'Exec'")
}

func TestTwoServersShareToolingMetadata(t *testing.T) {
	h := newForeignCommitServer(t, nil)
	other := h.beside()
	ids := map[string]bool{}
	tooling := func(handler http.Handler, object, body string) {
		t.Helper()
		response := h.call(handler, http.MethodPost, foreignCommitREST+"tooling/sobjects/"+object, body)
		var created struct{ ID string }
		if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil || response.Code != http.StatusCreated || created.ID == "" {
			t.Fatalf("create %s = HTTP %d: %s", object, response.Code, response.Body)
		}
		if ids[created.ID] {
			t.Errorf("%s got the ID %s of another record", object, created.ID)
		}
		ids[created.ID] = true
	}
	tooling(h.handler, "MetadataContainer", `{"Name":"First"}`)
	tooling(other.handler, "MetadataContainer", `{"Name":"Second"}`)
	tooling(h.handler, "MetadataContainer", `{"Name":"Third"}`)
	tooling(other.handler, "ApexClass", `{"Body":"public class FromOther { public static void go() { insert new Account(Name = 'Ran FromOther'); } }"}`)
	run := h.call(h.handler, http.MethodGet, foreignCommitREST+"tooling/executeAnonymous/?anonymousBody="+url.QueryEscape("FromOther.go();"), "")
	if run.Code != http.StatusOK || !strings.Contains(run.Body.String(), `"success":true`) {
		t.Fatalf("run the class of the other server = HTTP %d: %s", run.Code, run.Body)
	}
	h.wantCount(1, "Account WHERE Name = 'Ran FromOther'")
	saved, err := storage.LoadSQLite(h.db)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(saved.Metadata.ToolingRecords); got != 4 {
		t.Errorf("saved Tooling records = %d, want 4", got)
	}
}

// A start must not write to a database that is up to date. Two servers would
// otherwise make each other start again on every request.
func TestTwoServersComeToRest(t *testing.T) {
	for name, files := range map[string]map[string]string{"records only": nil, "with a Flow": {
		"flows/Stamp.flow-meta.xml": `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><label>Stamp</label><processType>AutoLaunchedFlow</processType><start><connector><targetReference>Set</targetReference></connector><object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordBeforeSave</triggerType></start><assignments><name>Set</name><label>Set</label><assignmentItems><assignToReference>$Record.Site</assignToReference><operator>Assign</operator><value><stringValue>flow</stringValue></value></assignmentItems></assignments><status>Active</status></Flow>`,
	}} {
		t.Run(name, func(t *testing.T) {
			h := newForeignCommitServer(t, files)
			other := h.beside()
			for i := range 3 {
				h.mustInsert("Account", fmt.Sprintf(`{"Name":"First %d"}`, i))
				other.mustInsert("Account", fmt.Sprintf(`{"Name":"Second %d"}`, i))
			}
			if files != nil {
				h.wantCount(6, "Account WHERE Site = 'flow'")
			}
			h.wantCount(6, "Account")
			other.wantCount(6, "Account")
			before := h.starts + other.starts
			for range 3 {
				h.serverCount("Account")
				other.serverCount("Account")
			}
			if after := h.starts + other.starts; after != before {
				t.Errorf("reading made the servers start %d times", after-before)
			}
		})
	}
}

func TestDevReloadReadsAgainAcrossRestart(t *testing.T) {
	class := func(name string) string {
		return "public class Stamp { public static void save() { insert new Account(Name = '" + name + "'); } }"
	}
	h := newForeignCommitServer(t, map[string]string{"classes/Stamp.cls": class("Earlier")})
	reads := 0
	err := reloadDevProject(h.handler, func() (devProjectState, error) {
		reads++
		state, err := loadDevProject(h.root, loadProjectIndex)
		if reads == 1 {
			// The watcher has finished reading. Change the file and restart
			// before it gets to publish what it read.
			writeTestFile(t, filepath.Join(h.root, "force-app/main/default/classes/Stamp.cls"), class("Current"))
			h.command("exec", "insert new Account(Name = 'Peer');")
			h.wantCount(1, "Account")
		}
		return state, err
	})
	if err != nil {
		t.Fatal(err)
	}
	run := h.call(h.handler, http.MethodGet, foreignCommitREST+"tooling/executeAnonymous/?anonymousBody="+url.QueryEscape("Stamp.save();"), "")
	if run.Code != http.StatusOK || !strings.Contains(run.Body.String(), `"success":true`) {
		t.Fatalf("execute saved class = HTTP %d: %s", run.Code, run.Body)
	}
	h.wantCount(1, "Account WHERE Name = 'Current'")
	if reads != 2 {
		t.Errorf("read project %d times, want 2", reads)
	}
}
