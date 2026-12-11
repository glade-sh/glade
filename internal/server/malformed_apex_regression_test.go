package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// TestToolingExecuteAnonymousSelfReferentialApexTerminates covers Apex that used
// to overflow the Go stack or spin forever (both fatal for the whole process):
// self-referential collection hashing, cyclic extends and self implements.
func TestToolingExecuteAnonymousSelfReferentialApexTerminates(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	srv := newLightningTestServer(t, &org, SourceMetadata{})
	cases := []struct {
		name, apex string
		compiled   bool
		problem    string
		column     int
	}{
		{"map cycle hashCode", "Map<String,Object> m = new Map<String,Object>(); m.put('a', m); m.hashCode();", true, "System.LimitException: Maximum stack depth reached: 1", 0},
		{"list cycle System.hashCode", "List<Object> a = new List<Object>(); List<Object> b = new List<Object>{ a }; a.add(b); System.hashCode(a);", true, "System.LimitException: Maximum stack depth reached: 2", 0},
		{"class extends itself", "class X extends X {}", false, "Circular definition: X", 7},
		{"class extends itself constructed", "class X extends X {} new X();", false, "Circular definition: X", 7},
		{"class extends cycle", "class A extends B {} class B extends A {}", false, "Circular definition: B", 7},
		{"class extends cycle constructed", "class A extends B {} class B extends A {} new A();", false, "Circular definition: B", 7},
		{"class implements itself", "class X implements X {} new X();", false, "", 0},
		// Native g2p_panic_cycles/org.tsv, cyc-self-implements and cyc-ctl-missing.
		{"self implements diagnostic", "class X implements X {}\nSystem.debug('after');", false, "Invalid interface: X", 20},
		{"missing superclass diagnostic", "class Y extends Missing {}\nSystem.debug('after');", false, "Invalid type: Missing", 17},
		{"override in superclass cycle", "class A extends B { public override void f() {} } class B extends A {}", false, "Circular definition: B", 7},
		{"missing interface method in superclass cycle", "interface I { void f(); } class A extends B implements I {} class B extends A {}", false, "Circular definition: B", 33},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan map[string]any, 1)
			go func() {
				req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape(tc.apex), nil)
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, req)
				var body map[string]any
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &body) != nil {
					body = map[string]any{"bad": rec.Body.String()}
				}
				done <- body
			}()
			select {
			case body := <-done:
				if _, bad := body["bad"]; bad {
					t.Fatalf("unexpected response: %v", body)
				}
				if body["compiled"] != tc.compiled || body["success"] != false {
					t.Fatalf("unexpected compilation or execution result: %v", body)
				}
				if tc.compiled {
					if body["compileProblem"] != nil || body["exceptionMessage"] != tc.problem {
						t.Fatalf("unexpected runtime failure: %v", body)
					}
				} else {
					problem, ok := body["compileProblem"].(string)
					if !ok || problem == "" || (tc.problem != "" && problem != tc.problem) || body["exceptionMessage"] != nil || body["exceptionStackTrace"] != nil {
						t.Fatalf("unexpected compile failure: %v", body)
					}
				}
				if tc.column != 0 && (body["line"] != float64(1) || body["column"] != float64(tc.column)) {
					t.Fatalf("unexpected diagnostic location: %v", body)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("did not terminate")
			}
		})
	}
}
