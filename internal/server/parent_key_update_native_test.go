package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	parentKeySeveral = regexp.MustCompile(`\[(<t[12]>), (<t[12]>)\]`)
	parentKeyPlace   = regexp.MustCompile(`\[line:1, column:\d+\]`)
)

// NATIVE parent_key_update/org.tsv at v50.0, v62.0 and v68.0: a REST write that names a
// parent by a key puts it into the lookup before the triggers run, or refuses the row and
// stores nothing of it. The routes are the update by Id, the update of a collection, a
// composite request, the upsert by a key, its collection, and the inserts for comparison.
func TestParentNamedByKeyInWritesNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "parent_key_update")
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "source"))); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	outcome := slices.Index(strings.Split(lines[0], "\t"), "outcome")
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if row[1] == "50.0" && regexp.MustCompile(`^(2|3|7|10 insertC)|collection`).MatchString(row[0]) {
			continue // Glade serves no collections at v50.0.
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			f := parentKeyFixture{t: t, s: observationProjectServer(t, root), names: map[string]string{}}
			sent, rest, ok := strings.Cut(row[outcome], " | HTTP ")
			answer, stored, ok2 := strings.Cut(rest, " | ")
			status, body, _ := strings.Cut(answer, " ")
			if !ok || !ok2 {
				t.Fatalf("unknown answer %s", row[outcome])
			}
			gotStatus, gotBody, gotStored := f.send(row[0], "/services/data/v"+row[1]+"/", sent)
			if got := fmt.Sprint(gotStatus); got != status {
				t.Errorf("HTTP %s, want %s: %s", got, status, gotBody)
			}
			if got, want := f.answer(gotBody), f.answer(body); !reflect.DeepEqual(got, want) {
				t.Errorf("answer %s, want %s", gotBody, body)
			}
			if gotStored != stored {
				t.Errorf("stored %s, want %s", gotStored, stored)
			}
		})
	}
}

var parentKeyRowError = regexp.MustCompile(`"","([A-Z_]+:.*?):([A-Za-z_]*) ?--"`)

// NATIVE parent_key_update/bulk.tsv at v62.0: the same in a column of Bulk API 2.0. An
// empty cell leaves the parent, and #N/A is a key without a value.
func TestParentNamedByKeyInBulkNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "parent_key_update")
	data, err := os.ReadFile(filepath.Join(dir, "bulk.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(dir, "source"))); err != nil {
		t.Fatal(err)
	}
	ids := regexp.MustCompile(`\[[^\]]*, [^\]]*\]`)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.Split(line, "\t")
		t.Run(row[0], func(t *testing.T) {
			f := parentKeyFixture{t: t, s: observationProjectServer(t, root), names: map[string]string{}}
			f.parents()
			operation, column, _ := strings.Cut(strings.TrimPrefix(row[0], "8 bulk2 "), ".")
			column, cell, _ := strings.Cut(column, " ")
			if cell == "blank" {
				cell = ""
			}
			key, value, external := "Id", f.create("PkKid__c", map[string]any{"Name": "k1", "KidKey__c": "k1", "Par__c": f.names["p2"]}), ""
			if operation == "upsert" {
				key, value, external = "KidKey__c", "k1", "KidKey__c"
			}
			w := httptest.NewRecorder()
			results, ok := f.s.runBulkCSVRows(w, httptest.NewRequest(http.MethodPost, "/services/data/v62.0/jobs/ingest", nil), operation, "PkKid__c", external, [][]string{{key, "Name", column}, {value, "n", cell}}, true, nil)
			if !ok || len(results) != 1 {
				t.Fatalf("%t %+v %s", ok, results, w.Body)
			}
			want, got := "", ""
			if refused := parentKeyRowError.FindStringSubmatch(row[5]); refused != nil {
				want = ids.ReplaceAllString(refused[1], "[ids]") + " " + refused[2]
			}
			if !results[0].Success {
				var fields []string
				for _, failure := range results[0].Errors {
					fields = append(fields, failure.Fields...)
				}
				got = ids.ReplaceAllString(results[0].StatusCode+":"+results[0].Error, "[ids]") + " " + strings.Join(fields, ",")
			}
			if got != want {
				t.Errorf("answer %q, want %q", got, want)
			}
			part := strings.Split(row[5], " | ")
			if got, want := f.stored("PkKid__c", "KidKey__c", "Name", "Par__c", []string{"k1"}), part[len(part)-1]; got != want {
				t.Errorf("stored %s, want %s", got, want)
			}
		})
	}
}

type parentKeyFixture struct {
	t     *testing.T
	s     *Server
	names map[string]string // Id of a record by its name in the rows
}

func (f parentKeyFixture) call(method, path string, body any) (int, string) {
	f.t.Helper()
	text, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	w := httptest.NewRecorder()
	f.s.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(string(text))))
	return w.Code, strings.TrimSpace(w.Body.String())
}

func (f parentKeyFixture) create(object string, fields map[string]any) string {
	f.t.Helper()
	code, body := f.call(http.MethodPost, "/services/data/v62.0/sobjects/"+object, fields)
	var made struct{ ID string }
	if code != http.StatusCreated || json.Unmarshal([]byte(body), &made) != nil {
		f.t.Fatalf("%s: HTTP %d %s", object, code, body)
	}
	return made.ID
}

func (f parentKeyFixture) parents() {
	f.t.Helper()
	for parent, stored := range map[string]string{"p1": "abc", "p2": "def"} {
		f.names[parent] = f.create("PkPar__c", map[string]any{"Name": parent, "KeyU__c": stored})
	}
	for _, parent := range []string{"t1", "t2"} {
		f.names[parent] = f.create("PkPar__c", map[string]any{"Name": parent, "KeyN__c": "twin"})
	}
}

