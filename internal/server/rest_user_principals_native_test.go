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
	"strconv"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestGate113NativeUserPrincipals(t *testing.T) {
	const fixture = "internal/apextest/testdata/conformance/g2p_server/principals/org.tsv"
	file, err := os.Open(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 267 || !reflect.DeepEqual(rows[0], []string{"api", "route", "name", "user_type", "profile", "is_request_user"}) {
		t.Fatalf("invalid native principals matrix, rows=%d, err=%v", len(rows), err)
	}
	h := gate113Server(t, "core")
	const soql = "SELECT Id,Name,UserType,Profile.Name FROM User ORDER BY Name"
	for offset := 1; offset < len(rows); offset += 7 {
		api, route := rows[offset][0], rows[offset][1]
		t.Run(api+"/"+route, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/"+route+"?q="+url.QueryEscape(soql), nil)
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			h.ServeHTTP(recorder, req)
			var result struct {
				TotalSize int
				Done      bool
				Records   []struct {
					Id             storage.ID
					Name, UserType string
					Profile        *struct{ Name string }
				}
			}
			if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &result) != nil || !result.Done || result.TotalSize != 7 || len(result.Records) != 7 {
				t.Fatalf("NATIVE principal inventory %s:%d %s %s: HTTP %d, records %d", fixture, offset+1, route, api, recorder.Code, len(result.Records))
			}
			current := h.currentUser(req, "")
			for i, record := range result.Records {
				expected := rows[offset+i]
				cite := fmt.Sprintf("NATIVE principal name, type, profile and request identity %s:%d %s %s", fixture, offset+i+1, route, api)
				t.Log(cite)
				isCurrent, err := strconv.ParseBool(expected[5])
				if err != nil || expected[0] != api || expected[1] != route {
					t.Fatalf("%s invalid row", cite)
				}
				name := record.Name
				if storage.IDsEqual(record.Id, current.ID) {
					currentName, _ := current.GetField("Name")
					if record.Name != currentName.String {
						t.Fatalf("%s request principal display name differs", cite)
					}
					name = "<current user>"
				}
				profile := "<null>"
				if record.Profile != nil {
					profile = record.Profile.Name
				}
				if name != expected[2] || record.UserType != expected[3] || profile != expected[4] || storage.IDsEqual(record.Id, current.ID) != isCurrent {
					t.Errorf("%s projection differs", cite)
				}
			}
		})
	}
}
