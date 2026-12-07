package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Apex REST and Visualforce remoting reach Apex through VM.CallStatic. Work
// queued by the call runs after its transaction commits, as on the Lightning
// action route: an after-commit platform event's Apex trigger sees the
// caller's DML, and a Queueable runs in its own transaction.
const apexCallAsyncResource = `@RestResource(urlMapping='/asyncsignals/*')
global class AsyncSignalResource {
    @HttpPost global static String publish() { return AsyncCtrl.pubEvent('r'); }
    @HttpPut global static String enqueue() { return AsyncCtrl.enqQueueable('r'); }
}`

const apexCallAsyncRemoting = `public class AsyncRemote {
    @RemoteAction public static String publish(String tag) { return AsyncCtrl.pubEvent(tag); }
    @RemoteAction public static String enqueue(String tag) { return AsyncCtrl.enqQueueable(tag); }
}`

func newApexCallAsyncHost(t *testing.T, api string) asyncDrainHost {
	t.Helper()
	meta := func(kind string) string {
		return fmt.Sprintf(`<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%s>`, kind, api, kind)
	}
	host := newAsyncDrainHostWithFiles(t, api, map[string]string{
		"classes/AsyncSignalResource.cls":          apexCallAsyncResource,
		"classes/AsyncSignalResource.cls-meta.xml": meta("ApexClass"),
		"classes/AsyncRemote.cls":                  apexCallAsyncRemoting,
		"classes/AsyncRemote.cls-meta.xml":         meta("ApexClass"),
		"pages/Remote.page":                        `<apex:page controller="AsyncRemote"></apex:page>`,
		"pages/Remote.page-meta.xml":               `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Remote</label></ApexPage>`,
	})
	configureVisualforceTestPrincipal(t, host.handler)
	return host
}

func TestApexCallRoutesDrainCommittedAsyncWork(t *testing.T) {
	cases := []struct {
		name, httpMethod, remoteMethod string
		want                           []string
	}{
		{"after-commit event trigger", http.MethodPost, "publish", []string{"D-r:action", "E-r:seesAction=1"}},
		{"queueable", http.MethodPut, "enqueue", []string{"D-r:action", "Q-r:seesAction=1"}},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/apexrest/"+tc.name, func(t *testing.T) {
				host := newApexCallAsyncHost(t, api)
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(tc.httpMethod, "/services/apexrest/asyncsignals/1", strings.NewReader(`{}`)))
				if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"ret"` {
					t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
				}
				if !equalRows(host.accounts(), tc.want...) {
					t.Fatalf("committed accounts = %v, want %v", host.accounts(), tc.want)
				}
			})
			t.Run(api+"/remoting/"+tc.name, func(t *testing.T) {
				host := newApexCallAsyncHost(t, api)
				responses := postVisualforceRemotingWithViewState(t, host.handler,
					`[{"action":"AsyncRemote","method":"`+tc.remoteMethod+`","data":["r"],"type":"rpc","tid":1}]`)
				if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
					t.Fatalf("responses = %#v", responses)
				}
				if !equalRows(host.accounts(), tc.want...) {
					t.Fatalf("committed accounts = %v, want %v", host.accounts(), tc.want)
				}
			})
		}
	}
}

// A callback failure rolls back only its own transaction. The caller's
// response and committed DML are unchanged.
func TestApexCallRoutesIsolateFailedAsyncCallback(t *testing.T) {
	const resource = `@RestResource(urlMapping='/asyncfail/*')
global class AsyncFailResource {
    @HttpPost global static String fail() { return AsyncCtrl.enqQueueableFail('r'); }
}`
	host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
		"classes/AsyncFailResource.cls":          resource,
		"classes/AsyncFailResource.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
	})
	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/asyncfail/1", strings.NewReader(`{}`)))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"ret"` {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if want := []string{"D-r:action"}; !equalRows(host.accounts(), want...) {
		t.Fatalf("committed accounts = %v, want %v", host.accounts(), want)
	}
}
