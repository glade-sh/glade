package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const collectionParentDir = "testdata/conformance/collection_parent_and_flow_text/"

type collectionParentHost struct {
	t       *testing.T
	user    storage.ID
	server  *Server
	seq     int
	good    map[string]string
	missing map[string]map[string]string
}

func newCollectionParentHost(t *testing.T) *collectionParentHost {
	t.Helper()
	return newParentHost(t, collectionParentDir+"source")
}

func newParentHost(t *testing.T, source string) *collectionParentHost {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		name, _ := filepath.Rel(source, path)
		writeServerTestFile(t, filepath.Join(root, name), string(body))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, shape)
	flows, err := automation.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(index)
	for _, name := range []string{"Account", "Contact"} {
		storage.EnsureStandardObject(&org, name)
	}
	automation.ApplyToOrg(&org, flows)
	server := NewWithSource(&org, SourceMetadata{Project: p})
	t.Cleanup(func() { server.Close() })
	server.SetProjectIndex(index)
	h := &collectionParentHost{t: t, server: server, good: map[string]string{}, missing: map[string]map[string]string{}}
	h.insert("CpPar__c", `"Name":"guard"`)
	for _, object := range []string{"Account", "CpPar__c"} {
		good := h.insert(object, `"Name":"good"`)[:15]
		gone := h.insert(object, `"Name":"gone"`)
		if code, body := h.send("DELETE", "/services/data/v67.0/sobjects/"+object+"/"+gone, "", ""); code != 204 {
			t.Fatalf("delete: %d %s", code, body)
		}
		never := good[:10] + "zZzZ9"
		h.good[object] = good
		h.missing[object] = map[string]string{"deleted": storage.ID18(gone), "never18": storage.ID18(never), "never15": never, "zeros15": good[:3] + "00000000fErN"}
	}
	return h
}

