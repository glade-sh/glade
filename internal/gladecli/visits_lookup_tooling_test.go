package gladecli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/server"
)

func TestVisitsLookupToolingNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_visits_lookup_soap"
	const table = "internal/apextest/testdata/conformance/g2p_visits_tooling/org.tsv"
	probe, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	end := strings.LastIndex(string(probe), "System.debug")
	if end < 0 {
		t.Fatal("missing DML capture output")
	}
	sources := map[string]string{
		"control":      "Integer i=1;",
		"bulk":         string(probe[:end]) + "System.assert(false,'G2START'+EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(results)))+'G2END');",
		"orders-field": "Order o; Object result=o.OrderedDate;",
	}
	file, err := os.Open(filepath.Join("../..", table))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 5
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, shape := range []string{"retail", "visits"} {
		t.Run(shape, func(t *testing.T) {
			host := "127.0.0.1:1789"
			root := t.TempDir()
			if err := copySelectionFixture(filepath.Join(fixture, "project"), root); err != nil {
				t.Fatal(err)
			}
			if shape == "visits" {
				config := filepath.Join(root, "config")
				if err := os.Rename(filepath.Join(config, "visits-scratch-def.json"), filepath.Join(config, "project-scratch-def.json")); err != nil {
					t.Fatal(err)
				}
			}
			org, err := orgForProject(root)
			if err != nil {
				t.Fatal(err)
			}
			assignVisitsLookupGrant(t, &org)
			metadata, err := serverSourceMetadata(root)
			if err != nil {
				t.Fatal(err)
			}
			srv := server.NewWithSource(&org, metadata)
			t.Cleanup(func() { srv.Close() })
			index, err := loadIndex(root)
			if err != nil {
				t.Fatal(err)
			}
			srv.SetProjectIndex(index)
			handler := server.GuardHTTPAuthority(srv, host)
			login := httptest.NewRequest(http.MethodPost, "http://"+host+"/services/oauth2/token", strings.NewReader("grant_type=password"))
			login.Header.Set("X-Glade-Client", "1")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, login)
			var issued struct {
				AccessToken string `json:"access_token"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &issued); err != nil || response.Code != http.StatusOK || issued.AccessToken == "" {
				t.Fatalf("local token request returned HTTP %d", response.Code)
			}
			bearer := sfAccessToken(orgConfig{OrgID: org.OrgID}, issued.AccessToken)
			seen := map[string]bool{}
			for i, row := range rows[1:] {
				if row[0] != shape {
					continue
				}
				api, route, key, want := row[1], row[2], row[3], row[4]
				testName := api + "/" + route + "/" + key
				if seen[testName] {
					t.Fatalf("duplicate capture %s", testName)
				}
				seen[testName] = true
				t.Run(testName, func(t *testing.T) {
					t.Logf("NATIVE %s %s:%d %s %s", key, table, i+2, route, api)
					source, ok := sources[key]
					if !ok {
						t.Fatalf("unrecognized case %q", key)
					}
					path := "http://" + host + "/services/data/v" + api + "/tooling/executeAnonymous"
					var req *http.Request
					switch route {
					case "tooling-get":
						req = httptest.NewRequest(http.MethodGet, path+"?anonymousBody="+url.QueryEscape(source), nil)
					case "tooling-post":
						body, err := json.Marshal(map[string]string{"anonymousBody": source})
						if err != nil {
							t.Fatal(err)
						}
						req = httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
						req.Header.Set("Content-Type", "application/json")
					default:
						t.Fatalf("unrecognized route %q", route)
					}
					req.Header.Set("Authorization", "Bearer "+bearer)
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					var got string
					if route == "tooling-get" {
						var result struct{ Compiled, Success bool }
						if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
							t.Fatalf("GET HTTP %d: %v", rec.Code, err)
						}
						got = fmt.Sprintf("HTTP %d|compiled=%t|success=%t", rec.Code, result.Compiled, result.Success)
					} else {
						var errs []struct{ ErrorCode, Message string }
						if err := json.Unmarshal(rec.Body.Bytes(), &errs); err != nil || len(errs) != 1 {
							t.Fatalf("POST HTTP %d: expected one Salesforce diagnostic", rec.Code)
						}
						got = fmt.Sprintf("HTTP %d|%s|%s|Allow=%s", rec.Code, errs[0].ErrorCode, errs[0].Message, rec.Header().Get("Allow"))
					}
					if got != want {
						t.Fatalf("got %q, want %q", got, want)
					}
				})
			}
			for n := 50; n <= 68; n++ {
				for _, routeCase := range []string{"tooling-get/control", "tooling-post/control", "tooling-post/bulk"} {
					if !seen[fmt.Sprintf("%d.0/%s", n, routeCase)] {
						t.Errorf("missing native %s at %d.0", routeCase, n)
					}
				}
			}
		})
	}
}
