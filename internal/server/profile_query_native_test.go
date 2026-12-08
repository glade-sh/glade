package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestProfileQueryPermissionNative(t *testing.T) {
	const evidence = "../apextest/testdata/conformance/g2p_profile_query/org.tsv"
	file, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 152 {
		t.Fatalf("Profile capture has %d rows including header: %v", len(rows), err)
	}
	handler := gate113Server(t, "core")
	for i, row := range rows[1:] {
		api, route, behavior := row[0], row[1], row[2]
		t.Run(fmt.Sprintf("%s/%s/%s", api, route, behavior), func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/testdata/conformance/g2p_profile_query/org.tsv:%d %s %s", behavior, i+2, route, api)
			rec := httptest.NewRecorder()
			path := "/services/data/v" + api + "/" + route + "?q=" + url.QueryEscape(row[3])
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if strconv.Itoa(rec.Code) != row[4] {
				t.Fatalf("HTTP %d, native %s", rec.Code, row[4])
			}
			var want, got any
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK {
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
			} else {
				var payload map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				result := map[string]any{"done": payload["done"]}
				if behavior == "expand" {
					records, ok := payload["records"].([]any)
					if !ok {
						t.Fatal("query response missing records")
					}
					result["records"] = float64(len(records))
					for _, field := range []string{"Id", "PermissionsUseAnyApiAuth"} {
						all := true
						for _, entry := range records {
							record, ok := entry.(map[string]any)
							if !ok {
								t.Fatal("unexpected record shape")
							}
							if _, exists := record[field]; !exists {
								all = false
							}
						}
						result[field] = all
					}
				}
				got = result
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response %v, native %v", got, want)
			}
		})
	}
}