func (f parentKeyFixture) send(id, base, sent string) (int, string, string) {
	contact := strings.HasPrefix(id, "9 ")
	object, key, name, lookup := "PkKid__c", "KidKey__c", "Name", "Par__c"
	if contact {
		object, key, name, lookup = "Contact", "PkCon__c", "LastName", "AccountId"
		f.names["a1"] = f.create("Account", map[string]any{"Name": "a1", "PkKey__c": "abc"})
		f.names["a2"] = f.create("Account", map[string]any{"Name": "a2", "PkKey__c": "def"})
	} else {
		f.parents()
	}
	kid := func(value string) string {
		if contact {
			return f.create(object, map[string]any{name: "c1", key: value, lookup: f.names["a2"]})
		}
		return f.create(object, map[string]any{name: "k1", key: value, lookup: f.names["p2"]})
	}
	for parent, stored := range f.names {
		sent = strings.ReplaceAll(sent, `"@`+parent+`"`, `"`+stored+`"`)
	}
	row := func(sent string, more map[string]any) map[string]any {
		fields := map[string]any{}
		if err := json.Unmarshal([]byte(sent), &fields); err != nil {
			f.t.Fatal(err)
		}
		fields[name] = "n"
		for field, value := range more {
			fields[field] = value
		}
		return fields
	}
	typed := map[string]string{"type": object}
	collection := func(allOrNone bool, rows ...map[string]any) map[string]any {
		return map[string]any{"allOrNone": allOrNone, "records": rows}
	}
	var code int
	var body string
	keys := []string{"k1"}
	route, _, _ := strings.Cut(strings.TrimPrefix(id, "9 contact "), ".")
	switch route {
	case "1 byId", "byId":
		code, body = f.call("PATCH", base+"sobjects/"+object+"/"+kid("k1"), row(sent, nil))
	case "2 collection", "collection":
		code, body = f.call("PATCH", base+"composite/sobjects", collection(false, row(sent, map[string]any{"attributes": typed, "id": kid("k1")})))
	case "3 three":
		keys = []string{"k1", "k2", "k3"}
		var rows []map[string]any
		for i, sent := range []string{`{"Par__r":{"KeyU__c":"abc"}}`, `{"Par__r":{"KeyU__c":"xyz"}}`, `{}`} {
			rows = append(rows, row(sent, map[string]any{"attributes": typed, "id": kid(keys[i])}))
		}
		code, body = f.call("PATCH", base+"composite/sobjects", collection(strings.HasSuffix(id, "True"), rows...))
	case "4 composite":
		code, body = f.call("POST", base+"composite", map[string]any{"compositeRequest": []any{map[string]any{
			"method": "PATCH", "url": base + "sobjects/" + object + "/" + kid("k1"), "referenceId": "r", "body": row(sent, nil)}}})
	case "5 byKey", "byKey":
		kid("k1")
		code, body = f.call("PATCH", base+"sobjects/"+object+"/"+key+"/k1", row(sent, nil))
	case "6 byKeyNew":
		code, body = f.call("PATCH", base+"sobjects/"+object+"/"+key+"/k1", row(sent, nil))
	case "7 upsertCollection":
		kid("k1")
		keys = []string{"k1", "k2"}
		code, body = f.call("PATCH", base+"composite/sobjects/"+object+"/"+key, collection(false,
			row(sent, map[string]any{"attributes": typed, key: "k1"}), row(sent, map[string]any{"attributes": typed, key: "k2"})))
	case "10 insert":
		code, body = f.call("POST", base+"sobjects/"+object, row(sent, map[string]any{key: "k1"}))
	case "10 insertCollection":
		code, body = f.call("POST", base+"composite/sobjects", collection(false, row(sent, map[string]any{"attributes": typed, key: "k1"})))
	default:
		f.t.Fatalf("unknown route %s", id)
	}
	return code, body, f.stored(object, key, name, lookup, keys)
}

// stored is what the rows say of the kids: name, name of the parent, what the trigger saw.
func (f parentKeyFixture) stored(object, key, name, lookup string, keys []string) string {
	var rows []string
	for _, value := range keys {
		for _, record := range f.s.Org.Objects[object].Records {
			if held, _ := record.GetField(key); held.String != value {
				continue
			}
			parent := "None"
			held, _ := record.GetField(lookup)
			for known, id := range f.names {
				if string(held.ID) == id || held.String == id {
					parent = known
				}
			}
			text, _ := record.GetField(name)
			line := text.String + " " + parent
			if object == "PkKid__c" {
				seen, _ := record.GetField("Seen__c")
				line += " [" + seen.String + "]"
			}
			rows = append(rows, line)
		}
	}
	if len(rows) == 0 {
		return "no kid"
	}
	return strings.Join(rows, " ; ")
}

// answer is a body with the names of the records for their Ids. Which of two records comes
// first in a text is not compared, nor the place in the request, which is another text here:
// request_values_routes/bodies.tsv has places.
func (f parentKeyFixture) answer(body string) any {
	for name, id := range f.names {
		body = strings.ReplaceAll(body, id, "<"+name+">")
	}
	body = parentKeySeveral.ReplaceAllString(body, "[<t1>, <t2>]")
	body = parentKeyPlace.ReplaceAllString(body, "[place]")
	var value any
	if json.Unmarshal([]byte(body), &value) != nil {
		return body
	}
	var clean func(any) any
	clean = func(value any) any {
		switch value := value.(type) {
		case []any:
			for i := range value {
				value[i] = clean(value[i])
			}
		case map[string]any:
			for name, held := range value {
				value[name] = clean(held)
			}
			if _, ok := value["id"].(string); ok {
				value["id"] = "ID"
			}
		}
		return value
	}
	return clean(value)
}
