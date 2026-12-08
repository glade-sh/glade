package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestGate113NativeLegacyUserDescriptor(t *testing.T) {
	const relative = "internal/apextest/testdata/conformance/g2p_server/user_legacy_descriptor/org.tsv"
	f, err := os.Open(filepath.Join("../..", relative))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 2 || !reflect.DeepEqual(rows[0], []string{"api", "route", "http_status", "name", "label", "type", "nillable"}) {
		t.Fatalf("invalid native field descriptor: %v", err)
	}
	row := rows[1]
	if row[0] != "50.0" || row[1] != "sobjects/User/describe" || row[3] != "UserPreferencesHideLegacyRetirementModal" {
		t.Fatalf("invalid descriptor capture key")
	}
	h := gate113Server(t, "core")
	req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[0]+"/"+row[1], nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	citation := fmt.Sprintf("NATIVE retired User preference %s:2 %s %s", relative, row[1], row[0])
	t.Log(citation)
	var body struct{ Fields []map[string]any }
	if strconv.Itoa(rec.Code) != row[2] || json.Unmarshal(rec.Body.Bytes(), &body) != nil {
		t.Fatalf("%s status %d", citation, rec.Code)
	}
	nillable, err := strconv.ParseBool(row[6])
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"name": row[3], "label": row[4], "type": row[5], "nillable": nillable}
	var matches []map[string]any
	for _, field := range body.Fields {
		if field["name"] == row[3] {
			matches = append(matches, gate113Select(field, "name", "label", "type", "nillable"))
		}
	}
	if len(matches) != 1 || !reflect.DeepEqual(matches[0], want) {
		t.Fatalf("%s got %#v, want %#v", citation, matches, want)
	}
}
