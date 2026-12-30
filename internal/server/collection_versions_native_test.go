package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Reading and deleting a collection and a single record, alone and inside a composite
// request, at versions below that of the org.
// NATIVE testdata/conformance/collection_versions/org.tsv 50.0 to 68.0.
func TestCollectionVersionsNative(t *testing.T) {
	table, err := os.ReadFile("testdata/conformance/collection_versions/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app/main/default/objects"), os.DirFS("../apextest/testdata/conformance/workflow_many/force-app/main/default/objects")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := observationProjectServer(t, root)
	send := func(method, path, body string) (int, string) {
		request := httptest.NewRequest(method, "/services/data/"+path, strings.NewReader(body))
		if body == "" {
			request = httptest.NewRequest(method, "/services/data/"+path, nil)
		}
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		s.ServeHTTP(response, request)
		return response.Code, strings.TrimSpace(response.Body.String())
	}
	answered := regexp.MustCompile(`^HTTP (\d+) ?(.*)$`)
	part := regexp.MustCompile(`(DELETE|GET) (v[\d.]+) (?:<c>|(composite/\S+))`)
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		row := strings.Split(line, "\t")
		cells := strings.Split(row[2], " | ")
		replace := []string{}
		back := []string{}
		for _, name := range []string{"a", "b", "c", "d", "gone"} {
			_, saved := send("POST", "v62.0/sobjects/WmRow__c", `{"Name":"`+name+`","Num__c":5,"Kind__c":"n"}`)
			var record struct{ ID string }
			if err := json.Unmarshal([]byte(saved), &record); err != nil || record.ID == "" {
				t.Fatalf("%s: %s", name, saved)
			}
			if name == "gone" || name == "a" && strings.HasSuffix(row[0], " deleted") {
				if code, answer := send("DELETE", "v62.0/sobjects/WmRow__c/"+record.ID, ""); code != 204 {
					t.Fatalf("%d %s", code, answer)
				}
			}
			replace, back = append(replace, "<"+name+">", record.ID), append(back, record.ID, "<"+name+">")
		}
		_, saved := send("POST", "v62.0/sobjects/Account", `{"Name":"other"}`)
		var account struct{ ID string }
		if err := json.Unmarshal([]byte(saved), &account); err != nil {
			t.Fatal(err)
		}
		never := storage.ID18(replace[1][:10] + "zzZZ9")
		wrong := replace[1][:15] + "zzz"
		replace = append(replace, "<account>", account.ID, "<never>", never, "<wrong>", wrong)
		// The Id of <wrong> begins with that of <a>, so it is replaced first.
		back = append([]string{wrong, "<wrong>"}, append(back, account.ID, "<account>", never, "<never>")...)
		call := strings.NewReplacer(replace...).Replace(cells[0])
		method, path, _ := strings.Cut(call, " ")
		path, body, _ := strings.Cut(path, " ")
		path = "v" + row[1] + "/" + path
		if strings.Contains(row[0], "composite, ") {
			parts := part.FindAllStringSubmatch(cells[0], -1)
			if len(parts) != 2 {
				t.Fatalf("%q", cells[0])
			}
			method, path = "POST", "v"+row[1]+"/composite"
			body = strings.NewReplacer(replace...).Replace(`{"compositeRequest":[{"method":"DELETE","referenceId":"del","url":"/services/data/` + parts[0][2] + `/sobjects/WmRow__c/<c>"},{"method":"GET","referenceId":"get","url":"/services/data/` + parts[1][2] + "/" + parts[1][3] + `"}]}`)
		}
		code, answer := send(method, path, body)
		want := answered.FindStringSubmatch(cells[1])
		if got := strings.NewReplacer(back...).Replace(answer); want == nil || want[1] != jsonNumber(code) || !sameJSONAnswer(got, want[2]) {
			t.Errorf("%s %s: %s\nnative %s\nGlade  HTTP %d %s", row[0], row[1], cells[0], cells[1], code, got)
		}
		seen++
	}
	if seen != 96 {
		t.Errorf("%d rows", seen)
	}
}

func jsonNumber(code int) string {
	text, _ := json.Marshal(code)
	return string(text)
}

func sameJSONAnswer(got, want string) bool {
	if got == "" || want == "" {
		return got == want
	}
	var a, b any
	return json.Unmarshal([]byte(got), &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
}
