package server

import (
	"encoding/json"
	"encoding/xml"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestSOAPApexQualifiedResponseNamespaceNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_soap_namespace/org.tsv"
	rows := testutil.ReadCaptureTSV(t, fixture)
	if len(rows[0]) != 8 {
		t.Fatal("unexpected SOAP namespace capture header")
	}
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	seen := map[[2]string]bool{}
	for i, row := range rows[1:] {
		if row[7] != "qualified" {
			continue
		}
		key := [2]string{row[0], row[1]}
		if seen[key] {
			t.Fatalf("duplicate SOAP response at line %d", i+2)
		}
		seen[key] = true
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			t.Logf("NATIVE %s:%d qualified Apex SOAP", fixture, i+2)
			w := httptest.NewRecorder()
			body := soapEnvelope(row[2])
			r := httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+row[0]+"/local", strings.NewReader(body))
			r.Header.Set("Content-Type", "text/xml; charset=utf-8")
			if row[5] == "Fault" {
				r.Header.Set("SOAPAction", "executeAnonymous")
				handler.ServeHTTP(w, r)
				if row[3] != "500" || w.Code != http.StatusInternalServerError {
					t.Fatalf("HTTP %d, native %s", w.Code, row[3])
				}
				decodeSOAPFault(t, w.Body.String())
				return
			}
			handler.ServeHTTP(w, r)
			if row[3] != "200" || w.Code != http.StatusOK {
				t.Fatalf("HTTP %d, native %s: %s", w.Code, row[3], w.Body)
			}
			assertSOAPApexResponseNamespace(t, w.Body.String(), row[4])
			var want map[string]string
			if err := json.Unmarshal([]byte(row[6]), &want); err != nil {
				t.Fatal(err)
			}
			if got := decodeSOAPResult(t, w.Body.String(), row[4]); !maps.Equal(got, want) {
				t.Fatalf("result = %v, native %v", got, want)
			}
		})
	}
	for _, api := range testutil.ApexCaptureAPIs() {
		for _, shape := range []string{"apex", "apex-operation"} {
			if !seen[[2]string{api, shape}] {
				t.Errorf("missing %s %s qualified response", api, shape)
			}
		}
	}
}

func TestSOAPApexLegacyResponseNamespace(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	for _, tc := range []struct{ name, version, operation string }{
		{"unqualified", "65.0", `<executeAnonymous><apexcode>Integer n=1;</apexcode></executeAnonymous>`},
		{"partner", "65.0", `<apex:executeAnonymous><apex:apexcode>Integer n=1;</apex:apexcode></apex:executeAnonymous>`},
		{"Apex String", "65.0", `<executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><String>Integer n=1;</String></executeAnonymous>`},
		{"foreign argument", "65.0", `<ap:executeAnonymous xmlns:ap="` + apexSOAPNamespace + `"><x:apexcode xmlns:x="urn:other">Integer n=1;</x:apexcode></ap:executeAnonymous>`},
		{"before the captured window", "49.0", `<executeAnonymous xmlns="` + apexSOAPNamespace + `"><apexcode>Integer n=1;</apexcode></executeAnonymous>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+tc.version+"/local", strings.NewReader(soapEnvelope(tc.operation))))
			result := decodeSOAPResult(t, w.Body.String())
			if w.Code != http.StatusOK || result["compiled"] != "true" || result["success"] != "true" {
				t.Fatalf("HTTP %d result %v", w.Code, result)
			}
			assertSOAPApexResponseNamespace(t, w.Body.String(), partnerSOAPNamespace)
		})
	}
}

func assertSOAPApexResponseNamespace(t *testing.T, body, want string) {
	t.Helper()
	var envelope struct {
		Body struct {
			Response struct{ XMLName xml.Name } `xml:"executeAnonymousResponse"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal([]byte(body), &envelope); err != nil {
		t.Fatal(err)
	}
	if got := envelope.Body.Response.XMLName.Space; got != want {
		t.Errorf("executeAnonymousResponse namespace = %q, want %q", got, want)
	}
}
