package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
)

// NATIVE ../vm/testdata/conformance/matcher_lookahead_replacement/org.tsv:2-293 tooling.executeAnonymous 62.0, 67.0.
// NATIVE ../vm/testdata/conformance/matcher_lookahead_replacement/org.tsv:294-3067 tooling.executeAnonymous 50.0 through 68.0.
func TestMatcherLookaheadReplacementNativeConformance(t *testing.T) {
	const dir = "../vm/testdata/conformance/matcher_lookahead_replacement/"
	readTable := func(name, header string, count int) [][]string {
		t.Helper()
		content, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
		if len(lines) != count+1 || lines[0] != header {
			t.Fatalf("%s: expected header %q and %d rows", name, header, count)
		}
		rows := make([][]string, count)
		for i, line := range lines[1:] {
			rows[i] = strings.Split(line, "\t")
			if len(rows[i]) != strings.Count(header, "\t")+1 {
				t.Fatalf("%s:%d: unexpected field count", name, i+2)
			}
		}
		return rows
	}

	// Each API has 72 replacement cases and a known-good literal control.
	const perAPI = 73
	const firstAPI, lastAPI = 50, 68
	// The original capture has two passes at 62.0 and 67.0.
	originalIndex := map[string]int{"62.0": 0, "67.0": 1}
	originalPassSize := len(originalIndex) * perAPI
	originalRows := 2 * originalPassSize
	cases := readTable("cases.tsv", "id\tapi\troute\tsource\texpected", (lastAPI-firstAPI+1)*perAPI)
	native := readTable("org.tsv", "case\tapi\troute\trepeat\tobservation\thttp_status\theaders\tbody", originalRows+2*len(cases))
	org := testOrg()
	handler := New(&org)
	seen := make(map[string]bool)
	for i, c := range cases {
		id, api, route, source := c[0], c[1], c[2], c[3]
		name := api + "/" + id
		if seen[name] || api != strconv.Itoa(firstAPI+i/perAPI)+".0" || route != "tooling.executeAnonymous" {
			t.Fatalf("cases.tsv:%d: duplicate or unexpected case %s (%s)", i+2, name, route)
		}
		seen[name] = true
		t.Run(name, func(t *testing.T) {
			query := url.Values{"anonymousBody": {source + " // pass 1"}}
			request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous/?"+query.Encode(), nil)
			request.Header.Set("Accept", "application/json")
			request.Header.Set("Cache-Control", "no-cache")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, request)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, native %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
			}
			type observation struct {
				Compiled            bool
				Success             bool
				ExceptionMessage    string
				ExceptionStackTrace string
			}
			var got observation
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			checkObservation := func(line, pass int) {
				t.Helper()
				row := native[line]
				if row[0] != id || row[1] != api || row[2] != route || row[3] != strconv.Itoa(pass+1) || row[5] != "200" {
					t.Fatalf("org.tsv:%d: unexpected case, route, repetition or status", line+2)
				}
				var want observation
				if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
					t.Fatal(err)
				}
				if row[4] != c[4] || !want.Compiled || want.Success || want.ExceptionMessage != "System.AssertException: Assertion Failed: GLADE="+row[4] {
					t.Fatalf("org.tsv:%d: observation differs from native response", line+2)
				}
				if got.Compiled != want.Compiled || got.Success != want.Success || got.ExceptionMessage != want.ExceptionMessage {
					t.Errorf("org.tsv:%d: native %+v, local body=%s", line+2, want, rec.Body.String())
				}
				if got.ExceptionStackTrace != want.ExceptionStackTrace {
					t.Errorf("org.tsv:%d: exceptionStackTrace = %q, native %q", line+2, got.ExceptionStackTrace, want.ExceptionStackTrace)
				}
				var headers map[string]string
				if err := json.Unmarshal([]byte(row[6]), &headers); err != nil {
					t.Fatalf("org.tsv:%d: invalid headers: %v", line+2, err)
				}
				if got, want := rec.Result().Header.Get("Cache-Control"), headers["cache-control"]; got != want {
					t.Errorf("org.tsv:%d: Cache-Control = %q, native %q", line+2, got, want)
				}
			}
			for pass := range 2 {
				checkObservation(originalRows+pass*len(cases)+i, pass)
				if index, ok := originalIndex[api]; ok {
					checkObservation(pass*originalPassSize+index*perAPI+i%perAPI, pass)
				}
			}
		})
	}
}
