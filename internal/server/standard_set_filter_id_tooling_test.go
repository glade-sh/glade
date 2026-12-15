package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Native Tooling executeAnonymous reports the caller-list constructor fault by
// its message alone, without a local error label.
func TestToolingStandardSetCallerListPlatformFault(t *testing.T) {
	const dir = "../apextest/testdata/conformance/standard-set-filter-id/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	handler := newEmptyCompileResultsServer(t)
	count := 0
	baseCount := 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		id, api, route, outcome := cols[0], cols[1], cols[2], cols[5]
		fault, ok := strings.CutPrefix(outcome, "platform fault: ")
		if !ok || route != "anonymous" {
			continue
		}
		if !nativeExecuteAnonymousVersion(api) {
			t.Fatalf("native platform fault row %s requires Tooling executeAnonymous API %s", id, api)
		}
		count++
		if api == "67.0" || api == "68.0" {
			baseCount++
		}
		t.Run(id, func(t *testing.T) {
			source, err := os.ReadFile(dir + strings.Split(id, "_")[1] + ".apex")
			if err != nil {
				t.Fatal(err)
			}
			query := url.Values{"anonymousBody": {string(source)}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil))
			var got anonymousErrorAnswer
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("HTTP %d %s: %v", rec.Code, rec.Body.String(), err)
			}
			if rec.Code != http.StatusOK || !got.Compiled || got.Success || got.ExceptionMessage == nil || *got.ExceptionMessage != fault {
				t.Fatalf("HTTP %d %s, want exceptionMessage %q", rec.Code, anonymousErrorJSON(got), fault)
			}
		})
	}
	if baseCount != 6 || count != 70 {
		t.Fatalf("replayed %d original and %d total platform fault rows, want 6 and 70", baseCount, count)
	}
}
