package server

import (
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const soapApexTestPath = "/services/Soap/s/65.0/00DLOCAL000000001"

func TestSOAPApexExecuteAnonymousInsertsIntoLocalOrg(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(soapEnvelope(`
		<apex:executeAnonymous>
			<apex:String>insert new Account(Name = 'SOAP Apex');</apex:String>
		</apex:executeAnonymous>`))))

	if rec.Code != http.StatusOK {
		t.Fatalf("SOAP executeAnonymous status = %d body=%s", rec.Code, rec.Body.String())
	}
	result := decodeSOAPResult(t, rec.Body.String())
	if result["compiled"] != "true" || result["success"] != "true" || result["line"] != "-1" || result["column"] != "-1" {
		t.Fatalf("SOAP executeAnonymous result = %#v body=%s", result, rec.Body.String())
	}
	if result["compileProblem"] != "" || result["exceptionMessage"] != "" || result["exceptionStackTrace"] != "" {
		t.Fatalf("SOAP executeAnonymous failure fields = %#v", result)
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records after SOAP executeAnonymous = %#v", org.Objects["Account"].Records)
	}
}

func TestSOAPApexExecuteAnonymousAcceptsSalesforceCLIShape(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(soapEnvelope(`
		<executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex">
			<apexcode>insert new Account(Name = 'SF CLI Apex');</apexcode>
		</executeAnonymous>`))))

	if rec.Code != http.StatusOK {
		t.Fatalf("SOAP executeAnonymous CLI shape status = %d body=%s", rec.Code, rec.Body.String())
	}
	result := decodeSOAPResult(t, rec.Body.String())
	if result["compiled"] != "true" || result["success"] != "true" {
		t.Fatalf("SOAP executeAnonymous CLI shape result = %#v body=%s", result, rec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records after SOAP executeAnonymous CLI shape = %#v", org.Objects["Account"].Records)
	}
}

func TestSOAPApexExecuteAnonymousCompileFailureReturnsSOAPResult(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(soapEnvelope(`
		<apex:executeAnonymous>
			<apex:String>Account a = ; insert new Account(Name = 'No Commit');</apex:String>
		</apex:executeAnonymous>`))))

	if rec.Code != http.StatusOK {
		t.Fatalf("SOAP executeAnonymous compile status = %d body=%s", rec.Code, rec.Body.String())
	}
	result := decodeSOAPResult(t, rec.Body.String())
	if result["compiled"] != "false" || result["success"] != "false" || result["line"] != "1" || result["column"] != "1" {
		t.Fatalf("SOAP compile failure result = %#v body=%s", result, rec.Body.String())
	}
	if result["compileProblem"] == "" {
		t.Fatalf("SOAP compileProblem missing: %#v body=%s", result, rec.Body.String())
	}
	if result["exceptionMessage"] != "" || result["exceptionStackTrace"] != "" {
		t.Fatalf("SOAP compile failure exception fields = %#v", result)
	}
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatalf("compile failure committed records = %#v", org.Objects["Account"].Records)
	}
}