func (h *collectionParentHost) send(method, path, contentType, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if h.user != "" {
		r.Header.Set("X-GLADE-User-Id", string(h.user))
	}
	w := httptest.NewRecorder()
	h.server.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func (h *collectionParentHost) insert(object, members string) string {
	h.t.Helper()
	code, body := h.send("POST", "/services/data/v67.0/sobjects/"+object, "application/json", "{"+members+"}")
	var saved struct{ ID string }
	if json.Unmarshal([]byte(body), &saved) != nil || code != 201 {
		h.t.Fatalf("setup %s: %d %s", object, code, body)
	}
	return saved.ID
}

type parentLink struct{ parent, field, name string }

var parentLinks = map[string]parentLink{"Contact": {"Account", "AccountId", "LastName"}, "CpRow__c": {"CpPar__c", "Par__c", "Name"}, "CpDet__c": {"CpPar__c", "Par__c", "Name"}, "CpMov__c": {"CpPar__c", "Par__c", "Name"}}

var parentRowNames = []string{"one", "two", "three"}

func (h *collectionParentHost) seed(object, tag string) (ids []string) {
	link := parentLinks[object]
	for _, name := range parentRowNames {
		members := fmt.Sprintf(`"%s":"%s","%s":"%s"`, link.name, tag+name, link.field, h.good[link.parent])
		if object != "Contact" {
			members += `,"Key__c":"` + tag + name + `"`
		}
		ids = append(ids, h.insert(object, members))
	}
	return ids
}

func (h *collectionParentHost) stored(object, tag string) string {
	link := parentLinks[object]
	fields := link.name + "," + link.field
	if object == "CpRow__c" {
		fields += ",Mode__c"
	}
	_, body := h.send("GET", "/services/data/v67.0/query?q="+url.QueryEscape("SELECT "+fields+" FROM "+object+" WHERE "+link.name+" LIKE '"+tag+"%' ORDER BY "+link.name), "", "")
	var answer struct{ Records []map[string]any }
	if err := json.Unmarshal([]byte(body), &answer); err != nil {
		return body
	}
	var rows []string
	for _, record := range answer.Records {
		row := strings.TrimPrefix(fmt.Sprint(record[link.name]), tag)
		if record[link.field] == nil {
			row += " without parent"
		}
		if mode, _ := record["Mode__c"].(string); mode != "" {
			row += " mode " + mode
		}
		rows = append(rows, row)
	}
	return "stored [" + strings.Join(rows, ", ") + "]"
}

func (h *collectionParentHost) bulk(api, operation, object, head string, rows []string, files ...string) string {
	if files == nil {
		files = []string{"failedResults", "successfulResults"}
	}
	base := "/services/data/v" + api + "/jobs/ingest"
	key := ""
	if operation == "upsert" {
		key = `"externalIdFieldName":"Key__c",`
	}
	_, body := h.send("POST", base, "application/json", `{"object":"`+object+`","operation":"`+operation+`",`+key+`"contentType":"CSV","lineEnding":"LF"}`)
	var job struct {
		ID, State                                   string
		NumberRecordsProcessed, NumberRecordsFailed int
	}
	_ = json.Unmarshal([]byte(body), &job)
	h.send("PUT", base+"/"+job.ID+"/batches", "text/csv", head+"\n"+strings.Join(rows, "\n")+"\n")
	h.send("PATCH", base+"/"+job.ID, "application/json", `{"state":"UploadComplete"}`)
	_, body = h.send("GET", base+"/"+job.ID, "", "")
	_ = json.Unmarshal([]byte(body), &job)
	out := fmt.Sprintf("%s processed %d failed %d", job.State, job.NumberRecordsProcessed, job.NumberRecordsFailed)
	for _, file := range files {
		code, body := h.send("GET", base+"/"+job.ID+"/"+file, "", "")
		out += fmt.Sprintf(" %s %d {%s}", file, code, strings.ReplaceAll(body, "\n", `\n`))
	}
	// The local server keeps 16 jobs at a time.
	if code, body := h.send("DELETE", base+"/"+job.ID, "", ""); code != 204 {
		h.t.Errorf("delete job: %d %s", code, body)
	}
	return out
}

var (
	parentTagText   = regexp.MustCompile(`cp\d+-`)
	parentJSONStart = regexp.MustCompile(`^(HTTP \d+ )(\[\{.*\}\])( stored \[.*\])?$`)
	parentRecordID  = regexp.MustCompile(`\b(00[13]|a[0-9A-Za-z]{2})[0-9A-Za-z]{12}([0-9A-Za-z]{3})?\b`)
	parentSentAs18  = regexp.MustCompile(`<SENT>[A-Z0-5]{3}\b`)
)

// parentAnswer brings both sides to one text: members of JSON in one order, Ids
// and the names of a run masked.
func parentAnswer(text, sent string) string {
	if sent != "" {
		for _, mask := range [][2]string{{sent, "<SENT>"}, {storage.ID18(sent[:15]), "<SENT as 18>"}, {sent[:15], "<SENT as 15>"}} {
			text = strings.ReplaceAll(text, mask[0], mask[1])
		}
	}
	text = parentTagText.ReplaceAllString(parentRecordID.ReplaceAllString(text, "ID"), "cp-")
	// The capture masks the first 15 characters of an 18 character Id in place.
	text = parentSentAs18.ReplaceAllString(text, "<SENT as 18>")
	if part := parentJSONStart.FindStringSubmatch(text); part != nil {
		var body any
		if json.Unmarshal([]byte(part[2]), &body) == nil {
			clear, _ := json.Marshal(body)
			return part[1] + string(clear) + part[3]
		}
	}
	return text
}

// A list of records with a missing parent, or with one that a flow refuses.
func TestCollectionParentAndFlowTextNative(t *testing.T) {
	var lines []string
	for _, name := range []string{"org.tsv", "single.tsv"} {
		data, err := os.ReadFile(collectionParentDir + name)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, strings.Split(strings.TrimSpace(string(data)), "\n")[1:]...)
	}
	h := newCollectionParentHost(t)
	replayed := 0
	for _, line := range lines {
		row := strings.Split(line, "\t")
		if len(row) != 7 {
			t.Fatalf("row %q", line)
		}
		id, api, want := row[0], row[1], row[5]
		parts := strings.Split(id, ".")
		if api == "50.0" && row[2] == "rest" && parts[0] != "single" && !strings.HasPrefix(id, "flow.single") {
			continue // The local server has collections from another version on.
		}
		replayed++
		h.seq++
		tag := fmt.Sprintf("cp%d-", h.seq)
		sent, answer := "", ""
		rows := func(row func(i int, name string) string) (out []string) {
			for i, name := range parentRowNames {
				out = append(out, row(i, name))
			}
			return out
		}
		collection := func(method, path string, records []string) {
			body := `{"allOrNone":` + fmt.Sprint(parts[len(parts)-1] == "all") + `,"records":[` + strings.Join(records, ",") + `]}`
			code, text := h.send(method, "/services/data/v"+api+"/"+path, "application/json", body)
			answer = fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(text))
		}
		object := "CpRow__c"
		if parts[0] == "flow" {
			mode := func(i int) string {
				if i == 1 {
					return parts[2]
				}
				return ""
			}
			member := func(i int) string {
				if mode(i) == "" {
					return `"Mode__c":null`
				}
				return `"Mode__c":"` + mode(i) + `"`
			}
			const typed = `{"attributes":{"type":"CpRow__c"},`
			switch operation := parts[1]; {
			case operation == "single":
				code, text := h.send("POST", "/services/data/v"+api+"/sobjects/CpRow__c", "application/json", `{"Name":"`+tag+`two","Mode__c":"`+mode(1)+`"}`)
				answer = fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(text))
			case operation == "insert" && parts[3] == "bulk":
				answer = h.bulk(api, "insert", object, "Name,Mode__c", rows(func(i int, name string) string { return tag + name + "," + mode(i) }))
			case operation == "update" && parts[3] == "bulk":
				ids := h.seed(object, tag)
				answer = h.bulk(api, "update", object, "Id,Mode__c", rows(func(i int, name string) string { return ids[i] + "," + mode(i) }))
			case operation == "insert":
				collection("POST", "composite/sobjects", rows(func(i int, name string) string { return typed + `"Name":"` + tag + name + `",` + member(i) + "}" }))
			default:
				ids := h.seed(object, tag)
				collection("PATCH", "composite/sobjects", rows(func(i int, name string) string { return typed + `"id":"` + ids[i] + `",` + member(i) + "}" }))
			}
		} else {
			if parts[0] == "single" {
				parts = append(parts[1:], "single")
			}
			object = parts[1]
			link := parentLinks[object]
			sent = h.missing[link.parent][parts[2]]
			parent := func(i int) string {
				if i == 1 {
					return sent
				}
				return h.good[link.parent]
			}
			record := func(i int, name string, more string) string {
				return fmt.Sprintf(`{"attributes":{"type":"%s"},%s"%s":"%s","%s":"%s"}`, object, more, link.name, tag+name, link.field, parent(i))
			}
			key := func(name string) string { return `"Key__c":"` + tag + name + `",` }
			switch operation := parts[0]; {
			case parts[3] == "single":
				method, path := "POST", object
				if operation == "update" {
					method, path = "PATCH", object+"/"+h.seed(object, tag)[1]
				}
				code, text := h.send(method, "/services/data/v"+api+"/sobjects/"+path, "application/json", fmt.Sprintf(`{"%s":"%s","%s":"%s"}`, link.name, tag+"two", link.field, sent))
				answer = fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(text))
			case parts[3] == "bulk":
				answer = h.bulk(api, "insert", object, "Name,Par__c", rows(func(i int, name string) string { return tag + name + "," + parent(i) }))
			case operation == "insert":
				collection("POST", "composite/sobjects", rows(func(i int, name string) string { return record(i, name, "") }))
			case operation == "update":
				ids := h.seed(object, tag)
				collection("PATCH", "composite/sobjects", rows(func(i int, name string) string { return record(i, name+" new", `"id":"`+ids[i]+`",`) }))
			case operation == "upsertNew":
				collection("PATCH", "composite/sobjects/"+object+"/Key__c", rows(func(i int, name string) string { return record(i, name, key(name)) }))
			case operation == "upsertOld":
				h.seed(object, tag)
				collection("PATCH", "composite/sobjects/"+object+"/Key__c", rows(func(i int, name string) string { return record(i, name+" new", key(name)) }))
			default:
				t.Fatalf("case %q", id)
			}
		}
		if strings.Contains(want, "stored [") {
			answer += " " + h.stored(object, tag)
		}
		if got, want := parentAnswer(answer, sent), parentAnswer(want, ""); got != want {
			t.Errorf("%s %s:\n got %s\nwant %s", id, api, got, want)
		}
	}
	if replayed < 700 {
		t.Errorf("only %d rows replayed", replayed)
	}
}

