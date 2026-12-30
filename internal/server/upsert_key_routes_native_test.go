package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

var (
	upsertKeySent  = regexp.MustCompile(`^sent (.*?): (?:HTTP (\d+) (.*)|batch Completed (.*)|JobComplete (.*)) \| stored (.*)$`)
	upsertKeyQuote = regexp.MustCompile(`"([^"]*)"`)
	upsertKeyLine  = regexp.MustCompile(`"([^"]*)","(true|false)","(true|false)","([^"]*)"`)
)

// NATIVE upsert_key_match/rest-org.tsv at v50.0 and v62.0: which record the key of
// an upsert means is the same by path, by collection, in Bulk API 1.0 and 2.0, and in Apex
// (TestUpsertKeyNamesTheStoredRecordNativeConformance).
func TestUpsertKeyRoutesNativeConformance(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "upsert_key_match")
	data, err := os.ReadFile(filepath.Join(dir, "rest-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := upsertKeyProject(t, dir)
	seen := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		id, api := row[0], row[1]
		if api == "49.0" {
			continue // Glade serves no REST API before 50.0. The rows are those of 62.0.
		}
		captured := upsertKeySent.FindStringSubmatch(row[slices.Index(strings.Split(strings.SplitN(string(data), "\n", 2)[0], "\t"), "outcome")])
		if captured == nil {
			t.Fatalf("%s %s: unknown answer %s", id, api, line)
		}
		part := strings.Split(id, ".")
		route, field, all := part[0], part[1]+"__c", part[len(part)-1] == "all"
		seen[route]++
		t.Run(id+"/"+api, func(t *testing.T) {
			s := upsertKeyServer(t, root, field)
			var keys []string
			for _, key := range upsertKeyQuote.FindAllStringSubmatch(captured[1], -1) {
				keys = append(keys, key[1])
			}
			var got, want []string
			base := "/services/data/v" + api + "/"
			send := func(path string, body any) (int, string) {
				text, _ := json.Marshal(body)
				w := httptest.NewRecorder()
				s.ServeHTTP(w, httptest.NewRequest("PATCH", base+path, strings.NewReader(string(text))))
				return w.Code, strings.TrimSpace(w.Body.String())
			}
			answer := func(id string, success, created bool, message string) string {
				if success && !created {
					id = map[bool]string{true: "stored", false: "other"}[strings.HasPrefix(id, storedUpsertKey) || id == "<stored>"]
				} else {
					id = ""
				}
				return fmt.Sprintf("%s success=%t created=%t %s", id, success, created, message)
			}
			parse := func(text string) (out []string) {
				type result struct {
					ID      string `json:"id"`
					Success bool   `json:"success"`
					Created bool   `json:"created"`
					Errors  []struct {
						StatusCode string   `json:"statusCode"`
						Message    string   `json:"message"`
						Fields     []string `json:"fields"`
					} `json:"errors"`
				}
				if strings.HasPrefix(text, "{") {
					text = "[" + text + "]"
				}
				var results []result
				if err := json.Unmarshal([]byte(text), &results); err != nil {
					t.Fatalf("%v in %s", err, text)
				}
				for _, r := range results {
					message := ""
					for _, e := range r.Errors {
						message += e.StatusCode + ":" + e.Message + ":" + strings.Join(e.Fields, ",")
					}
					out = append(out, answer(r.ID, r.Success, r.Created, message))
				}
				return out
			}
			switch route {
			case "path":
				code, body := send("sobjects/SeKey__c/"+field+"/"+url.PathEscape(keys[0]), map[string]string{"Name": "sent", "Note__c": "new"})
				got, want = append(parse(body), fmt.Sprint(code)), append(parse(captured[3]), captured[2])
			case "collection":
				var records []map[string]any
				for i, key := range keys {
					records = append(records, map[string]any{"attributes": map[string]string{"type": "SeKey__c"}, "Name": "sent", "Note__c": fmt.Sprintf("new%d", i+1), field: key})
				}
				code, body := send("composite/sobjects/SeKey__c/"+field, map[string]any{"allOrNone": all, "records": records})
				got, want = append(parse(body), fmt.Sprint(code)), append(parse(captured[3]), captured[2])
			case "bulk1", "bulk2":
				rows := [][]string{{"Name", "Note__c", field}}
				for i, key := range keys {
					rows = append(rows, []string{"sent", fmt.Sprintf("new%d", i+1), key})
				}
				path := base + "jobs/ingest"
				if route == "bulk1" {
					path = "/services/async/" + api + "/job"
				}
				results, ok := s.runBulkCSVRows(httptest.NewRecorder(), httptest.NewRequest("POST", path, nil), "upsert", "SeKey__c", field, rows, route == "bulk2", nil)
				if !ok {
					t.Fatalf("results %+v", results)
				}
				for _, r := range results {
					message := ""
					for _, e := range r.Errors {
						message += e.StatusCode + ":" + e.Message + ":" + strings.Join(e.Fields, ",")
					}
					got = append(got, answer(string(r.ID), r.Success, r.Created, message))
				}
				if route == "bulk1" {
					for _, r := range upsertKeyLine.FindAllStringSubmatch(captured[4], -1) {
						want = append(want, answer(r[1], r[2] == "true", r[3] == "true", strings.TrimSuffix(r[4], " --")))
					}
				} else {
					want = bulk2Answers(captured[5], answer)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("answers\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			var stored []string
			for _, record := range s.Org.Objects["SeKey__c"].Records {
				key, note := "None", record.Fields["Note__c"].String
				if value, ok := record.GetField(field); ok && value.Kind == storage.ValueString {
					key = value.String
				}
				stored = append(stored, `"`+key+`"/`+note)
			}
			slices.Sort(stored)
			left := regexp.MustCompile(`"[^"]*"/\w+`).FindAllString(captured[6], -1)
			slices.Sort(left)
			if !slices.Equal(stored, left) {
				t.Errorf("stored %q, want %q", stored, left)
			}
		})
	}
	for _, route := range []string{"path", "collection", "bulk1", "bulk2"} {
		if seen[route] == 0 {
			t.Errorf("no row for %s", route)
		}
	}
}

// bulk2Answers reads the files of the successful and of the failed rows of a job.
func bulk2Answers(text string, answer func(id string, success, created bool, message string) string) (out []string) {
	ok, failed, _ := strings.Cut(text, "} failed {")
	for _, line := range strings.Split(ok, `\n`)[1:] {
		if cell := upsertKeyQuote.FindAllStringSubmatch(line, -1); len(cell) > 1 {
			out = append(out, answer(cell[0][1], true, cell[1][1] == "true", ""))
		}
	}
	for _, line := range strings.Split(failed, `\n`)[1:] {
		if cell := upsertKeyQuote.FindAllStringSubmatch(line, -1); len(cell) > 1 {
			out = append(out, answer("", false, false, strings.TrimSuffix(cell[1][1], " --")))
		}
	}
	return out
}

const storedUpsertKey = "a00000000000001"

func upsertKeyProject(t *testing.T, dir string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app/main/default/objects"), os.DirFS(filepath.Join(dir, "force-app/main/default/objects"))); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	return root
}

// upsertKeyServer has one record with the key "abc".
func upsertKeyServer(t *testing.T, root, field string) *Server {
	t.Helper()
	s := observationProjectServer(t, root)
	object := s.Org.Objects["SeKey__c"]
	object.PutRecord(storedUpsertKey, storage.Record{ID: storedUpsertKey, Object: "SeKey__c", Fields: map[string]storage.Value{
		"Name": storage.StringValue("stored"), "Note__c": storage.StringValue("old"), field: storage.StringValue("abc")}})
	s.Org.Objects["SeKey__c"] = object
	storage.RebuildObjectIndexes(s.Org, "SeKey__c")
	return s
}

// NATIVE upsert_key_match/named-org.tsv at v62.0: a parent that a child names by a key, and
// a record that is read by one, are found like the record of an upsert.
func TestRecordsNamedByKeyNativeConformance(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "upsert_key_match")
	data, err := os.ReadFile(filepath.Join(dir, "named-org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := upsertKeyProject(t, dir)
	missing := regexp.MustCompile(`Foreign key external ID: .*? in entity SeKey__c`)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		t.Run(row[0], func(t *testing.T) {
			part := strings.Split(row[0], ".")
			field := part[2] + "__c"
			key := map[string]string{"same": "abc", "trail": "abc ", "lead": " abc", "upper": "ABC", "none": "xyz"}[part[3]]
			want := missing.FindString(row[5])
			s := upsertKeyServer(t, root, field)
			w := httptest.NewRecorder()
			base := "/services/data/v" + row[1] + "/"
			switch part[1] {
			case "get":
				s.ServeHTTP(w, httptest.NewRequest("GET", base+"sobjects/SeKey__c/"+field+"/"+url.PathEscape(key), nil))
				if found := strings.Contains(row[5], "HTTP 200"); (w.Code == 200) != found || !found && w.Code != 404 {
					t.Errorf("%q: HTTP %d %s, want %s", key, w.Code, w.Body, row[5])
				}
				return
			case "parentCollection":
				body, _ := json.Marshal(map[string]any{"records": []any{map[string]any{"attributes": map[string]string{"type": "SkKid__c"}, "Name": "k", "Par__r": map[string]string{field: key}}}})
				s.ServeHTTP(w, httptest.NewRequest("POST", base+"composite/sobjects", strings.NewReader(string(body))))
			case "parentBulk":
				results, ok := s.runBulkCSVRows(w, httptest.NewRequest("POST", base+"jobs/ingest", nil), "insert", "SkKid__c", "", [][]string{{"Name", "Par__r." + field}, {"k", key}}, true, nil)
				fmt.Fprintf(w, "%t %+v", ok, results)
			default:
				t.Fatalf("unknown route %s", part[1])
			}
			if got := missing.FindString(w.Body.String()); got != want {
				t.Errorf("%q: %q, want %q in %s", key, got, want, w.Body)
			}
			parents := 0
			for _, kid := range s.Org.Objects["SkKid__c"].Records {
				if parent, ok := kid.GetField("Par__c"); ok && storage.IDsEqual(parent.ID, storedUpsertKey) {
					parents++
				}
			}
			if (parents == 1) != (want == "") {
				t.Errorf("%q: %d children of the stored record, %s", key, parents, w.Body)
			}
		})
	}
}
