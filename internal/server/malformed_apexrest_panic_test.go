package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// TestApexRESTHostileBodiesNeverPanic posts hostile JSON, query strings and
// headers to Apex REST, Visualforce remoting and Aura-enabled controllers that
// bind typed parameters. Binding failures must come back as native-shaped
// errors, never as a panic.
func TestApexRESTHostileBodiesNeverPanic(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	src := `@RestResource(urlMapping='/hostile/*')
global class HostileResource {
  global class Wrapper { public String name; public Integer count; public List<Wrapper> kids; public Map<String,Object> extra; public Account acct; public Date d; public Datetime dt; public Id recId; public Decimal amt; public Blob b; public Wrapper self; }
  @HttpGet global static String doGet() { return RestContext.request.requestURI + RestContext.request.params.get('p'); }
  @HttpPost global static String doPost(Wrapper w, List<Integer> nums, Map<String,String> m, Account a, String s, Integer i, Boolean b, Decimal d, Date dt, Datetime ts, Id id, Blob bl, Object o) {
    return String.valueOf(w) + nums + m + a + s + i + b + d + dt + ts + id + o;
  }
  @HttpPut global static void doPut() { Object o = JSON.deserializeUntyped(RestContext.request.requestBody.toString()); RestContext.response.responseBody = Blob.valueOf(JSON.serialize(o)); }
  @HttpPatch global static Account doPatch(Account a) { insert a; return a; }
  @HttpDelete global static void doDelete() { Wrapper w = (Wrapper)JSON.deserialize(RestContext.request.requestBody.toString(), Wrapper.class); w.kids.size(); }
}`
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/HostileResource.cls"), src)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/HostileResource.cls-meta.xml"), `<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/HostileController.cls"), `public with sharing class HostileController {
  public String message { get; set; }
  @AuraEnabled public static String echo(String s, Integer i, List<String> l, Map<String,Object> m, Account a, Id id, Date d, Decimal dec) { return s + i + l + m + a + id + d + dec; }
  @RemoteAction public static String remote(String s, Integer i, List<Integer> l, Map<String,Object> m, Account a) { return s + i + l + m + a; }
  public PageReference save() { message = 'saved'; return null; }
}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/HostileController.cls-meta.xml"), `<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/pages/Hostile.page"), `<apex:page controller="HostileController"><apex:form><apex:outputText value="{!message}"/><apex:commandButton value="Save" action="{!save}"/></apex:form></apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	srv := newVisualforceHTMLTestServer(t, &org, source)
	srv.SetProjectIndex(typesys.Build(p, schema))
	if srv.runtimeErr != nil {
		t.Fatal(srv.runtimeErr)
	}
	bodies := []string{
		``, `null`, `[]`, `{}`, `{`, `[1,`, `"s"`, `1`, `true`, `{"w":null}`, `{"w":1}`, `{"w":[]}`, `{"w":"x"}`, `{"w":{"name":1}}`, `{"w":{"count":"x"}}`, `{"w":{"kids":1}}`, `{"w":{"kids":[null]}}`, `{"w":{"kids":[1]}}`,
		`{"w":{"extra":1}}`, `{"w":{"extra":[]}}`, `{"w":{"acct":1}}`, `{"w":{"acct":{"attributes":1}}}`, `{"w":{"acct":{"Nope":1}}}`, `{"w":{"d":"x"}}`, `{"w":{"d":1}}`, `{"w":{"dt":"x"}}`, `{"w":{"recId":"x"}}`, `{"w":{"recId":1}}`,
		`{"w":{"amt":"x"}}`, `{"w":{"amt":1e999}}`, `{"w":{"b":1}}`, `{"w":{"b":"!!"}}`, `{"w":{"self":{"self":{"self":{"self":null}}}}}`, `{"nums":"x"}`, `{"nums":["x"]}`, `{"nums":[null]}`, `{"nums":{}}`, `{"nums":[1e999]}`, `{"nums":[99999999999]}`, `{"m":[]}`, `{"m":{"a":1}}`, `{"m":{"a":null}}`,
		`{"a":1}`, `{"a":[]}`, `{"a":{"Name":[]}}`, `{"a":{"Name":{}}}`, `{"a":{"AnnualRevenue":"x"}}`, `{"a":{"Id":"x"}}`, `{"a":{"attributes":{"type":"Contact"}}}`, `{"s":1}`, `{"s":[]}`, `{"i":"x"}`, `{"i":1.5}`, `{"i":1e999}`, `{"i":null}`, `{"b":"x"}`, `{"b":1}`, `{"d":"x"}`, `{"dt":"x"}`, `{"ts":1}`, `{"id":"x"}`, `{"id":1}`, `{"bl":1}`, `{"bl":"!!"}`, `{"o":{"a":{"b":[]}}}`,
		`{"w":` + strings.Repeat(`{"self":`, 2000) + `null` + strings.Repeat(`}`, 2000) + `}`, strings.Repeat(`[`, 20000), strings.Repeat(`{"a":`, 20000), `{"a":"` + strings.Repeat("x", 500000) + `"}`, "\x00", "\xff\xfe", `{"a":"\ud800"}`, `{"a":"\u"}`, `{"a":1,"a":2}`, `{"":1}`, `{"__proto__":1}`,
		`[{"action":"HostileController","method":"remote","data":["a",1,[1],{},{}],"type":"rpc","tid":1}]`, `[{"action":"HostileController","method":"remote","data":[null,null,null,null,null],"type":"rpc","tid":1}]`, `[{"action":"HostileController","method":"remote","data":[],"type":"rpc","tid":1}]`,
		`[{"action":"HostileController","method":"remote","data":[1,"a",["x"],[],1],"type":"rpc","tid":1}]`, `[{"action":"HostileController","method":"remote","data":[{"a":1}],"type":"rpc","tid":1}]`, `[{"action":"","method":"","data":null,"type":"","tid":0}]`, `[null]`, `[[]]`, `[{"action":1}]`, `[{"data":1}]`,
		`{"actions":[{"descriptor":"apex://HostileController/ACTION$echo","params":{"s":1,"i":"x","l":1,"m":1,"a":1,"id":1,"d":1,"dec":"x"}}]}`, `{"actions":[{"descriptor":"apex://HostileController/ACTION$echo","params":{}}]}`, `{"actions":[{"descriptor":"apex://HostileController/ACTION$echo","params":null}]}`,
		`{"actions":[{"descriptor":"apex://Nope/ACTION$x"}]}`, `{"actions":[{"descriptor":"apex://"}]}`, `{"actions":[{"descriptor":1}]}`, `{"actions":[null]}`, `{"actions":1}`,
		`message=%7B%22actions%22%3A%5B%7B%22descriptor%22%3A%22apex%3A%2F%2FHostileController%2FACTION%24echo%22%2C%22params%22%3A%7B%22i%22%3A%22x%22%7D%7D%5D%7D&aura.context=%7B%7D&aura.token=x`, `message=%zz`, `message=&aura.context=`, `message=[`,
		`{"records":[{"attributes":{"type":"Account"},"Name":"x"}]}`, `{"Name":"x"}`, `{"Name":null}`, `{"Name":{}}`, `{"Name":1e999}`,
	}
	paths := []string{
		"/services/apexrest/hostile/x", "/services/apexrest/hostile/", "/services/apexrest/hostile", "/services/apexrest/hostile/%00", "/services/apexrest/hostile/a/b/c/../../..", "/services/apexrest/hostile/x?p=", "/services/apexrest/hostile/x?p=%00&p=2&q",
		"/services/data/v67.0/apexrest/hostile/x", "/services/apexrest/nope", "/services/apexrest/",
		"/apex/Hostile", "/apex/Hostile?x=%00", "/apex/Hostile?core.apexpages.request.devconsole=1", "/apex/Nope",
		"/apexremote", "/webruntime/api/apex/execute", "/aura", "/aura?r=1", "/aura?aura.ApexAction.execute=1", "/lightning/r/Account/001000000000000AAA/view", "/lwr/apex/execute", "/webruntime/api/apex/execute/@udd/01/x",
		"/services/data/v67.0/ui-api/records", "/services/data/v67.0/ui-api/records/batch/001000000000000AAA,x", "/services/data/v67.0/sobjects/Account", "/services/data/v67.0/composite", "/services/Soap/class/HostileResource",
	}
	headers := []map[string]string{nil, {"Content-Type": "application/json"}, {"Content-Type": "application/xml"}, {"Content-Type": "application/x-www-form-urlencoded"}, {"Content-Type": "multipart/form-data; boundary=x"}, {"Content-Type": "text/plain;charset=nope"}, {"Content-Type": ";;;"}, {"Content-Length": "-1"}, {"Accept": "*/*;q=x"}, {"Accept-Encoding": "gzip, br, nope"}, {"X-HTTP-Method-Override": "NOPE"}, {"Authorization": "Bearer \x7f"}, {"Cookie": "a=b; ; =; sid=\x00"}, {"Sforce-Call-Options": "client=;;"}, {"Content-Encoding": "gzip"}, {"Content-Encoding": "nope"}}
	seen := map[string]bool{}
	for _, path := range paths {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			for bi, body := range bodies {
				hdr := headers[bi%len(headers)]
				func() {
					defer func() {
						if r := recover(); r != nil {
							key := fmt.Sprintf("%.100v", r)
							if !seen[key] {
								seen[key] = true
								t.Errorf("panic %v: %s %s hdr=%v body=%.120q", r, method, path, hdr, body)
							}
						}
					}()
					req := httptest.NewRequest(method, path, strings.NewReader(body))
					for k, v := range hdr {
						req.Header.Set(k, v)
					}
					srv.ServeHTTP(httptest.NewRecorder(), req)
				}()
			}
		}
	}
}
