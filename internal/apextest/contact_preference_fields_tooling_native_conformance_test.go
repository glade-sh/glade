package apextest_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/server"
)

func TestContactPreferenceFieldsToolingNativeConformance(t *testing.T) {
	replayToolingRows(t, "contact_preference_fields_ungranted", "")
	replayToolingRows(t, "contact_preference_fields_granted", "CapContactPreferenceR2")
}

func TestAuthFlowDefaultToolingNativeConformance(t *testing.T) {
	replayToolingRows(t, "auth_flow_default_positions", "")
}

func replayToolingRows(t *testing.T, family, permission string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	type answer struct {
		Line                int     `json:"line"`
		Column              int     `json:"column"`
		Compiled            bool    `json:"compiled"`
		Success             bool    `json:"success"`
		CompileProblem      *string `json:"compileProblem"`
		ExceptionStackTrace *string `json:"exceptionStackTrace"`
		ExceptionMessage    *string `json:"exceptionMessage"`
	}
	toolingRows := 0
	handlers := map[string]*server.Server{}
	for _, row := range apextest.ReadNativeRouteTSV(t, filepath.Join(fixture, "org.tsv")) {
		id, api, route := row["id"], row["api"], row["route"]
		if route != "tooling" {
			continue
		}
		toolingRows++
		handler := handlers[api]
		if handler == nil {
			handler = nativeRouteServer(t, fixture, api, permission)
			handlers[api] = handler
		}
		t.Run(family+"/"+api+"/"+id, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join(fixture, "tooling", id+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var request struct {
				Request struct {
					Method string `json:"method"`
					Path   string `json:"path"`
					Query  struct {
						AnonymousBody string `json:"anonymousBody"`
					} `json:"query"`
				} `json:"request"`
			}
			if err := json.Unmarshal(raw, &request); err != nil || request.Request.Method != http.MethodGet || request.Request.Path == "" || request.Request.Query.AnonymousBody == "" {
				t.Fatalf("invalid capture input: %v", err)
			}
			status, wantJSON, ok := strings.Cut(row["outcome"], `\n`)
			var want answer
			if err := json.Unmarshal([]byte(wantJSON), &want); err != nil || !ok || status != "HTTP 200" {
				t.Fatalf("invalid capture result: %q (%v)", row["outcome"], err)
			}
			query := url.Values{"anonymousBody": {request.Request.Query.AnonymousBody}}
			path := strings.ReplaceAll(request.Request.Path, "{api}", api) + "?" + query.Encode()
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			var got answer
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatalf("HTTP %d: %v: %s", recorder.Code, err, recorder.Body)
			}
			if recorder.Code != http.StatusOK || !reflect.DeepEqual(got, want) {
				t.Errorf("HTTP %d %s\nwant HTTP 200 %s", recorder.Code, recorder.Body, wantJSON)
			}
		})
	}
	if toolingRows == 0 {
		t.Fatal("no Tooling observations")
	}
}