func TestSOAPApexExecuteAnonymousVersion60AcceptsSource(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/60.0/00DLOCAL000000001", strings.NewReader(soapEnvelope(`
		<apex:executeAnonymous><apex:String>System.debug('legacy');</apex:String></apex:executeAnonymous>`))))
	result := decodeSOAPResult(t, rec.Body.String())
	if rec.Code != http.StatusOK || result["compiled"] != "true" || result["success"] != "true" ||
		result["line"] != "-1" || result["column"] != "-1" || result["compileProblem"] != "" ||
		result["exceptionMessage"] != "" || result["exceptionStackTrace"] != "" {
		t.Fatalf("status = %d result=%#v body=%s", rec.Code, result, rec.Body.String())
	}
}

func TestSOAPApexRejectsVersionsOutsideConfirmedWindow(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, version := range []string{"49.0", "69.0"} {
		path := strings.Replace(soapApexTestPath, "65.0", version, 1)
		body := soapEnvelope(`<apex:executeAnonymous><apex:String>System.debug('boundary');</apex:String></apex:executeAnonymous>`)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		fault := decodeSOAPFault(t, rec.Body.String())
		if rec.Code != http.StatusInternalServerError || fault["faultcode"] != "sf:INVALID_VERSION" ||
			fault["faultstring"] != "unsupported API version "+version {
			t.Fatalf("API %s: HTTP %d fault=%v", version, rec.Code, fault)
		}
	}
}

func TestSOAPApexExecuteAnonymousPreservesURIVersion(t *testing.T) {
	org := testOrg()
	org.APIVersion = "65.0"
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/67.0/00DLOCAL000000001", strings.NewReader(soapEnvelope(`
		<apex:executeAnonymous><apex:String>List&lt;Account&gt; rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];</apex:String></apex:executeAnonymous>`))))
	result := decodeSOAPResult(t, rec.Body.String())
	if rec.Code != http.StatusOK || result["compiled"] != "false" || !strings.Contains(result["compileProblem"], "WITH SECURITY_ENFORCED") {
		t.Fatalf("status = %d result=%#v body=%s", rec.Code, result, rec.Body.String())
	}
}

func TestSOAPApexRejectsUnknownMethod(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(soapEnvelope(`
		<apex:notExecuteAnonymous>
			<apex:String>System.debug('nope');</apex:String>
		</apex:notExecuteAnonymous>`))))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("unknown SOAP method status = %d body=%s", rec.Code, rec.Body.String())
	}
	fault := decodeSOAPFault(t, rec.Body.String())
	if fault["faultcode"] == "" || !strings.Contains(fault["faultstring"], "unknown SOAP method") {
		t.Fatalf("unknown SOAP method fault = %#v body=%s", fault, rec.Body.String())
	}
}

func TestSOAPApexRejectsMalformedXML(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	method := "<apex:executeAnonymous><apex:String>System.debug('example');</apex:String></apex:executeAnonymous>"
	for _, tc := range []struct {
		name string
		body string
	}{
		{"inside method", soapEnvelope(strings.TrimSuffix(method, "</apex:executeAnonymous>"))},
		{"unclosed envelope", strings.TrimSuffix(soapEnvelope(method), "</soapenv:Envelope>")},
		{"trailing text", soapEnvelope(method) + "trailing text"},
		{"second root", soapEnvelope(method) + "<extra/>"},
		{"empty body", ""},
		{"absent body", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(tc.body))
			if tc.name == "absent body" {
				req.Body = nil
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want SOAP fault", rec.Code)
			}
			if fault := decodeSOAPFault(t, rec.Body.String()); fault["faultcode"] != "sf:MALFORMED_XML" {
				t.Fatalf("faultcode = %q, want sf:MALFORMED_XML", fault["faultcode"])
			}
		})
	}
}

func nativeApexSOAPEnvelope(body string) string {
	return strings.Replace(soapEnvelope(body), "urn:partner.soap.sforce.com", apexSOAPNamespace, 1)
}

func soapEnvelope(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:apex="urn:partner.soap.sforce.com">
	<soapenv:Body>` + body + `</soapenv:Body>
</soapenv:Envelope>`
}

func decodeSOAPResult(t *testing.T, body string) map[string]string {
	t.Helper()
	fields := map[string]string{}
	decoder := xml.NewDecoder(strings.NewReader(body))
	var inResult bool
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			if token.Name.Local == "result" {
				inResult = true
				continue
			}
			if !inResult {
				continue
			}
			var value string
			if err := decoder.DecodeElement(&value, &token); err != nil {
				t.Fatal(err)
			}
			fields[token.Name.Local] = value
		case xml.EndElement:
			if token.Name.Local == "result" {
				inResult = false
			}
		}
	}
	if len(fields) == 0 {
		t.Fatalf("SOAP result missing: %s", body)
	}
	return fields
}

func decodeSOAPFault(t *testing.T, body string) map[string]string {
	t.Helper()
	fields := map[string]string{}
	decoder := xml.NewDecoder(strings.NewReader(body))
	var inFault bool
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			if token.Name.Local == "Fault" {
				inFault = true
				continue
			}
			if !inFault {
				continue
			}
			var value string
			if err := decoder.DecodeElement(&value, &token); err != nil {
				t.Fatal(err)
			}
			fields[token.Name.Local] = value
		case xml.EndElement:
			if token.Name.Local == "Fault" {
				inFault = false
			}
		}
	}
	if len(fields) == 0 {
		t.Fatalf("SOAP fault missing: %s", body)
	}
	return fields
}
