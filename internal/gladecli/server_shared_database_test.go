package gladecli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

// One child process runs real exec commands. The pipes let the parent choose
// where a commit falls inside a slow HTTP request without relying on sleeps.
func sharedDatabaseExec(t *testing.T, db string) func(string) {
	t.Helper()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "-test.run=^TestServerSharedDatabaseModel$")
	cmd.Dir = filepath.Dir(db)
	cmd.Env = append(os.Environ(), shardSelectorEnv+"=", "GLADE_TEST_SHARED_DB="+db)
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewScanner(output)
	t.Cleanup(func() {
		_ = input.Close()
		for lines.Scan() {
		}
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	})
	return func(name string) {
		t.Helper()
		if _, err := fmt.Fprintln(input, name); err != nil {
			t.Fatal(err)
		}
		if !lines.Scan() || lines.Text() != "saved" {
			t.Fatalf("exec failed for %s: %s", name, lines.Text())
		}
	}
}

type modelDownload struct {
	*httptest.ResponseRecorder
	started, resume chan struct{}
}

func (d *modelDownload) Write(b []byte) (int, error) {
	if d.Body.Len() == 0 {
		close(d.started)
		<-d.resume
	}
	return d.ResponseRecorder.Write(b)
}

func TestServerSharedDatabaseModel(t *testing.T) {
	if db := os.Getenv("GLADE_TEST_SHARED_DB"); db != "" {
		input := bufio.NewScanner(os.Stdin)
		for input.Scan() {
			stmt := "insert new Account(Name = '" + input.Text() + "');"
			var diagnostic bytes.Buffer
			if Run(t.Context(), []string{"exec", "--db", db, "--debug-log", "-", stmt}, io.Discard, &diagnostic) != 0 {
				t.Fatal(diagnostic.String())
			}
			fmt.Println("saved")
		}
		if err := input.Err(); err != nil {
			t.Fatal(err)
		}
		return
	}

	db := filepath.Join(t.TempDir(), "shared.sqlite")
	disk, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	org := storage.NewOrgState()
	account := storageBaseline().Objects["Account"]
	account.Definition.Fields["Description"] = storage.Field{APIName: "Description", Type: storage.FieldString}
	org.Objects["Account"] = account
	users := storage.NewObjectState(storage.ObjectDefinition{APIName: "User", KeyPrefix: "005"})
	users.PutRecord(storage.DefaultUserID, storage.Record{ID: storage.DefaultUserID, Object: "User", Fields: map[string]storage.Value{"IsActive": storage.BooleanValue(true)}})
	org.Objects["User"] = users
	storage.ResetNonPlatformData(&org)
	if err := disk.Save(org); err != nil {
		t.Fatal(err)
	}
	run := sharedDatabaseExec(t, db)
	starts := 0
	var live [2]*server.Server
	project := modelProject(t)
	start := func(index int) *server.RestartingServer {
		t.Helper()
		h, err := server.NewRestartingServer(func() (*server.Server, error) {
			starts++
			store, loaded, err := openDBStore(io.Discard, db, ".")
			if err != nil {
				return nil, err
			}
			srv := server.NewWithStoreAndSource(&loaded, store, project.source)
			srv.SetProjectRuntime(project.index, project.runtime, project.runtimeErr)
			srv.VisualforceHTMLUserID = storage.DefaultUserID
			srv.OnClose = store.Close
			live[index] = srv
			return srv, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	servers := [2]*server.RestartingServer{start(0), start(1)}
	defer func() {
		for _, s := range servers {
			_ = s.Close()
		}
	}()
	const records = foreignCommitREST + "sobjects/Account"
	const query = foreignCommitREST + "query?q=SELECT+Id,Name,Description+FROM+Account"
	model := org.Clone()
	var ids, deleted []storage.ID
	var step, saved, refused, downloads, commands int
	writer := -1
	request := func(s *server.RestartingServer, method, path string, body io.Reader) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, body)
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, r)
		return rec
	}
	send := func(index int, method, path, body string, status int) {
		t.Helper()
		rec := request(servers[index], method, path, strings.NewReader(body))
		if rec.Code != status {
			t.Fatalf("step %d: %s HTTP %d, want %d", step, method, rec.Code, status)
		}
		writer = index
	}
	read := func(rec *httptest.ResponseRecorder, want storage.OrgState) {
		t.Helper()
		var reply struct {
			TotalSize int
			Records   []struct {
				ID                storage.ID
				Name, Description string
			}
		}
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &reply) != nil || reply.TotalSize != len(reply.Records) {
			t.Fatalf("step %d: query HTTP %d, records %d", step, rec.Code, len(reply.Records))
		}
		seen := map[storage.ID]bool{}
		for _, row := range reply.Records {
			key := storage.IDIdentityKey(row.ID)
			_, expected, ok := storage.LookupRecordByID(want.Objects["Account"].Records, key)
			if seen[key] || !ok || expected.System.IsDeleted || expected.Fields["Name"].String != row.Name || expected.Fields["Description"].String != row.Description {
				t.Fatalf("step %d: query doubled or changed a record", step)
			}
			seen[key] = true
		}
		for id, row := range want.Objects["Account"].Records {
			if seen[storage.IDIdentityKey(id)] == row.System.IsDeleted {
				t.Fatalf("step %d: query membership changed", step)
			}
		}
	}
	check := func() {
		t.Helper()
		diskOrg, err := disk.Load()
		if err != nil {
			t.Fatal(err)
		}
		bindModelTimes(t, &model, diskOrg)
		checkModelState(t, step, "disk", model, diskOrg)
		for i, srv := range servers {
			// Check the writer before any GET can replace it.
			if writer == i {
				checkModelState(t, step, "writer", model, *live[i].Org)
			}
			read(request(srv, "GET", query, nil), model)
			checkModelState(t, step, fmt.Sprintf("server %d", i), model, *live[i].Org)
			// Export exposes all field maps, including rows hidden by SOQL.
			reply := request(srv, "GET", foreignCommitREST+"glade/fixture", nil)
			got, err := storage.ReadFixture(reply.Body)
			if reply.Code != http.StatusOK || err != nil || !maps.Equal(got.IDSequences, model.IDSequences) {
				t.Fatalf("step %d server %d: export HTTP %d, error %v or changed counters", step, i, reply.Code, err)
			}
			checkModelExport(t, step, i, model, got)
		}
		writer = -1
	}
	insert := func(index int, name string, viaExec bool) {
		t.Helper()
		id := modelAccount(t, &model, name)
		if viaExec {
			run(name)
			commands++
			writer = -1
		} else {
			rec := request(servers[index], "POST", records, strings.NewReader(`{"Name":"`+name+`"}`))
			var created struct {
				ID      storage.ID
				Success bool
			}
			if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &created) != nil || !created.Success {
				t.Fatalf("step %d: insert HTTP %d", step, rec.Code)
			}
			if !storage.IDsEqual(id, created.ID) {
				t.Fatalf("step %d: missing or reused ID, expected slot %d", step, model.IDSequences["Account"])
			}
			writer = index
		}
		ids = append(ids, id)
		saved++
	}
	edit := func(id storage.ID, field, value string, remove bool) {
		table := model.Objects["Account"]
		row := table.Records[id].Clone()
		if field != "" {
			row.Fields[field] = storage.StringValue(value)
		}
		row.System.IsDeleted = remove
		row.System.LastModifiedByID = storage.DefaultUserID
		row.System.LastModifiedDate = ""
		row.System.SystemModstamp = ""
		table.PutRecord(id, row)
		model.Objects["Account"] = table
		saved++
	}
	random := rand.New(rand.NewPCG(55, 1))
	var deletes, restores, descriptions int
	for step = 0; step < 300; step++ {
		index := random.IntN(2)
		s := servers[index]
		name := fmt.Sprintf("row-%d", step)
		switch choice := random.IntN(24); {
		case choice == 0:
			insert(index, name, true)
		case choice < 5 || len(ids) == 0:
			insert(index, name, false)
		case choice < 9:
			id := ids[random.IntN(len(ids))]
			field := "Name"
			if choice == 8 {
				field = "Description"
				descriptions++
			}
			send(index, "PATCH", records+"/"+string(id), `{"`+field+`":"`+name+`"}`, http.StatusNoContent)
			edit(id, field, name, false)
		case choice < 11:
			before := model.Clone()
			body, send := io.Pipe()
			result := make(chan *httptest.ResponseRecorder, 1)
			go func() { result <- request(s, "POST", records, body) }()
			if _, err := io.WriteString(send, `{"Name":"refused-`); err != nil {
				t.Fatal(err)
			}
			insert(1-index, name, random.IntN(4) == 0)
			_, _ = io.WriteString(send, name+`"}`)
			_ = send.Close()
			rec := <-result
			if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "another process changed") {
				t.Fatalf("step %d: expected refusal, got HTTP %d", step, rec.Code)
			}
			checkModelState(t, step, "refused writer", before, *live[index].Org)
			refused++
		case choice < 13:
			before := model.Clone()
			d := &modelDownload{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
			done := make(chan struct{})
			go func() { defer close(done); s.ServeHTTP(d, httptest.NewRequest("GET", query, nil)) }()
			<-d.started
			insert(1-index, name, false)
			read(request(s, "GET", query, nil), model)
			close(d.resume)
			<-done
			read(d.ResponseRecorder, before)
			downloads++
		case choice == 13:
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			servers[index] = start(index)
		case choice == 14:
			j := random.IntN(len(ids))
			id := ids[j]
			send(index, "DELETE", records+"/"+string(id), "", http.StatusNoContent)
			ids = append(ids[:j], ids[j+1:]...)
			deleted = append(deleted, id)
			edit(id, "", "", true)
			deletes++
		case choice == 15 && len(deleted) > 0:
			id := deleted[len(deleted)-1]
			send(index, "POST", foreignCommitREST+"glade/db-manager/objects/Account/records/"+string(id)+"/undelete", "", http.StatusOK)
			deleted = deleted[:len(deleted)-1]
			ids = append(ids, id)
			edit(id, "", "", false)
			restores++
		default:
			read(request(s, "GET", query, nil), model)
		}
		check()
	}
	// Reset, import chosen IDs ahead of the counter, and cross both spellings.
	send(1, "POST", foreignCommitREST+"glade/reset/data", "", http.StatusOK)
	model = org.Clone()
	check()
	step++
	fixture := storage.NewFixture()
	imported := storage.FixtureObject{Name: "Account"}
	for i := 1; i <= 2; i++ {
		id := modelAccountID(uint64(i))
		if i == 1 {
			id = storage.ID(storage.ID18(string(id)))
		}
		fields := map[string]storage.Value{"Name": storage.StringValue(fmt.Sprintf("import-%d", i)), "Description": storage.StringValue("keep")}
		if i == 2 {
			fields["ParentId"] = storage.IDValue(imported.Records[0].ID)
		}
		imported.Records = append(imported.Records, storage.FixtureRecord{ID: id, Fields: fields})
		table := model.Objects["Account"]
		table.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: fields})
		model.Objects["Account"] = table
	}
	fixture.Objects = []storage.FixtureObject{imported}
	data, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	send(0, "POST", foreignCommitREST+"glade/fixture", string(data), http.StatusOK)
	model.IDSequences["Account"] = 2
	check()
	step++
	// The second server merges the other spelling into the stored key.
	first := imported.Records[0]
	first.Fields = map[string]storage.Value{"Name": storage.StringValue("merged"), "Description": storage.StringValue("keep")}
	accounts := model.Objects["Account"]
	accounts.PutRecord(first.ID, storage.Record{ID: first.ID, Object: "Account", Fields: first.Fields})
	model.Objects["Account"] = accounts
	first.ID = storage.IDIdentityKey(first.ID)
	merge := func(index int, objects ...storage.FixtureObject) {
		t.Helper()
		f := storage.NewFixture()
		f.Objects = objects
		body, err := json.Marshal(f)
		if err != nil {
			t.Fatal(err)
		}
		send(index, "POST", foreignCommitREST+"glade/fixture?mode=merge", string(body), http.StatusOK)
		check()
		step++
	}
	merge(1, storage.FixtureObject{Name: "Account", Records: []storage.FixtureRecord{first}})
	// Import both kinds of history before either source table exists.
	mirror := func(name string, ids ...storage.ID) storage.FixtureObject {
		table := storage.NewObjectState(storage.ObjectDefinition{APIName: name})
		block := storage.FixtureObject{Name: name}
		for _, id := range ids {
			fields := map[string]storage.Value{"Comments": storage.StringValue("retained")}
			table.PutRecord(id, storage.Record{ID: id, Object: name, Fields: fields})
			block.Records = append(block.Records, storage.FixtureRecord{ID: id, Fields: fields})
		}
		model.Objects[name] = table
		return block
	}
	model.IDSequences["ProcessInstanceStep"] = 7
	model.IDSequences["ProcessInstanceWorkitem"] = 4
	merge(0, mirror("ProcessInstanceHistory", "04h100000000007", "04i100000000004"))
	model.IDSequences["ProcessInstanceStep"] = 9
	merge(1, mirror("ProcessInstanceStep", "04h100000000007", "04h100000000009"))
	insert(1, "after-import", false)
	check()
	step++
	insert(0, "from-exec", true)
	check()
	step++
	// A page load saves what its action writes before it answers: once per load,
	// and the next server to open the database starts after both rows.
	for load := 0; load < 2; load++ {
		send(0, "GET", "/apex/OnLoad", "", http.StatusOK)
		modelAccount(t, &model, "Page")
		check()
		step++
	}
	if err := servers[0].Close(); err != nil {
		t.Fatal(err)
	}
	servers[0] = start(0)
	check()
	step++
	insert(0, "save-page", false)
	check()
	step++
	send(1, "POST", "/services/apexrest/work/1", "{}", http.StatusOK)
	modelAccount(t, &model, "Queued")
	modelQueue(t, &model)
	check()
	t.Logf("%d steps, %d saved (%d exec), %d refused, %d long downloads, %d starts, %d deletes, %d restores", step+1, saved, commands, refused, downloads, starts, deletes, restores)
	if refused == 0 || downloads == 0 || commands == 0 || starts <= 2 || deletes == 0 || restores == 0 || descriptions == 0 {
		t.Fatal("missing interleavings")
	}
}

