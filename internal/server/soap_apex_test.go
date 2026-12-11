package server

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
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
	result := decodeSOAPResult(t, rec.Body.String(), partnerSOAPNamespace)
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
	result := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)
	if result["compiled"] != "true" || result["success"] != "true" {
		t.Fatalf("SOAP executeAnonymous CLI shape result = %#v body=%s", result, rec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records after SOAP executeAnonymous CLI shape = %#v", org.Objects["Account"].Records)
	}
}

func TestSOAPApexExecuteAnonymousCLIDebugOnly(t *testing.T) {
	org := testOrg()
	log := soapAnonymousDebugLog(t, New(&org), "67.0", "DEBUGONLY",
		"System.debug(LoggingLevel.FINE, 'verbose'); System.debug('visible');")
	const header = "67.0 APEX_CODE,DEBUG;APEX_PROFILING,INFO"
	if line, _, _ := strings.Cut(log, "\n"); line != header && !strings.HasPrefix(line, header+" ") {
		t.Error("SOAP DEBUGONLY log categories differ from the native capture")
	}
	if strings.Contains(log, "|FINE|verbose") || !strings.Contains(log, "|DEBUG|visible") {
		t.Error("SOAP DEBUGONLY log did not filter at DEBUG severity")
	}
}

func soapAnonymousDebugLog(t *testing.T, handler http.Handler, api, level, source string) string {
	t.Helper()
	log, _ := soapAnonymousDebugResult(t, handler, api, level, source, "true")
	if log == "" {
		t.Fatal("SOAP DebuggingInfo.debugLog is missing")
	}
	return log
}

func soapAnonymousDebugResult(t *testing.T, handler http.Handler, api, level, source, wantSuccess string) (string, map[string]string) {
	t.Helper()
	rec := soapAnonymousRequest(t, handler, api, level, source)
	if rec.Code != http.StatusOK {
		t.Fatalf("SOAP executeAnonymous status = %d", rec.Code)
	}
	result := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)
	if result["compiled"] != "true" || result["success"] != wantSuccess {
		t.Fatalf("SOAP executeAnonymous compiled=%q success=%q, want true/%s", result["compiled"], result["success"], wantSuccess)
	}
	var response struct {
		Log string `xml:"Header>DebuggingInfo>debugLog"`
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Log, result
}

func soapAnonymousRequest(t *testing.T, handler http.Handler, api, level, source string) *httptest.ResponseRecorder {
	t.Helper()
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(source)); err != nil {
		t.Fatal(err)
	}
	body := `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
		<soapenv:Header><DebuggingHeader xmlns="http://soap.sforce.com/2006/08/apex"><debugLevel>` + level + `</debugLevel></DebuggingHeader></soapenv:Header>
		<soapenv:Body><executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><apexcode>` + escaped.String() + `</apexcode></executeAnonymous></soapenv:Body>
	</soapenv:Envelope>`
	path := "/services/Soap/s/" + api + "/00DLOCAL000000001"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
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
	result := decodeSOAPResult(t, rec.Body.String(), partnerSOAPNamespace)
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
	result := decodeSOAPResult(t, rec.Body.String(), partnerSOAPNamespace)
	if rec.Code != http.StatusOK || result["compiled"] != "true" || result["success"] != "true" ||
		result["line"] != "-1" || result["column"] != "-1" || result["compileProblem"] != "" ||
		result["exceptionMessage"] != "" || result["exceptionStackTrace"] != "" {
		t.Fatalf("status = %d result=%#v body=%s", rec.Code, result, rec.Body.String())
	}
}

