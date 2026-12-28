package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

// Page actions share the local server's post-commit worker. The response
// observes the submission and the next request sees the callback.
func TestVisualforcePageActionJobs(t *testing.T) {
	for _, route := range []string{"load", "constructor", "post", "ajax", "failure", "mixed", "rejected"} {
		t.Run(route, func(t *testing.T) {
			action, constructor, later := "", "", ""
			if route == "load" || route == "rejected" {
				action = ` action="{!run}"`
			} else if route == "constructor" {
				constructor = "public PageWork(){ run(); }"
			} else if route == "mixed" {
				later = "System.enqueueJob(new AsyncCtrl.Q('later',false,false),5);"
			}
			host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
				"classes/PageWork.cls": `public class PageWork {` + constructor + `
                    public String seen {get; set;}
                    public PageReference run(){
                        AsyncCtrl.enqQueueable('page');` + later + `
                        seen = 'callbacks=' + [SELECT COUNT() FROM Account WHERE Name = 'Q-page'];
                        return null;
                    }
                    public PageReference fail(){
                        AsyncCtrl.enqQueueableFail('page');
                        seen = 'callbacks=0';
                        return null;
                    }
                }`,
				"classes/PageWork.cls-meta.xml": `<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
				"pages/Submit.page":             `<apex:page controller="PageWork"` + action + `><apex:form id="f"><apex:outputPanel id="result"><apex:outputText value="{!seen}"/></apex:outputPanel><apex:commandButton id="send" action="{!run}" value="Send"/><apex:commandButton id="bad" action="{!fail}" value="Fail"/></apex:form></apex:page>`,
				"pages/Submit.page-meta.xml":    `<ApexPage><apiVersion>67.0</apiVersion><label>Submit</label></ApexPage>`,
			})
			configureVisualforceTestPrincipal(t, host.handler)
			host.checkRequestAfterRestart(t, func() {
				saves := 0
				if route == "mixed" {
					host.org.SetLocalJobClock(time.Now)
				}
				if route == "rejected" {
					host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
						saves++
						return errors.New("submission rejected")
					})
				}
				response := httptest.NewRecorder()
				host.handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/apex/Submit", nil))
				if route == "rejected" {
					if saves != 1 {
						t.Fatalf("submission and callback saves = %d, want only the submission", saves)
					}
					return
				}
				if route != "load" && route != "constructor" {
					form := url.Values{}
					for _, key := range []string{visualforce.ViewStateFormFieldName(), "__vf_csrf"} {
						form.Set(key, extractHTMLInput(response.Body.String(), key))
					}
					a := "{!run}"
					if route == "failure" {
						a = "{!fail}"
					}
					form.Set(visualforce.ViewStateActionFieldName(), a)
					if route == "ajax" {
						form.Set("__vf_ajax", "1")
						form.Set("__vf_rerender", "f:result")
					}
					req := httptest.NewRequest(http.MethodPost, "/apex/Submit", strings.NewReader(form.Encode()))
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					response = httptest.NewRecorder()
					host.handler.ServeHTTP(response, req)
				}
				if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "callbacks=0") {
					t.Fatalf("page did not see submission, status %d", response.Code)
				}
			}, func(t *testing.T, s *Server) {
				if route == "rejected" {
					requireNoActionWrites(t, s.Org)
					return
				}
				want := []string{"D-page:action", "Q-page:seesAction=1"}
				status := "Completed"
				if route == "failure" {
					want = want[:1]
					status = "Failed"
				}
				if got := liveDiskAccounts(s.Org); !equalRows(got, want...) {
					t.Errorf("accounts %v, want %v", got, want)
				}
				jobs := s.Org.Objects["AsyncApexJob"].Records
				var got []string
				for _, job := range jobs {
					got = append(got, job.Fields["Status"].String)
				}
				statuses := []string{status}
				if route == "mixed" {
					statuses = append(statuses, "Queued")
					if s.Org.LocalJobCount() != 1 {
						t.Error("delayed payload not retained")
					}
				}
				if !equalRows(sortedRows(got), statuses...) {
					t.Errorf("job statuses %v, want %v", got, statuses)
				}
			})
		})
	}
}
