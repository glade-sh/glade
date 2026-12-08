package server

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToolingAnonymousFailureLocations(t *testing.T) {
	const dir = "testdata/conformance/anonymous_failure_locations"
	var cases map[string]struct{ API, Route, Source, SHA256 string }
	readAnonymousErrorRows(t, filepath.Join(dir, "cases.json"), &cases)
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	header, rows, ok := strings.Cut(string(data), "\n")
	if !ok || header != "case\tanswer" || len(cases) != 3 {
		t.Fatal("incomplete anonymous location fixture")
	}
	handler := newEmptyCompileResultsServer(t)
	for row := range strings.SplitSeq(strings.TrimSuffix(rows, "\n"), "\n") {
		id, answer, ok := strings.Cut(row, "\t")
		probe, found := cases[id]
		if !ok || !found || probe.API != "68.0" || probe.Route != "GET tooling/executeAnonymous" {
			t.Fatalf("invalid anonymous location case %q", id)
		}
		delete(cases, id)
		t.Run(id, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, probe.Source))
			if err != nil {
				t.Fatal(err)
			}
			if sum := fmt.Sprintf("%x", sha256.Sum256(source)); sum != probe.SHA256 {
				t.Fatalf("anonymous body SHA-256 = %s, want %s", sum, probe.SHA256)
			}
			query := url.Values{"anonymousBody": {string(source)}}
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+probe.API+"/tooling/executeAnonymous?"+query.Encode(), nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusOK)
			}
			var want, got map[string]json.RawMessage
			if err := json.Unmarshal([]byte(answer), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"compiled", "success", "exceptionMessage", "line", "column"} {
				if want[key] == nil {
					t.Fatalf("missing native %s", key)
				}
			}
			for key, value := range want {
				if string(got[key]) != string(value) {
					t.Errorf("%s = %s, want %s", key, got[key], value)
				}
			}
		})
	}
	if len(cases) != 0 {
		t.Fatalf("missing native answers for %v", cases)
	}
}