// The captured rules for values and parents begin at API 50.0. The record
// routes answer nothing below it; a wider window needs a rule of its own.
func TestRecordRoutesBeginAtAPI50(t *testing.T) {
	h := newCollectionParentHost(t)
	for _, body := range []string{`{"Name":"old-refused","Par__c":"a00000000000009"}`, `{"Name":"old-stored"}`} {
		if code, answer := h.send("POST", "/services/data/v49.0/sobjects/CpRow__c", "application/json", body); code != 404 {
			t.Errorf("POST at 49.0: %d %s", code, answer)
		}
	}
	if stored := h.stored("CpRow__c", "old-"); stored != "stored []" {
		t.Error(stored)
	}
}

// Bulk API 2.0 with a deleted parent and with one that never existed, for a
// lookup, a fixed master and one that can change.
func TestBulk2ParentsNative(t *testing.T) {
	data, err := os.ReadFile(collectionParentDir + "bulk2.tsv")
	if err != nil {
		t.Fatal(err)
	}
	h := newCollectionParentHost(t)
	first := storage.ID18(h.good["CpPar__c"])
	second := storage.ID18(h.insert("CpPar__c", `"Name":"good2"`))
	places := map[string]string{first: "P1", second: "P2"}
	replayed := 0
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 7 {
			t.Fatalf("row %q", line)
		}
		replayed++
		parts, api := strings.Split(row[0], "."), row[1]
		operation, object := parts[0], parts[1]
		sent := h.missing["CpPar__c"][strings.Replace(parts[2], "never", "never18", 1)]
		tag := fmt.Sprintf("cp%d-", i)
		good := first
		if operation != "insert" && object != "CpDet__c" {
			good = second
		}
		rows := func(prefix func(i int, name string) string) (out []string) {
			for i, name := range parentRowNames {
				parent := good
				if i == 1 {
					parent = sent
				}
				out = append(out, prefix(i, tag+name)+","+parent)
			}
			return out
		}
		files := []string{"failedResults", "successfulResults", "unprocessedrecords"}
		var answer string
		switch operation {
		case "insert":
			answer = h.bulk(api, "insert", object, "Name,Par__c", rows(func(_ int, name string) string { return name }), files...)
		case "update":
			ids := h.seed(object, tag)
			answer = h.bulk(api, "update", object, "Id,Name,Par__c", rows(func(i int, name string) string { return ids[i] + "," + name + " new" }), files...)
		case "upsertNew":
			answer = h.bulk(api, "upsert", object, "Key__c,Name,Par__c", rows(func(_ int, name string) string { return name + "," + name }), files...)
		case "upsertOld":
			h.seed(object, tag)
			answer = h.bulk(api, "upsert", object, "Key__c,Name,Par__c", rows(func(_ int, name string) string { return name + "," + name + " new" }), files...)
		default:
			t.Fatalf("case %q", row[0])
		}
		var stored []string
		_, body := h.send("GET", "/services/data/v67.0/query?q="+url.QueryEscape("SELECT Name, Par__c FROM "+object+" WHERE Name LIKE '"+tag+"%' ORDER BY Name"), "", "")
		var found struct {
			Records []struct{ Name, Par__c string }
		}
		if err := json.Unmarshal([]byte(body), &found); err != nil {
			t.Fatal(err)
		}
		for _, record := range found.Records {
			stored = append(stored, strings.TrimPrefix(record.Name, tag)+" in "+places[storage.ID18(record.Par__c)])
		}
		answer = "upload 201 close 200 " + strings.Replace(answer, "unprocessedrecords", "unprocessed", 1) + " stored [" + strings.Join(stored, ", ") + "]"
		for _, mask := range [][2]string{{sent, "<SENT>"}, {sent[:15], "<SENT as 15>"}, {first, "<P1>"}, {second, "<P2>"}, {tag, ""}} {
			answer = strings.ReplaceAll(answer, mask[0], mask[1])
		}
		if got := parentRecordID.ReplaceAllString(answer, "ID"); got != row[5] {
			t.Errorf("%s %s:\n got %s\nwant %s", row[0], api, got, row[5])
		}
	}
	if replayed != 192 {
		t.Errorf("%d rows replayed", replayed)
	}
}
