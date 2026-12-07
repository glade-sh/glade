package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestExternalKeyLengthHTTPNativeConformance(t *testing.T) {
	rows := neighborHTTPNativeRows(t, "external_key_length_http")
	const code = "FIELD_INTEGRITY_EXCEPTION"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			handler := neighborDMLServer()
			base := "/services/data/v" + api
			path := base + "/sobjects/" + neighborDMLObject + "/Key__c/"
			for _, row := range rows {
				if row.api != api {
					continue
				}
				t.Run(row.route, func(t *testing.T) {
					if row.route == "REST query" {
						neighborAssertNoRows(t, handler, base, "SELECT Name FROM "+neighborDMLObject)
						return
					}
					_, message, ok := strings.Cut(row.outcome, code+": ")
					if !ok {
						t.Fatalf("missing %s in captured outcome %q", code, row.outcome)
					}
					message, _, _ = strings.Cut(message, ";")
					switch row.route {
					case "REST PATCH":
						rec := neighborJSONRequest(t, handler, http.MethodPatch, path+"abcdef", map[string]string{"Name": "REST"})
						neighborWriteError(t, rec, code, message, "")
					case "Composite":
						rec := neighborCompositeWrite(t, handler, base, http.MethodPatch, path+"bcdefg", map[string]string{"Name": "Composite"})
						neighborWriteError(t, rec, code, message, "")
					case "Bulk v2":
						neighborBulkWriteFailure(t, handler, base, "upsert", "Key__c", "Key__c", "cdefgh", code, message)
					case "SOAP upsert":
						envelope := partnerSOAPEnvelope(`
<urn:upsert>
  <urn:externalIDFieldName>Key__c</urn:externalIDFieldName>
  <urn:sObjects>
    <sf:type>JuniperRow__c</sf:type>
    <sf:Name>SOAP</sf:Name>
    <sf:Key__c>defghi</sf:Key__c>
  </urn:sObjects>
</urn:upsert>`)
						rec := neighborHTTPRequest(handler, http.MethodPost, "/services/Soap/u/"+api, "text/xml; charset=UTF-8", envelope)
						if rec.Code != http.StatusOK {
							t.Fatalf("SOAP upsert: HTTP %d, %s", rec.Code, rec.Body)
						}
						assertSOAPText(t, rec.Body.String(), "statusCode", code)
						assertSOAPText(t, rec.Body.String(), "message", message)
						assertSOAPText(t, rec.Body.String(), "success", "false")
						assertSOAPText(t, rec.Body.String(), "created", "false")
					default:
						t.Fatalf("unknown oracle route %q", row.route)
					}
				})
			}
		})
	}
}
