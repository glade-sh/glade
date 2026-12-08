package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// TestRESTMalformedRequestsNeverPanic sends hostile bodies, paths and query
// strings to the local REST server. A panic would surface as a dropped
// connection rather than a Salesforce-shaped error.
func TestRESTMalformedRequestsNeverPanic(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	for _, name := range []string{"Lead", "Case", "Task", "Contact", "Opportunity"} {
		storage.EnsureStandardObject(&org, name)
	}
	srv := newLightningTestServer(t, &org, SourceMetadata{})
	base := "/services/data/v67.0"
	paths := []string{
		"/", "/services/data", base, base + "/", base + "/sobjects", base + "/sobjects/", base + "/sobjects/Account", base + "/sobjects/Account/",
		base + "/sobjects/Account/describe", base + "/sobjects/Account/describe/", base + "/sobjects/Account/001000000000000AAA", base + "/sobjects/Account/Nope/x",
		base + "/sobjects/Account/listviews", base + "/sobjects/Account/listviews/x/results", base + "/sobjects/Account/quickActions", base + "/sobjects/Nope",
		base + "/sobjects/Account/%00", base + "/sobjects/Account/../../..", base + "/sobjects/Account/updated", base + "/sobjects/Account/deleted",
		base + "/sobjects/Account/updated?start=x&end=y", base + "/sobjects/Account/deleted?start=2020-01-01T00:00:00Z", base + "/sobjects/Account/deleted?start=2020&end=",
		base + "/sobjects/Account/describe/layouts", base + "/sobjects/Account/describe/compactLayouts", base + "/sobjects/Account/describe/namedLayouts/x", base + "/sobjects/Account/describe/approvalLayouts",
		base + "/sobjects/Account/describe/approvalLayouts/x", base + "/sobjects/Account/describe/layouts/012000000000000AAA", base + "/sobjects/Account/describe/layouts/nope",
		base + "/sobjects/Account/Name/xyz", base + "/sobjects/Account/Id/001", base + "/sobjects/Account/ExtId__c/", base + "/sobjects/Account/001000000000000AAA/Contacts",
		base + "/sobjects/Account/001000000000000AAA/Nope", base + "/sobjects/Account/001000000000000AAA/undelete",
		base + "/query", base + "/query?q=", base + "/query?q=SELECT", base + "/query?q=SELECT+Id+FROM", base + "/query?q=%00", base + "/query?q=SELECT+Id+FROM+Account+WHERE+Id+IN+(",
		base + "/query/01gxx000000000A-2000", base + "/query/", base + "/query/x", base + "/query/01g-1", base + "/query/01g-99999999999999999999", base + "/queryAll?q=SELECT", base + "/queryAll?q=FIND+%7Bx%7D",
		base + "/query?explain=", base + "/query?explain=SELECT+Id+FROM", base + "/search?q=", base + "/search?q=FIND", base + "/search?q=FIND+%7B", base + "/search?q=FIND+%7Bx%7D+RETURNING+Account(", base + "/parameterizedSearch?q=%00",
		base + "/limits", base + "/limits/recordCount?sObjects=", base + "/limits/recordCount?sObjects=Nope,,Account", base + "/recent", base + "/recent?limit=-1", base + "/recent?limit=999999999999999999999",
		base + "/composite", base + "/composite/batch", base + "/composite/tree/Account", base + "/composite/tree/", base + "/composite/sobjects", base + "/composite/sobjects?ids=&fields=", base + "/composite/sobjects/Account?ids=,,&fields=Id",
		base + "/composite/sobjects/Account/Id", base + "/composite/graph", base + "/composite/sobjects?ids=001&fields=",
		base + "/tooling", base + "/tooling/executeAnonymous", base + "/tooling/executeAnonymous?anonymousBody=", base + "/tooling/executeAnonymous?anonymousBody=%00", base + "/tooling/executeAnonymous?anonymousBody=System.debug(",
		base + "/tooling/executeAnonymous?anonymousBody=Integer+i%3D1/0%3B", base + "/tooling/executeAnonymous?anonymousBody=Account+a%3Dnull%3Ba.Name%3D'x'%3B", base + "/tooling/query?q=", base + "/tooling/query?q=SELECT+Id+FROM", base + "/tooling/query/x",
		base + "/tooling/sobjects", base + "/tooling/sobjects/ApexClass", base + "/tooling/sobjects/ApexClass/describe", base + "/tooling/sobjects/ApexClass/x", base + "/tooling/sobjects/Nope",
		base + "/tooling/tests", base + "/tooling/runTestsSynchronous", base + "/tooling/runTestsAsynchronous", base + "/tooling/symbols?category=x&namespace=&name=", base + "/tooling/completions?type=apex", base + "/tooling/completions?type=",
		base + "/tooling/apexTestQueue", base + "/tooling/runTestsAsynchronous?tests=", base + "/tooling/runTestsSynchronous?classnames=,,", base + "/tooling/runTestsSynchronous?classnames=x&maxFailedTests=-1",
		base + "/jobs/ingest", base + "/jobs/ingest/", base + "/jobs/ingest/x", base + "/jobs/ingest/x/batches", base + "/jobs/ingest/x/successfulResults", base + "/jobs/ingest/x/failedResults", base + "/jobs/ingest/x/unprocessedrecords",
		base + "/jobs/query", base + "/jobs/query/x", base + "/jobs/query/x/results", base + "/jobs/query/x/results?locator=%00&maxRecords=-1", base + "/jobs/query/x/results?maxRecords=zz",
		base + "/ui-api/object-info", base + "/ui-api/object-info/Account", base + "/ui-api/object-info/Nope", base + "/ui-api/records", base + "/ui-api/records/001", base + "/ui-api/records/batch/001,,002",
		base + "/ui-api/records/batch/", base + "/ui-api/record-defaults/create/Account", base + "/ui-api/record-ui/001", base + "/ui-api/layout/Account", base + "/ui-api/layout/Account?layoutType=x&mode=y&recordTypeId=%00",
		base + "/ui-api/lookups/Account/Owner/User", base + "/ui-api/lookups/x", base + "/ui-api/list-ui/Account/x", base + "/ui-api/list-records/Account/x?pageSize=-5&pageToken=zz", base + "/ui-api/related-list-records/001/Contacts?pageSize=zz",
		base + "/ui-api/object-info/batch/Account,,Nope", base + "/ui-api/apps", base + "/ui-api/actions/record/001", base + "/ui-api/mru-list-ui/Account", base + "/ui-api/favorites",
		base + "/apexrest", base + "/apexrest/", base + "/apexrest/nope", "/services/apexrest/", "/services/apexrest/nope/%00", "/services/apexrest//", "/services/apexrest/a/../../b",
		"/services/Soap/u/67.0", "/services/Soap/c/67.0", "/services/Soap/m/67.0", "/services/Soap/T/67.0", "/services/Soap/s/67.0", "/services/Soap/class/Nope", "/services/Soap/",
		"/services/async/67.0/job", "/services/async/67.0/job/x", "/services/async/67.0/job/x/batch", "/services/async/67.0/job/x/batch/y/result", "/services/async/67.0/job/x/batch/y/request",
		"/services/oauth2/token", "/services/oauth2/userinfo", "/services/oauth2/authorize", "/services/oauth2/revoke", "/services/oauth2/introspect", "/id/00D000000000000AAA/005000000000000AAA", "/id/x/y", "/id/",
		"/services/data/v99999999999999.0/sobjects", "/services/data/vx/sobjects", "/services/data/v/sobjects", "/services/data/v67/sobjects", "/services/data/v-1.0/sobjects",
		"/apex/Nope", "/apex/", "/resource/Nope", "/resource/", "/assets/", "/assets/../x", "/lightning/r/Account/001/view", "/lightning/o/Account/list", "/lightning/n/x", "/lightning/", "/s/", "/s/x",
		"/aura", "/aura?aura.token=x", "/lwc", "/lwc/", "/lwc/x", "/builder", "/builder/x", "/inspect", "/inspect/", "/state", "/reset", "/fixture", "/fixture/x", "/glade", "/glade/", "/glade/discovery",
		"/.well-known/glade", "/visualforce", "/visualforce/x", "/components/", "/components/c/x", "/objects/", "/objects/Account", "/lookup", "/lookup/x", "/tab/x", "/record/x", "/preview", "/preview/x",
	}
	bodies := []string{
		"", "null", "[]", "{}", "{", "}", `{"`, `{"a"`, `{"a":`, `{"a":}`, `[`, `[null]`, `[[]]`, `"s"`, `1`, `true`, "\x00", "\xff\xfe", `{"records":null}`, `{"records":[null]}`, `{"records":"x"}`,
		`{"allOrNone":"x","compositeRequest":null}`, `{"compositeRequest":[null]}`, `{"compositeRequest":[{}]}`, `{"compositeRequest":[{"method":"GET"}]}`, `{"compositeRequest":[{"method":"GET","url":"","referenceId":""}]}`,
		`{"compositeRequest":[{"method":"POST","url":"/services/data/v67.0/sobjects/Account","referenceId":"a","body":null}]}`, `{"compositeRequest":[{"method":"POST","url":"/services/data/v67.0/sobjects/Account","referenceId":"a","body":[]}]}`,
		`{"compositeRequest":[{"method":"GET","url":"/services/data/v67.0/sobjects/Account/@{a.id}","referenceId":"b"}]}`, `{"compositeRequest":[{"method":"GET","url":"@{a.b.c}","referenceId":"@{x}"}]}`,
		`{"compositeRequest":[{"method":"GET","url":"/services/data/v67.0/composite","referenceId":"r"}]}`, `{"compositeRequest":[{"method":"GET","url":"/services/data/v67.0/query?q=@{r.records[99].Id}","referenceId":"r2"}]}`,
		`{"batchRequests":null}`, `{"batchRequests":[null]}`, `{"batchRequests":[{}]}`, `{"batchRequests":[{"method":"GET","url":"v67.0/limits"}]}`, `{"batchRequests":[{"method":"POST","url":"v67.0/sobjects/Account","richInput":null}]}`,
		`{"graphs":null}`, `{"graphs":[null]}`, `{"graphs":[{}]}`, `{"graphs":[{"graphId":"g","compositeRequest":[null]}]}`,
		`{"Name":null}`, `{"Name":1}`, `{"Name":[]}`, `{"Name":{}}`, `{"Name":"x","attributes":null}`, `{"attributes":{"type":null}}`, `{"attributes":{"type":"Nope"}}`, `{"attributes":"x"}`, `{"Id":"x","Name":"y"}`, `{"Name":"` + strings.Repeat("a", 300000) + `"}`,
		`{"OwnerId":"x"}`, `{"ParentId":null,"AnnualRevenue":"x"}`, `{"AnnualRevenue":1e999}`, `{"AnnualRevenue":-1e999}`, `{"NumberOfEmployees":99999999999999999999}`, `{"CreatedDate":"x"}`, `{"BillingLatitude":"x"}`, `{"IsDeleted":"x"}`,
		`{"query":null}`, `{"operation":null}`, `{"operation":"insert","object":null}`, `{"operation":"query","query":null}`, `{"operation":"query","query":"SELECT"}`, `{"operation":"x","object":"Account","contentType":"CSV","lineEnding":"CRLF"}`,
		`{"object":"Account","operation":"upsert"}`, `{"object":"Account","operation":"upsert","externalIdFieldName":""}`, `{"object":"Account","operation":"insert","columnDelimiter":"x","lineEnding":"x"}`,
		`{"anonymousBody":null}`, `{"tests":null}`, `{"tests":[null]}`, `{"classNames":null}`, `{"classids":"x"}`, `{"testLevel":null}`, `{"tests":[{"classId":null}]}`, `{"tests":[{"className":"Nope","testMethods":null}]}`,
		`{"allOrNone":true,"records":[{"attributes":{"type":"Account"},"Name":"x"},null,[],"x"]}`, `{"records":[{"attributes":{"type":"Account","referenceId":"r"},"Name":"x","Contacts":{"records":null}}]}`,
		`{"records":[{"attributes":{"type":"Account","referenceId":"r"},"Name":"x","Contacts":{"records":[null]}}]}`, `{"records":[{"attributes":{"type":"Account","referenceId":"r"},"Name":"x","Contacts":[]}]}`,
		`{"records":[{"attributes":{"type":"Account","referenceId":"r"},"Name":"x"},{"attributes":{"type":"Account","referenceId":"r"},"Name":"y"}]}`,
		`<?xml version="1.0"?><x/>`, `<`, `<a>`, `<soapenv:Envelope`, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"/>`, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body/></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><query/></soapenv:Body></soapenv:Envelope>`, `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><query xmlns="urn:partner.soap.sforce.com"><queryString/></query></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><create xmlns="urn:partner.soap.sforce.com"><sObjects/></create></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><create xmlns="urn:partner.soap.sforce.com"><sObjects><type/></sObjects></create></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><update xmlns="urn:partner.soap.sforce.com"><sObjects><type>Account</type><Id/></sObjects></update></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><delete xmlns="urn:partner.soap.sforce.com"><ids/></delete></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><String/></executeAnonymous></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><login xmlns="urn:partner.soap.sforce.com"/></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><describeSObject xmlns="urn:partner.soap.sforce.com"/></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><describeSObjects xmlns="urn:partner.soap.sforce.com"><sObjectType/></describeSObjects></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><retrieve xmlns="urn:partner.soap.sforce.com"><fieldList/><sObjectType/><ids/></retrieve></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><search xmlns="urn:partner.soap.sforce.com"><searchString/></search></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><upsert xmlns="urn:partner.soap.sforce.com"><externalIDFieldName/><sObjects/></upsert></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><deploy xmlns="http://soap.sforce.com/2006/04/metadata"/></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><retrieve xmlns="http://soap.sforce.com/2006/04/metadata"/></soapenv:Body></soapenv:Envelope>`,
		`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"><soapenv:Body><checkDeployStatus xmlns="http://soap.sforce.com/2006/04/metadata"><asyncProcessId/></checkDeployStatus></soapenv:Body></soapenv:Envelope>`,
		"Id,Name\n", "Id,Name\n\"unterminated", "Name\n,,,,\n", "\n\n\n", "Name,Name\nx,y\n", "Id\n001000000000000AAA\n", "Nope\nx\n", "Name\n" + strings.Repeat("x,", 10000) + "\n",
		"a=1&b=%zz", "grant_type=password", "grant_type=refresh_token&refresh_token=", "grant_type=authorization_code&code=", "token=",
		`[{"action":null,"method":null,"data":null,"type":"rpc","tid":1}]`, `[{"action":"X","method":"y","data":[null],"type":"rpc","tid":"z"}]`, `{"actions":[{"descriptor":null}]}`, `message={"actions":[null]}&aura.context={}&aura.token=x`,
		`message=%7B%22actions%22%3A%5B%7B%22descriptor%22%3A%22x%22%7D%5D%7D`,
	}
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete, http.MethodHead, http.MethodOptions}
	ctypes := []string{"application/json", "application/xml", "text/csv", "application/x-www-form-urlencoded", "text/xml; charset=UTF-8", ""}
	panics := map[string]bool{}
	run := func(method, path, body, ctype string) {
		defer func() {
			if r := recover(); r != nil {
				key := fmt.Sprintf("%v", r)
				if len(key) > 120 {
					key = key[:120]
				}
				if !panics[method+path+key] {
					panics[method+path+key] = true
					t.Errorf("panic %v: %s %s ct=%q body=%.100q", r, method, path, ctype, body)
				}
			}
		}()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		req.Header.Set("Sforce-Query-Options", "batchSize=x")
		srv.ServeHTTP(httptest.NewRecorder(), req)
	}
	for _, p := range paths {
		for _, m := range methods {
			run(m, p, "", "application/json")
		}
	}
	for _, p := range paths {
		for _, m := range []string{http.MethodPost, http.MethodPatch, http.MethodPut} {
			for i, b := range bodies {
				run(m, p, b, ctypes[i%len(ctypes)])
			}
		}
	}
}
