package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// requestAccessServer serves a project whose class Rb reports what the user may
// do with an object and an event no grant names.
func requestAccessServer(t *testing.T, namespace, profileName string) (send func(method, target, body, user string) string, handler *Server, user string) {
	t.Helper()
	dir := t.TempDir()
	meta := func(kind, body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	source := "force-app/main/default/"
	for name, body := range map[string]string{
		"sfdx-project.json": `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"` + namespace + `","sourceApiVersion":"62.0"}`,
		source + "classes/Rb.cls": `@RestResource(urlMapping='/rb/*')
global without sharing class Rb implements Queueable {
 String tag; global Rb(String t) { tag = t; }
 global Rb() {}
 @HttpGet global static String go() {
  String found = RestContext.request.params.get('look') == null ? '' : look();
  if (RestContext.request.params.get('last') != null) System.enqueueJob(new RbLink(RestContext.request.params.get('last')));
  if (RestContext.request.params.get('job') != null) System.enqueueJob(new Rb(RestContext.request.params.get('job')));
  if (RestContext.request.params.get('later') != null) System.enqueueJob(new Rb(RestContext.request.params.get('later')), 1);
  return found;
 }
 global String getAll() { return look(); }
 global void execute(QueueableContext c) { Database.insert(new RbLog__c(Name = tag, Text__c = look()), AccessLevel.SYSTEM_MODE); }
 global static String look() {
  String o = 'LOOK ';
  for (Schema.DescribeSObjectResult d : new List<Schema.DescribeSObjectResult>{RbPlain__c.SObjectType.getDescribe(), RbEvent__e.SObjectType.getDescribe()}) {
   o += (d.isAccessible() ? '1' : '0') + (d.isCreateable() ? '1' : '0') + ' ';
  }
  try { List<RbPlain__c> l = [SELECT Id FROM RbPlain__c WITH USER_MODE]; o += 'read '; } catch (Exception e) { o += 'refused '; }
  try { Database.insert(new RbPlain__c(Name = 'x'), AccessLevel.USER_MODE); o += 'write '; } catch (Exception e) { o += 'refused '; }
  return o + (EventBus.publish(new RbEvent__e(Txt__c = 'x')).isSuccess() ? 'publish' : 'refused') + ' END';
 }
}`,
		source + "classes/RbLink.cls": `public without sharing class RbLink implements Queueable {
 String tag; public RbLink(String t) { tag = t; }
 public void execute(QueueableContext c) { System.attachFinalizer(new RbLast(tag)); }
}`,
		source + "classes/RbLast.cls": `public without sharing class RbLast implements Finalizer {
 String tag; public RbLast(String t) { tag = t; }
 public void execute(FinalizerContext c) { new Rb(tag).execute((QueueableContext) null); }
}`,
		source + "classes/RbTest.cls": `@IsTest private class RbTest { @IsTest static void look() {
 User u = new User(Username = 'rbtest@example.invalid', Alias = 'rb', Email = 'rb@example.invalid', LastName = 'Rb', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Marketing User'].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
 insert u; String found; System.runAs(u) { found = Rb.look(); }
 System.assert(false, found);
} }`,
		source + "pages/RbPage.page":                               `<apex:page controller="Rb"><apex:outputText value="{!all}"/></apex:page>`,
		source + "pages/RbPage.page-meta.xml":                      meta("ApexPage", `<apiVersion>62.0</apiVersion><label>RbPage</label>`),
		source + "profiles/RbCus.profile-meta.xml":                 meta("Profile", `<custom>true</custom><objectPermissions><allowCreate>false</allowCreate><allowDelete>false</allowDelete><allowEdit>false</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>RbEvent__e</object><viewAllRecords>false</viewAllRecords></objectPermissions><userLicense>Salesforce</userLicense>`),
		source + "objects/RbPlain__c/RbPlain__c.object-meta.xml":   meta("CustomObject", `<deploymentStatus>Deployed</deploymentStatus><label>P</label><nameField><label>N</label><type>Text</type></nameField><pluralLabel>P</pluralLabel><sharingModel>ReadWrite</sharingModel>`),
		source + "objects/RbLog__c/RbLog__c.object-meta.xml":       meta("CustomObject", `<deploymentStatus>Deployed</deploymentStatus><label>L</label><nameField><label>N</label><type>Text</type></nameField><pluralLabel>L</pluralLabel><sharingModel>ReadWrite</sharingModel>`),
		source + "objects/RbLog__c/fields/Text__c.field-meta.xml":  meta("CustomField", `<fullName>Text__c</fullName><label>T</label><length>255</length><type>Text</type>`),
		source + "objects/RbEvent__e/RbEvent__e.object-meta.xml":   meta("CustomObject", `<deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>E</label><pluralLabel>E</pluralLabel><publishBehavior>PublishImmediately</publishBehavior>`),
		source + "objects/RbEvent__e/fields/Txt__c.field-meta.xml": meta("CustomField", `<fullName>Txt__c</fullName><label>T</label><length>20</length><type>Text</type>`),
	} {
		if strings.HasSuffix(name, ".cls") {
			writeRequestAccessFile(t, filepath.Join(dir, name+"-meta.xml"), meta("ApexClass", `<apiVersion>62.0</apiVersion><status>Active</status>`))
		}
		writeRequestAccessFile(t, filepath.Join(dir, name), body)
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(index)
	handler = NewWithSource(&org, SourceMetadata{Project: p})
	if err := handler.SetProjectIndex(index); err != nil {
		t.Fatal(err)
	}
	send = func(method, target, body, user string) string {
		request := httptest.NewRequest(method, target, strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		if user != "" {
			request.Header.Set("X-GLADE-User-Id", user)
			handler.VisualforceHTMLUserID = storage.ID(user)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, request)
		return rec.Body.String()
	}
	profile := ""
	for id, record := range org.Objects["Profile"].Records {
		if record.Fields["Name"].String == profileName {
			profile = string(id)
		}
	}
	var made struct{ ID string }
	raw := send(http.MethodPost, "/services/data/v62.0/sobjects/User", `{"Username":"rb@example.invalid","Alias":"rb","Email":"rb@example.invalid","LastName":"Rb","ProfileId":"`+profile+`","TimeZoneSidKey":"America/Los_Angeles","LocaleSidKey":"en_US","EmailEncodingKey":"UTF-8","LanguageLocaleKey":"en_US"}`, "")
	if err := json.Unmarshal([]byte(raw), &made); err != nil || made.ID == "" {
		t.Fatalf("create the user: %s", raw)
	}
	return send, handler, made.ID
}

func writeRequestAccessFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func requestAccessAnswer(t *testing.T, raw string) string {
	t.Helper()
	_, found, _ := strings.Cut(raw, "LOOK ")
	found, _, ok := strings.Cut(found, " END")
	if !ok {
		t.Fatalf("no answer in %.400s", raw)
	}
	return found
}

func requestAccessLog(t *testing.T, handler *Server, object, tag string) string {
	t.Helper()
	for _, record := range handler.Org.Objects[object].Records {
		if record.Fields["Name"].String == tag {
			for name, value := range record.Fields {
				if strings.HasSuffix(name, "Text__c") {
					return requestAccessAnswer(t, value.String)
				}
			}
		}
	}
	t.Fatalf("the job %s left no record", tag)
	return ""
}

const (
	requestAccessRefused = "00 00 refused refused publish"
	requestAccessOpen    = "11 11 read write publish"
)

// A project with a namespace has no rows on the routes of a request, for its
// platform events either: it keeps the access it had before the rules.
func TestRequestAccessNamespaceKeepsItsAnswer(t *testing.T) {
	for _, project := range []struct{ namespace, profile, want string }{
		{"", "Marketing User", requestAccessRefused},
		{"rbns", "Marketing User", requestAccessOpen},
		// The profile grants the event read access alone, by its name without
		// the namespace.
		{"rbns", "RbCus", requestAccessOpen},
	} {
		namespace, want := project.namespace, project.want
		send, handler, user := requestAccessServer(t, namespace, project.profile)
		root, prefix := "/services/apexrest/", ""
		if namespace != "" {
			prefix = namespace + "__"
		}
		look := url.QueryEscape("System.assert(false, Rb.look());")
		for route, raw := range map[string]string{
			"Apex REST": send(http.MethodGet, root+"rb/x?look=1", "", user),
			"page":      send(http.MethodGet, "/apex/RbPage", "", user),
			"anonymous": send(http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous?anonymousBody="+look, "", user),
		} {
			if got := requestAccessAnswer(t, raw); got != want {
				t.Errorf("namespace %q, %s, %s: %s, want %s", namespace, project.profile, route, got, want)
			}
		}
		send(http.MethodGet, root+"rb/x?look=1&job=after", "", user)
		send(http.MethodGet, root+"rb/x?job=alone", "", user)
		for _, tag := range []string{"after", "alone"} {
			if got := requestAccessLog(t, handler, prefix+"RbLog__c", tag); got != want {
				t.Errorf("namespace %q, %s, job %s: %s, want %s", namespace, project.profile, tag, got, want)
			}
		}
		// A finalizer answers the same under every limit profile.
		for _, limits := range []string{"", "default", "strict-async"} {
			handler.LimitProfile = limits
			send(http.MethodGet, root+"rb/x?last=last"+limits, "", user)
			if got := requestAccessLog(t, handler, prefix+"RbLog__c", "last"+limits); got != want {
				t.Errorf("namespace %q, %s, finalizer with limit profile %q: %s, want %s", namespace, project.profile, limits, got, want)
			}
		}
		handler.LimitProfile = ""
		// The users with rows may not enqueue in anonymous Apex, so its jobs
		// keep their answer, also after a describe in the block itself.
		send(http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape("Rb.look(); System.enqueueJob(new Rb('anonymous'));"), "", user)
		if got := requestAccessLog(t, handler, prefix+"RbLog__c", "anonymous"); got != requestAccessOpen {
			t.Errorf("namespace %q, %s, job of anonymous Apex: %s, want %s", namespace, project.profile, got, requestAccessOpen)
		}
	}
}

// Requests, their jobs and test runs of one server do not change each other's
// answers, in any order and for another user.
func TestRequestAccessDoesNotCross(t *testing.T) {
	ask := func(send func(method, target, body, user string) string, handler *Server, user, what string, n int) string {
		tag := what + string(rune('a'+n))
		switch what {
		case "request":
			return requestAccessAnswer(t, send(http.MethodGet, "/services/apexrest/rb/x?look=1", "", user))
		case "administrator":
			return requestAccessAnswer(t, send(http.MethodGet, "/services/apexrest/rb/x?look=1", "", storage.DefaultUserID))
		case "job":
			send(http.MethodGet, "/services/apexrest/rb/x?look=1&job="+tag, "", user)
			return requestAccessLog(t, handler, "RbLog__c", tag)
		case "anonymous job":
			send(http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous?anonymousBody="+url.QueryEscape("Rb.look(); System.enqueueJob(new Rb('"+tag+"'));"), "", user)
			return requestAccessLog(t, handler, "RbLog__c", tag)
		}
		run := apextest.Run(*handler.Index, apextest.Options{SelectedClasses: []string{"RbTest"}, NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
			t.Fatalf("unexpected test run: %+v", run.Suites)
		}
		return requestAccessAnswer(t, run.Suites[0].Cases[0].Problem.Message)
	}
	steps := []string{"request", "test", "job", "administrator", "anonymous job", "test", "request", "anonymous job", "job", "test", "administrator", "request"}
	alone := map[string]string{}
	for _, what := range steps {
		if alone[what] == "" {
			send, handler, user := requestAccessServer(t, "", "Marketing User")
			alone[what] = ask(send, handler, user, what, 0)
		}
	}
	for what, want := range map[string]string{"request": requestAccessRefused, "test": requestAccessRefused, "job": requestAccessRefused, "administrator": requestAccessOpen, "anonymous job": requestAccessOpen} {
		if alone[what] != want {
			t.Errorf("%s alone: %s, want %s", what, alone[what], want)
		}
	}
	send, handler, user := requestAccessServer(t, "", "Marketing User")
	for n, what := range steps {
		if got := ask(send, handler, user, what, n); got != alone[what] {
			t.Errorf("step %d, %s: %s, alone %s", n, what, got, alone[what])
		}
	}
}
