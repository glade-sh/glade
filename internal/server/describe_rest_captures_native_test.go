package server

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// capturedRESTProject serves the metadata of one capture and returns the rows
// of its org.tsv and a GET of the server.
func capturedRESTProject(t *testing.T, capture string, tables ...string) ([][]string, func(string) map[string]any) {
	t.Helper()
	base := filepath.Join("..", "apextest", "testdata", "conformance", capture)
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(base, "force-app"))); err != nil {
		t.Fatal(err)
	}
	tableName := "org.tsv"
	if len(tables) > 0 {
		tableName = tables[0]
	}
	if tableName == "filters.tsv" {
		dest := filepath.Join(root, "force-app/main/default/objects/DxWorkItem__c/listViews")
		if err := os.CopyFS(dest, os.DirFS(filepath.Join(base, "filters"))); err != nil {
			t.Fatal(err)
		}
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	definition, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		definition = []byte(`{"edition":"Developer"}`)
	}
	writeServerTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(typesys.Build(p, sch))
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := NewWithSource(&org, source)
	table, err := os.ReadFile(filepath.Join(base, tableName))
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		rows = append(rows, strings.Split(line, "\t"))
	}
	if len(rows) == 0 {
		t.Fatal("empty capture")
	}
	if len(rows)%2 != 0 {
		t.Fatal("unpaired capture")
	}
	for i, row := range rows[:len(rows)/2] {
		other := rows[i+len(rows)/2]
		if len(row) != 5 || len(other) != 5 || row[4] != "1" || other[4] != "2" || !reflect.DeepEqual(row[:4], other[:4]) {
			t.Fatalf("unpaired observation at row %d", i+2)
		}
	}
	return rows, func(path string) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		// Exercise the handler directly outside the public REST window.
		if strings.Contains(rec.Body.String(), "unsupported API version") {
			parts := strings.Split(strings.TrimPrefix(path, "/services/data/"), "/")
			if parts[0] != "v50.0" && parts[0] != "v63.0" && parts[0] != "v64.0" {
				t.Fatalf("unexpected unsupported GET %s", path)
			}
			t.Logf("GET %s is not served, testing the object handler", path)
			rec = httptest.NewRecorder()
			handler.handleObject(rec, httptest.NewRequest(http.MethodGet, path, nil), parts[0], parts[2:])
		}
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); rec.Code != http.StatusOK || err != nil {
			t.Fatalf("GET %s status=%d err=%v body=%s", path, rec.Code, err, rec.Body.String())
		}
		return out
	}
}

