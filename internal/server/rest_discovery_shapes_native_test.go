package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// readRESTShapeRows requires exactly one native observation per resource at
// each retained version. The historical index and object catalogs are split out.
func readRESTShapeRows(t *testing.T, fixture string, resources ...string) [][]string {
	t.Helper()
	file, err := os.Open("testdata/" + fixture + "/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != "api,resource,observation" {
		t.Fatalf("%s: incomplete native shape matrix", fixture)
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		seen[row[0]+"/"+row[1]] = true
	}
	expectedRows := 1 // header
	for api := 50; api <= 68; api++ {
		for _, resource := range resources {
			// Only Composite and limits widened their version windows.
			if resource != "composite" && resource != "limits" && api < 65 && api != 60 &&
				!(api == 62 && strings.HasPrefix(resource, "sobjects")) {
				continue
			}
			key := fmt.Sprintf("%d.0/%s", api, resource)
			if !seen[key] {
				t.Fatalf("%s: missing native row %s", fixture, key)
			}
			expectedRows++
		}
	}
	if len(rows) != expectedRows {
		t.Fatalf("%s: got %d rows, want %d", fixture, len(rows), expectedRows)
	}
	return rows[1:]
}

func getDiscoveryLink(t *testing.T, handler *Server, path, contentType string, dest any) {
	t.Helper()
	if path == "" {
		t.Fatal("missing discovery link")
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: HTTP %d: %s", path, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), dest); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
}

func TestRESTDiscoveryNativePayloads(t *testing.T) {
	for _, row := range readRESTShapeRows(t, "rest_discovery_shapes", "sobjects", "sobjects/Account", "composite") {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			var native map[string]any
			if err := json.Unmarshal([]byte(row[2]), &native); err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			addContactChildForCompositeTreeTest(&org)
			handler := New(&org)
			base := "/services/data/v" + row[0]
			var got map[string]any
			getDiscoveryLink(t, handler, base+"/"+row[1], "", &got)
			if keys, ok := native["keys"].([]any); ok {
				if len(got) != len(keys) {
					t.Errorf("envelope has %d keys, native %v", len(got), keys)
				}
				for _, key := range keys {
					if _, exists := got[key.(string)]; !exists {
						t.Errorf("missing native envelope key %s", key)
					}
				}
			}
			switch row[1] {
			case "sobjects":
				for _, key := range []string{"encoding", "maxBatchSize"} {
					if got[key] != native[key] {
						t.Errorf("%s=%v; native=%v", key, got[key], native[key])
					}
				}
				found := false
				for _, entry := range got["sobjects"].([]any) {
					object := entry.(map[string]any)
					if object["name"] != "Contact" {
						continue
					}
					found = true
					var summary struct{ ObjectDescribe struct{ Name string } }
					getDiscoveryLink(t, handler, object["url"].(string), "", &summary)
					var describe struct{ Name string }
					getDiscoveryLink(t, handler, object["describe"].(string), "", &describe)
					if summary.ObjectDescribe.Name != "Contact" || describe.Name != "Contact" {
						t.Errorf("Contact links returned summary %q and describe %q", summary.ObjectDescribe.Name, describe.Name)
					}
				}
				if !found {
					t.Fatal("Contact missing from catalog")
				}
			case "sobjects/Account":
				if native["objectDescribeType"] != "dict" || native["recentItemsType"] != "list" {
					t.Fatal("unexpected native envelope types")
				}
				describe, ok := got["objectDescribe"].(map[string]any)
				if !ok {
					t.Errorf("objectDescribe=%T; native object", got["objectDescribe"])
				}
				if _, ok := got["recentItems"].([]any); !ok {
					t.Errorf("recentItems=%T; native array", got["recentItems"])
				}
				for key := range describe {
					if !slices.Contains(native["objectDescribeKeys"].([]any), any(key)) {
						t.Errorf("objectDescribe has nonnative key %s", key)
					}
				}
				urls, _ := describe["urls"].(map[string]any)
				path, _ := urls["describe"].(string)
				for _, contentType := range []string{"", "application/json"} {
					var result struct{ Name string }
					getDiscoveryLink(t, handler, path, contentType, &result)
					if result.Name != "Account" {
						t.Errorf("GET %s with Content-Type %q: name=%q", path, contentType, result.Name)
					}
				}
				var recent []map[string]any
				getDiscoveryLink(t, handler, urls["recent"].(string), "", &recent)
			case "composite":
				if !reflect.DeepEqual(got, native) {
					t.Errorf("payload=%v; native=%v", got, native)
				}
				rec := httptest.NewRecorder()
				payload := `{"records":[{"attributes":{"type":"Account","referenceId":"one"},"Name":"Discovery"}]}`
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, got["sobjects"].(string), strings.NewReader(payload)))
				var results []struct{ ID, ReferenceID string }
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &results) != nil || len(results) != 1 || results[0].ID == "" || results[0].ReferenceID != "one" {
					t.Fatalf("POST collection: HTTP %d: %s", rec.Code, rec.Body)
				}
				rec = httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, got["tree"].(string)+"/Account", strings.NewReader("{}")))
				assertSalesforceError(t, rec, http.StatusBadRequest, "REQUIRED_FIELD_MISSING", "at least one tree record")
			}
		})
	}
}

func TestRESTDiscoveryNativeShapes(t *testing.T) {
	raw, err := os.ReadFile("testdata/rest_api_version_routes.json")
	if err != nil {
		t.Fatal(err)
	}
	var table restRouteTable
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{
		"/services/data/v%s/sobjects":         false,
		"/services/data/v%s/sobjects/Account": false,
		"/services/data/v%s/composite":        false,
	}
	for _, row := range table.Cases {
		if _, wanted := paths[row.Path]; !wanted || len(row.Native["67.0"].Keys) == 0 {
			continue
		}
		if paths[row.Path] {
			t.Fatalf("duplicate native discovery route %s", row.Path)
		}
		paths[row.Path] = true
		for _, api := range []string{"60.0", "65.0", "67.0", "68.0"} {
			t.Run(api+"/"+row.Path, func(t *testing.T) {
				native, captured := row.Native[api]
				if !captured || native.Status != http.StatusOK || len(native.Keys) == 0 {
					t.Fatal("native discovery shape missing")
				}
				org := testOrg()
				rec := httptest.NewRecorder()
				New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf(row.Path, api), nil))
				if rec.Code != native.Status {
					t.Fatalf("status=%d native=%d body=%s", rec.Code, native.Status, rec.Body.String())
				}
				if got := restRouteKeys(rec.Body.Bytes()); !slices.Equal(got, native.Keys) {
					t.Errorf("local keys %v; native %v", got, native.Keys)
				}
			})
		}
	}
	for path, seen := range paths {
		if !seen {
			t.Errorf("native discovery path missing: %s", path)
		}
	}
}