func TestSOAPApexExecuteAnonymousVersionWindowNative(t *testing.T) {
	const fixture = "apextest/testdata/conformance/soap_anon_version_window/org.tsv"
	const source = "Integer i = 1;"
	const operation = "<apex:executeAnonymous><apex:String>" + source + "</apex:String></apex:executeAnonymous>"
	nativeBody := soapEnvelope(`<executeAnonymous xmlns="` + apexSOAPNamespace + `"><apexcode>` + source + `</apexcode></executeAnonymous>`)
	rows := testutil.ReadCaptureTSV(t, "../"+fixture)
	if len(rows) != 14 || strings.Join(rows[0], ",") != "id,route,api,http_status,compiled,success,snippet" {
		t.Fatal("expected the header and all 13 native anonymous Apex rows")
	}
	org := testOrg()
	handler := New(&org)
	defer handler.Close()
	for i, row := range rows[1:] {
		route, api := row[1], row[2]
		t.Run(route+"/"+api, func(t *testing.T) {
			wantStatus, err := strconv.Atoi(row[3])
			if err != nil {
				t.Fatal(err)
			}
			behavior := "accepts"
			if wantStatus != http.StatusOK {
				behavior = "rejects"
			}
			t.Logf("NATIVE %s internal/%s:%d %s %s", behavior, fixture, i+2, route, api)
			switch route {
			case "rest-anon":
				path := "/services/data/v" + api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(source)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
				var got map[string]json.RawMessage
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if rec.Code != wantStatus || string(got["compiled"]) != row[4] || string(got["success"]) != row[5] {
					t.Fatalf("HTTP %d compiled=%s success=%s, want HTTP %d compiled=%s success=%s", rec.Code, got["compiled"], got["success"], wantStatus, row[4], row[5])
				}
			case "soap-anon":
				namespace := apexSOAPNamespace
				if api == "49.0" {
					namespace = partnerSOAPNamespace
				}
				type soapRequest struct{ name, body, namespace string }
				requests := []soapRequest{{"apexcode", nativeBody, namespace}}
				switch api {
				case "49.0", "69.0":
					requests = append(requests, soapRequest{"legacy", soapEnvelope(operation), partnerSOAPNamespace})
				case "50.0":
					requests = append(requests, soapRequest{"apex-string", nativeApexSOAPEnvelope(operation), partnerSOAPNamespace})
				}
				for _, request := range requests {
					t.Run(request.name, func(t *testing.T) {
						path := strings.Replace(soapApexTestPath, "65.0", api, 1)
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(request.body)))
						if rec.Code != wantStatus {
							t.Fatalf("HTTP %d, want %d: %s", rec.Code, wantStatus, rec.Body.String())
						}
						if wantStatus != http.StatusOK {
							code, message, ok := strings.Cut(strings.TrimPrefix(row[6], "FAULT "), ": ")
							fault := decodeSOAPFault(t, rec.Body.String())
							if !ok || fault["faultcode"] != code || fault["faultstring"] != message {
								t.Fatalf("SOAP fault = %v, want %s", fault, row[6])
							}
							return
						}
						assertSOAPApexVersionResult(t, rec, request.namespace, row[4], row[5])
					})
				}
			default:
				t.Fatalf("unexpected native route %q", route)
			}
		})
	}
}

func TestSOAPApexExecuteAnonymousUncapturedVersions(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	defer handler.Close()
	// NEEDS-CAPTURE: These versions fall inside the current window and have no row in the capture.
	for _, api := range []string{"51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "62.0", "63.0"} {
		t.Run(api, func(t *testing.T) {
			rec := postNativeAnonymousSOAP(t, handler, api, "System.debug('captured');")
			assertSOAPApexVersionResult(t, rec, apexSOAPNamespace, "true", "true")
		})
	}
}

func assertSOAPApexVersionResult(t *testing.T, rec *httptest.ResponseRecorder, namespace, compiled, success string) {
	t.Helper()
	if strings.Contains(rec.Body.String(), "DebuggingInfo") {
		t.Error("SOAP returned DebuggingInfo without a DebuggingHeader")
	}
	result := decodeSOAPResult(t, rec.Body.String(), namespace)
	if result["compiled"] != compiled || result["success"] != success {
		t.Fatalf("SOAP result = %v, want compiled=%s success=%s", result, compiled, success)
	}
}

