package server

import (
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestNeighborSOAPApexExactChildAliasNativeFault(t *testing.T) {
	for _, version := range []string{"67.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			org := testOrg()
			storage.EnsureStandardObject(&org, "Contact")
			handler := New(&org)
			body := soapEnvelope("<apex:executeAnonymous><apex:String>" + html.EscapeString(neighborExactContactAlias) +
				"</apex:String></apex:executeAnonymous>")
			rec := httptest.NewRecorder()
			path := strings.Replace(soapApexTestPath, "65.0", version, 1)
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
			var envelope struct {
				Fault soapFault `xml:"Body>Fault"`
			}
			if err := xml.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			const want = "UNKNOWN_EXCEPTION: An unexpected error occurred. Please include this ErrorId if you contact support: [error id] (-171859124)"
			if rec.Code != http.StatusInternalServerError || envelope.Fault.Code != "sf:UNKNOWN_EXCEPTION" || envelope.Fault.String != want {
				t.Fatalf("status = %d, fault = %+v", rec.Code, envelope.Fault)
			}
			if len(org.Objects["Account"].Records) != 0 || len(org.Objects["Contact"].Records) != 0 {
				t.Fatal("failed anonymous transaction committed records")
			}
		})
	}
}
