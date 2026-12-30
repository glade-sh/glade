package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// Every row of the capture: what a save by REST, a collection or Bulk 2.0 takes,
// what it refuses, and what a query, a record and a result file answer.
func TestRequestValuesNative(t *testing.T) {
	const dir = "testdata/conformance/request_values/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ api, object string }
	groups := map[key][][]string{}
	var order []key
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 {
			t.Fatalf("row %q", line)
		}
		k := key{row[0], row[2]}
		if groups[k] == nil {
			order = append(order, k)
		}
		groups[k] = append(groups[k], row)
	}
	if len(order) != 8 {
		t.Fatalf("%d groups", len(order))
	}
	files := valueFormFiles(t)
	for _, k := range order {
		t.Run(k.api+"/"+k.object, func(t *testing.T) { replayRequestValues(t, files, k.api, k.object, groups[k]) })
	}
}

func replayRequestValues(t *testing.T, files map[string]string, api, object string, rows [][]string) {
	host, org := valueFormHost(t, files)
	base := "/services/data/v" + api + "/"
	send := func(method, path, contentType, body string) (int, string) {
		r := httptest.NewRequest(method, base+path, strings.NewReader(body))
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		w := httptest.NewRecorder()
		host.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	query := func(soql string) string {
		code, body := send("GET", "query?q="+url.QueryEscape(soql), "", "")
		var answer struct{ Records []map[string]any }
		decoder := json.NewDecoder(strings.NewReader(body))
		decoder.UseNumber()
		if code != http.StatusOK || decoder.Decode(&answer) != nil {
			return fmt.Sprint(code, body)
		}
		for _, record := range answer.Records {
			delete(record, "attributes")
			delete(record, "Id")
		}
		if answer.Records == nil {
			return "[]"
		}
		text, _ := json.Marshal(answer.Records)
		return string(text)
	}
	check := func(row []string, status int, answer string) {
		t.Helper()
		want := row[8]
		if row[7] != "" && row[7] != fmt.Sprint(status) || !sameJSON(answer, want) {
			t.Errorf("%s %s %s %s:\n got %d %s\nwant %s %s", row[3], row[4], row[5], row[6], status, answer, row[7], want)
		}
	}
	id := ""
	var bulkCases [][]string
	for _, row := range rows {
		if row[4] == "bulk query" {
			bulkCases = append(bulkCases, row)
		}
	}
	results := map[string][]string{}
	for _, row := range rows {
		if api == "50.0" && (row[4] == "rest get" || strings.HasPrefix(row[4], "collection ") || row[4] == "records after") {
			continue // The local server has these routes from another version on.
		}
		label, field, sent := row[3]+"."+api+"."+row[1], row[5], row[6]
		switch row[4] {
		case "rest insert":
			code, body := send("POST", "sobjects/"+object, "application/json", `{"Name":"`+label+`","`+field+`":`+sent+`}`)
			var saved struct{ ID string }
			_ = json.Unmarshal([]byte(body), &saved)
			id = saved.ID
			check(row, code, body)
		case "rest query":
			check(row, 0, query("SELECT "+field+",Seen__c FROM "+object+" WHERE Name='"+label+"'"))
		case "rest get":
			code, body := send("GET", "sobjects/"+object+"/"+id+"?fields="+field, "", "")
			check(row, code, body)
		case "collection upsert first", "collection upsert second":
			step := strings.TrimPrefix(row[4], "collection upsert ")
			if step == "first" {
				table := org.Objects[object]
				for key, record := range table.Records {
					if _, ok := record.Fields[field]; ok {
						table.DeleteRecord(key)
					}
				}
				org.Objects[object] = table
				storage.RebuildObjectIndexes(org, object)
			}
			code, body := send("PATCH", "composite/sobjects/"+object+"/"+field, "application/json", `{"allOrNone":false,"records":[{"attributes":{"type":"`+object+`"},"Name":"pair `+step+`","`+field+`":`+sent+`}]}`)
			check(row, code, body)
		case "records after":
			check(row, 0, query("SELECT Name,"+field+",Seen__c FROM "+object+" WHERE "+field+" != null ORDER BY Name"))
		case "job":
			results = runValueJob(t, send, object, api, bulkCases)
			check(row, http.StatusOK, results["job"][0])
		case "successfulResults", "failedResults":
			// The capture lists the rows of a file in the order of the job.
			lines := results[row[4]]
			if len(lines) == 0 {
				t.Errorf("no more %s, want %s", row[4], row[8])
				continue
			}
			if got := lines[0]; got != row[8] {
				t.Errorf("%s:\n got %s\nwant %s", row[4], got, row[8])
			}
			results[row[4]] = lines[1:]
		case "bulk query":
			check(row, 0, query("SELECT "+field+",Seen__c FROM "+object+" WHERE Name='bulk "+label+"'"))
		default:
			t.Fatalf("step %q", row[4])
		}
	}
	for file, lines := range results {
		if file != "job" && len(lines) != 0 {
			t.Errorf("%s has %d more rows: %s", file, len(lines), lines[0])
		}
	}
}

var valueRecordID = regexp.MustCompile(`\ba[0-9A-Za-z]{14}([0-9A-Za-z]{3})?\b`)

func runValueJob(t *testing.T, send func(method, path, contentType, body string) (int, string), object, api string, cases [][]string) map[string][]string {
	t.Helper()
	columns := []string{"At__c", "Box__c", "Clock__c", "Cur__c", "Day__c", "Num__c", "Pct__c", "Txt__c", "Whole__c"}
	var body strings.Builder
	body.WriteString("Name," + strings.Join(columns, ",") + "\n")
	for _, row := range cases {
		fmt.Fprintf(&body, `"bulk %s.%s.%s"`, row[3], api, row[1])
		for _, column := range columns {
			cell := ""
			if column == row[5] {
				cell = row[6]
			}
			body.WriteString(`,"` + cell + `"`)
		}
		body.WriteString("\n")
	}
	code, answer := send("POST", "jobs/ingest", "application/json", `{"object":"`+object+`","operation":"insert","contentType":"CSV","lineEnding":"LF"}`)
	var job struct{ ID string }
	if json.Unmarshal([]byte(answer), &job) != nil || job.ID == "" {
		t.Fatalf("job: %d %s", code, answer)
	}
	send("PUT", "jobs/ingest/"+job.ID+"/batches", "text/csv", body.String())
	send("PATCH", "jobs/ingest/"+job.ID, "application/json", `{"state":"UploadComplete"}`)
	_, answer = send("GET", "jobs/ingest/"+job.ID, "", "")
	var state struct {
		State                  string
		NumberRecordsProcessed int
		NumberRecordsFailed    int
	}
	_ = json.Unmarshal([]byte(answer), &state)
	out := map[string][]string{"job": {fmt.Sprintf("state=%s numberRecordsProcessed=%d numberRecordsFailed=%d", state.State, state.NumberRecordsProcessed, state.NumberRecordsFailed)}}
	for _, file := range []string{"successfulResults", "failedResults"} {
		_, answer = send("GET", "jobs/ingest/"+job.ID+"/"+file+"/", "", "")
		if _, err := csv.NewReader(strings.NewReader(answer)).ReadAll(); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, line := range strings.Split(strings.TrimSpace(answer), "\n") {
			out[file] = append(out[file], valueRecordID.ReplaceAllString(line, "ID"))
		}
	}
	return out
}

// sameJSON compares two answers with the digits of their numbers.
func sameJSON(got, want string) bool {
	if got == want {
		return true
	}
	decode := func(text string) (value any, ok bool) {
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		return value, decoder.Decode(&value) == nil
	}
	left, leftOK := decode(valueRecordID.ReplaceAllString(got, "ID"))
	right, rightOK := decode(want)
	return leftOK && rightOK && reflect.DeepEqual(left, right)
}

// valueFormFiles is the project of the capture.
func valueFormFiles(t *testing.T) map[string]string {
	t.Helper()
	const dir = "testdata/conformance/request_values/"
	files := map[string]string{}
	err := filepath.WalkDir(dir+"source/force-app/main/default", func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		name, _ := filepath.Rel(dir+"source/force-app/main/default", path)
		files[name] = string(body)
		switch filepath.Ext(name) {
		case ".cls":
			files[name+"-meta.xml"] = `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`
		case ".trigger":
			files[name+"-meta.xml"] = `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func valueFormHost(t *testing.T, files map[string]string) (*Server, *storage.OrgState) {
	t.Helper()
	root := deployProject(t, files)
	org := testOrg()
	host := deployServer(t, root, &org, nil).server
	schema, err := gladeschema.LoadProject(host.Source.Project)
	if err != nil {
		t.Fatal(err)
	}
	for name, describe := range sobject.BuildDescribeRegistry(schema).Objects {
		if strings.HasPrefix(name, "Value") {
			org.Objects[name] = storage.NewObjectState(sobject.ToObjectDefinition(describe))
		}
	}
	org.ClearRuntimeSchemaStamp()
	storage.EnsureStandardObject(&org, "User")
	users := org.Objects["User"]
	users.PutRecord("005000000000aBLAAY", storage.Record{ID: "005000000000aBLAAY", Object: "User", Fields: map[string]storage.Value{
		"Username": storage.StringValue("admin@example.invalid"), "IsActive": storage.BooleanValue(true), "TimeZoneSidKey": storage.StringValue("America/Los_Angeles")}})
	org.Objects["User"] = users
	org.DisplayUser = nil
	return host, &org
}
