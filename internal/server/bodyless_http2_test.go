package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCapturedBodylessGETOverHTTP2(t *testing.T) {
	knowledge := newRESTWindowProject(t, true)
	tooling := newEmptyCompileResultsServer(t)
	for _, route := range []struct {
		name    string
		path    string
		handler http.Handler
	}{
		{"Knowledge describe", "/services/data/v58.0/sobjects/KnowledgeArticleVersion/describe", knowledge},
		{"Tooling tests", "/services/data/v64.0/tooling/tests", tooling},
		{"Tooling symbols", "/services/data/v67.0/tooling/symbols?category=builtin&namespace=System&name=ApexPages", tooling},
	} {
		t.Run(route.name, func(t *testing.T) {
			server := httptest.NewUnstartedServer(route.handler)
			server.EnableHTTP2 = true
			server.StartTLS()
			t.Cleanup(server.Close)
			for _, tc := range []struct {
				name string
				body io.Reader
				want int
			}{
				{"bodyless", nil, http.StatusOK},
				{"with body", strings.NewReader("{}"), http.StatusNotFound},
			} {
				t.Run(tc.name, func(t *testing.T) {
					req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+route.path, tc.body)
					if err != nil {
						t.Fatal(err)
					}
					res, err := server.Client().Do(req)
					if err != nil {
						t.Fatal(err)
					}
					defer res.Body.Close()
					if res.ProtoMajor != 2 || res.StatusCode != tc.want {
						t.Fatalf("%s status %d, want HTTP/2 status %d", res.Proto, res.StatusCode, tc.want)
					}
				})
			}
		})
	}
}