func modelAccountID(n uint64) storage.ID {
	return storage.ID(fmt.Sprintf("0011%011s", strings.ToUpper(strconv.FormatUint(n, 36))))
}

func modelAccount(t *testing.T, model *storage.OrgState, name string) storage.ID {
	t.Helper()
	table := model.Objects["Account"]
	for {
		model.IDSequences["Account"]++
		id := modelAccountID(model.IDSequences["Account"])
		if _, _, ok := storage.LookupRecordByID(table.Records, id); ok {
			continue
		}
		table.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
			"Name":             storage.StringValue(name),
			"CleanStatus":      storage.StringValue("Pending"),
			"IsDeleted":        storage.BooleanValue(false),
			"IsCustomerPortal": storage.BooleanValue(false),
		}, System: storage.SystemFields{
			CreatedByID: storage.DefaultUserID, LastModifiedByID: storage.DefaultUserID, OwnerID: storage.DefaultUserID,
		}})
		model.Objects["Account"] = table
		return id
	}
}

// Bind only the clock readings of this step. Later checks keep those exact values.
func bindModelTimes(t *testing.T, model *storage.OrgState, actual storage.OrgState) {
	t.Helper()
	for _, object := range []string{"Account", "AsyncApexJob"} {
		table := model.Objects[object]
		for id, row := range table.Records {
			if row.System.LastModifiedByID == "" || row.System.LastModifiedDate != "" {
				continue
			}
			observed := actual.Objects[object].Records[id]
			stamp := observed.System.LastModifiedDate
			if _, err := time.Parse(time.RFC3339, stamp); err != nil {
				t.Fatalf("%s missing or invalid audit time", object)
			}
			if row.System.CreatedByID != "" && row.System.CreatedDate == "" {
				row.System.CreatedDate = stamp
			}
			row.System.LastModifiedDate = stamp
			row.System.SystemModstamp = stamp
			if object == "AsyncApexJob" {
				row.Fields["CompletedDate"] = storage.DateTimeValue(stamp)
			}
			table.PutRecord(id, row)
		}
	}
}

