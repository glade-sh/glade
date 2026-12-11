package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Native observations are in
// ../apextest/testdata/conformance/payment_gateway_adapter/response_interface/org.tsv.
// Anonymous rows whose probe needs no project class replay through the
// projectless Tooling executeAnonymous endpoint.
func TestToolingPaymentGatewayResponseInterfaceNativeConformance(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "payment_gateway_adapter", "response_interface")
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	handler := New(&org)
	replayed := 0
	for _, row := range rows[1:] {
		shape, api, route := row[0], row[1], row[2]
		if route != "anonymous" || row[3] != "Pass" {
			continue
		}
		var body string
		switch shape {
		case "fresh", "tokenCheck":
			body = read(shape + ".apex")
		case "freshCast":
			body = read("fresh.apex") + "\n" + read("cast.apex")
		default:
			continue
		}
		replayed++
		t.Run(strings.Join(row[:3], "/"), func(t *testing.T) {
			query := url.Values{"anonymousBody": {body}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil))
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != http.StatusOK {
				t.Fatalf("REST status %d: %s (%v)", rec.Code, rec.Body.String(), err)
			}
			if got["compiled"] != true || got["success"] != true {
				t.Fatalf("native %v; Tooling compileProblem %v, exception %v", row, got["compileProblem"], got["exceptionMessage"])
			}
		})
	}
	if replayed != 3*19 {
		t.Fatalf("expected three projectless anonymous rows per source API, replayed %d", replayed)
	}
}

func TestToolingExecuteAnonymousSaleResponseReflection(t *testing.T) {
	source, err := os.ReadFile("../apextest/testdata/conformance/g2p_payment_adapter_neighbors/HIER.apex")
	if err != nil {
		t.Fatal(err)
	}
	// The native HIER_A rows reach the final assertion with these observations.
	const outcome = `Assertion Failed: G67_RESULT|{"bad":"System.TypeException","newinst":"true","assign":"true","type":"commercepayments.SaleResponse","a":"true|false|true|true|false"}`
	query := url.Values{"anonymousBody": {string(source)}}.Encode()
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			org := testOrg()
			rec := httptest.NewRecorder()
			New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query, nil))
			var got toolingExecuteAnonymousSOAPResult
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("HTTP %d: %v, body=%s", rec.Code, err, rec.Body)
			}
			if rec.Code != http.StatusOK || !got.Compiled || got.Success || got.CompileProblem != nil ||
				!strings.HasSuffix(stringValue(got.ExceptionMessage), outcome) {
				t.Fatalf("HTTP %d, body=%s, want assertion %q", rec.Code, rec.Body, outcome)
			}
		})
	}
}
