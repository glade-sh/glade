package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/visualforce"
)

const keptParametersClass = `public class KeptParameters implements Queueable {
	public Map<String,String> params {get; set;}
	public String seen {get; set;}
	public KeptParameters() { params = ApexPages.currentPage().getParameters(); }
	public PageReference show() { seen = 'kept=' + params.get('color'); return null; }
	@RemoteAction public static Id submit() {
		PageReference page = new PageReference('/apex/Remote?color=blue');
		KeptParameters job = new KeptParameters();
		job.params = page.getParameters();
		return System.enqueueJob(job, 1);
	}
	public void execute(QueueableContext c) { insert new Account(Name='kept', Description=params.get('color')); }
}`

func keptParametersHost(t *testing.T) asyncDrainHost {
	t.Helper()
	host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(apexSource("KeptParameters", "class", keptParametersClass), map[string]string{
		"pages/Remote.page":          `<apex:page controller="KeptParameters"><apex:form id="f"><apex:outputText value="{!seen}"/><apex:commandButton id="send" action="{!show}" value="Send"/></apex:form></apex:page>`,
		"pages/Remote.page-meta.xml": `<ApexPage><apiVersion>62.0</apiVersion><label>Remote</label></ApexPage>`,
	}))
	configureVisualforceTestPrincipal(t, host.handler)
	return host
}

// A controller may keep the parameters of its page. The postback reads them.
func TestPostbackKeepsPageParameters(t *testing.T) {
	host := keptParametersHost(t)
	first := httptest.NewRecorder()
	host.handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/apex/Remote?color=blue", nil))
	form := url.Values{visualforce.ViewStateActionFieldName(): {"{!show}"}}
	for _, key := range []string{visualforce.ViewStateFormFieldName(), "__vf_csrf"} {
		form.Set(key, extractHTMLInput(first.Body.String(), key))
	}
	req := httptest.NewRequest(http.MethodPost, "/apex/Remote", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "kept=blue") {
		t.Fatalf("postback = HTTP %d, %.300s", rec.Code, rec.Body.String())
	}
}

func TestDelayedJobKeepsPageParameters(t *testing.T) {
	host := keptParametersHost(t)
	runDelayedRemote(t, host, `[{"action":"KeptParameters","method":"submit","data":[],"type":"rpc","tid":1}]`, 1)
	if got := liveDiskAccounts(host.handler.Org); !equalRows(got, "kept:blue") {
		t.Fatalf("delayed job saved %v", got)
	}
}