func checkModelExport(t *testing.T, step, server int, want storage.OrgState, got storage.Fixture) {
	t.Helper()
	seen := make(map[string]bool)
	for _, object := range got.Objects {
		rows := want.Objects[object.Name].Records
		if seen[object.Name] || len(rows) != len(object.Records) {
			t.Fatalf("step %d server %d: export changed %s count", step, server, object.Name)
		}
		seen[object.Name] = true
		ids := make(map[storage.ID]bool)
		_, owned := storage.ResolveFieldName(want.Objects[object.Name].Definition, want.Namespace, "OwnerId")
		for _, row := range object.Records {
			record, ok := rows[row.ID]
			if _, named := record.GetField("OwnerId"); owned && !named && record.System.OwnerID != "" {
				// The export names the owner that a save set.
				record.Fields = maps.Clone(record.Fields)
				record.Fields["OwnerId"] = storage.IDValue(record.System.OwnerID)
			}
			a, err := json.Marshal(row.Fields)
			b, expectedErr := json.Marshal(record.Fields)
			if !ok || ids[row.ID] || err != nil || expectedErr != nil || !bytes.Equal(a, b) || !slices.Equal(row.ExplicitNulls, slices.Sorted(maps.Keys(record.ExplicitNulls))) {
				t.Fatalf("step %d server %d: changed or duplicate %s in export", step, server, object.Name)
			}
			ids[row.ID] = true
		}
	}
	for name, table := range want.Objects {
		if len(table.Records) != 0 && !seen[name] {
			t.Fatalf("step %d server %d: export missing %s", step, server, name)
		}
	}
}

