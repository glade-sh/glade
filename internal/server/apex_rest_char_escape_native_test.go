package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

var charEscapeFaultCode = regexp.MustCompile(`: [0-9]+-[0-9]+ \(-?[0-9]+\) \(-?[0-9]+\)`)

// The rows hold each response body after JSON decoding.
func TestApexRestCharEscapeNative(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_neighbor_probes")
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for i, line := range strings.Split(string(data), "\n") {
		row := strings.Split(line, "\t")
		mode, ok := strings.CutPrefix(row[0], "rest_")
		if !ok {
			continue
		}
		checked++
		version := row[1]
		t.Run(mode+"/"+version, func(t *testing.T) {
			t.Logf("NATIVE getChars escape internal/apextest/testdata/conformance/g2p_neighbor_probes/org.tsv:%d rest %s", i+1, version)
			status, body, ok := strings.Cut(row[5], `\n`)
			if !ok {
				t.Fatalf("row has no response body: %q", row[5])
			}
			org := testOrg()
			handler := New(&org)
			handler.SetProjectIndex(loadApexRestUpdateCountProject(t, filepath.Join(fixture, "project"), version))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/gpchars/x?m="+mode, nil))
			var got any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("response is not JSON: HTTP %d %s", rec.Code, rec.Body)
			}
			var want any = body
			if mode == "bad" {
				// Each native run reports its own incident reference.
				if err := json.Unmarshal([]byte(charEscapeFaultCode.ReplaceAllString(body, "")), &want); err != nil {
					t.Fatal(err)
				}
			}
			if gotStatus := fmt.Sprintf("HTTP %d", rec.Code); gotStatus != status || !reflect.DeepEqual(got, want) {
				t.Errorf("got %s %v; native %s %v", gotStatus, got, status, want)
			}
		})
	}
	if checked == 0 {
		t.Fatal("no REST rows")
	}
}
