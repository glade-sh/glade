package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardInsertRESTNativeConformance(t *testing.T) {
	paths, err := filepath.Glob("testdata/standard_insert_validation/*/org.tsv")
	if err != nil || len(paths) == 0 {
		t.Fatalf("native REST observations: %v", err)
	}
	for _, path := range paths {
		dir := filepath.Dir(path)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			reader := csv.NewReader(f)
			reader.Comma = '\t'
			rows, err := reader.ReadAll()
			if err != nil || len(rows) < 2 {
				t.Fatalf("native REST capture: %v", err)
			}
			body, err := os.ReadFile(filepath.Join(dir, "composite.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range rows[1:] {
				t.Run(row[0], func(t *testing.T) {
					var want map[string]string
					if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
						t.Fatal(err)
					}
					org := testOrg()
					request := httptest.NewRequest(http.MethodPost, "/services/data/v"+row[0]+"/composite", strings.NewReader(strings.ReplaceAll(string(body), "/v62.0/", "/v"+row[0]+"/")))
					request.Header.Set("Content-Type", "application/json")
					response := httptest.NewRecorder()
					New(&org).ServeHTTP(response, request)
					if response.Code != http.StatusOK {
						t.Fatalf("HTTP %d: %s", response.Code, response.Body)
					}
					var result struct {
						Responses []struct {
							ID     string          `json:"referenceId"`
							Status int             `json:"httpStatusCode"`
							Body   json.RawMessage `json:"body"`
						} `json:"compositeResponse"`
					}
					if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
						t.Fatal(err)
					}
					if len(result.Responses) != len(want) {
						t.Fatalf("Glade returned %d subresponses, native %d", len(result.Responses), len(want))
					}
					for _, child := range result.Responses {
						got := "SUCCESS"
						if child.Status >= http.StatusBadRequest {
							var faults []salesforceError
							if err := json.Unmarshal(child.Body, &faults); err != nil || len(faults) == 0 {
								t.Fatalf("%s: invalid error body %s", child.ID, child.Body)
							}
							got = faults[0].ErrorCode + "[" + strings.Join(faults[0].Fields, ",") + "]"
						} else if child.Status == http.StatusOK {
							var fields map[string]any
							if err := json.Unmarshal(child.Body, &fields); err != nil {
								t.Fatal(err)
							}
							got = fmt.Sprintf("SUCCESS:DurationType=%v,ShouldAutoCreateSvcAppt=%v", fields["DurationType"], fields["ShouldAutoCreateSvcAppt"])
						}
						if expected := want[child.ID]; got != expected {
							t.Errorf("%s: Glade %q, native %q", child.ID, got, expected)
						}
					}
				})
			}
		})
	}
}
