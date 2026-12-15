package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

// A zero CPU budget reaches the synchronous limit on the first statement.
func TestCPUFollowupToolingMessage(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.LimitMode = vm.LimitModeStrict
	caps, _ := vm.LimitCapsForProfile("strict-sync")
	caps.CPUTimeMS = 0
	handler.LimitCaps = caps
	for _, api := range testutil.NativeCaptureAPIs() {
		path := filepath.Join("..", "vm", "testdata", "conformance", "cpu_time", "native", "versioned", "api"+strings.TrimSuffix(api, ".0"), "org.tsv")
		native, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?anonymousBody="+url.QueryEscape("Integer i=1;"), nil))
		var response toolingExecuteAnonymousSOAPResult
		if json.Unmarshal(rec.Body.Bytes(), &response) != nil || rec.Code != http.StatusOK || !response.Compiled || response.Success || response.ExceptionMessage == nil {
			t.Fatalf("api %s: status=%d body=%s", api, rec.Code, rec.Body.String())
		}
		kind, message, ok := strings.Cut(*response.ExceptionMessage, ": ")
		if !ok || !strings.Contains(string(native), "\n"+api+"\texhaustion\tanonymous\t"+kind+"\t"+message+"\t") {
			t.Fatalf("api %s: exception %q differs from native exhaustion row", api, *response.ExceptionMessage)
		}
	}
	for _, api := range []string{"62.0", "67.0"} {
		for run := 0; run < 2; run++ {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v"+api+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"Integer i=1;"}`)))
			if api == "62.0" {
				if rec.Code != http.StatusNotFound {
					t.Fatalf("api %s: status=%d body=%s", api, rec.Code, rec.Body.String())
				}
				continue
			}
			if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":false`)) || !bytes.Contains(rec.Body.Bytes(), []byte("Apex CPU time limit exceeded")) {
				t.Fatalf("api %s run %d: status=%d body=%s", api, run, rec.Code, rec.Body.String())
			}
		}
	}
}
