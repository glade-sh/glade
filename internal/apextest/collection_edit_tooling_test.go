package apextest_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
)

func TestCollectionEditToolingRoute(t *testing.T) {
	for _, family := range []string{"collection_edits", "collection_member_identity", "collection_id_members"} {
		t.Run(family, func(t *testing.T) {
			checkCollectionTooling(t, filepath.Join("testdata", "conformance", family))
		})
	}
}

func checkCollectionTooling(t *testing.T, dir string) {
	t.Helper()
	handler := nativeRouteServer(t, dir, "68.0", "")
	for id, check := range apextest.CollectionEditChecks(t, dir) {
		t.Run(id, func(t *testing.T) {
			path := "/services/data/v68.0/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(check[0])
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			var got struct {
				Compiled, Success                bool
				ExceptionMessage, CompileProblem string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK || !got.Compiled || got.Success != (check[1] == "") || got.ExceptionMessage != check[1] {
				t.Errorf("HTTP %d, result %+v err=%v, want fault %q", rec.Code, got, err, check[1])
			}
		})
	}
}