func checkModelState(t *testing.T, step int, where string, want, got storage.OrgState) {
	t.Helper()
	if !maps.Equal(want.IDSequences, got.IDSequences) {
		t.Fatalf("step %d %s: counters %v, want %v", step, where, got.IDSequences, want.IDSequences)
	}
	for name, table := range got.Objects {
		if len(table.Records) != len(want.Objects[name].Records) {
			t.Fatalf("step %d %s: %d %s records, want %d", step, where, len(table.Records), name, len(want.Objects[name].Records))
		}
	}
	for name, table := range want.Objects {
		seen := map[storage.ID]bool{}
		for id, row := range table.Records {
			actual, ok := got.Objects[name].Records[id]
			key := storage.IDIdentityKey(id)
			if !ok || seen[key] || row.ID != id || actual.ID != id {
				t.Fatalf("step %d %s: missing or doubled %s", step, where, name)
			}
			seen[key] = true
			a, err := json.Marshal(actual)
			b, wantErr := json.Marshal(row)
			if err != nil || wantErr != nil || !bytes.Equal(a, b) {
				var x, y map[string]json.RawMessage
				_ = json.Unmarshal(a, &x)
				_ = json.Unmarshal(b, &y)
				for k, v := range x {
					if !bytes.Equal(v, y[k]) {
						var diff []string
						for field, value := range actual.Fields {
							if !storage.ValuesEqual(row.Fields[field], value) {
								diff = append(diff, field)
							}
						}
						t.Fatalf("step %d %s: changed %s.%s, differing fields %v (fields %v, want %v)", step, where, name, k, diff, slices.Sorted(maps.Keys(actual.Fields)), slices.Sorted(maps.Keys(row.Fields)))
					}
				}
				t.Fatalf("step %d %s: incomplete %s row", step, where, name)
			}
		}
	}
}

