package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMissingLookupHTTPNativeConformance(t *testing.T) {
	rows := neighborHTTPNativeRows(t, "missing_lookup_http")
	const absent15 = "a0100000000fErN"
	const placeholder = "a01999999999999"
	absent := storage.ID18(absent15)
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			handler := neighborDMLServer()
			base := "/services/data/v" + api
			path := base + "/sobjects/" + neighborDMLObject
			t.Run("absent-parent-control", func(t *testing.T) {
				neighborAssertNoRows(t, handler, base, "SELECT Id FROM JuniperParent__c WHERE Id = '"+absent+"'")
			})
			for _, row := range rows {
				if row.api != api {
					continue
				}
				t.Run(row.id+"/"+row.route, func(t *testing.T) {
					target, diagnostic, field := absent, "insufficient access rights on cross-reference id: "+absent15, ""
					code := "INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY"
					badID := row.id == "G5-12-placeholder"
					if badID {
						target, diagnostic, field = placeholder, placeholder, "Parent__c"
						code = "MALFORMED_ID"
					}
					if row.route != "REST query" && !(badID && row.route == "Lightning UI API") && !strings.Contains(row.outcome, code) {
						t.Fatalf("missing %s in captured outcome %q", code, row.outcome)
					}
					body := map[string]string{"Name": row.route, "Parent__c": target}
					switch row.route {
					case "REST POST":
						rec := neighborJSONRequest(t, handler, http.MethodPost, path, body)
						neighborWriteError(t, rec, code, diagnostic, field)
						if strings.Contains(rec.Body.String(), absent) {
							t.Errorf("expected 15-character diagnostic ID, body %s", rec.Body)
						}
					case "Composite":
						rec := neighborCompositeWrite(t, handler, base, http.MethodPost, path, body)
						neighborWriteError(t, rec, code, diagnostic, field)
						if strings.Contains(rec.Body.String(), absent) {
							t.Errorf("expected 15-character diagnostic ID, body %s", rec.Body)
						}
					case "Bulk v2":
						neighborBulkWriteFailure(t, handler, base, "insert", "", "Parent__c", target, code, diagnostic)
					case "Lightning UI API":
						rec := neighborJSONRequest(t, handler, http.MethodPost, base+"/ui-api/records", map[string]any{
							"apiName": neighborDMLObject, "fields": body,
						})
						if badID {
							if rec.Code != http.StatusBadRequest {
								t.Errorf("UI API malformed ID: HTTP %d, %s", rec.Code, rec.Body)
							}
							return
						}
						var result struct {
							Output struct {
								Errors      []salesforceError          `json:"errors"`
								FieldErrors map[string]json.RawMessage `json:"fieldErrors"`
							} `json:"output"`
						}
						if err := json.Unmarshal(rec.Body.Bytes(), &result); rec.Code != http.StatusForbidden || err != nil ||
							len(result.Output.Errors) != 1 || len(result.Output.FieldErrors) != 0 {
							t.Fatalf("UI API missing target: HTTP %d, %s (decode %v)", rec.Code, rec.Body, err)
						}
						if got := result.Output.Errors[0]; got.ErrorCode != code || got.Message != diagnostic {
							t.Errorf("UI API error = %+v, want %s and %q", got, code, diagnostic)
						}
					case "REST query":
						neighborAssertNoRows(t, handler, base, "SELECT Name FROM "+neighborDMLObject)
					default:
						t.Fatalf("unknown oracle route %q", row.route)
					}
				})
			}
			t.Run("no-residue-with-placeholder", func(t *testing.T) {
				neighborAssertNoRows(t, handler, base, "SELECT Name FROM "+neighborDMLObject)
			})
		})
	}
}