func decodedCapture(t *testing.T, text string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

// NATIVE describe_rest_list_view/org.tsv
func TestRESTListViewColumnsNativeConformance(t *testing.T) {
	rows, get := capturedRESTProject(t, "describe_rest_list_view")
	views := map[string]string{"open": "DxOpen", "all": "DxAll", "more": "DxMore", "system": "DxSystem", "account": "DxAccount"}
	for _, row := range rows {
		if row[2] != "columns" {
			continue
		}
		api, view := row[0], row[1]
		object := "DxWorkItem__c"
		if view == "account" {
			object = "Account"
		}
		answer := get("/services/data/v" + api + "/sobjects/" + object + "/listviews/" + views[view] + "/describe")
		got := answer["columns"].([]any)
		want := decodedCapture(t, row[3]).([]any)
		for i := range max(len(got), len(want)) {
			var g, w any
			if i < len(got) {
				g = got[i]
			}
			if i < len(want) {
				w = want[i]
			}
			if !reflect.DeepEqual(g, w) {
				t.Errorf("%s %s column %d:\n got %v\nwant %v", api, view, i, g, w)
			}
		}
	}
}

// restPicklistFacets are the parts of a described field a capture row holds.
func restPicklistFacets(field map[string]any, want map[string]any) map[string]any {
	got := map[string]any{}
	for key := range want {
		if key != "values" {
			got[key] = field[key]
		}
	}
	if _, asked := want["values"]; asked {
		values := []any{}
		for _, entry := range field["picklistValues"].([]any) {
			choice := entry.(map[string]any)
			values = append(values, []any{choice["value"], choice["validFor"]})
		}
		got["values"] = values
	}
	return got
}

// checkCapturedRESTFields compares each row with the described field. A row of
// gaps.tsv holds what Glade answers where it differs from Salesforce.
func checkCapturedRESTFields(t *testing.T, capture string, tables ...string) {
	rows, get := capturedRESTProject(t, capture, tables...)
	gaps := map[string]string{}
	if listed, err := os.ReadFile(filepath.Join("..", "apextest", "testdata", "conformance", capture, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			cells := strings.Split(line, "\t")
			gaps[strings.Join(cells[:3], "\t")] = cells[3]
		}
	}
	described := map[string]map[string]map[string]any{}
	for _, row := range rows {
		api, object, name := row[0], row[1], row[2]
		fields := described[api+object]
		if fields == nil {
			fields = map[string]map[string]any{}
			answer := get("/services/data/v" + api + "/sobjects/" + object + "/describe")
			entries, _ := answer["fields"].([]any)
			for _, entry := range entries {
				field := entry.(map[string]any)
				fields[field["name"].(string)] = field
			}
			described[api+object] = fields
		}
		want := decodedCapture(t, row[3]).(map[string]any)
		got := "not described"
		if field, ok := fields[name]; ok {
			facets := restPicklistFacets(field, want)
			if reflect.DeepEqual(facets, want) {
				got = ""
			} else {
				text, err := json.Marshal(facets)
				if err != nil {
					t.Fatal(err)
				}
				got = string(text)
			}
		}
		key := strings.Join(row[:3], "\t")
		if got != gaps[key] {
			t.Errorf("GAP\t%s\t%s\n native %s", key, got, row[3])
		}
	}
}

// NATIVE describe_rest_dependent_picklist/org.tsv
func TestRESTDependentPicklistNativeConformance(t *testing.T) {
	checkCapturedRESTFields(t, "describe_rest_dependent_picklist")
}

// NATIVE describe_rest_knowledge/org.tsv
func TestRESTKnowledgeDescribeNativeConformance(t *testing.T) {
	checkCapturedRESTFields(t, "describe_rest_knowledge")
}

// NATIVE describe_rest_rollup/org.tsv
func TestRESTRollupDescribeNativeConformance(t *testing.T) {
	checkCapturedRESTFields(t, "describe_rest_rollup")
}

// NATIVE describe_rest_knowledge/choices.tsv and generation.tsv
func TestRESTKnowledgeChoicesNativeConformance(t *testing.T) {
	for _, table := range []string{"choices.tsv", "generation.tsv"} {
		rows, get := capturedRESTProject(t, "describe_rest_knowledge", table)
		for _, row := range rows {
			answer := get("/services/data/v" + row[0] + "/sobjects/" + row[1] + "/describe")
			want := decodedCapture(t, row[3])
			var got any
			for _, raw := range answer["fields"].([]any) {
				field := raw.(map[string]any)
				if field["name"] != row[2] {
					continue
				}
				got = field["picklistValues"]
				if table == "generation.tsv" && want != nil {
					got = restPicklistFacets(field, want.(map[string]any))
				}
				if want == nil {
					t.Errorf("%v unexpectedly present", row[:3])
				}
				break
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%v got %v, want %v", row[:3], got, want)
			}
		}
	}
}

// NATIVE describe_rest_list_view/org.tsv and filters.tsv
func TestRESTListViewPayloadNativeConformance(t *testing.T) {
	for _, table := range []string{"org.tsv", "filters.tsv"} {
		rows, get := capturedRESTProject(t, "describe_rest_list_view", table)
		for _, row := range rows {
			api, view, part := row[0], row[1], row[2]
			if part == "columns" {
				continue
			}
			object := "DxWorkItem__c"
			if view == "account" {
				object = "Account"
			}
			path := "/services/data/v" + api + "/sobjects/" + object + "/listviews"
			var answer map[string]any
			switch part {
			case "collection":
				answer = get(path)
				seen := map[string]bool{}
				for _, raw := range answer["listviews"].([]any) {
					item := raw.(map[string]any)
					id := item["id"].(string)
					if id == "" || seen[id] {
						t.Fatalf("missing or duplicate list view id")
					}
					seen[id] = true
					marker := "<" + item["developerName"].(string) + ">"
					for _, key := range []string{"describeUrl", "resultsUrl", "url"} {
						item[key] = strings.ReplaceAll(item[key].(string), id, marker)
					}
					item["id"] = marker
				}
			case "describe":
				answer = get(path + "/Dx" + strings.ToUpper(view[:1]) + view[1:] + "/describe")
				if id, _ := answer["id"].(string); id == "" {
					t.Fatal("missing list view id")
				}
				answer["id"] = "<id>"
				delete(answer, "columns") // TestRESTListViewColumnsNativeConformance compares these.
			default:
				t.Fatal(part)
			}
			if want := decodedCapture(t, row[3]); !reflect.DeepEqual(answer, want) {
				t.Errorf("%s %s %s got %v, want %v", api, view, part, answer, want)
			}
		}
	}
}

// NATIVE describe_rest_list_view/account.tsv. Includes the server default API.
func TestRESTAccountIDNativeConformance(t *testing.T) {
	checkCapturedRESTFields(t, "describe_rest_list_view", "account.tsv")
}