func modelProject(t *testing.T) devProjectState {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	dir := filepath.Join(root, "force-app/main/default")
	for name, source := range map[string]string{
		"OnLoad":   "public class OnLoad {public OnLoad() {} public void go() {insert new Account(Name='Page');}}",
		"SaveJob":  "public class SaveJob implements Queueable {public void execute(QueueableContext c) {insert new Account(Name='Queued');}}",
		"StartJob": "@RestResource(urlMapping='/work/*') global class StartJob {@HttpPost global static String submit() {System.enqueueJob(new SaveJob()); return 'ok';}}",
	} {
		writeTestFile(t, filepath.Join(dir, "classes", name+".cls"), source)
		writeTestFile(t, filepath.Join(dir, "classes", name+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>65.0</apiVersion><status>Active</status></ApexClass>`)
	}
	writeTestFile(t, filepath.Join(dir, "pages/OnLoad.page"), `<apex:page controller="OnLoad" action="{!go}">loaded</apex:page>`)
	writeTestFile(t, filepath.Join(dir, "pages/OnLoad.page-meta.xml"), fmt.Sprintf(foreignCommitPageMeta, "OnLoad"))
	project, err := loadDevProject(root, loadProjectIndex)
	if err != nil {
		t.Fatal(err)
	}
	if project.runtimeErr != nil {
		t.Fatal(project.runtimeErr)
	}
	return project
}

func modelQueue(t *testing.T, model *storage.OrgState) {
	t.Helper()
	class := storage.Record{ID: "01p6a1826ff796f", Object: "ApexClass", Fields: map[string]storage.Value{"Name": storage.StringValue("SaveJob"), "NamespacePrefix": storage.NullValue()}}
	job := storage.Record{ID: "707000000000001", Object: "AsyncApexJob", System: storage.SystemFields{CreatedByID: storage.DefaultUserID, LastModifiedByID: storage.DefaultUserID}, Fields: map[string]storage.Value{
		"Status": storage.StringValue("Completed"), "JobType": storage.StringValue("Queueable"), "ApexClassId": storage.IDValue(class.ID), "ApexClassName": storage.StringValue("SaveJob"), "MethodName": storage.NullValue(),
		"JobItemsProcessed": storage.IntegerValue(0), "NumberOfErrors": storage.IntegerValue(0), "TotalJobItems": storage.IntegerValue(0),
	}}
	for _, row := range []storage.Record{class, job} {
		table := storage.NewObjectState(storage.ObjectDefinition{APIName: row.Object})
		table.PutRecord(row.ID, row)
		model.Objects[row.Object] = table
	}
	model.IDSequences["AsyncApexJob"] = 1
}
