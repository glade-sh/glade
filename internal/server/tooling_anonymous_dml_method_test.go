package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func toolingAnonymousGET(path, source string) *http.Request {
	return httptest.NewRequest(http.MethodGet, path+"?"+url.Values{"anonymousBody": {source}}.Encode(), nil)
}

func TestToolingAnonymousDMLMethodNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/tooling_anonymous_dml_method"
	cases := validationRows(t, dir, "cases.tsv", "case\tapi\tmethod\troute\tcontent_type\taccept\tsource")
	observations := validationRows(t, dir, "org.tsv", "case\tapi\trepeat\tutc\tstatus\tcontent_type\tallow\tbody\tcount_before\tcount_after")
	byCase := map[string][][]string{}
	for _, row := range observations {
		key := row[0] + "/" + row[1]
		byCase[key] = append(byCase[key], row)
	}
	if len(cases) != 8 {
		t.Fatalf("got %d method and header cases, want 8", len(cases))
	}
	for _, c := range cases {
		key := c[0] + "/" + c[1]
		rows := byCase[key]
		delete(byCase, key)
		t.Run(key, func(t *testing.T) {
			if len(rows) != 2 || rows[0][2] != "1" || rows[1][2] != "2" || !reflect.DeepEqual(rows[0][4:8], rows[1][4:8]) {
				t.Fatal("expected two agreeing native HTTP outcomes")
			}
			for _, row := range rows {
				t.Run(row[2], func(t *testing.T) {
					org := testOrg()
					storage.EnsureDeterministicPlatformData(&org)
					handler := New(&org)
					t.Cleanup(func() { handler.Close() })
					req := toolingAnonymousGET(c[3], c[6])
					if c[2] == http.MethodPost {
						body, err := json.Marshal(map[string]string{"anonymousBody": c[6]})
						if err != nil {
							t.Fatal(err)
						}
						req = httptest.NewRequest(http.MethodPost, c[3], bytes.NewReader(body))
					}
					req.Header.Set("Content-Type", c[4])
					if c[5] != "" {
						req.Header.Set("Accept", c[5])
					}
					rec := httptest.NewRecorder()
					req.Host = "127.0.0.1:1789"
					req.Header.Set("Authorization", "Bearer "+storage.DefaultOrgID+"!"+case340OwnedToken(t, handler))
					GuardHTTPAuthority(handler, req.Host).ServeHTTP(rec, req)
					if strconv.Itoa(rec.Code) != row[4] || strings.Split(rec.Header().Get("Content-Type"), ";")[0] != strings.Split(row[5], ";")[0] || rec.Header().Get("Allow") != row[6] {
						t.Errorf("HTTP %d, headers %v, want HTTP %s, media type %q, Allow %q", rec.Code, rec.Header(), row[4], row[5], row[6])
					}
					var got, want any
					if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal([]byte(row[7]), &want); err != nil {
						t.Fatal(err)
					}
					if object, ok := got.(map[string]any); ok {
						delete(object, "logs") // Glade's local debug output.
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("Glade %s, native %s", rec.Body.Bytes(), row[7])
					}
					before, err := strconv.Atoi(row[8])
					if err != nil {
						t.Fatal(err)
					}
					after, err := strconv.Atoi(row[9])
					if err != nil {
						t.Fatal(err)
					}
					// Each replay starts with an empty Account table. Native runs count
					// matching synthetic Accounts before and after the same statement.
					if added := len(org.Objects["Account"].Records); added != after-before {
						t.Errorf("added %d Accounts, native count changed from %d to %d", added, before, after)
					}
				})
			}
		})
	}
	if len(byCase) != 0 {
		t.Fatal("native observations without a case")
	}
}

func TestToolingAnonymousQueryPOST(t *testing.T) {
	for version := 62; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			t.Cleanup(func() { handler.Close() })
			path := "/services/data/v" + api + "/tooling/executeAnonymous"
			req := toolingAnonymousGET(path, "insert new Account(Name='method probe');")
			req.Method = http.MethodPost
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "HEAD,GET" {
				t.Errorf("POST returned HTTP %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
			}
			if added := len(org.Objects["Account"].Records); added != 0 {
				t.Errorf("POST committed %d Accounts", added)
			}
		})
	}
}

func TestToolingAnonymousUnsupportedMethods(t *testing.T) {
	for _, version := range []int{60, 62, 63, 64, 65, 66, 67, 68} {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			t.Cleanup(func() { handler.Close() })
			path := "/services/data/v" + api + "/tooling/executeAnonymous"
			for _, method := range []string{http.MethodHead, http.MethodPut} {
				req := toolingAnonymousGET(path, "insert new Account(Name='unsupported method');")
				req.Method = method
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)
				wantStatus, wantAllow := http.StatusMethodNotAllowed, "GET, POST"
				if version >= 62 && version <= 64 {
					wantStatus, wantAllow = http.StatusNotFound, ""
				}
				if rec.Code != wantStatus || rec.Header().Get("Allow") != wantAllow {
					t.Errorf("%s returned HTTP %d, Allow %q, want HTTP %d, Allow %q", method, rec.Code, rec.Header().Get("Allow"), wantStatus, wantAllow)
				}
			}
			if added := len(org.Objects["Account"].Records); added != 0 {
				t.Errorf("unsupported methods committed %d Accounts", added)
			}
		})
	}
}
