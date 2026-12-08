package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestG2PAnonymousMutationLocations(t *testing.T) {
	const file = "testdata/conformance/g2p_anonymous_mutation/org.tsv"
	data, err := os.ReadFile("../apextest/" + file)
	if err != nil {
		t.Fatal(err)
	}
	header, rows, _ := strings.Cut(strings.TrimSuffix(string(data), "\n"), "\n")
	if header != "ledger\tcase\tapi\troute\tsource_json\tanswer_json" {
		t.Fatal("invalid anonymous mutation header")
	}
	// These self-contained collection expressions do not need a project or
	// persisted classes. Exercise the public route on an in-memory org.
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	counts := map[string]map[string]bool{}
	for i, line := range strings.Split(rows, "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 6 || fields[3] != "GET tooling/executeAnonymous" {
			t.Fatalf("invalid row %d", i+2)
		}
		shape, api := fields[1], fields[2]
		if counts[api] == nil {
			counts[api] = map[string]bool{}
		}
		if counts[api][shape] {
			t.Fatalf("duplicate %s at %s", shape, api)
		}
		counts[api][shape] = true
		t.Run(api+"/"+shape, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", shape, file, i+2, fields[3], api)
			var source string
			var native, got map[string]json.RawMessage
			if err := json.Unmarshal([]byte(fields[4]), &source); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(fields[5]), &native); err != nil {
				t.Fatal(err)
			}
			query := url.Values{"anonymousBody": {source}}
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, want 200", rec.Code)
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{"compiled", "success", "line", "column", "exceptionMessage", "exceptionStackTrace", "compileProblem"} {
				if _, ok := native[field]; !ok {
					t.Fatalf("native response missing %s", field)
				}
			}
			for field, expected := range native {
				if string(got[field]) != string(expected) {
					t.Errorf("%s = %s, want %s", field, got[field], expected)
				}
			}
		})
	}
	for v := 50; v <= 68; v++ {
		if n := len(counts[fmt.Sprintf("%d.0", v)]); n != 31 {
			t.Errorf("API %d.0 has %d mutation probes, want 31", v, n)
		}
	}
}