func TestSOAPApexDirectAssertionStackNativeConformance(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	defer handler.Close()
	for _, group := range []string{"bind", "observations"} {
		data, err := os.ReadFile("../apextest/testdata/conformance/source_boundary/" + group + "/cases.json")
		if err != nil {
			t.Fatal(err)
		}
		var rows []struct {
			API, ID, Route, Source string
			Native                 json.RawMessage
		}
		if err := json.Unmarshal(data, &rows); err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			if row.API != "62.0" || row.Route != "anonymous" {
				continue
			}
			switch row.ID {
			case "local-shadow", "dynamic-key", "snapshot":
			default:
				continue
			}
			var want struct{ Line, Column, ExceptionMessage, ExceptionStackTrace string }
			if err := json.Unmarshal(row.Native, &want); err != nil {
				t.Fatal(err)
			}
			for major := 50; major <= 64; major++ {
				api := fmt.Sprintf("%d.0", major)
				t.Run(api+"/"+row.ID, func(t *testing.T) {
					_, got := soapAnonymousDebugResult(t, handler, api, "", row.Source, "false")
					if got["line"] != want.Line || got["column"] != want.Column ||
						got["exceptionMessage"] != want.ExceptionMessage || got["exceptionStackTrace"] != want.ExceptionStackTrace {
						t.Errorf("assertion response = %v, want %+v", got, want)
					}
				})
			}
		}
	}
}

func TestSOAPApexRejectsLegacyVersionBelowCapturedWindow(t *testing.T) {
	// NEEDS-CAPTURE: APIs below 49.0 retain the existing version policy.
	org := testOrg()
	handler := New(&org)
	defer handler.Close()
	const api = "48.0"
	path := strings.Replace(soapApexTestPath, "65.0", api, 1)
	body := soapEnvelope(`<apex:executeAnonymous><apex:String>System.debug('version boundary');</apex:String></apex:executeAnonymous>`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("HTTP %d, want SOAP version fault", rec.Code)
	}
	fault := decodeSOAPFault(t, rec.Body.String())
	if fault["faultcode"] != "sf:INVALID_VERSION" || fault["faultstring"] != "unsupported API version "+api {
		t.Fatalf("unexpected SOAP version fault: %v", fault)
	}
}

func TestSOAPApexHistoricalConstructorDiagnostic(t *testing.T) {
	// standard_constructor_complete/org.tsv captures these positions at APIs 60 and 68.
	for _, version := range []string{"60.0", "68.0"} {
		for _, test := range []struct{ object, column string }{
			{"Contact", "15"},
			{"Lead", "12"},
			{"PricebookEntry", "22"},
		} {
			t.Run(version+"/"+test.object, func(t *testing.T) {
				org := testOrg()
				source := fmt.Sprintf("%[1]s row = new %[1]s(SyntheticAbsentField = 'x');", test.object)
				rec := postNativeAnonymousSOAP(t, New(&org), version, source)
				want := map[string]string{
					"compiled": "false", "success": "false", "line": "1", "column": test.column,
					"compileProblem":   "Field does not exist: SyntheticAbsentField on " + test.object,
					"exceptionMessage": "", "exceptionStackTrace": "",
				}
				if got := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace); !reflect.DeepEqual(got, want) {
					t.Fatalf("SOAP result = %v, native %v", got, want)
				}
			})
		}
	}
}

func TestSOAPApexCapturedDiagnosticCoordinates(t *testing.T) {
	// Constructor controls bracket API 65 in standard_constructor_complete/org.tsv.
	// The API 65 static bind rows are in source_boundary/bind/org.tsv.
	for _, tt := range []struct {
		name, source, column, problem string
	}{
		{"constructor", "Contact row = new Contact(SyntheticAbsentField = 'x');", "15", "Field does not exist: SyntheticAbsentField on Contact"},
		{"static-field", "List<Account> rows=[SELECT Id FROM Account WHERE Name=:AbsentFilter.name];\n", "56", "Variable does not exist: AbsentFilter"},
		{"static-call", "List<Account> rows=[SELECT Id FROM Account WHERE Name=:AbsentFilter.value()];\n", "56", "Variable does not exist: AbsentFilter"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			rec := postNativeAnonymousSOAP(t, New(&org), "65.0", tt.source)
			want := map[string]string{
				"compiled": "false", "success": "false", "line": "1", "column": tt.column,
				"compileProblem": tt.problem, "exceptionMessage": "", "exceptionStackTrace": "",
			}
			if got := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace); !reflect.DeepEqual(got, want) {
				t.Fatalf("SOAP result = %v, native %v", got, want)
			}
		})
	}
}

func TestSOAPApexDirectAssertionStackNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/source_boundary/observations/"
	raw, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	// The anonymous snapshot source in cases.json is identical at every API.
	const source = "Account sample=new Account(Name='before');Map<String,Object> fields=sample.getPopulatedFieldsAsMap();sample.Name='after';System.assert(false,'OBS|'+JSON.serialize(new List<Object>{fields.get('Name'),sample.Name}));"
	count := 0
	for _, row := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		fields := strings.SplitN(row, "\t", 4)
		if len(fields) != 4 || fields[1] != "anonymous" || fields[2] != "snapshot" {
			continue
		}
		count++
		t.Run(fields[0], func(t *testing.T) {
			var want map[string]any
			if err := json.Unmarshal([]byte(fields[3]), &want); err != nil {
				t.Fatal(err)
			}
			for _, route := range []struct{ name, path string }{
				{"org-suffixed", strings.Replace(soapApexTestPath, "65.0", fields[0], 1)},
				{"version-only", "/services/Soap/s/" + fields[0]},
			} {
				t.Run(route.name, func(t *testing.T) {
					org := testOrg()
					rec := postNativeAnonymousSOAPAt(t, New(&org), route.path, source)
					got := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)
					for key, value := range want {
						if got[key] != fmt.Sprint(value) {
							t.Errorf("%s = %q, native %v", key, got[key], value)
						}
					}
				})
			}
		})
	}
	if count != 19 {
		t.Fatalf("read %d native snapshot assertions, want 19", count)
	}
}

func postNativeAnonymousSOAP(t *testing.T, handler http.Handler, version, source string) *httptest.ResponseRecorder {
	t.Helper()
	path := strings.Replace(soapApexTestPath, "65.0", version, 1)
	return postNativeAnonymousSOAPAt(t, handler, path, source)
}

func postNativeAnonymousSOAPAt(t *testing.T, handler http.Handler, path, source string) *httptest.ResponseRecorder {
	t.Helper()
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(source)); err != nil {
		t.Fatal(err)
	}
	body := soapEnvelope(fmt.Sprintf("<executeAnonymous xmlns=%q><apexcode>%s</apexcode></executeAnonymous>", apexSOAPNamespace, escaped.String()))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("SOAP executeAnonymous HTTP status = %d, want %d", rec.Code, http.StatusOK)
	}
	return rec
}

func TestSOAPApexExecuteAnonymousPreservesURIVersion(t *testing.T) {
	org := testOrg()
	org.APIVersion = "65.0"
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/67.0/00DLOCAL000000001", strings.NewReader(soapEnvelope(`
		<apex:executeAnonymous><apex:String>List&lt;Account&gt; rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];</apex:String></apex:executeAnonymous>`))))
	result := decodeSOAPResult(t, rec.Body.String(), partnerSOAPNamespace)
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

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/65.0", strings.NewReader(soapEnvelope("<apex:executeAnonymous/>"))))
	if rec.Code != http.StatusInternalServerError || decodeSOAPFault(t, rec.Body.String())["faultcode"] != "sf:MALFORMED_XML" {
		t.Fatalf("version-only endpoint returned HTTP %d", rec.Code)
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

func decodeSOAPResult(t *testing.T, body string, namespace ...string) map[string]string {
	t.Helper()
	wantNamespace := partnerSOAPNamespace
	if len(namespace) != 0 {
		wantNamespace = namespace[0]
	}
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
			if (token.Name.Local == "executeAnonymousResponse" || token.Name.Local == "result") && token.Name.Space != wantNamespace {
				t.Fatalf("%s namespace = %q, want %q", token.Name.Local, token.Name.Space, wantNamespace)
			}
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
