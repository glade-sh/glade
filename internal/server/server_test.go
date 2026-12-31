package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const serverAlternateAPIVersion = "60.0"

var (
	serverTestDataPath      = "/services/data/v" + storage.DefaultRESTAPIVersion
	serverAlternateDataPath = "/services/data/v" + serverAlternateAPIVersion
)

func assertQueryRecordShape(t *testing.T, record map[string]any, objectName, id, url string) {
	t.Helper()
	attrs, ok := record["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("record attributes missing or wrong type: %#v", record)
	}
	if attrs["type"] != objectName || attrs["url"] != url {
		t.Fatalf("record attributes = %#v", attrs)
	}
	if record["Id"] != id {
		t.Fatalf("record Id = %#v", record["Id"])
	}
	for _, internal := range []string{"fields", "system", "children", "object", "id", "explicitNulls"} {
		if _, ok := record[internal]; ok {
			t.Fatalf("record leaked internal %q field: %#v", internal, record)
		}
	}
}

func TestDefaultFavicon(t *testing.T) {
	handler := &Server{}
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(method, "/favicon.ico", nil))
		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Errorf("%s /favicon.ico returned %d with body %q, want 204 with no body", method, rec.Code, rec.Body.String())
		}
	}
}

func TestRequestBaseURLUsesForwardedHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://local.example/services/apexrest/test", nil)
	req.Host = "internal.example"
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "trail.example.test:8443")

	if got := requestBaseURL(req); got != "https://trail.example.test:8443" {
		t.Fatalf("base URL = %q", got)
	}
}

func TestRequestBaseURLIgnoresUnsafeForwardedProto(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://local.example/services/apexrest/test", nil)
	req.Host = "internal.example"
	req.Header.Set("X-Forwarded-Proto", "javascript")
	req.Header.Set("X-Forwarded-Host", "trail.example.test")

	if got := requestBaseURL(req); got != "http://trail.example.test" {
		t.Fatalf("base URL = %q", got)
	}
}

func testSourceMetadata(t *testing.T) SourceMetadata {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/LocalOne.cls"), "public class LocalOne {}")
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/LocalTwo.cls"), "public class LocalTwo {}")
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/triggers/AccountTrigger.trigger"), "trigger AccountTrigger on Account (before insert) {}")
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/pages/Edit.page"), `<apex:page controller="LocalOne"/>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/listViews/AllAccounts.listView-meta.xml"), `<ListView><label>All Accounts</label><columns>Id</columns><columns>Name</columns><filterScope>Everything</filterScope></ListView>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/layouts/Account-Account Layout.layout-meta.xml"), `<Layout>
		<layoutSections>
			<label>Account Information</label>
			<style>TwoColumnsTopToBottom</style>
			<layoutColumns>
				<layoutItems><field>Name</field><behavior>Required</behavior></layoutItems>
			</layoutColumns>
			<layoutColumns>
				<layoutItems><field>Description</field><behavior>Edit</behavior></layoutItems>
			</layoutColumns>
		</layoutSections>
	</Layout>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/compactLayouts/Card.compactLayout-meta.xml"), `<CompactLayout><label>Card</label><fields>Name</fields></CompactLayout>`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/objects/Widget__c/Widget__c.object-meta.xml"), `<CustomObject><label>Widget</label></CustomObject>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func writeServerTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVersionDiscoveryRoot(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{"/services/data", "/services/data/"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		var versions []apiVersionEntry
		if err := json.Unmarshal(rec.Body.Bytes(), &versions); err != nil {
			t.Fatalf("%s unmarshal: %v body=%s", path, err, rec.Body.String())
		}
		if len(versions) != len(storage.SupportedRESTAPIVersions) {
			t.Fatalf("%s versions = %#v", path, versions)
		}
		for i, version := range storage.SupportedRESTAPIVersions {
			want := apiVersionEntry{Version: version, Label: "GLADE Local API v" + version, URL: "/services/data/v" + version}
			if versions[i] != want {
				t.Fatalf("%s version[%d] = %#v, want %#v", path, i, versions[i], want)
			}
		}
	}
}

func TestUnsupportedAPIVersionRouting(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, version := range []string{"30.0", "64.0", "69.0", "67.1", "junk"} {
		// Data routes use the GET paths of the captured route rows
		// (rest_sobjects, rest_tooling_sobjects, rest_composite_root and their
		// floor rows). SOAP and Bulk v1 are POST routes with local routing only.
		for _, route := range []struct {
			name   string
			method string
			path   string
			soap   bool
		}{
			{name: "rest", method: http.MethodGet, path: "/services/data/v" + version + "/sobjects"},
			{name: "tooling", method: http.MethodGet, path: "/services/data/v" + version + "/tooling/sobjects"},
			{name: "composite", method: http.MethodGet, path: "/services/data/v" + version + "/composite"},
			{name: "soap", method: http.MethodPost, path: "/services/Soap/u/" + version + "/00D000000000mH2", soap: true},
			{name: "bulk-v1", method: http.MethodPost, path: "/services/async/" + version + "/job"},
		} {
			t.Run(route.name+"/"+version, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(route.method, route.path, strings.NewReader("")))
				if route.soap {
					if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "sf:INVALID_VERSION") || !strings.Contains(rec.Body.String(), "unsupported API version "+version) {
						t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
					}
					return
				}
				requested := version
				if route.name != "bulk-v1" {
					requested = "v" + version
				}
				// Data routes answer versions Salesforce does not serve with its
				// own bodies: 410 GONE below 31.0 and 404 NOT_FOUND above the
				// window. Versions it serves outside the window, malformed
				// versions and Bulk v1 keep the local message.
				status, code, message := http.StatusNotFound, "NOT_FOUND", "unsupported API version "+requested
				if route.name != "bulk-v1" {
					switch version {
					case "30.0":
						status, code, message = http.StatusGone, "GONE", nativeRetiredRESTVersionMessage
					case "69.0":
						message = nativeRESTResourceNotFoundMessage
					}
				}
				assertSalesforceError(t, rec, status, code, message)
			})
		}
	}
}

func TestSupportedAPIVersionRouting(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, version := range storage.SupportedRESTAPIVersions {
		t.Run(version, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+version+"/sobjects", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestUnsupportedStoredRESTAPIVersion(t *testing.T) {
	org := testOrg()
	org.APIVersion = "64.0"
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	for _, test := range []struct {
		method string
		path   string
	}{
		{method: http.MethodGet, path: "/id/00D000000000mH2/005000000000001"},
		{method: http.MethodGet, path: "/services/oauth2/userinfo"},
		{method: http.MethodPost, path: "/services/oauth2/token"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(test.method, test.path, nil))
		assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unsupported API version 64.0")
	}
}

func TestToolingPlatformEventMigrationAPI67IsExplicitlyUnsupported(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	discovery := httptest.NewRecorder()
	handler.ServeHTTP(discovery, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/sobjects", nil))
	if discovery.Code != http.StatusOK || strings.Contains(discovery.Body.String(), "PlatformEventMigration") {
		t.Fatalf("status = %d body=%s", discovery.Code, discovery.Body.String())
	}

	describe := httptest.NewRecorder()
	handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/tooling/sobjects/PlatformEventMigration/describe", nil))
	assertSalesforceError(t, describe, http.StatusNotFound, "NOT_FOUND", "unknown tooling endpoint")
}

func TestToolingAPIVersionAvailability(t *testing.T) {
	for _, objectName := range []string{
		"CustomNotifActionDef",
		"CustomNotificationActionGroup",
		"ExtConvParticipantIntegDef",
		"SandboxProcessStage",
	} {
		objectName := objectName
		t.Run("tooling:"+strings.ToLower(objectName), func(t *testing.T) {
			org := testOrg()
			handler := NewWithSource(&org, testSourceMetadata(t))
			for _, test := range []struct {
				version string
				present bool
			}{{"65.0", false}, {"66.0", true}, {"67.0", true}} {
				discovery := httptest.NewRecorder()
				handler.ServeHTTP(discovery, httptest.NewRequest(http.MethodGet, "/services/data/v"+test.version+"/tooling/sobjects", nil))
				if discovery.Code != http.StatusOK || strings.Contains(discovery.Body.String(), `"name":"`+objectName+`"`) != test.present {
					t.Fatalf("API %s discovery status=%d present=%t body=%s", test.version, discovery.Code, test.present, discovery.Body.String())
				}

				describe := httptest.NewRecorder()
				handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, "/services/data/v"+test.version+"/tooling/sobjects/"+objectName+"/describe", nil))
				if test.present && describe.Code != http.StatusOK {
					t.Fatalf("API %s describe status=%d body=%s", test.version, describe.Code, describe.Body.String())
				}
				if !test.present && describe.Code != http.StatusNotFound {
					t.Fatalf("API %s describe status=%d body=%s", test.version, describe.Code, describe.Body.String())
				}
			}
		})
	}
}

func TestSourceMetadataKeepsEndpointDefaultIndependentOfSourceVersion(t *testing.T) {
	source, err := NewSourceMetadataFromProject(project.Project{SourceAPIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if source.ToolingOrg.APIVersion != storage.DefaultRESTAPIVersion {
		t.Fatalf("tooling endpoint version = %q", source.ToolingOrg.APIVersion)
	}
}

func TestToolingExecuteAnonymousPreservesRequestVersion(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	const body = `{"anonymousBody":"List<Account> rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];"}`
	for _, test := range []struct {
		version      string
		wantCompiled string
		wantProblem  string
	}{
		{version: "66.0", wantCompiled: `"compiled":true`},
		{version: "67.0", wantCompiled: `"compiled":false`, wantProblem: "WITH SECURITY_ENFORCED"},
	} {
		t.Run(test.version, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v"+test.version+"/tooling/executeAnonymous", strings.NewReader(body)))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), test.wantCompiled) || !strings.Contains(rec.Body.String(), test.wantProblem) {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestToolingExecuteAnonymousRejectsEndpointOutsideSourceWindow(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v60.0/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"System.debug('legacy');"}`)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"compiled":false`) || !strings.Contains(rec.Body.String(), "unsupported source API version") {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestInvocableParameterConstructorValidationAPI66IsExplicitlyUnsupported(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v66.0/actions/custom/apex/ReleaseContractProbe", strings.NewReader(`[]`)))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Invocable Apex REST actions are not implemented in the local server")
}

func TestOpenAPISpecWildcardIsExplicitlyUnsupported(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/async/specifications/oas3?resources=/sobjects/*", nil))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "OpenAPI specification generation is not implemented in the local server")
}

func TestVersionDiscoveryRootMethodNotAllowed(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data", nil))
	assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if rec.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("Allow = %q", rec.Header().Get("Allow"))
	}
}

type blockingResponseWriter struct {
	header      http.Header
	release     chan struct{}
	wroteHeader chan struct{}
	code        int
	once        sync.Once
}

func newBlockingResponseWriter() *blockingResponseWriter {
	return &blockingResponseWriter{
		header:      http.Header{},
		release:     make(chan struct{}),
		wroteHeader: make(chan struct{}),
	}
}

func (w *blockingResponseWriter) Header() http.Header {
	return w.header
}

func (w *blockingResponseWriter) WriteHeader(code int) {
	w.code = code
	w.once.Do(func() {
		close(w.wroteHeader)
	})
	<-w.release
}

func (w *blockingResponseWriter) Write(payload []byte) (int, error) {
	if w.code == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return len(payload), nil
}

func TestReadDiscoveryRequestsDoNotSerializeOnResponseWrite(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	blocking := newBlockingResponseWriter()
	firstDone := make(chan struct{})
	secondExited := make(chan struct{})
	secondStarted := false
	release := sync.OnceFunc(func() { close(blocking.release) })
	watchdog := time.NewTimer(2 * time.Second)
	defer watchdog.Stop()
	t.Cleanup(func() {
		release()
		select {
		case <-firstDone:
		case <-time.After(30 * time.Second):
			t.Error("first discovery worker did not exit")
		}
		if secondStarted {
			select {
			case <-secondExited:
			case <-time.After(30 * time.Second):
				t.Error("second discovery worker did not exit")
			}
		}
	})
	go func() {
		defer close(firstDone)
		handler.ServeHTTP(blocking, httptest.NewRequest(http.MethodGet, "/services/data", nil))
	}()

	select {
	case <-blocking.wroteHeader:
	case <-watchdog.C:
		t.Fatal("first discovery request did not reach response write")
	}

	secondDone := make(chan *httptest.ResponseRecorder, 1)
	secondStarted = true
	go func() {
		defer close(secondExited)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data", nil))
		secondDone <- rec
	}()

	select {
	case rec := <-secondDone:
		if rec.Code != http.StatusOK {
			t.Fatalf("second discovery status = %d body=%s", rec.Code, rec.Body.String())
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("second read-only discovery request was blocked by another read response write")
	}

	release()
	watchdog.Reset(2 * time.Second)
	select {
	case <-firstDone:
	case <-watchdog.C:
		t.Fatal("first discovery request did not finish")
	}
}

func TestSObjectCRUDAndQuery(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	body := `{"Name":{"kind":"string","string":"Acme"}}`
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(body)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID storage.ID `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || !strings.HasPrefix(string(created.ID), "001") {
		t.Fatalf("created id = %s", created.ID)
	}

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if get.Code != http.StatusOK || !bytes.Contains(get.Body.Bytes(), []byte(`"Acme"`)) {
		t.Fatalf("get status = %d body=%s", get.Code, get.Body.String())
	}

	patch := httptest.NewRecorder()
	handler.ServeHTTP(patch, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/"+string(created.ID), strings.NewReader(`{"Name":{"kind":"string","string":"Changed"}}`)))
	if patch.Code != http.StatusNoContent {
		t.Fatalf("patch status = %d body=%s", patch.Code, patch.Body.String())
	}

	query := httptest.NewRecorder()
	handler.ServeHTTP(query, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account%20WHERE%20Name%20=%20'Changed'", nil))
	if query.Code != http.StatusOK || !bytes.Contains(query.Body.Bytes(), []byte(`"totalSize":1`)) {
		t.Fatalf("query status = %d body=%s", query.Code, query.Body.String())
	}

	del := httptest.NewRecorder()
	handler.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d body=%s", del.Code, del.Body.String())
	}
}

func TestRESTQueryHidesReseededAutomatedProcessUser(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	users := org.Objects["User"]
	var automatedProcessID storage.ID
	for id, user := range users.Records {
		if userType := user.Fields["UserType"]; userType.String == "AutomatedProcess" {
			automatedProcessID = id
			user.Fields["usertype"] = userType
			delete(user.Fields, "UserType")
			users.PutRecord(id, user)
			break
		}
	}
	if automatedProcessID == "" {
		t.Fatal("missing seeded Automated Process user")
	}
	org.Objects["User"] = users

	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)
	defer handler.Close()
	// rest-query-projection/org.tsv shows the direct REST query at 65.0 returns
	// the two platform users, so the REST view synthesizes them. The reseeded
	// stored row must still be removed.
	if _, stored := org.Objects["User"].Records[automatedProcessID]; stored {
		t.Fatal("reseeding kept the stored Automated Process user")
	}
	response := httptest.NewRecorder()
	path := serverTestDataPath + "/query?q=" + url.QueryEscape("SELECT Id FROM User")
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("query status = %d, body = %s", response.Code, response.Body.String())
	}
	var result struct {
		Records []struct{} `json:"records"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Records) == 0 {
		t.Fatal("REST query returned no users")
	}
}

func TestQueryExplainReturnsUnsupportedFeature(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/query?explain=SELECT%20Id%20FROM%20Account",
		serverTestDataPath + "/query?explain=",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "SOQL query plan explain is not implemented in the local server")
	}

	normal := httptest.NewRecorder()
	handler.ServeHTTP(normal, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account%20WHERE%20Name%20=%20'Acme'", nil))
	if normal.Code != http.StatusOK || !bytes.Contains(normal.Body.Bytes(), []byte(`"totalSize":1`)) || !bytes.Contains(normal.Body.Bytes(), []byte(`"Name":"Acme"`)) {
		t.Fatalf("normal query status = %d body=%s", normal.Code, normal.Body.String())
	}

	wrongMethod := httptest.NewRecorder()
	handler.ServeHTTP(wrongMethod, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/query?explain=SELECT%20Id%20FROM%20Account", nil))
	// NATIVE query-method internal/apextest/testdata/conformance/g2p_rest_queries/org.tsv:394 POST-query 65.0
	assertSalesforceError(t, wrongMethod, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "HTTP Method 'POST' not allowed. Allowed are HEAD,GET")
	if got := wrongMethod.Header().Get("Allow"); got != "HEAD,GET" {
		t.Fatalf("Allow = %q, want HEAD,GET", got)
	}
}

func TestSObjectRecordGETFieldProjection(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	object.Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Trail"),
			"Description":    storage.StringValue("Lake shore account"),
			"External_Id__c": storage.StringValue("EXT-1"),
		},
	}
	org.Objects["Account"] = object
	handler := New(&org)

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/001000000000001?fields=Name,Description", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("projected get status = %d body=%s", get.Code, get.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	assertQueryRecordShape(t, payload, "Account", "001000000000001", serverTestDataPath+"/sobjects/Account/001000000000001")
	if payload["Name"] != "Trail" || payload["Description"] != "Lake shore account" {
		t.Fatalf("projected get payload = %#v", payload)
	}
	if _, ok := payload["External_Id__c"]; ok {
		t.Fatalf("projected get leaked unrequested field: %#v", payload)
	}
	if len(payload) != 4 {
		t.Fatalf("projected get field count = %d payload=%#v", len(payload), payload)
	}
}

func TestSObjectExternalIDRecordGETFieldProjection(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	object.Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Trail"),
			"Description":    storage.StringValue("Lake shore account"),
			"External_Id__c": storage.StringValue("EXT-1"),
		},
	}
	org.Objects["Account"] = object
	handler := New(&org)

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects/Account/External_Id__c/EXT-1?fields=Name", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("projected external id get status = %d body=%s", get.Code, get.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	assertQueryRecordShape(t, payload, "Account", "001000000000001", serverAlternateDataPath+"/sobjects/Account/001000000000001")
	if payload["Name"] != "Trail" {
		t.Fatalf("projected external id get payload = %#v", payload)
	}
	for _, field := range []string{"Description", "External_Id__c"} {
		if _, ok := payload[field]; ok {
			t.Fatalf("projected external id get leaked %s: %#v", field, payload)
		}
	}
	if len(payload) != 3 {
		t.Fatalf("projected external id get field count = %d payload=%#v", len(payload), payload)
	}
}

func TestSObjectRecordGETFieldProjectionRejectsUnknownField(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Trail")
	handler := New(&org)

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/001000000000001?fields=Name,Nope__c", nil))
	if get.Code != http.StatusBadRequest || !bytes.Contains(get.Body.Bytes(), []byte(`"errorCode":"INVALID_FIELD"`)) {
		t.Fatalf("unknown projected field status = %d body=%s", get.Code, get.Body.String())
	}
}

func TestSObjectRecordGETBlankFieldsPreservesFullPayload(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	object.Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Trail"),
			"External_Id__c": storage.StringValue("EXT-1"),
		},
		ExplicitNulls: map[string]bool{"Description": true},
	}
	org.Objects["Account"] = object
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/001000000000001",
		serverTestDataPath + "/sobjects/Account/001000000000001?fields=%20%20",
	} {
		get := httptest.NewRecorder()
		handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, path, nil))
		if get.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, get.Code, get.Body.String())
		}
		var payload map[string]any
		if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload["Name"] != "Trail" || payload["External_Id__c"] != "EXT-1" {
			t.Fatalf("%s full payload = %#v", path, payload)
		}
		if value, ok := payload["Description"]; !ok || value != nil {
			t.Fatalf("%s full payload Description = %#v ok=%v", path, value, ok)
		}
	}
}

func TestSObjectExternalIDRoutesCRUD(t *testing.T) {
	org := testOrg()
	addExternalIDFieldForTest(&org)
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", strings.NewReader(`{"Name":"Trail","Description":null}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("external id create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID      storage.ID `json:"id"`
		Success bool       `json:"success"`
		Created bool       `json:"created"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || !strings.HasPrefix(string(created.ID), "001") || !created.Success || !created.Created {
		t.Fatalf("external id create payload = %#v", created)
	}
	createdURL := serverAlternateDataPath + "/sobjects/Account/" + string(created.ID)

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects/Account/External_Id__c/EXT-1", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("external id get status = %d body=%s", get.Code, get.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	attrs, ok := payload["attributes"].(map[string]any)
	if !ok || attrs["url"] != createdURL {
		t.Fatalf("external id record attributes = %#v", payload["attributes"])
	}
	if payload["Id"] != string(created.ID) || payload["External_Id__c"] != "EXT-1" || payload["Description"] != nil {
		t.Fatalf("external id get payload = %#v", payload)
	}

	update := httptest.NewRecorder()
	handler.ServeHTTP(update, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", strings.NewReader(`{"Name":"Trail Updated","External_Id__c":"EXT-1","Description":null}`)))
	// NATIVE request_values_routes/org.tsv "upsert by key, known", 50.0 62.0 67.0 68.0
	created.ID, created.Success, created.Created = "", false, true
	knownID := payload["Id"]
	if err := json.Unmarshal(update.Body.Bytes(), &created); update.Code != http.StatusOK || err != nil || string(created.ID) != knownID || !created.Success || created.Created {
		t.Fatalf("external id update status = %d body=%s", update.Code, update.Body.String())
	}

	updatedGet := httptest.NewRecorder()
	handler.ServeHTTP(updatedGet, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", nil))
	if updatedGet.Code != http.StatusOK || !bytes.Contains(updatedGet.Body.Bytes(), []byte(`"Trail Updated"`)) || !bytes.Contains(updatedGet.Body.Bytes(), []byte(`"Description":null`)) {
		t.Fatalf("external id updated get status = %d body=%s", updatedGet.Code, updatedGet.Body.String())
	}

	del := httptest.NewRecorder()
	handler.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", nil))
	if del.Code != http.StatusNoContent {
		t.Fatalf("external id delete status = %d body=%s", del.Code, del.Body.String())
	}

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", nil))
	if missing.Code != http.StatusNotFound || !bytes.Contains(missing.Body.Bytes(), []byte(`"errorCode":"NOT_FOUND"`)) {
		t.Fatalf("external id missing status = %d body=%s", missing.Code, missing.Body.String())
	}
}

func TestSObjectExternalIDRoutesRejectNonExternalFieldsAndMethods(t *testing.T) {
	org := testOrg()
	addExternalIDFieldForTest(&org)
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/Name/Acme",
		serverTestDataPath + "/sobjects/Account/Missing_Key__c/Acme",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusBadRequest || !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"INVALID_FIELD"`)) {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
	}

	method := httptest.NewRecorder()
	handler.ServeHTTP(method, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", strings.NewReader(`{}`)))
	if method.Code != http.StatusMethodNotAllowed {
		t.Fatalf("external id method status = %d body=%s", method.Code, method.Body.String())
	}
	if got := method.Header().Get("Allow"); got != "GET, PATCH, DELETE" {
		t.Fatalf("external id method Allow = %q", got)
	}
	if !bytes.Contains(method.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("external id method shape = %s", method.Body.String())
	}
}

func TestSObjectExternalIDRoutesHandleEscapedPathSegments(t *testing.T) {
	org := testOrg()
	addExternalIDFieldForTest(&org)
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/External_Id__c/DEPT%2F001", strings.NewReader(`{"Name":"Slash Trail"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("external id escaped create status = %d body=%s", create.Code, create.Body.String())
	}

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/External_Id__c/DEPT%2F001", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("external id escaped get status = %d body=%s", get.Code, get.Body.String())
	}
	if !bytes.Contains(get.Body.Bytes(), []byte(`"External_Id__c":"DEPT/001"`)) || !bytes.Contains(get.Body.Bytes(), []byte(`"Slash Trail"`)) {
		t.Fatalf("external id escaped get body = %s", get.Body.String())
	}
}

func TestStorageValuesEqualCaseInsensitiveIDStringCoercion(t *testing.T) {
	field := storage.Field{Type: storage.FieldID, CaseSensitive: false}
	if !dml.NewUpsertKey("Key__c", field, storage.StringValue("abc001")).Names(storage.IDValue("ABC001")) {
		t.Fatal("case-insensitive ID/string external ID comparison failed")
	}
	field.CaseSensitive = true
	if dml.NewUpsertKey("Key__c", field, storage.StringValue("abc001")).Names(storage.IDValue("ABC001")) {
		t.Fatal("case-sensitive ID/string external ID comparison matched")
	}
}

func TestQueryPaginationNoBatchSizePreservesFullResult(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	addAccountForTest(&org, "001000000000003", "C")
	handler := New(&org)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		TotalSize      int              `json:"totalSize"`
		Done           bool             `json:"done"`
		Records        []map[string]any `json:"records"`
		NextRecordsURL string           `json:"nextRecordsUrl"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.TotalSize != 3 || !payload.Done || len(payload.Records) != 3 || payload.NextRecordsURL != "" {
		t.Fatalf("payload = %#v", payload)
	}
	assertQueryRecordShape(t, payload.Records[0], "Account", "001000000000001", serverTestDataPath+"/sobjects/Account/001000000000001")
}

func TestQueryColumnsMetadataForSalesforceCLI(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	handler := New(&org)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account&columns=true", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		ColumnMetadata []struct {
			ColumnName string `json:"columnName"`
		} `json:"columnMetadata"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.ColumnMetadata) != 2 || payload.ColumnMetadata[0].ColumnName != "Id" || payload.ColumnMetadata[1].ColumnName != "Name" {
		t.Fatalf("columnMetadata = %#v body=%s", payload.ColumnMetadata, recorder.Body.String())
	}
}

func TestQueryRecordLinks(t *testing.T) {
	org := testOrg()
	const id = "001000000000001"
	addAccountForTest(&org, id, "Linked account")
	handler := New(&org)

	for _, api := range []string{"62.0", "63.0", "64.0", "65.0"} {
		for _, route := range []string{"query", "queryAll"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				queryPath := "/services/data/v" + api + "/" + route + "?q=" + url.QueryEscape("SELECT Id, Name FROM Account")
				result := httptest.NewRecorder()
				handler.ServeHTTP(result, httptest.NewRequest(http.MethodGet, queryPath, nil))
				if result.Code != http.StatusOK {
					t.Fatalf("query status = %d: %s", result.Code, result.Body)
				}
				var payload struct {
					Records []map[string]any
				}
				if err := json.Unmarshal(result.Body.Bytes(), &payload); err != nil {
					t.Fatal(err)
				}
				if len(payload.Records) != 1 {
					t.Fatalf("query returned %d records, want 1", len(payload.Records))
				}
				recordPath := "/services/data/v" + api + "/sobjects/Account/" + id
				assertQueryRecordShape(t, payload.Records[0], "Account", id, recordPath)

				record := httptest.NewRecorder()
				attrs := payload.Records[0]["attributes"].(map[string]any)
				handler.ServeHTTP(record, httptest.NewRequest(http.MethodGet, attrs["url"].(string), nil))
				if record.Code != http.StatusOK {
					t.Fatalf("record link status = %d: %s", record.Code, record.Body)
				}
				var account struct {
					ID   string `json:"Id"`
					Name string
				}
				if err := json.Unmarshal(record.Body.Bytes(), &account); err != nil {
					t.Fatal(err)
				}
				if account.ID != id || account.Name != "Linked account" {
					t.Fatalf("record link returned %+v", account)
				}
			})
		}
	}
}

func TestQueryPaginationFirstAndNextPage(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	addAccountForTest(&org, "001000000000003", "C")
	handler := New(&org)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account&batchSize=2", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}
	var firstPayload struct {
		TotalSize      int              `json:"totalSize"`
		Done           bool             `json:"done"`
		Records        []map[string]any `json:"records"`
		NextRecordsURL string           `json:"nextRecordsUrl"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstPayload); err != nil {
		t.Fatal(err)
	}
	if firstPayload.TotalSize != 3 || firstPayload.Done || len(firstPayload.Records) != 2 {
		t.Fatalf("first payload = %#v", firstPayload)
	}
	if firstPayload.NextRecordsURL != serverTestDataPath+"/query/gladeql000001-2" {
		t.Fatalf("nextRecordsUrl = %q", firstPayload.NextRecordsURL)
	}
	assertQueryRecordShape(t, firstPayload.Records[0], "Account", "001000000000001", serverTestDataPath+"/sobjects/Account/001000000000001")

	next := httptest.NewRecorder()
	handler.ServeHTTP(next, httptest.NewRequest(http.MethodGet, firstPayload.NextRecordsURL, nil))
	if next.Code != http.StatusOK {
		t.Fatalf("next status = %d body=%s", next.Code, next.Body.String())
	}
	var nextPayload struct {
		TotalSize      int              `json:"totalSize"`
		Done           bool             `json:"done"`
		Records        []map[string]any `json:"records"`
		NextRecordsURL string           `json:"nextRecordsUrl"`
	}
	if err := json.Unmarshal(next.Body.Bytes(), &nextPayload); err != nil {
		t.Fatal(err)
	}
	if nextPayload.TotalSize != 3 || !nextPayload.Done || len(nextPayload.Records) != 1 || nextPayload.NextRecordsURL != "" {
		t.Fatalf("next payload = %#v", nextPayload)
	}
	if nextPayload.Records[0]["Id"] != "001000000000003" {
		t.Fatalf("next record = %#v", nextPayload.Records[0])
	}
	assertQueryRecordShape(t, nextPayload.Records[0], "Account", "001000000000003", serverTestDataPath+"/sobjects/Account/001000000000003")
}

func TestQueryPaginationInvalidBatchSize(t *testing.T) {
	tests := []string{"", "0", "-1", "abc", "2001"}
	for _, batchSize := range tests {
		t.Run(batchSize, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, "001000000000001", "A")
			handler := New(&org)

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize="+batchSize, nil))
			if recorder.Code != http.StatusBadRequest || !bytes.Contains(recorder.Body.Bytes(), []byte("MALFORMED_QUERY")) {
				t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}
}

func TestQueryPaginationDefaultBatchSizeBoundary(t *testing.T) {
	org := testOrg()
	for i := 1; i <= maxQueryBatchSize+1; i++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001%012d", i)), fmt.Sprintf("Account %04d", i))
	}
	handler := New(&org)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		TotalSize      int              `json:"totalSize"`
		Done           bool             `json:"done"`
		Records        []map[string]any `json:"records"`
		NextRecordsURL string           `json:"nextRecordsUrl"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.TotalSize != maxQueryBatchSize+1 || payload.Done || len(payload.Records) != maxQueryBatchSize {
		t.Fatalf("default batch payload = total=%d done=%v records=%d body=%s", payload.TotalSize, payload.Done, len(payload.Records), recorder.Body.String())
	}
	if payload.NextRecordsURL != serverTestDataPath+"/query/gladeql000001-2000" {
		t.Fatalf("nextRecordsUrl = %q", payload.NextRecordsURL)
	}
}

func TestQueryPaginationMaxExplicitBatchSizeBoundary(t *testing.T) {
	org := testOrg()
	for i := 1; i <= maxQueryBatchSize+1; i++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001%012d", i)), fmt.Sprintf("Account %04d", i))
	}
	handler := New(&org)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize=2000", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte(`"totalSize":2001`)) || !bytes.Contains(recorder.Body.Bytes(), []byte(`"done":false`)) || !bytes.Contains(recorder.Body.Bytes(), []byte(`"nextRecordsUrl":"`+serverTestDataPath+`/query/gladeql000001-2000"`)) {
		t.Fatalf("max explicit batch payload = %s", recorder.Body.String())
	}
}

func TestQueryAllIncludesSoftDeletedRows(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Active")
	addAccountForTest(&org, "001000000000002", "Deleted")
	object := org.Objects["Account"]
	deleted := object.Records["001000000000002"]
	deleted.System.IsDeleted = true
	object.Records["001000000000002"] = deleted
	org.Objects["Account"] = object
	handler := New(&org)

	query := httptest.NewRecorder()
	handler.ServeHTTP(query, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name,%20IsDeleted%20FROM%20Account", nil))
	if query.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", query.Code, query.Body.String())
	}
	if bytes.Contains(query.Body.Bytes(), []byte(`"Name":"Deleted"`)) {
		t.Fatalf("query exposed deleted record: %s", query.Body.String())
	}

	queryAll := httptest.NewRecorder()
	handler.ServeHTTP(queryAll, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/queryAll?q=SELECT%20Id,%20Name,%20IsDeleted%20FROM%20Account", nil))
	if queryAll.Code != http.StatusOK {
		t.Fatalf("queryAll status = %d body=%s", queryAll.Code, queryAll.Body.String())
	}
	if !bytes.Contains(queryAll.Body.Bytes(), []byte(`"totalSize":2`)) || !bytes.Contains(queryAll.Body.Bytes(), []byte(`"Name":"Deleted"`)) || !bytes.Contains(queryAll.Body.Bytes(), []byte(`"IsDeleted":true`)) {
		t.Fatalf("queryAll did not expose deleted row: %s", queryAll.Body.String())
	}
}

func TestQueryMoreRowsRemainSnapshotAfterOrgMutation(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	addAccountForTest(&org, "001000000000003", "C")
	handler := New(&org)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account&batchSize=2", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}

	object := org.Objects["Account"]
	mutated := object.Records["001000000000003"]
	mutated.Fields["Name"] = storage.StringValue("Mutated")
	mutated.System.IsDeleted = true
	object.Records["001000000000003"] = mutated
	org.Objects["Account"] = object

	next := httptest.NewRecorder()
	handler.ServeHTTP(next, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query/gladeql000001-2", nil))
	if next.Code != http.StatusOK {
		t.Fatalf("next status = %d body=%s", next.Code, next.Body.String())
	}
	if !bytes.Contains(next.Body.Bytes(), []byte(`"Name":"C"`)) || bytes.Contains(next.Body.Bytes(), []byte(`"Name":"Mutated"`)) {
		t.Fatalf("queryMore did not use snapshotted rows: %s", next.Body.String())
	}
}

func TestQueryMoreUnknownLocator(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query/gladeql999999-2", nil))
	if recorder.Code != http.StatusBadRequest || !bytes.Contains(recorder.Body.Bytes(), []byte("INVALID_QUERY_LOCATOR_FORMAT")) {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestQueryMoreMalformedAndExpiredLocators(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	handler := New(&org)

	for _, token := range []string{"not-a-locator", "gladeql000001-x", "gladeql000001--1"} {
		t.Run("malformed "+token, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query/"+token, nil))
			if recorder.Code != http.StatusBadRequest || !bytes.Contains(recorder.Body.Bytes(), []byte("INVALID_QUERY_LOCATOR")) {
				t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
			}
		})
	}

	for i := 0; i < maxQueryLocators+1; i++ {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize=1", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("locator seed %d status = %d body=%s", i, recorder.Code, recorder.Body.String())
		}
	}
	expired := httptest.NewRecorder()
	handler.ServeHTTP(expired, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query/gladeql000001-1", nil))
	if expired.Code != http.StatusBadRequest || !bytes.Contains(expired.Body.Bytes(), []byte("QUERY_LOCATOR_EXPIRED")) {
		t.Fatalf("expired status = %d body=%s", expired.Code, expired.Body.String())
	}
}

func TestQueryMoreMethodBoundary(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	handler := New(&org)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize=1", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/query/gladeql000001-1", nil))
	// NATIVE query-method internal/apextest/testdata/conformance/g2p_rest_queries/org.tsv:407 PATCH-query/{locator} 65.0
	assertSalesforceError(t, recorder, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "HTTP Method 'PATCH' not allowed. Allowed are HEAD,GET")
	if recorder.Header().Get("Allow") != "HEAD,GET" {
		t.Fatalf("method boundary status=%d allow=%q body=%s", recorder.Code, recorder.Header().Get("Allow"), recorder.Body.String())
	}
}

func TestQueryMoreRejectsOffsetAtEnd(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	addAccountForTest(&org, "001000000000003", "C")
	handler := New(&org)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize=2", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d body=%s", first.Code, first.Body.String())
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query/gladeql000001-3", nil))
	if recorder.Code != http.StatusBadRequest || !bytes.Contains(recorder.Body.Bytes(), []byte("QUERY_LOCATOR_NOT_FOUND")) {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestSObjectRecordGetShapeAndNullPatch(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"Acme","Description":"Old"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID storage.ID `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if get.Code != http.StatusOK {
		t.Fatalf("get status = %d body=%s", get.Code, get.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	attrs, ok := payload["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("attributes missing from %#v", payload)
	}
	if attrs["type"] != "Account" || attrs["url"] != serverTestDataPath+"/sobjects/Account/"+string(created.ID) {
		t.Fatalf("attributes = %#v", attrs)
	}
	if payload["Id"] != string(created.ID) || payload["Name"] != "Acme" || payload["Description"] != "Old" {
		t.Fatalf("record payload = %#v", payload)
	}
	if _, ok := payload["fields"]; ok {
		t.Fatalf("record payload exposed storage fields wrapper: %#v", payload)
	}

	patch := httptest.NewRecorder()
	handler.ServeHTTP(patch, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/"+string(created.ID), strings.NewReader(`{"Description":null}`)))
	if patch.Code != http.StatusNoContent {
		t.Fatalf("patch status = %d body=%s", patch.Code, patch.Body.String())
	}
	stored := org.Objects["Account"].Records[created.ID]
	if _, ok := stored.Fields["Description"]; ok || !stored.ExplicitNulls["Description"] {
		t.Fatalf("stored null state = fields %#v explicitNulls %#v", stored.Fields, stored.ExplicitNulls)
	}

	get = httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if err := json.Unmarshal(get.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if value, ok := payload["Description"]; !ok || value != nil {
		t.Fatalf("Description after null patch = %#v in %#v", value, payload)
	}
}

func TestSObjectCRUDMissingAndDeletedEdges(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	missingGet := httptest.NewRecorder()
	handler.ServeHTTP(missingGet, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/001000000000999", nil))
	assertSalesforceError(t, missingGet, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")

	missingPatch := httptest.NewRecorder()
	handler.ServeHTTP(missingPatch, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/001000000000999", strings.NewReader(`{"Name":"Missing"}`)))
	assertSalesforceError(t, missingPatch, http.StatusNotFound, "NOT_FOUND", "record not found")

	missingDelete := httptest.NewRecorder()
	handler.ServeHTTP(missingDelete, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/001000000000999", nil))
	// NATIVE testdata/conformance/collection_versions/org.tsv "delete single never" 50.0 62.0.
	assertSalesforceError(t, missingDelete, http.StatusNotFound, "INVALID_CROSS_REFERENCE_KEY", "invalid cross reference id")

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"To Delete"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID storage.ID `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	del := httptest.NewRecorder()
	handler.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d body=%s", del.Code, del.Body.String())
	}
	getDeleted := httptest.NewRecorder()
	handler.ServeHTTP(getDeleted, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	assertSalesforceError(t, getDeleted, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")

	// NATIVE rest_no_rights/rest-org.tsv missing.* rest 50.0, 62.0, 68.0
	patchDeleted := httptest.NewRecorder()
	handler.ServeHTTP(patchDeleted, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/"+string(created.ID), strings.NewReader(`{"Name":"Deleted"}`)))
	assertSalesforceError(t, patchDeleted, http.StatusNotFound, "ENTITY_IS_DELETED", "entity is deleted")

	deleteDeleted := httptest.NewRecorder()
	handler.ServeHTTP(deleteDeleted, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	// NATIVE testdata/conformance/collection_versions/org.tsv "4 delete deleted" 50.0 to 68.0.
	assertSalesforceError(t, deleteDeleted, http.StatusNotFound, "ENTITY_IS_DELETED", "entity is deleted")

	recent := httptest.NewRecorder()
	handler.ServeHTTP(recent, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/recent", nil))
	if recent.Code != http.StatusOK {
		t.Fatalf("recent status = %d body=%s", recent.Code, recent.Body.String())
	}
	if bytes.Contains(recent.Body.Bytes(), []byte(`To Delete`)) || bytes.Contains(recent.Body.Bytes(), []byte(created.ID)) {
		t.Fatalf("recent exposed deleted record: %s", recent.Body.String())
	}

	allRecent := httptest.NewRecorder()
	handler.ServeHTTP(allRecent, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/recent", nil))
	if allRecent.Code != http.StatusOK {
		t.Fatalf("all recent status = %d body=%s", allRecent.Code, allRecent.Body.String())
	}
	if bytes.Contains(allRecent.Body.Bytes(), []byte(`To Delete`)) || bytes.Contains(allRecent.Body.Bytes(), []byte(created.ID)) {
		t.Fatalf("aggregate recent exposed deleted record: %s", allRecent.Body.String())
	}
}

func TestSObjectCRUDValidationErrorsUseDMLStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		before     func(*storage.OrgState)
		wantStatus int
		wantCode   string
		wantField  string
	}{
		{
			name:       "create missing required field",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/sobjects/Account",
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "REQUIRED_FIELD_MISSING",
			wantField:  "Name",
		},
		{
			name:       "create unknown field",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/sobjects/Account",
			body:       `{"Name":"Acme","Nope__c":"bad"}`,
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_FIELD",
			wantField:  "Nope__c",
		},
		{
			name:       "patch unknown field",
			method:     http.MethodPatch,
			path:       serverTestDataPath + "/sobjects/Account/001000000000001",
			body:       `{"Nope__c":"bad"}`,
			before:     func(org *storage.OrgState) { addAccountForTest(org, "001000000000001", "Acme") },
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_FIELD",
			wantField:  "Nope__c",
		},
		{
			name:       "patch calculated field",
			method:     http.MethodPatch,
			path:       serverTestDataPath + "/sobjects/Account/001000000000001",
			body:       `{"Formula__c":"blocked"}`,
			before:     func(org *storage.OrgState) { addAccountForTest(org, "001000000000001", "Acme") },
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_FIELD_FOR_INSERT_UPDATE",
			wantField:  "Formula__c",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			if tt.before != nil {
				tt.before(&org)
			}
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, tt.wantStatus, tt.wantCode, tt.wantField)
		})
	}
}

func TestSObjectExternalIDNullBlankAndDuplicateEdges(t *testing.T) {
	// NATIVE upsert_key_match/rest-org.tsv path.*.spaces
	t.Run("path of spaces makes a record without the key", func(t *testing.T) {
		org := testOrg()
		handler := New(&org)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/External_Id__c/%20", strings.NewReader(`{"Name":"Blank"}`)))
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d body=%s", rec.Code, rec.Body)
		}
	})

	t.Run("body null external id mismatches path", func(t *testing.T) {
		org := testOrg()
		handler := New(&org)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/sobjects/Account/External_Id__c/EXT-1", strings.NewReader(`{"Name":"Null","External_Id__c":null}`)))
		assertSalesforceError(t, rec, http.StatusBadRequest, "DML_EXCEPTION", "does not match path value")
	})

	t.Run("duplicate external id lookup is stable duplicate value", func(t *testing.T) {
		org := testOrg()
		object := org.Objects["Account"]
		object.Records["001000000000001"] = storage.Record{ID: "001000000000001", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("A"), "External_Id__c": storage.StringValue("DUP")}}
		object.Records["001000000000002"] = storage.Record{ID: "001000000000002", Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("B"), "External_Id__c": storage.StringValue("dup")}}
		org.Objects["Account"] = object
		handler := New(&org)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/External_Id__c/DUP", nil))
		assertSalesforceError(t, rec, http.StatusBadRequest, "DUPLICATE_VALUE", "matched multiple records")
	})
}

func TestRecentResourcesHonorLimitQuery(t *testing.T) {
	org := testOrg()
	for i := 1; i <= 3; i++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001000000000%03d", i)), fmt.Sprintf("Account %d", i))
	}
	handler := New(&org)

	objectRecent := httptest.NewRecorder()
	handler.ServeHTTP(objectRecent, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/recent?limit=2", nil))
	if objectRecent.Code != http.StatusOK {
		t.Fatalf("object recent status = %d body=%s", objectRecent.Code, objectRecent.Body.String())
	}
	objectItems := decodeRecentItems(t, objectRecent)
	if len(objectItems) != 2 || objectItems[0]["Id"] != "001000000000003" || objectItems[1]["Id"] != "001000000000002" {
		t.Fatalf("object recent items = %#v", objectItems)
	}

	globalRecent := httptest.NewRecorder()
	handler.ServeHTTP(globalRecent, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/recent?limit=1", nil))
	if globalRecent.Code != http.StatusOK {
		t.Fatalf("global recent status = %d body=%s", globalRecent.Code, globalRecent.Body.String())
	}
	globalItems := decodeRecentItems(t, globalRecent)
	if len(globalItems) != 1 || globalItems[0]["Id"] != "001000000000003" {
		t.Fatalf("global recent items = %#v", globalItems)
	}
}

func TestRecentResourcesUseDefaultLimitForAbsentAndBlank(t *testing.T) {
	org := testOrg()
	for i := 1; i <= 26; i++ {
		addAccountForTest(&org, storage.ID(fmt.Sprintf("001000000000%03d", i)), fmt.Sprintf("Account %d", i))
	}
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/recent",
		serverTestDataPath + "/sobjects/Account/recent?limit=",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("recent status for %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
		items := decodeRecentItems(t, rec)
		if len(items) != 25 || items[0]["Id"] != "001000000000026" || items[24]["Id"] != "001000000000002" {
			t.Fatalf("recent items for %s = len %d %#v", path, len(items), items)
		}
	}
}

func TestRecentResourcesRejectMalformedLimit(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	handler := New(&org)

	for _, raw := range []string{"0", "-1", "abc", "1.5"} {
		path := serverTestDataPath + "/sobjects/Account/recent?limit=" + raw
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusBadRequest, "MALFORMED_QUERY", "limit must be a positive integer no greater than 200")
	}
}

func TestRecentResourcesRejectTooLargeLimit(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/recent?limit=201",
		serverTestDataPath + "/sobjects/Account/recent?limit=201",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusBadRequest, "MALFORMED_QUERY", "limit must be a positive integer no greater than 200")
	}
}

func TestRecentResourcesMethodHandlingIgnoresLimit(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/recent?limit=1",
		serverTestDataPath + "/sobjects/Account/recent?limit=1",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	}
}

func TestSObjectUpdatedResourceReturnsNonDeletedIDs(t *testing.T) {
	org := testOrg()
	object := org.Objects["Account"]
	object.Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{"Name": storage.StringValue("Old")},
		System: storage.SystemFields{CreatedDate: "2026-05-01T00:00:00Z"},
	}
	object.Records["001000000000002"] = storage.Record{
		ID:     "001000000000002",
		Object: "Account",
		Fields: map[string]storage.Value{"Name": storage.StringValue("New")},
		System: storage.SystemFields{LastModifiedDate: "2026-05-02T00:00:00Z"},
	}
	object.Records["001000000000003"] = storage.Record{
		ID:     "001000000000003",
		Object: "Account",
		Fields: map[string]storage.Value{"Name": storage.StringValue("Deleted")},
		System: storage.SystemFields{LastModifiedDate: "2026-05-03T00:00:00Z", IsDeleted: true},
	}
	org.Objects["Account"] = object
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/updated?start=2026-05-01T12:00:00Z&end=2026-05-02T12:00:00Z", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("updated status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		LatestDateCovered string   `json:"latestDateCovered"`
		IDs               []string `json:"ids"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.LatestDateCovered != "2026-05-02T00:00:00Z" || len(payload.IDs) != 1 || payload.IDs[0] != "001000000000002" {
		t.Fatalf("updated payload = %#v body=%s", payload, rec.Body.String())
	}

	endBoundary := httptest.NewRecorder()
	handler.ServeHTTP(endBoundary, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/updated?start=2026-05-01T00:00:00Z&end=2026-05-02T00:00:00Z", nil))
	if endBoundary.Code != http.StatusOK {
		t.Fatalf("updated end-boundary status = %d body=%s", endBoundary.Code, endBoundary.Body.String())
	}
	if bytes.Contains(endBoundary.Body.Bytes(), []byte("001000000000002")) {
		t.Fatalf("updated end boundary included exclusive end record: %s", endBoundary.Body.String())
	}

	emptyWindow := httptest.NewRecorder()
	handler.ServeHTTP(emptyWindow, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/updated?start=2026-05-02T00:00:00Z&end=2026-05-02T00:00:00Z", nil))
	if emptyWindow.Code != http.StatusOK {
		t.Fatalf("updated empty-window status = %d body=%s", emptyWindow.Code, emptyWindow.Body.String())
	}
	if !bytes.Contains(emptyWindow.Body.Bytes(), []byte(`"ids":[]`)) {
		t.Fatalf("updated start=end window returned ids: %s", emptyWindow.Body.String())
	}

	trailing := httptest.NewRecorder()
	handler.ServeHTTP(trailing, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/updated/", nil))
	if trailing.Code != http.StatusOK || !bytes.Contains(trailing.Body.Bytes(), []byte("001000000000001")) || !bytes.Contains(trailing.Body.Bytes(), []byte("001000000000002")) || bytes.Contains(trailing.Body.Bytes(), []byte("001000000000003")) {
		t.Fatalf("updated trailing status = %d body=%s", trailing.Code, trailing.Body.String())
	}
}

func TestSObjectDeletedResourceAfterDelete(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"Soft Gone"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID storage.ID `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	del := httptest.NewRecorder()
	handler.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/sobjects/Account/"+string(created.ID), nil))
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d body=%s", del.Code, del.Body.String())
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/deleted/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("deleted status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		EarliestDateAvailable string `json:"earliestDateAvailable"`
		LatestDateCovered     string `json:"latestDateCovered"`
		DeletedRecords        []struct {
			ID          string `json:"id"`
			DeletedDate string `json:"deletedDate"`
		} `json:"deletedRecords"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.EarliestDateAvailable == "" || payload.LatestDateCovered == "" || len(payload.DeletedRecords) != 1 {
		t.Fatalf("deleted payload = %#v body=%s", payload, rec.Body.String())
	}
	if payload.DeletedRecords[0].ID != string(created.ID) || payload.DeletedRecords[0].DeletedDate == "" {
		t.Fatalf("deleted record = %#v body=%s", payload.DeletedRecords[0], rec.Body.String())
	}
}

func TestDeletedPayloadEarliestDateAvailableUsesRetainedDeletionHistory(t *testing.T) {
	object := storage.ObjectState{Records: map[storage.ID]storage.Record{
		"001000000000001": {
			ID:     "001000000000001",
			Object: "Account",
			System: storage.SystemFields{LastModifiedDate: "2026-04-01T00:00:00Z", IsDeleted: true},
		},
		"001000000000002": {
			ID:     "001000000000002",
			Object: "Account",
			System: storage.SystemFields{LastModifiedDate: "2026-05-03T00:00:00Z", IsDeleted: true},
		},
	}}

	payload, err := deletedPayload(object, httptest.NewRequest(http.MethodGet, "/?start=2026-05-02T00:00:00Z&end=2026-05-04T00:00:00Z", nil))
	if err != nil {
		t.Fatal(err)
	}
	if payload.EarliestDateAvailable != "2026-04-01T00:00:00Z" {
		t.Fatalf("earliestDateAvailable = %q, want 2026-04-01T00:00:00Z", payload.EarliestDateAvailable)
	}
	if len(payload.DeletedRecords) != 1 || payload.DeletedRecords[0].ID != "001000000000002" {
		t.Fatalf("deletedRecords = %#v, want only the in-window record", payload.DeletedRecords)
	}
}

func TestSObjectUpdatedDeletedResourceErrorsAndMethods(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/updated", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")

	malformed := httptest.NewRecorder()
	handler.ServeHTTP(malformed, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/updated?start=not-a-date", nil))
	assertSalesforceError(t, malformed, http.StatusBadRequest, "MALFORMED_QUERY", "malformed start date")

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/updated",
		serverTestDataPath + "/sobjects/Account/deleted",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q", path, got)
		}
	}
}

func TestSObjectLayoutMetadataEdges(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/layouts",
		serverTestDataPath + "/sobjects/Account/describe/layouts",
		serverTestDataPath + "/sobjects/Account/describe/approvalLayouts",
		serverTestDataPath + "/sobjects/Account/describe/namedLayouts",
		serverTestDataPath + "/sobjects/Account/namedLayouts/Account%20Layout",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "layout")
	}

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/describe/approvalLayouts",
		serverTestDataPath + "/sobjects/Account/describe/namedLayouts",
		serverTestDataPath + "/sobjects/Account/namedLayouts/Account%20Layout",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q", path, got)
		}
	}

	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Missing__c/describe/approvalLayouts", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")

	unknown = httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/namedLayouts/Account%20Layout", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")
}

func TestSObjectCompactLayoutsStub(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/compactLayouts",
		serverTestDataPath + "/sobjects/Account/describe/compactLayouts",
		serverTestDataPath + "/sobjects/Account/describe/compactLayouts/012000000000001",
	} {
		compact := httptest.NewRecorder()
		handler.ServeHTTP(compact, httptest.NewRequest(http.MethodGet, path, nil))
		if compact.Code != http.StatusOK {
			t.Fatalf("%s compact status = %d body=%s", path, compact.Code, compact.Body.String())
		}
		var payload struct {
			ObjectType             string           `json:"objectType"`
			CompactLayouts         []map[string]any `json:"compactLayouts"`
			DefaultCompactLayoutID *string          `json:"defaultCompactLayoutId"`
			Message                string           `json:"message"`
		}
		if err := json.Unmarshal(compact.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.ObjectType != "Account" || len(payload.CompactLayouts) != 0 || payload.DefaultCompactLayoutID != nil || !strings.Contains(payload.Message, "empty local stub") {
			t.Fatalf("%s compact payload = %#v", path, payload)
		}
	}

	method := httptest.NewRecorder()
	handler.ServeHTTP(method, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account/describe/compactLayouts/012000000000001", nil))
	assertSalesforceError(t, method, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got := method.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("Allow = %q, want %q", got, http.MethodGet)
	}

	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/describe/compactLayouts", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")

	unknown = httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/describe/compactLayouts/012000000000001", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")
}

func TestSObjectCompactLayoutDescribeMethodBoundary(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/describe/compactLayouts",
		serverTestDataPath + "/sobjects/Account/describe/compactLayouts/012000000000001",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q, want %q", path, got, http.MethodGet)
		}
	}
}

func TestAdvertisedSObjectURLStubs(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["Type"] = storage.Field{
		APIName: "Type",
		Type:    storage.FieldPicklist,
		PicklistValues: []storage.PicklistValue{
			{Value: "Prospect", Label: "Prospect", Default: true, Active: true},
			{Value: "Customer", Label: "Customer", Active: true},
		},
	}
	account.Definition.Fields["Active__c"] = storage.Field{APIName: "Active__c", Type: storage.FieldBoolean, DefaultValue: "true"}
	org.Objects["Account"] = account
	handler := New(&org)

	defaults := httptest.NewRecorder()
	handler.ServeHTTP(defaults, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/defaultValues?fields=Type,Active__c,Name", nil))
	if defaults.Code != http.StatusOK {
		t.Fatalf("default values status = %d body=%s", defaults.Code, defaults.Body.String())
	}
	var defaultsPayload struct {
		ObjectType    string         `json:"objectType"`
		DefaultValues map[string]any `json:"defaultValues"`
	}
	if err := json.Unmarshal(defaults.Body.Bytes(), &defaultsPayload); err != nil {
		t.Fatal(err)
	}
	if defaultsPayload.ObjectType != "Account" || defaultsPayload.DefaultValues["Type"] != "Prospect" || defaultsPayload.DefaultValues["Active__c"] != true {
		t.Fatalf("default values payload = %#v raw=%s", defaultsPayload, defaults.Body.String())
	}
	if _, ok := defaultsPayload.DefaultValues["Name"]; ok {
		t.Fatalf("default values should not include fields without defaults: %#v", defaultsPayload.DefaultValues)
	}

	postDefaultValues := httptest.NewRecorder()
	handler.ServeHTTP(postDefaultValues, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account/defaultValues", nil))
	assertSalesforceError(t, postDefaultValues, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got := postDefaultValues.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("Allow = %q, want %q", got, http.MethodGet)
	}

	rowTemplate := httptest.NewRecorder()
	handler.ServeHTTP(rowTemplate, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/%7BID%7D", nil))
	assertSalesforceError(t, rowTemplate, http.StatusBadRequest, "MALFORMED_ID", "rowTemplate placeholder")
}

func TestSObjectQuickActionRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/quickActions",
		serverTestDataPath + "/sobjects/Account/quickActions/NewTask",
		serverTestDataPath + "/sobjects/Account/quickActions/NewTask/defaultValues",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "quick action metadata")
	}

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/quickActions",
		serverTestDataPath + "/sobjects/Account/quickActions/NewTask",
		serverTestDataPath + "/sobjects/Account/quickActions/NewTask/defaultValues",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q, want %q", path, got, http.MethodGet)
		}
	}

	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/quickActions", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")
}

func TestSObjectListViewRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	collection := httptest.NewRecorder()
	handler.ServeHTTP(collection, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/listviews", nil))
	if collection.Code != http.StatusOK {
		t.Fatalf("listviews collection status = %d body=%s", collection.Code, collection.Body.String())
	}
	var payload struct {
		Done      bool             `json:"done"`
		Size      int              `json:"size"`
		Listviews []map[string]any `json:"listviews"`
		Object    string           `json:"objectType"`
		URL       string           `json:"url"`
		Message   string           `json:"message"`
	}
	if err := json.Unmarshal(collection.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Done || payload.Size != 0 || len(payload.Listviews) != 0 || payload.Object != "Account" || payload.URL != serverTestDataPath+"/sobjects/Account/listviews" || !strings.Contains(payload.Message, "empty local stub") {
		t.Fatalf("listviews payload = %#v", payload)
	}

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/listviews/00B000000000001/describe",
		serverTestDataPath + "/sobjects/Account/listviews/00B000000000001/results",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "list view describe and result execution")
	}

	for _, path := range []string{
		serverTestDataPath + "/sobjects/Account/listviews",
		serverTestDataPath + "/sobjects/Account/listviews/00B000000000001/describe",
		serverTestDataPath + "/sobjects/Account/listviews/00B000000000001/results",
	} {
		method := httptest.NewRecorder()
		handler.ServeHTTP(method, httptest.NewRequest(http.MethodPost, path, nil))
		assertSalesforceError(t, method, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		if got := method.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q, want %q", path, got, http.MethodGet)
		}
	}

	unknown := httptest.NewRecorder()
	handler.ServeHTTP(unknown, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Missing__c/listviews", nil))
	assertSalesforceError(t, unknown, http.StatusNotFound, "NOT_FOUND", "unknown object")
}

func TestSObjectListViewsLayoutsAndCompactLayoutsFromSource(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Trail Account")
	handler := NewWithSource(&org, testSourceMetadata(t))

	collection := httptest.NewRecorder()
	handler.ServeHTTP(collection, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/listviews", nil))
	if collection.Code != http.StatusOK || !bytes.Contains(collection.Body.Bytes(), []byte(`"developerName":"AllAccounts"`)) || !bytes.Contains(collection.Body.Bytes(), []byte(`"size":1`)) {
		t.Fatalf("listviews collection status=%d body=%s", collection.Code, collection.Body.String())
	}

	describe := httptest.NewRecorder()
	handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/listviews/00B000000000001/describe", nil))
	if describe.Code != http.StatusOK || !bytes.Contains(describe.Body.Bytes(), []byte(`"query":"SELECT Id, Name FROM Account ORDER BY Id ASC NULLS FIRST"`)) {
		t.Fatalf("listview describe status=%d body=%s", describe.Code, describe.Body.String())
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/listviews/00B000000000001/results", nil))
	if results.Code != http.StatusOK || !bytes.Contains(results.Body.Bytes(), []byte(`Trail Account`)) || !bytes.Contains(results.Body.Bytes(), []byte(`"listViewId":"00B000000000001"`)) {
		t.Fatalf("listview results status=%d body=%s", results.Code, results.Body.String())
	}

	compact := httptest.NewRecorder()
	handler.ServeHTTP(compact, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/describe/compactLayouts", nil))
	if compact.Code != http.StatusOK || !bytes.Contains(compact.Body.Bytes(), []byte(`"defaultCompactLayoutId":"0CL000000000001"`)) || !bytes.Contains(compact.Body.Bytes(), []byte(`"fields":["Name"]`)) {
		t.Fatalf("compact status=%d body=%s", compact.Code, compact.Body.String())
	}

	layouts := httptest.NewRecorder()
	handler.ServeHTTP(layouts, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/describe/layouts", nil))
	if layouts.Code != http.StatusOK || !bytes.Contains(layouts.Body.Bytes(), []byte(`Account-Account Layout`)) || !bytes.Contains(layouts.Body.Bytes(), []byte(`"heading":"Account Information"`)) || !bytes.Contains(layouts.Body.Bytes(), []byte(`"componentType":"Field"`)) {
		t.Fatalf("layouts status=%d body=%s", layouts.Code, layouts.Body.String())
	}
	named := httptest.NewRecorder()
	handler.ServeHTTP(named, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/namedLayouts/Account-Account%20Layout", nil))
	if named.Code != http.StatusOK || !bytes.Contains(named.Body.Bytes(), []byte(`"name":"Account-Account Layout"`)) || !bytes.Contains(named.Body.Bytes(), []byte(`"fieldApiName":"Name"`)) || !bytes.Contains(named.Body.Bytes(), []byte(`"uiBehavior":"Required"`)) {
		t.Fatalf("named layout status=%d body=%s", named.Code, named.Body.String())
	}
}

func TestDescribeEndpoints(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/services/data", nil))
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte(`"url":"`+serverTestDataPath+`"`)) {
		t.Fatalf("versions status = %d body=%s", list.Code, list.Body.String())
	}

	sobjects := httptest.NewRecorder()
	handler.ServeHTTP(sobjects, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects", nil))
	if sobjects.Code != http.StatusOK || !bytes.Contains(sobjects.Body.Bytes(), []byte(`"Account"`)) {
		t.Fatalf("sobjects status = %d body=%s", sobjects.Code, sobjects.Body.String())
	}
}

func TestDiscoveryIdentityAndUserInfoRejectUnsupportedMethods(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "version-discovery-post", method: http.MethodPost, path: "/services/data"},
		{name: "resource-discovery-post", method: http.MethodPost, path: serverTestDataPath},
		{name: "identity-post", method: http.MethodPost, path: "/id/00D000000000mH2/005000000000001"},
		{name: "userinfo-post", method: http.MethodPost, path: "/services/oauth2/userinfo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			if got := rec.Header().Get("Allow"); got != http.MethodGet {
				t.Fatalf("Allow = %q, want %q", got, http.MethodGet)
			}
		})
	}
}

func TestSOAPAndBulkV1RoutesReachProtocolSeams(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, tc := range []struct {
		name string
		path string
		want string
	}{
		{name: "soap", path: "/services/Soap/u/65.0", want: "unknown SOAP method"},
		{name: "bulk v1", path: "/services/async/65.0/job", want: "Bulk API v1 routes"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader("")))
			if tc.name == "soap" {
				if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), tc.want) {
					t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
				}
				return
			}
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", tc.want)
		})
	}
}

func TestSObjectResourceShape(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("object resource status = %d body=%s", rec.Code, rec.Body.String())
	}

	var payload struct {
		ObjectDescribe struct {
			Name      string            `json:"name"`
			Label     string            `json:"label"`
			KeyPrefix string            `json:"keyPrefix"`
			Custom    bool              `json:"custom"`
			URLs      map[string]string `json:"urls"`
		} `json:"objectDescribe"`
		RecentItems []map[string]any `json:"recentItems"`
		Fields      any              `json:"fields"`
		Records     any              `json:"records"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	describe := payload.ObjectDescribe
	if describe.Name != "Account" || describe.Label != "Account" || describe.KeyPrefix != "001" || describe.Custom {
		t.Fatalf("object identity payload = %#v", payload)
	}
	if payload.RecentItems == nil {
		t.Fatal("recentItems must be an array")
	}
	wantURLs := map[string]string{
		"rowTemplate":     serverTestDataPath + "/sobjects/Account/{ID}",
		"defaultValues":   serverTestDataPath + "/sobjects/Account/defaultValues?recordTypeId&fields",
		"describe":        serverTestDataPath + "/sobjects/Account/describe",
		"recent":          serverTestDataPath + "/sobjects/Account/recent",
		"updated":         serverTestDataPath + "/sobjects/Account/updated",
		"deleted":         serverTestDataPath + "/sobjects/Account/deleted",
		"items":           serverTestDataPath + "/sobjects/Account",
		"layouts":         serverTestDataPath + "/sobjects/Account/describe/layouts",
		"approvalLayouts": serverTestDataPath + "/sobjects/Account/describe/approvalLayouts",
		"compactLayouts":  serverTestDataPath + "/sobjects/Account/compactLayouts",
		"namedLayouts":    serverTestDataPath + "/sobjects/Account/namedLayouts/{LAYOUT_NAME}",
		"quickActions":    serverTestDataPath + "/sobjects/Account/quickActions",
		"listviews":       serverTestDataPath + "/sobjects/Account/listviews",
	}
	for name, url := range wantURLs {
		if describe.URLs[name] != url {
			t.Fatalf("urls[%s] = %q, want %q; payload=%#v", name, describe.URLs[name], url, payload)
		}
	}
	if payload.Fields != nil || payload.Records != nil {
		t.Fatalf("object resource leaked internal fields/records: %#v", payload)
	}
}

func TestSObjectDescribePayloadIncludesCommonMetadataShape(t *testing.T) {
	org := testOrg()
	account := org.Objects["Account"]
	account.Definition.EnableSearch = true
	account.Definition.Label = "Account"
	account.Definition.PluralLabel = "Accounts"
	account.Definition.Fields["Id"] = storage.Field{APIName: "Id", Label: "Account ID", Type: storage.FieldID, Required: true}
	account.Definition.Fields["Name"] = storage.Field{APIName: "Name", Label: "Account Name", Type: storage.FieldString, Required: true}
	account.Definition.Fields["External_Id__c"] = storage.Field{APIName: "External_Id__c", Label: "External ID", Type: storage.FieldString, ExternalID: true, Unique: true}
	account.Definition.Fields["Rating"] = storage.Field{
		APIName: "Rating",
		Label:   "Rating",
		Type:    storage.FieldPicklist,
		PicklistValues: []storage.PicklistValue{
			{Value: "Hot", Label: "Hot Label", Active: true, Default: true},
			{Value: "Cold", Active: false},
		},
	}
	account.Definition.RecordTypes = []storage.RecordTypeInfo{{ID: "012000000000001", DeveloperName: "Business", Name: "Business Account", Active: true, Available: true, Default: true}}
	org.Objects["Account"] = account
	org.Objects["Contact"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   "Contact",
			Label:     "Contact",
			KeyPrefix: "003",
			Fields: map[string]storage.Field{
				"AccountId": {APIName: "AccountId", Label: "Account ID", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
				"LastName":  {APIName: "LastName", Label: "Last Name", Type: storage.FieldString, Required: true},
			},
			Relations: []storage.Relationship{{
				Field:              "AccountId",
				ParentObjects:      []string{"Account"},
				ParentRelationship: "Account",
				ChildRelationship:  "Contacts",
				CascadeDelete:      true,
			}},
		},
		Records: map[storage.ID]storage.Record{},
	}
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/describe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("describe status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Name               string           `json:"name"`
		Label              string           `json:"label"`
		LabelPlural        string           `json:"labelPlural"`
		Custom             bool             `json:"custom"`
		KeyPrefix          string           `json:"keyPrefix"`
		Searchable         bool             `json:"searchable"`
		Queryable          bool             `json:"queryable"`
		Createable         bool             `json:"createable"`
		Updateable         bool             `json:"updateable"`
		Deletable          bool             `json:"deletable"`
		Fields             []map[string]any `json:"fields"`
		RecordTypeInfos    []map[string]any `json:"recordTypeInfos"`
		ChildRelationships []map[string]any `json:"childRelationships"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Name != "Account" || payload.Label != "Account" || payload.LabelPlural != "Accounts" || payload.Custom || payload.KeyPrefix != "001" {
		t.Fatalf("object describe identity = %#v", payload)
	}
	if !payload.Searchable || !payload.Queryable || !payload.Createable || !payload.Updateable || !payload.Deletable {
		t.Fatalf("object flags = %#v", payload)
	}
	if len(payload.RecordTypeInfos) != 1 || payload.RecordTypeInfos[0]["recordTypeId"] != "012000000000001" || payload.RecordTypeInfos[0]["defaultRecordTypeMapping"] != true {
		t.Fatalf("recordTypeInfos = %#v", payload.RecordTypeInfos)
	}
	if len(payload.ChildRelationships) != 1 || payload.ChildRelationships[0]["childSObject"] != "Contact" || payload.ChildRelationships[0]["field"] != "AccountId" || payload.ChildRelationships[0]["relationshipName"] != "Contacts" || payload.ChildRelationships[0]["cascadeDelete"] != true {
		t.Fatalf("childRelationships = %#v", payload.ChildRelationships)
	}

	fieldByName := func(name string) map[string]any {
		t.Helper()
		for _, field := range payload.Fields {
			if field["name"] == name {
				return field
			}
		}
		t.Fatalf("missing field %s in %#v", name, payload.Fields)
		return nil
	}
	id := fieldByName("Id")
	// NATIVE describe_rest_list_view/account.tsv, Account.Id at APIs 50, 62, 65, 67 and 68.
	if id["label"] != "Account ID" || id["type"] != "id" || id["nillable"] != false || id["createable"] != false || id["updateable"] != false || id["idLookup"] != true {
		t.Fatalf("Id field = %#v", id)
	}
	name := fieldByName("Name")
	if name["label"] != "Account Name" || name["nillable"] != false || name["createable"] != true || name["filterable"] != true || name["sortable"] != true {
		t.Fatalf("Name field = %#v", name)
	}
	external := fieldByName("External_Id__c")
	if external["externalId"] != true || external["unique"] != true || external["idLookup"] != true {
		t.Fatalf("external id field = %#v", external)
	}
	rating := fieldByName("Rating")
	values, ok := rating["picklistValues"].([]any)
	if !ok || len(values) != 2 {
		t.Fatalf("Rating picklistValues = %#v", rating["picklistValues"])
	}
	hot, ok := values[0].(map[string]any)
	if !ok || hot["value"] != "Hot" || hot["label"] != "Hot Label" || hot["active"] != true || hot["defaultValue"] != true {
		t.Fatalf("hot picklist value = %#v", values[0])
	}
	cold, ok := values[1].(map[string]any)
	if !ok || cold["value"] != "Cold" || cold["label"] != "Cold" || cold["active"] != false || cold["defaultValue"] != false {
		t.Fatalf("cold picklist value = %#v", values[1])
	}
}

func TestDescribePayloadSearchabilityUsesObjectDefinition(t *testing.T) {
	account, ok := storage.StandardObjectDefinition("Account")
	if !ok {
		t.Fatal("Account standard definition missing")
	}

	for _, tc := range []struct {
		name       string
		definition storage.ObjectDefinition
		want       bool
	}{
		{name: "default custom object", definition: storage.ObjectDefinition{APIName: "Default__c"}, want: false},
		{name: "enabled custom object", definition: storage.ObjectDefinition{APIName: "Enabled__c", EnableSearch: true}, want: true},
		{name: "Account", definition: account, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			searchable, ok := describePayload(tc.definition, nil)["searchable"].(bool)
			if !ok {
				t.Fatalf("searchable payload value has wrong type: %#v", describePayload(tc.definition, nil)["searchable"])
			}
			if searchable != tc.want {
				t.Fatalf("searchable = %v, want %v", searchable, tc.want)
			}
		})
	}
}

func TestRequestedAPIVersionAppearsInSObjectURLs(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	addAccountForTest(&org, "001000000000002", "Beta")
	addAccountForTest(&org, "001000000000003", "Gamma")
	handler := New(&org)

	sobjects := httptest.NewRecorder()
	handler.ServeHTTP(sobjects, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects", nil))
	if sobjects.Code != http.StatusOK {
		t.Fatalf("sobjects status = %d body=%s", sobjects.Code, sobjects.Body.String())
	}
	if !bytes.Contains(sobjects.Body.Bytes(), []byte(serverAlternateDataPath+"/sobjects/Account")) || bytes.Contains(sobjects.Body.Bytes(), []byte(serverTestDataPath+"/sobjects/Account")) {
		t.Fatalf("sobjects versioned URLs = %s", sobjects.Body.String())
	}

	object := httptest.NewRecorder()
	handler.ServeHTTP(object, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects/Account", nil))
	if object.Code != http.StatusOK {
		t.Fatalf("object status = %d body=%s", object.Code, object.Body.String())
	}
	var objectPayload struct {
		ObjectDescribe struct {
			URLs map[string]string `json:"urls"`
		} `json:"objectDescribe"`
		RecentItems []map[string]any `json:"recentItems"`
	}
	if err := json.Unmarshal(object.Body.Bytes(), &objectPayload); err != nil {
		t.Fatal(err)
	}
	if objectPayload.ObjectDescribe.URLs["describe"] != serverAlternateDataPath+"/sobjects/Account/describe" ||
		objectPayload.ObjectDescribe.URLs["rowTemplate"] != serverAlternateDataPath+"/sobjects/Account/{ID}" {
		t.Fatalf("object versioned URLs = %#v", objectPayload)
	}

	record := httptest.NewRecorder()
	handler.ServeHTTP(record, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects/Account/001000000000001", nil))
	if record.Code != http.StatusOK {
		t.Fatalf("record status = %d body=%s", record.Code, record.Body.String())
	}
	var recordPayload map[string]any
	if err := json.Unmarshal(record.Body.Bytes(), &recordPayload); err != nil {
		t.Fatal(err)
	}
	attrs, ok := recordPayload["attributes"].(map[string]any)
	if !ok || attrs["url"] != serverAlternateDataPath+"/sobjects/Account/001000000000001" {
		t.Fatalf("record attributes = %#v", recordPayload["attributes"])
	}

	recent := httptest.NewRecorder()
	handler.ServeHTTP(recent, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/sobjects/Account/recent", nil))
	if recent.Code != http.StatusOK {
		t.Fatalf("recent status = %d body=%s", recent.Code, recent.Body.String())
	}
	if !bytes.Contains(recent.Body.Bytes(), []byte(serverAlternateDataPath+"/sobjects/Account/001000000000001")) || bytes.Contains(recent.Body.Bytes(), []byte(serverTestDataPath+"/sobjects/Account/001000000000001")) {
		t.Fatalf("recent versioned URLs = %s", recent.Body.String())
	}

	globalRecent := httptest.NewRecorder()
	handler.ServeHTTP(globalRecent, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/recent", nil))
	if globalRecent.Code != http.StatusOK {
		t.Fatalf("global recent status = %d body=%s", globalRecent.Code, globalRecent.Body.String())
	}
	if !bytes.Contains(globalRecent.Body.Bytes(), []byte(serverAlternateDataPath+"/sobjects/Account/001000000000001")) || bytes.Contains(globalRecent.Body.Bytes(), []byte(serverTestDataPath+"/sobjects/Account/001000000000001")) {
		t.Fatalf("global recent versioned URLs = %s", globalRecent.Body.String())
	}

	query := httptest.NewRecorder()
	handler.ServeHTTP(query, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/query?q=SELECT%20Id%20FROM%20Account&batchSize=2", nil))
	if query.Code != http.StatusOK {
		t.Fatalf("query status = %d body=%s", query.Code, query.Body.String())
	}
	var queryPayload struct {
		NextRecordsURL string `json:"nextRecordsUrl"`
	}
	if err := json.Unmarshal(query.Body.Bytes(), &queryPayload); err != nil {
		t.Fatal(err)
	}
	if queryPayload.NextRecordsURL != serverAlternateDataPath+"/query/gladeql000001-2" {
		t.Fatalf("query nextRecordsUrl = %q", queryPayload.NextRecordsURL)
	}
}

func TestResourceDiscoveryIncludesStableServerEndpoints(t *testing.T) {
	for _, dataPath := range []string{serverTestDataPath, serverAlternateDataPath} {
		t.Run(dataPath, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, dataPath, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("discovery status = %d body=%s", rec.Code, rec.Body.String())
			}
			var payload map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			base := dataPath
			want := map[string]string{
				"actions":      base + "/actions",
				"analytics":    base + "/analytics",
				"appMenu":      base + "/appMenu",
				"chatter":      base + "/chatter",
				"composite":    base + "/composite",
				"connect":      base + "/connect",
				"jobs":         base + "/jobs",
				"limits":       base + "/limits",
				"metadata":     base + "/metadata",
				"process":      base + "/process",
				"query":        base + "/query",
				"queryAll":     base + "/queryAll",
				"quickActions": base + "/quickActions",
				"recent":       base + "/recent",
				"search":       base + "/search",
				"sobjects":     base + "/sobjects",
				"support":      base + "/support",
				"tabs":         base + "/tabs",
				"theme":        base + "/theme",
				"tooling":      base + "/tooling",
				"wave":         base + "/wave",
			}
			for name, url := range want {
				if payload[name] != url {
					t.Fatalf("discovery[%s] = %q, want %q; payload=%#v", name, payload[name], url, payload)
				}
			}
		})
	}
}

func TestCompositeTreeCreatesAccountAndChildContact(t *testing.T) {
	org := testOrg()
	addContactChildForCompositeTreeTest(&org)
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/tree/Account", strings.NewReader(`{
  "records": [
    {
      "attributes": {"referenceId": "AccountRef"},
      "Name": "Tree Account",
      "Contacts": {
        "records": [
          {"attributes": {"referenceId": "ContactRef"},"LastName": "Needle"}
        ]
      }
    }
  ]
}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("tree status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasErrors bool `json:"hasErrors"`
		Results   []struct {
			ReferenceID string           `json:"referenceId"`
			ID          string           `json:"id"`
			Errors      []map[string]any `json:"errors"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.HasErrors || len(body.Results) != 2 || body.Results[0].ReferenceID != "AccountRef" || body.Results[1].ReferenceID != "ContactRef" {
		t.Fatalf("tree body = %#v raw=%s", body, rec.Body.String())
	}
	accountID := storage.ID(body.Results[0].ID)
	contactID := storage.ID(body.Results[1].ID)
	contact := org.Objects["Contact"].Records[contactID]
	if contact.Fields["AccountId"].ID != accountID {
		t.Fatalf("contact AccountId = %#v want %s", contact.Fields["AccountId"], accountID)
	}
}

// Contact and User both name an Account by AccountId. The relationship name
// picks Contact every time.
func TestCompositeTreeChildRelationshipWithSharedLookupName(t *testing.T) {
	org := testOrg()
	addContactChildForCompositeTreeTest(&org)
	storage.EnsureStandardObject(&org, "User")
	if _, ok := org.Objects["User"].Definition.Fields["AccountId"]; !ok {
		t.Fatal("User has no AccountId")
	}
	handler := New(&org)
	for i := 0; i < 20; i++ {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/tree/Account", strings.NewReader(
			`{"records":[{"attributes":{"referenceId":"a"},"Name":"Tree","Contacts":{"records":[{"attributes":{"referenceId":"c"},"LastName":"Needle"}]}}]}`)))
		if rec.Code != http.StatusCreated {
			t.Fatalf("tree %d status = %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
}

func TestCompositeTreeCreatesGenericRelationshipChildren(t *testing.T) {
	org := testOrg()
	addOrderChildForCompositeTreeTest(&org)
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/tree/Account", strings.NewReader(`{
  "records": [
    {
      "attributes": {"referenceId": "AccountRef"},
      "Name": "Tree Account",
      "Orders__r": {
        "records": [
          {"attributes": {"referenceId": "OrderRef"},"Name": "Order One"}
        ]
      }
    }
  ]
}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("generic tree status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Results []struct {
			ReferenceID string `json:"referenceId"`
			ID          string `json:"id"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Results) != 2 || body.Results[1].ReferenceID != "OrderRef" {
		t.Fatalf("generic tree body = %#v raw=%s", body, rec.Body.String())
	}
	order := org.Objects["Order__c"].Records[storage.ID(body.Results[1].ID)]
	if order.Fields["Account__c"].ID != storage.ID(body.Results[0].ID) {
		t.Fatalf("order Account__c = %#v want %s", order.Fields["Account__c"], body.Results[0].ID)
	}
}

func TestCompositeTreeAllOrNoneRollsBackWithErrorArrays(t *testing.T) {
	org := testOrg()
	addContactChildForCompositeTreeTest(&org)
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/tree/Account", strings.NewReader(`{
  "records": [
    {
      "attributes": {"referenceId": "AccountRef"},
      "Name": "Tree Account",
      "Contacts": {
        "records": [
          {"attributes": {"referenceId": "ContactRef"},"Email": "missing-last-name@example.test"}
        ]
      }
    }
  ]
}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("rollback status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasErrors bool `json:"hasErrors"`
		Results   []struct {
			ReferenceID string           `json:"referenceId"`
			Success     bool             `json:"success"`
			Errors      []map[string]any `json:"errors"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	// Native nested tree observations at APIs 62.0 and 67.0 report only the failing child.
	if !body.HasErrors || len(body.Results) != 1 || body.Results[0].ReferenceID != "ContactRef" || body.Results[0].Success || len(body.Results[0].Errors) == 0 {
		t.Fatalf("rollback body = %#v raw=%s", body, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("rollback Account records = %d", got)
	}
	if got := len(org.Objects["Contact"].Records); got != 0 {
		t.Fatalf("rollback Contact records = %d", got)
	}
}

func TestCompositeTreeRejectsNestedShapesBeyondLocalMetadata(t *testing.T) {
	org := testOrg()
	addContactChildForCompositeTreeTest(&org)
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/tree/Account", strings.NewReader(`{
  "records": [
    {
      "attributes": {"referenceId": "AccountRef"},
      "Name": "Tree Account",
      "Contacts": {
        "records": [
          {
            "attributes": {"referenceId": "ContactRef"},
            "LastName": "Needle",
            "Cases": {"records": [{"attributes": {"referenceId": "CaseRef"},"Subject": "Nested"}]}
          }
        ]
      }
    }
  ]
}`)))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "nested Composite tree child relationships")
}

func TestCompositeGraphOrchestratesSupportedSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/graph", strings.NewReader(`{
  "graphs": [
    {
      "graphId": "GraphOne",
      "compositeRequest": [
        {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"createAccount","body":{"Name":"Graph Account"}},
        {"method":"GET","url":"`+serverTestDataPath+`/sobjects/Account/@{createAccount.id}","referenceId":"getAccount"}
      ]
    }
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("graph status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Graphs []struct {
			GraphID       string `json:"graphId"`
			IsSuccessful  bool   `json:"isSuccessful"`
			GraphResponse struct {
				CompositeResponse []struct {
					ReferenceID    string         `json:"referenceId"`
					HTTPStatusCode int            `json:"httpStatusCode"`
					Body           map[string]any `json:"body"`
				} `json:"compositeResponse"`
			} `json:"graphResponse"`
		} `json:"graphs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Graphs) != 1 || body.Graphs[0].GraphID != "GraphOne" || !body.Graphs[0].IsSuccessful || len(body.Graphs[0].GraphResponse.CompositeResponse) != 2 {
		t.Fatalf("graph body = %#v raw=%s", body, rec.Body.String())
	}
	if got := body.Graphs[0].GraphResponse.CompositeResponse[1].Body["Name"]; got != "Graph Account" {
		t.Fatalf("graph get Name = %#v body=%s", got, rec.Body.String())
	}
}

func TestCompositeGraphPartialGraphFailureRollsBackFailedGraph(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/graph", strings.NewReader(`{
  "graphs": [
    {
      "graphId": "GoodGraph",
      "compositeRequest": [
        {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"good","body":{"Name":"Good Graph"}}
      ]
    },
    {
      "graphId": "BadGraph",
      "compositeRequest": [
        {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"beforeFailure","body":{"Name":"Rolled Back"}},
        {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"bad","body":{"Description":"Missing name"}}
      ]
    }
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("partial graph status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Graphs []struct {
			GraphID      string `json:"graphId"`
			IsSuccessful bool   `json:"isSuccessful"`
		} `json:"graphs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Graphs) != 2 || !body.Graphs[0].IsSuccessful || body.Graphs[1].IsSuccessful {
		t.Fatalf("partial graph body = %#v raw=%s", body, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
	for _, record := range org.Objects["Account"].Records {
		if value, ok := record.Fields["Name"]; ok && value.String == "Rolled Back" {
			t.Fatalf("failed graph committed record: %#v", record)
		}
	}
}

func TestCompositeGenericRouteFamiliesValidateEnvelopesBeforeUnsupported(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, tc := range []struct {
		name    string
		path    string
		body    string
		message string
	}{
		{
			name:    "generic missing compositeRequest",
			path:    serverTestDataPath + "/composite",
			body:    `{}`,
			message: "compositeRequest is required",
		},
		{
			name:    "generic missing reference id",
			path:    serverTestDataPath + "/composite",
			body:    `{"compositeRequest":[{"method":"GET","url":"` + serverTestDataPath + `/limits"}]}`,
			message: "compositeRequest[0].referenceId is required",
		},
		{
			name:    "batch missing url",
			path:    serverTestDataPath + "/composite/batch",
			body:    `{"batchRequests":[{"method":"GET"}]}`,
			message: "batchRequests[0].url is required",
		},
		{
			name:    "tree missing record reference",
			path:    serverTestDataPath + "/composite/tree/Account",
			body:    `{"records":[{"attributes":{},"Name":"Acme"}]}`,
			message: "records[0].attributes.referenceId is required",
		},
		{
			name:    "tree missing object",
			path:    serverTestDataPath + "/composite/tree",
			body:    `{"records":[{"attributes":{"referenceId":"AccountRef"},"Name":"Acme"}]}`,
			message: "object name is required",
		},
		{
			name:    "graph missing graph id",
			path:    serverTestDataPath + "/composite/graph",
			body:    `{"graphs":[{"compositeRequest":[{"method":"GET","url":"` + serverTestDataPath + `/limits","referenceId":"LimitsRef"}]}]}`,
			message: "graphs[0].graphId is required",
		},
		{
			name:    "graph missing subrequest",
			path:    serverTestDataPath + "/composite/graph",
			body:    `{"graphs":[{"graphId":"GraphOne"}]}`,
			message: "graphs[0].compositeRequest is required",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
			assertSalesforceError(t, rec, http.StatusBadRequest, "REQUIRED_FIELD_MISSING", tc.message)
		})
	}
}

func TestGenericCompositeOrchestratesSupportedRESTSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "allOrNone": true,
  "compositeRequest": [
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"createAccount","body":{"Name":"Composite"}},
    {"method":"GET","url":"`+serverTestDataPath+`/sobjects/Account/@{createAccount.id}","referenceId":"getAccount"},
    {"method":"GET","url":"`+serverTestDataPath+`/query?q=SELECT%20Id,%20Name%20FROM%20Account%20WHERE%20Id%20=%20'@{createAccount.id}'","referenceId":"queryAccount"},
    {"method":"GET","url":"`+serverTestDataPath+`/limits","referenceId":"limits"}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		CompositeResponse []struct {
			Body           map[string]any `json:"body"`
			HTTPStatusCode int            `json:"httpStatusCode"`
			ReferenceID    string         `json:"referenceId"`
		} `json:"compositeResponse"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.CompositeResponse) != 4 {
		t.Fatalf("responses = %#v", body.CompositeResponse)
	}
	if body.CompositeResponse[0].ReferenceID != "createAccount" || body.CompositeResponse[0].HTTPStatusCode != http.StatusCreated {
		t.Fatalf("create response = %#v", body.CompositeResponse[0])
	}
	if got := body.CompositeResponse[1].Body["Name"]; got != "Composite" {
		t.Fatalf("get body Name = %#v body=%#v", got, body.CompositeResponse[1].Body)
	}
	if got := body.CompositeResponse[2].Body["totalSize"]; got != float64(1) {
		t.Fatalf("query totalSize = %#v body=%#v", got, body.CompositeResponse[2].Body)
	}
	if _, ok := body.CompositeResponse[3].Body["DailyApiRequests"]; !ok {
		t.Fatalf("limits body = %#v", body.CompositeResponse[3].Body)
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
}

func TestCompositeBatchOrchestratesSupportedRESTSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/batch", strings.NewReader(`{
  "batchRequests": [
    {"method":"GET","url":"`+serverTestDataPath+`/limits"},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Name":"Batch Local"}},
    {"method":"GET","url":"`+serverTestDataPath+`/query?q=SELECT%20Id,%20Name%20FROM%20Account%20WHERE%20Name%20=%20'Batch%20Local'"}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("batch status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasErrors bool `json:"hasErrors"`
		Results   []struct {
			Result     map[string]any `json:"result"`
			StatusCode int            `json:"statusCode"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.HasErrors {
		t.Fatalf("batch hasErrors = true body=%s", rec.Body.String())
	}
	if len(body.Results) != 3 {
		t.Fatalf("results = %#v", body.Results)
	}
	if _, ok := body.Results[0].Result["DailyApiRequests"]; !ok || body.Results[0].StatusCode != http.StatusOK {
		t.Fatalf("limits response = %#v", body.Results[0])
	}
	if body.Results[1].StatusCode != http.StatusCreated {
		t.Fatalf("create response = %#v", body.Results[1])
	}
	if got := body.Results[2].Result["totalSize"]; got != float64(1) {
		t.Fatalf("query totalSize = %#v body=%#v", got, body.Results[2].Result)
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
}

func TestCompositeBatchPartialFailureCommitsSuccessfulSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/batch", strings.NewReader(`{
  "batchRequests": [
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Name":"Batch Good"}},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Description":"Missing name"}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("batch status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasErrors bool `json:"hasErrors"`
		Results   []struct {
			StatusCode int `json:"statusCode"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.HasErrors {
		t.Fatalf("batch hasErrors = false body=%s", rec.Body.String())
	}
	if len(body.Results) != 2 || body.Results[0].StatusCode != http.StatusCreated || body.Results[1].StatusCode < 400 {
		t.Fatalf("batch results = %#v body=%s", body.Results, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
}

func TestCompositeBatchHaltOnErrorStopsAfterFirstFailure(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/batch", strings.NewReader(`{
  "haltOnError": true,
  "batchRequests": [
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Name":"Batch Before Failure"}},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Description":"Missing name"}},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","body":{"Name":"Should Not Run"}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("batch status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		HasErrors bool `json:"hasErrors"`
		Results   []struct {
			StatusCode int `json:"statusCode"`
		} `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.HasErrors {
		t.Fatalf("batch hasErrors = false body=%s", rec.Body.String())
	}
	if len(body.Results) != 2 || body.Results[0].StatusCode != http.StatusCreated || body.Results[1].StatusCode < 400 {
		t.Fatalf("batch results = %#v body=%s", body.Results, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
	for _, record := range org.Objects["Account"].Records {
		if value, ok := record.Fields["Name"]; ok && value.String == "Should Not Run" {
			t.Fatalf("haltOnError allowed later request to run: %#v", record)
		}
	}
}

func TestCompositeBatchRejectsMoreThanTwentyFiveSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	requests := make([]string, 0, 26)
	for i := 0; i < 26; i++ {
		requests = append(requests, `{"method":"GET","url":"`+serverTestDataPath+`/limits"}`)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/batch", strings.NewReader(`{"batchRequests":[`+strings.Join(requests, ",")+`]}`)))
	assertSalesforceError(t, rec, http.StatusBadRequest, "REQUEST_LIMIT_EXCEEDED", "25 subrequests")
}

func TestCompositeRejectsOversizeBody(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	body := `{"compositeRequest":[{"method":"GET","url":"` + serverTestDataPath + `/limits","referenceId":"` + strings.Repeat("x", maxLocalRequestBodyBytes+1) + `"}]}`
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(body)))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413; body length=%d", rec.Code, rec.Body.Len())
	}
	var errors []salesforceError
	if err := json.Unmarshal(rec.Body.Bytes(), &errors); err != nil {
		t.Fatalf("body is not a Salesforce error array: %v", err)
	}
	if len(errors) != 1 || errors[0].ErrorCode != "REQUEST_LIMIT_EXCEEDED" || !strings.Contains(errors[0].Message, "request body too large") {
		t.Fatalf("errors = %#v", errors)
	}
}

func TestGenericCompositeAllOrNoneRollsBackMutatingSubrequests(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "allOrNone": true,
  "compositeRequest": [
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"good","body":{"Name":"Good"}},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"bad","body":{"Description":"Missing name"}}
  ]
}`)))
	// NATIVE request_values_routes/org.tsv "composite create allOrNone=true"
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "PROCESSING_HALTED") {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("rolled back Account records = %d", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"good"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"bad"`)) {
		t.Fatalf("reference ids missing: %s", rec.Body.String())
	}
}

func TestGenericCompositeAllOrNoneDoesNotLeakQueryLocators(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	addAccountForTest(&org, "001000000000002", "Trail")
	addAccountForTest(&org, "001000000000003", "Local")
	handler := New(&org)

	initial := httptest.NewRecorder()
	handler.ServeHTTP(initial, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account%20ORDER%20BY%20Name&batchSize=1", nil))
	if initial.Code != http.StatusOK {
		t.Fatalf("initial query status = %d body=%s", initial.Code, initial.Body.String())
	}
	if got := len(handler.queryLocators); got != 1 {
		t.Fatalf("initial query locators = %d", got)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "allOrNone": true,
  "compositeRequest": [
    {"method":"GET","url":"`+serverTestDataPath+`/query?q=SELECT%20Id,%20Name%20FROM%20Account%20ORDER%20BY%20Name&batchSize=1","referenceId":"pagedQuery"},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"bad","body":{"Description":"Missing name"}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	// The query answers beside the failed save, but its other pages went with the
	// request. No row shows what Salesforce sends, so the answer has no link.
	if got := len(handler.queryLocators); got != 1 {
		t.Fatalf("rolled back composite leaked query locators = %d", got)
	}
	if body := rec.Body.String(); strings.Contains(body, "nextRecordsUrl") || !strings.Contains(body, `"totalSize":3`) {
		t.Fatalf("composite answer = %s", body)
	}
}

func TestGenericCompositePartialFailureCommitsWithoutAllOrNone(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "compositeRequest": [
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"good","body":{"Name":"Good"}},
    {"method":"POST","url":"`+serverTestDataPath+`/sobjects/Account","referenceId":"bad","body":{"Description":"Missing name"}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
}

func TestGenericCompositeCanCallCompositeSObjectRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "compositeRequest": [
    {"method":"POST","url":"`+serverTestDataPath+`/composite/sobjects","referenceId":"nestedComposite","body":{"records":[{"attributes":{"type":"Account","referenceId":"row"},"Name":"Nested"}]}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("committed Account records = %d", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"nestedComposite"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"row"`)) {
		t.Fatalf("nested composite response = %s", rec.Body.String())
	}
}

func TestGenericCompositeRejectsUnclosedReference(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite", strings.NewReader(`{
  "compositeRequest": [
    {"method":"GET","url":"`+serverTestDataPath+`/limits","referenceId":"limits"},
    {"method":"GET","url":"`+serverTestDataPath+`/sobjects/Account/@{limits.DailyApiRequests","referenceId":"bad"}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"httpStatusCode":400`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`unclosed Composite reference`)) {
		t.Fatalf("unclosed reference response = %s", rec.Body.String())
	}
}

func TestRESTSearchReturnsStableUnsupportedError(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/search?q=FIND%20%7BAcme%7D", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("REST search status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"UNSUPPORTED_FEATURE"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`Search/SOSL is not implemented`)) {
		t.Fatalf("REST search shape = %s", rec.Body.String())
	}
}

func TestRESTSearchRejectsNonGETMethod(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/search?q=FIND%20%7BAcme%7D", strings.NewReader(`{}`)))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("REST search method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("REST search Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("REST search method shape = %s", rec.Body.String())
	}
}

func TestToolingAndBulkJobsDiscoveryRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	tooling := httptest.NewRecorder()
	handler.ServeHTTP(tooling, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/tooling", nil))
	if tooling.Code != http.StatusOK {
		t.Fatalf("tooling discovery status = %d body=%s", tooling.Code, tooling.Body.String())
	}
	var toolingPayload map[string]string
	if err := json.Unmarshal(tooling.Body.Bytes(), &toolingPayload); err != nil {
		t.Fatal(err)
	}
	if toolingPayload["executeAnonymous"] != serverAlternateDataPath+"/tooling/executeAnonymous" || toolingPayload["sobjects"] != serverAlternateDataPath+"/tooling/sobjects" || toolingPayload["runTestsSynchronous"] != serverAlternateDataPath+"/tooling/runTestsSynchronous" {
		t.Fatalf("tooling discovery payload = %#v", toolingPayload)
	}
	toolingPost := httptest.NewRecorder()
	handler.ServeHTTP(toolingPost, httptest.NewRequest(http.MethodPost, serverAlternateDataPath+"/tooling", nil))
	assertSalesforceError(t, toolingPost, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got := toolingPost.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("tooling Allow = %q", got)
	}

	jobs := httptest.NewRecorder()
	handler.ServeHTTP(jobs, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/jobs", nil))
	if jobs.Code != http.StatusOK {
		t.Fatalf("jobs discovery status = %d body=%s", jobs.Code, jobs.Body.String())
	}
	var jobsPayload map[string]string
	if err := json.Unmarshal(jobs.Body.Bytes(), &jobsPayload); err != nil {
		t.Fatal(err)
	}
	if jobsPayload["query"] != serverAlternateDataPath+"/jobs/query" || jobsPayload["ingest"] != serverAlternateDataPath+"/jobs/ingest" {
		t.Fatalf("jobs discovery payload = %#v", jobsPayload)
	}
	jobsPost := httptest.NewRecorder()
	handler.ServeHTTP(jobsPost, httptest.NewRequest(http.MethodPost, serverAlternateDataPath+"/jobs", nil))
	assertSalesforceError(t, jobsPost, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got := jobsPost.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("jobs Allow = %q", got)
	}

	ingestJobs := httptest.NewRecorder()
	handler.ServeHTTP(ingestJobs, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/jobs/ingest", nil))
	if ingestJobs.Code != http.StatusOK {
		t.Fatalf("ingest jobs status = %d body=%s", ingestJobs.Code, ingestJobs.Body.String())
	}
	var ingestPayload map[string]any
	if err := json.Unmarshal(ingestJobs.Body.Bytes(), &ingestPayload); err != nil {
		t.Fatal(err)
	}
	if ingestPayload["done"] != true {
		t.Fatalf("ingest jobs payload = %#v", ingestPayload)
	}
	records, ok := ingestPayload["records"].([]any)
	if !ok || len(records) != 0 {
		t.Fatalf("ingest jobs records = %#v", ingestPayload["records"])
	}
}

func TestToolingCommonRoutesReturnStableUnsupportedErrors(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, tc := range []struct {
		method  string
		path    string
		message string
	}{
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects", message: "Tooling sObject discovery"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexClass/describe", message: "Tooling sObject describe"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexClass", message: "Tooling ApexClass object collection"},
		{method: http.MethodPost, path: serverTestDataPath + "/tooling/sobjects/ApexClass", message: "Tooling ApexClass object collection"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexClass/01p000000000001", message: "Tooling ApexClass object record"},
		{method: http.MethodPatch, path: serverTestDataPath + "/tooling/sobjects/ApexTrigger/01q000000000001", message: "Tooling ApexTrigger object record"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexLog", message: "Tooling ApexLog object collection"},
		{method: http.MethodPost, path: serverTestDataPath + "/tooling/sobjects/TraceFlag", message: "Tooling TraceFlag object collection"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexTestResult/07M000000000001", message: "Tooling ApexTestResult object record"},
		{method: http.MethodPatch, path: serverTestDataPath + "/tooling/sobjects/ContainerAsyncRequest/1dr000000000001", message: "Tooling ContainerAsyncRequest object record"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ContainerMember", message: "Tooling ContainerMember object collection"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexClassMember", message: "Tooling ApexClassMember object collection"},
		{method: http.MethodPatch, path: serverTestDataPath + "/tooling/sobjects/ApexTriggerMember/01q000000000001", message: "Tooling ApexTriggerMember object record"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexTestRunResult", message: "Tooling ApexTestRunResult object collection"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/sobjects/ApexTestSuite/05F000000000001", message: "Tooling ApexTestSuite object record"},
		{method: http.MethodPost, path: serverTestDataPath + "/tooling/runTestsAsynchronous", message: "Tooling runTestsAsynchronous"},
		{method: http.MethodPost, path: serverTestDataPath + "/tooling/runTestsSynchronous", message: "Tooling runTestsSynchronous"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/coverage", message: "Tooling ApexCodeCoverage"},
		{method: http.MethodGet, path: serverTestDataPath + "/tooling/completions", message: "Tooling completions"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("%s %s status = %d body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"UNSUPPORTED_FEATURE"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(tc.message)) {
			t.Fatalf("%s %s unsupported shape = %s", tc.method, tc.path, rec.Body.String())
		}
	}
}

func TestToolingTestOrchestrationStubsValidateBodies(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	queue := httptest.NewRecorder()
	handler.ServeHTTP(queue, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexTestQueueItem", strings.NewReader(`{"ApexClassId":"01p000000000001"}`)))
	assertSalesforceError(t, queue, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Tooling ApexTestQueueItem object collection")

	missingClass := httptest.NewRecorder()
	handler.ServeHTTP(missingClass, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexTestQueueItem", strings.NewReader(`{}`)))
	assertSalesforceError(t, missingClass, http.StatusBadRequest, "REQUIRED_FIELD_MISSING", "ApexTestQueueItem.ApexClassId is required")

	malformedQueue := httptest.NewRecorder()
	handler.ServeHTTP(malformedQueue, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexTestQueueItem", strings.NewReader(`{"ApexClassId":`)))
	assertSalesforceError(t, malformedQueue, http.StatusBadRequest, "JSON_PARSER_ERROR", "unexpected EOF")

	runTests := httptest.NewRecorder()
	handler.ServeHTTP(runTests, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/runTestsAsynchronous", strings.NewReader(`{"tests":[{"classId":"01p000000000001","testMethods":["testOne"]}]}`)))
	assertSalesforceError(t, runTests, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Tooling runTestsAsynchronous")

	malformedRunTests := httptest.NewRecorder()
	handler.ServeHTTP(malformedRunTests, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/runTestsSynchronous", strings.NewReader(`{"tests":`)))
	assertSalesforceError(t, malformedRunTests, http.StatusBadRequest, "JSON_PARSER_ERROR", "unexpected EOF")
}

func TestToolingDeployChainMemberStubsValidateBodies(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	member := httptest.NewRecorder()
	handler.ServeHTTP(member, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexClassMember", strings.NewReader(`{"MetadataContainerId":"1dc000000000001","ContentEntityId":"01p000000000001","Body":"public class LocalClass {}"}`)))
	assertSalesforceError(t, member, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Tooling ApexClassMember object collection")

	missingContainer := httptest.NewRecorder()
	handler.ServeHTTP(missingContainer, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ContainerMember", strings.NewReader(`{"ContentEntityId":"01p000000000001"}`)))
	assertSalesforceError(t, missingContainer, http.StatusBadRequest, "REQUIRED_FIELD_MISSING", "ContainerMember.MetadataContainerId is required")

	malformedMember := httptest.NewRecorder()
	handler.ServeHTTP(malformedMember, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexTriggerMember", strings.NewReader(`{"MetadataContainerId":`)))
	assertSalesforceError(t, malformedMember, http.StatusBadRequest, "JSON_PARSER_ERROR", "unexpected EOF")

	record := httptest.NewRecorder()
	handler.ServeHTTP(record, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/tooling/sobjects/ApexPageMember/066000000000001", strings.NewReader(`{"Body":"<apex:page/>"}`)))
	assertSalesforceError(t, record, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Tooling ApexPageMember object record")
}

func TestToolingQueryReadsLocalSourceMetadata(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	for _, tc := range []struct{ base, route string }{
		{serverTestDataPath, "query"},
		{"/services/data/v68.0", "queryAll"},
	} {
		path := tc.base + "/tooling/" + tc.route + "?q=SELECT%20Id,%20Name,%20Body%20FROM%20ApexClass%20WHERE%20Name%20=%20'LocalOne'"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if strings.Contains(path, "/tooling/queryAll?") {
			assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
			continue
		}
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"totalSize":1`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`LocalOne`)) {
			t.Fatalf("%s body = %s", path, rec.Body.String())
		}
		var payload struct {
			Records []map[string]any `json:"records"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		if len(payload.Records) != 1 || payload.Records[0]["Name"] != "LocalOne" || !strings.Contains(fmt.Sprint(payload.Records[0]["Body"]), "public class LocalOne") {
			t.Fatalf("%s records = %#v", path, payload.Records)
		}
		assertQueryRecordShape(t, payload.Records[0], "ApexClass", "01p000000000001", tc.base+"/tooling/sobjects/ApexClass/01p000000000001")
	}
}

func TestToolingQueryReadsVirtualSchemaMetadata(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "Contact")
	handler := New(&org)

	tests := []struct {
		name     string
		query    string
		contains []string
	}{
		{
			name:  "entity-definition",
			query: "SELECT Id, QualifiedApiName, Label FROM EntityDefinition WHERE QualifiedApiName = 'Account'",
			contains: []string{
				`"totalSize":1`,
				`"QualifiedApiName":"Account"`,
				`"Label":"Account"`,
			},
		},
		{
			name:  "entity-particle",
			query: "SELECT Id, QualifiedApiName, DataType FROM EntityParticle WHERE EntityDefinitionId = 'Account' AND QualifiedApiName = 'Name'",
			contains: []string{
				`"totalSize":1`,
				`"QualifiedApiName":"Name"`,
				`"DataType":"STRING"`,
			},
		},
		{
			name:  "field-definition",
			query: "SELECT Id, QualifiedApiName, DataType FROM FieldDefinition WHERE EntityDefinitionId = 'Account' AND QualifiedApiName = 'Name'",
			contains: []string{
				`"totalSize":1`,
				`"QualifiedApiName":"Name"`,
				`"DataType":"STRING"`,
			},
		},
		{
			name:  "relationship-domain",
			query: "SELECT Id, ParentSobjectId, ChildSobjectId, FieldId, RelationshipName FROM RelationshipDomain WHERE ParentSobjectId = 'Account' AND ChildSobjectId = 'Contact'",
			contains: []string{
				`"totalSize":1`,
				`"ParentSobjectId":"Account"`,
				`"ChildSobjectId":"Contact"`,
				`"FieldId":"Contact.AccountId"`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			path := serverTestDataPath + "/tooling/query?q=" + url.QueryEscape(tc.query)
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
			for _, want := range tc.contains {
				if !bytes.Contains(rec.Body.Bytes(), []byte(want)) {
					t.Fatalf("body missing %q: %s", want, rec.Body.String())
				}
			}
		})
	}
}

func TestToolingFieldDefinitionContinuationAtAPI62(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	h := New(&org)
	t.Cleanup(func() { h.Close() })

	const query = "SELECT QualifiedApiName, DataType FROM FieldDefinition WHERE EntityDefinition.QualifiedApiName = 'FinanceTransaction' AND QualifiedApiName IN ('CreationMode', 'EffectiveDate', 'TotalAmountWithTax') ORDER BY QualifiedApiName"
	const prefix = "/services/data/v62.0/tooling/query/"
	next := restQueryPath("62.0", "tooling/query", query) + "&batchSize=1"
	for i, want := range []struct{ QualifiedApiName, DataType string }{
		{"CreationMode", "Picklist"},
		{"EffectiveDate", "Date/Time"},
		{"TotalAmountWithTax", "Currency(16, 2)"},
	} {
		rec := restQueryRequest(h, next, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("page %d: HTTP %d: %s", i+1, rec.Code, rec.Body)
		}
		var page struct {
			TotalSize      int
			Done           bool
			Records        []struct{ QualifiedApiName, DataType string }
			NextRecordsURL string
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if page.TotalSize != 3 || len(page.Records) != 1 || page.Records[0] != want {
			t.Fatalf("page %d = %+v, want one of three fields: %+v", i+1, page, want)
		}
		if page.Done != (i == 2) || (page.Done && page.NextRecordsURL != "") || (!page.Done && !strings.HasPrefix(page.NextRecordsURL, prefix)) {
			t.Fatalf("page %d: done=%v next=%q", i+1, page.Done, page.NextRecordsURL)
		}
		next = page.NextRecordsURL
	}

	newer := restQueryPath("67.0", "tooling/query", query) + "&batchSize=1"
	issued := restLocatorPage(t, restQueryRequest(h, newer, ""), 3, 1, false)
	replayed := strings.Replace(issued, "/v67.0/", "/v62.0/", 1) + "?q=" + url.QueryEscape(query)
	rec := restQueryRequest(h, replayed, "")
	assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unsupported API version v62.0")
}

func TestToolingSObjectDiscoveryDescribeAndRecordRead(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	discovery := httptest.NewRecorder()
	handler.ServeHTTP(discovery, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/sobjects", nil))
	if discovery.Code != http.StatusOK || !bytes.Contains(discovery.Body.Bytes(), []byte(`"name":"ApexClass"`)) {
		t.Fatalf("tooling sobjects status=%d body=%s", discovery.Code, discovery.Body.String())
	}

	describe := httptest.NewRecorder()
	handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/sobjects/ApexClass/describe", nil))
	if describe.Code != http.StatusOK || !bytes.Contains(describe.Body.Bytes(), []byte(`"createable":false`)) || !bytes.Contains(describe.Body.Bytes(), []byte(`"name":"Body"`)) {
		t.Fatalf("tooling describe status=%d body=%s", describe.Code, describe.Body.String())
	}

	record := httptest.NewRecorder()
	handler.ServeHTTP(record, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/sobjects/ApexClass/01p000000000001", nil))
	if record.Code != http.StatusOK || !bytes.Contains(record.Body.Bytes(), []byte(`LocalOne`)) {
		t.Fatalf("tooling record status=%d body=%s", record.Code, record.Body.String())
	}

	write := httptest.NewRecorder()
	handler.ServeHTTP(write, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/tooling/sobjects/ApexClass/01p000000000001", strings.NewReader(`{"Body":"changed"}`)))
	assertSalesforceError(t, write, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
}

func TestToolingQueryUnsupportedWithoutLocalModel(t *testing.T) {
	for _, endpoint := range []string{serverTestDataPath + "/tooling/query", "/services/data/v68.0/tooling/query", "/services/data/v65.0/tooling/queryAll", "/services/data/v68.0/tooling/queryAll"} {
		t.Run(endpoint, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, endpoint+"?q=SELECT%20Id%20FROM%20TraceFlag&batchSize=1", nil))
			if strings.HasSuffix(endpoint, "/queryAll") {
				// NATIVE route absent internal/apextest/testdata/conformance/g2p_tooling/org.tsv:153 tooling/queryAll 65.0
				assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
				assertRESTRejectionMessage(t, rec, strings.TrimPrefix(strings.Split(endpoint, "/")[3], "v"), "The requested resource does not exist")
				return
			}
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Tooling query for TraceFlag")
		})
	}
}

func TestToolingSearchReturnsStableUnsupportedError(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/search?q=FIND%20%7BAcme%7D", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("tooling search status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"UNSUPPORTED_FEATURE"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`Tooling search is not implemented`)) {
		t.Fatalf("tooling search shape = %s", rec.Body.String())
	}
}

func TestToolingUnknownRouteStillReturnsNotFound(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{
		serverTestDataPath + "/tooling/not-a-real-route",
		serverTestDataPath + "/tooling/sobjects/NoSuchToolingObject",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s unknown tooling status = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"NOT_FOUND"`)) {
			t.Fatalf("%s unknown tooling shape = %s", path, rec.Body.String())
		}
	}
}

func TestToolingCommonRoutesMethodHandling(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "tooling completions", path: serverTestDataPath + "/tooling/completions"},
		{name: "tooling queryAll", path: "/services/data/v68.0/tooling/queryAll"},
		{name: "tooling search", path: serverTestDataPath + "/tooling/search"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tc.path, nil))
		if tc.name == "tooling queryAll" {
			assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist")
			continue
		}
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s method status = %d body=%s", tc.name, rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s Allow = %q", tc.name, got)
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
			t.Fatalf("%s method shape = %s", tc.name, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, serverTestDataPath+"/tooling/sobjects/ApexClass/01p000000000001", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("tooling metadata record method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != "GET, PATCH, DELETE" {
		t.Fatalf("tooling metadata record Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("tooling metadata record method shape = %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, serverTestDataPath+"/tooling/sobjects/ApexLog", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("tooling ApexLog collection method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("tooling ApexLog collection Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("tooling ApexLog collection method shape = %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/sobjects/ApexTestResult", strings.NewReader(`{}`)))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("tooling ApexTestResult collection method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("tooling ApexTestResult collection Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("tooling ApexTestResult collection method shape = %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/tooling/sobjects/ApexTestResult/07M000000000001", strings.NewReader(`{}`)))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("tooling ApexTestResult record method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("tooling ApexTestResult record Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("tooling ApexTestResult record method shape = %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/runTestsSynchronous", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("tooling runTestsSynchronous method status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Fatalf("tooling runTestsSynchronous Allow = %q", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
		t.Fatalf("tooling runTestsSynchronous method shape = %s", rec.Body.String())
	}
}

func TestBulkAPIJobsReturnStableErrors(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, tc := range []struct {
		method  string
		path    string
		status  int
		code    string
		message string
	}{
		{http.MethodGet, serverTestDataPath + "/jobs/query", http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Bulk API v2 query jobs"},
		{http.MethodPost, serverTestDataPath + "/jobs/ingest", http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Bulk API v2 ingest jobs"},
		{http.MethodGet, serverTestDataPath + "/jobs/ingest/750000000000001", http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist"},
		{http.MethodPatch, serverTestDataPath + "/jobs/ingest/750000000000001", http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist"},
		{http.MethodDelete, serverTestDataPath + "/jobs/ingest/750000000000001", http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist"},
		{http.MethodPut, serverTestDataPath + "/jobs/ingest/750000000000001/batches", http.StatusNotFound, "NOT_FOUND", "The requested resource does not exist"},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`)))
			assertSalesforceError(t, rec, tc.status, tc.code, tc.message)
		})
	}
}

func TestBulkAPIQueryJobLifecycleReturnsLocalCSVResults(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	addAccountForTest(&org, "001000000000002", "Trail")
	handler := New(&org)

	queryText := "SELECT Id, Name FROM Account ORDER BY Name"
	createBody := fmt.Sprintf(`{"operation":"query","query":%q}`, queryText)
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/jobs/query", strings.NewReader(createBody)))
	if create.Code != http.StatusOK {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID                     string `json:"id"`
		Operation              string `json:"operation"`
		State                  string `json:"state"`
		Query                  string `json:"query"`
		NumberRecordsProcessed int    `json:"numberRecordsProcessed"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "750000000000001" || created.Operation != "query" || created.State != "UploadComplete" || created.Query != "" || created.NumberRecordsProcessed != 0 {
		t.Fatalf("created job = %#v", created)
	}

	getJob := httptest.NewRecorder()
	handler.ServeHTTP(getJob, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID, nil))
	if getJob.Code != http.StatusOK {
		t.Fatalf("get job status = %d body=%s", getJob.Code, getJob.Body.String())
	}
	var fetched struct {
		ID                     string `json:"id"`
		State                  string `json:"state"`
		NumberRecordsProcessed int    `json:"numberRecordsProcessed"`
	}
	if err := json.Unmarshal(getJob.Body.Bytes(), &fetched); err != nil {
		t.Fatal(err)
	}
	if fetched.ID != created.ID || fetched.State != "JobComplete" || fetched.NumberRecordsProcessed != 2 {
		t.Fatalf("fetched job = %#v", fetched)
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID+"/results", nil))
	if results.Code != http.StatusOK {
		t.Fatalf("results status = %d body=%s", results.Code, results.Body.String())
	}
	if got := results.Header().Get("Content-Type"); got != "text/csv" {
		t.Fatalf("results Content-Type = %q", got)
	}
	want := "\"Id\",\"Name\"\n\"001000000000001\",\"Acme\"\n\"001000000000002\",\"Trail\"\n"
	if results.Body.String() != want {
		t.Fatalf("results csv = %q, want %q", results.Body.String(), want)
	}
}

func TestBulkAPIQueryJobResultsUseLocatorPaging(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "A")
	addAccountForTest(&org, "001000000000002", "B")
	addAccountForTest(&org, "001000000000003", "C")
	handler := New(&org)

	queryText := "SELECT Id, Name FROM Account ORDER BY Name"
	createBody := fmt.Sprintf(`{"operation":"query","query":%q}`, queryText)
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/jobs/query", strings.NewReader(createBody)))
	if create.Code != http.StatusOK {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.State != "UploadComplete" {
		t.Fatalf("created state = %#v", created)
	}

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID+"/results?maxRecords=2", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first results status = %d body=%s", first.Code, first.Body.String())
	}
	if got := first.Header().Get("Sforce-Locator"); got != created.ID+"-2" {
		t.Fatalf("first locator = %q", got)
	}
	if got := first.Header().Get("Sforce-NumberOfRecords"); got != "2" {
		t.Fatalf("first record count = %q", got)
	}
	if want := "\"Id\",\"Name\"\n\"001000000000001\",\"A\"\n\"001000000000002\",\"B\"\n"; first.Body.String() != want {
		t.Fatalf("first csv = %q want %q", first.Body.String(), want)
	}

	next := httptest.NewRecorder()
	handler.ServeHTTP(next, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID+"/results?locator="+created.ID+"-2&maxRecords=2", nil))
	if next.Code != http.StatusOK {
		t.Fatalf("next results status = %d body=%s", next.Code, next.Body.String())
	}
	if got := next.Header().Get("Sforce-Locator"); got != "null" {
		t.Fatalf("next locator = %q", got)
	}
	if got := next.Header().Get("Sforce-NumberOfRecords"); got != "1" {
		t.Fatalf("next record count = %q", got)
	}
	if want := "\"Id\",\"Name\"\n\"001000000000003\",\"C\"\n"; next.Body.String() != want {
		t.Fatalf("next csv = %q want %q", next.Body.String(), want)
	}

	invalid := httptest.NewRecorder()
	handler.ServeHTTP(invalid, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID+"/results?locator=99", nil))
	assertSalesforceError(t, invalid, http.StatusBadRequest, "INVALID_QUERY_VALUE", "Query parameter 'locator' has invalid value: 99")
}

func TestBulkAPIQueryJobResultsReadCaseInsensitiveSelectedFields(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Acme")
	handler := New(&org)

	queryText := "SELECT id, name FROM Account"
	createBody := fmt.Sprintf(`{"operation":"query","query":%q}`, queryText)
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/jobs/query", strings.NewReader(createBody)))
	if create.Code != http.StatusOK {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/jobs/query/"+created.ID+"/results", nil))
	if results.Code != http.StatusOK {
		t.Fatalf("results status = %d body=%s", results.Code, results.Body.String())
	}
	want := "\"Id\",\"Name\"\n\"001000000000001\",\"Acme\"\n"
	if results.Body.String() != want {
		t.Fatalf("results csv = %q, want %q", results.Body.String(), want)
	}
}

func TestBulkAPIQueryJobsRejectNonScalarProjections(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, queryText := range []string{
		"SELECT FIELDS(ALL) FROM Account",
		"SELECT Owner.Name FROM Account",
	} {
		t.Run(queryText, func(t *testing.T) {
			createBody := fmt.Sprintf(`{"operation":"query","query":%q}`, queryText)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/jobs/query", strings.NewReader(createBody)))
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "simple scalar field projections")
		})
	}
}

func TestBulkAPIJobsRejectDisallowedMethodsWithAllowHeader(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, tc := range []struct {
		name   string
		method string
		path   string
		allow  string
	}{
		{name: "query collection rejects patch", method: http.MethodPatch, path: serverTestDataPath + "/jobs/query", allow: "GET, POST"},
		{name: "query results reject post", method: http.MethodPost, path: serverTestDataPath + "/jobs/query/750000000000001/results", allow: "GET"},
		{name: "ingest collection rejects patch", method: http.MethodPatch, path: serverTestDataPath + "/jobs/ingest", allow: "GET, POST"},
		{name: "ingest batches are put-only", method: http.MethodGet, path: serverTestDataPath + "/jobs/ingest/750000000000001/batches", allow: "PUT"},
		{name: "ingest failed results reject delete", method: http.MethodDelete, path: serverTestDataPath + "/jobs/ingest/750000000000001/failedResults", allow: "GET"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`)))
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s %s status = %d body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("%s %s Allow = %q, want %q", tc.method, tc.path, got, tc.allow)
			}
			if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"METHOD_NOT_ALLOWED"`)) {
				t.Fatalf("%s %s method shape = %s", tc.method, tc.path, rec.Body.String())
			}
		})
	}
}

func TestBulkAPIJobMutatorsValidateJSONBodies(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, tc := range []struct {
		name            string
		method          string
		path            string
		wantWellFormed  int
		wantCode        string
		wantMessagePart string
	}{
		{name: "query create", method: http.MethodPost, path: serverTestDataPath + "/jobs/query", wantWellFormed: http.StatusBadRequest, wantCode: "REQUIRED_FIELD_MISSING", wantMessagePart: "query is required"},
		{name: "query update", method: http.MethodPatch, path: serverTestDataPath + "/jobs/query/750000000000001", wantWellFormed: http.StatusNotImplemented, wantCode: "UNSUPPORTED_FEATURE", wantMessagePart: "Bulk API v2"},
		{name: "ingest create", method: http.MethodPost, path: serverTestDataPath + "/jobs/ingest", wantWellFormed: http.StatusNotImplemented, wantCode: "UNSUPPORTED_FEATURE", wantMessagePart: "Bulk API v2"},
		{name: "ingest update", method: http.MethodPatch, path: serverTestDataPath + "/jobs/ingest/750000000000001", wantWellFormed: http.StatusNotFound, wantCode: "NOT_FOUND", wantMessagePart: "The requested resource does not exist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			malformed := httptest.NewRecorder()
			handler.ServeHTTP(malformed, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"operation":`)))
			assertSalesforceError(t, malformed, http.StatusBadRequest, "JSON_PARSER_ERROR", "unexpected EOF")

			wellFormed := httptest.NewRecorder()
			handler.ServeHTTP(wellFormed, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"operation":"query"}`)))
			assertSalesforceError(t, wellFormed, tc.wantWellFormed, tc.wantCode, tc.wantMessagePart)
		})
	}
}

func TestCommonRESTNamespaceStubsReturnStableUnsupportedErrors(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	for _, tc := range []struct {
		method  string
		path    string
		message string
	}{
		{method: http.MethodGet, path: serverTestDataPath + "/connect", message: "Connect REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/chatter/feed-elements", message: "Chatter REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/analytics/reports", message: "Analytics REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/wave", message: "Wave REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/support", message: "Support REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/process/approvals", message: "Process REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/actions/standard/emailSimple", message: "Actions REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/apps", message: "Apps REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/appMenu", message: "AppMenu REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/appMenu/AppSwitcher", message: "AppMenu REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/tabs", message: "Tabs REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/theme/brand", message: "Theme REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/quickActions", message: "QuickActions REST namespace"},
		{method: http.MethodGet, path: serverTestDataPath + "/quickActions/Account/NewTask", message: "QuickActions REST namespace"},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{}`)))
		if rec.Code != http.StatusNotImplemented {
			t.Fatalf("%s %s status = %d body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Allow") != "" {
			t.Fatalf("%s %s unexpected Allow = %q", tc.method, tc.path, rec.Header().Get("Allow"))
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"errorCode":"UNSUPPORTED_FEATURE"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(tc.message)) {
			t.Fatalf("%s %s unsupported shape = %s", tc.method, tc.path, rec.Body.String())
		}
	}
}

func TestMetadataRESTDiscoveryAndReadStubs(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	root := httptest.NewRecorder()
	handler.ServeHTTP(root, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/metadata", nil))
	if root.Code != http.StatusOK {
		t.Fatalf("metadata discovery status = %d body=%s", root.Code, root.Body.String())
	}
	var discovery map[string]string
	if err := json.Unmarshal(root.Body.Bytes(), &discovery); err != nil {
		t.Fatal(err)
	}
	base := serverAlternateDataPath + "/metadata"
	for key, want := range map[string]string{
		"components":       base + "/components",
		"deployRequest":    base + "/deployRequest",
		"describe":         base + "/describe",
		"describeMetadata": base + "/describeMetadata",
		"listMetadata":     base + "/listMetadata",
		"retrieveRequest":  base + "/retrieveRequest",
	} {
		if discovery[key] != want {
			t.Fatalf("metadata discovery[%s] = %q, want %q; payload=%#v", key, discovery[key], want, discovery)
		}
	}

	rootPost := httptest.NewRecorder()
	handler.ServeHTTP(rootPost, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/metadata", strings.NewReader(`{}`)))
	assertSalesforceError(t, rootPost, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got := rootPost.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("metadata root Allow = %q", got)
	}

	for _, tc := range []struct {
		name    string
		path    string
		message string
	}{
		{name: "describe", path: serverTestDataPath + "/metadata/describe", message: "Metadata REST describeMetadata"},
		{name: "describeMetadata", path: serverTestDataPath + "/metadata/describeMetadata", message: "Metadata REST describeMetadata"},
		{name: "listMetadata", path: serverTestDataPath + "/metadata/listMetadata", message: "Metadata REST listMetadata"},
		{name: "components", path: serverTestDataPath + "/metadata/components", message: "Metadata REST component discovery"},
		{name: "component type", path: serverTestDataPath + "/metadata/components/ApexClass", message: "Metadata REST component read and discovery"},
		{name: "component full name", path: serverTestDataPath + "/metadata/components/ApexClass/TrailService", message: "Metadata REST component read and discovery"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", tc.message)

			method := httptest.NewRecorder()
			handler.ServeHTTP(method, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(`{}`)))
			assertSalesforceError(t, method, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			if got := method.Header().Get("Allow"); got != http.MethodGet {
				t.Fatalf("%s Allow = %q", tc.path, got)
			}
		})
	}
}

func TestMetadataRESTReadsLocalSourceFiles(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	describe := httptest.NewRecorder()
	handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/describeMetadata", nil))
	if describe.Code != http.StatusOK || !bytes.Contains(describe.Body.Bytes(), []byte(`"xmlName":"ApexClass"`)) || !bytes.Contains(describe.Body.Bytes(), []byte(`"xmlName":"ListView"`)) {
		t.Fatalf("describeMetadata status=%d body=%s", describe.Code, describe.Body.String())
	}

	list := httptest.NewRecorder()
	handler.ServeHTTP(list, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/listMetadata?type=ApexClass", nil))
	if list.Code != http.StatusOK || !bytes.Contains(list.Body.Bytes(), []byte(`"fullName":"LocalOne"`)) || bytes.Contains(list.Body.Bytes(), []byte(`AccountTrigger`)) {
		t.Fatalf("listMetadata status=%d body=%s", list.Code, list.Body.String())
	}

	components := httptest.NewRecorder()
	handler.ServeHTTP(components, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/components/ApexClass", nil))
	if components.Code != http.StatusOK || !bytes.Contains(components.Body.Bytes(), []byte(`"size":2`)) {
		t.Fatalf("components status=%d body=%s", components.Code, components.Body.String())
	}

	component := httptest.NewRecorder()
	handler.ServeHTTP(component, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/components/ApexClass/LocalOne", nil))
	if component.Code != http.StatusOK || !bytes.Contains(component.Body.Bytes(), []byte(`public class LocalOne`)) {
		t.Fatalf("component status=%d body=%s", component.Code, component.Body.String())
	}

	deploy := httptest.NewRecorder()
	handler.ServeHTTP(deploy, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/metadata/deployRequest", strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
	if deploy.Code != http.StatusOK || !bytes.Contains(deploy.Body.Bytes(), []byte(`"status":"Succeeded"`)) {
		t.Fatalf("deploy status=%d body=%s", deploy.Code, deploy.Body.String())
	}
}

func TestMetadataRESTRetrieveJobLifecycleUsesLocalSourceRecords(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/metadata/retrieveRequest", strings.NewReader(`{"packageNames":["unpackaged"]}`)))
	if create.Code != http.StatusOK {
		t.Fatalf("retrieve create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID         string `json:"id"`
		Done       bool   `json:"done"`
		Status     string `json:"status"`
		Success    bool   `json:"success"`
		Components int    `json:"numberComponentsTotal"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "0Ar000000000001" || !created.Done || created.Status != "Succeeded" || !created.Success || created.Components == 0 {
		t.Fatalf("retrieve created = %#v raw=%s", created, create.Body.String())
	}

	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/retrieveRequest/"+created.ID, nil))
	if status.Code != http.StatusOK || !bytes.Contains(status.Body.Bytes(), []byte(`"id":"`+created.ID+`"`)) {
		t.Fatalf("retrieve status=%d body=%s", status.Code, status.Body.String())
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/retrieveRequest/"+created.ID+"/results", nil))
	if results.Code != http.StatusOK || !bytes.Contains(results.Body.Bytes(), []byte(`"components"`)) || !bytes.Contains(results.Body.Bytes(), []byte(`"LocalOne"`)) {
		t.Fatalf("retrieve results=%d body=%s", results.Code, results.Body.String())
	}
}

func TestMetadataRESTDeployJobLifecycleValidatesLocalMetadata(t *testing.T) {
	org := testOrg()
	handler := NewWithSource(&org, testSourceMetadata(t))

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/metadata/deployRequest", strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
	if create.Code != http.StatusOK {
		t.Fatalf("deploy create status = %d body=%s", create.Code, create.Body.String())
	}
	var created struct {
		ID         string `json:"id"`
		Done       bool   `json:"done"`
		Status     string `json:"status"`
		Success    bool   `json:"success"`
		CheckOnly  bool   `json:"checkOnly"`
		Components int    `json:"numberComponentsTotal"`
	}
	if err := json.Unmarshal(create.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != "0Af000000000001" || !created.Done || created.Status != "Succeeded" || !created.Success || !created.CheckOnly || created.Components == 0 {
		t.Fatalf("deploy created = %#v raw=%s", created, create.Body.String())
	}

	status := httptest.NewRecorder()
	handler.ServeHTTP(status, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/deployRequest/"+created.ID, nil))
	if status.Code != http.StatusOK || !bytes.Contains(status.Body.Bytes(), []byte(`"id":"`+created.ID+`"`)) {
		t.Fatalf("deploy status=%d body=%s", status.Code, status.Body.String())
	}

	results := httptest.NewRecorder()
	handler.ServeHTTP(results, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/deployRequest/"+created.ID+"/results", nil))
	if results.Code != http.StatusOK || !bytes.Contains(results.Body.Bytes(), []byte(`"componentSuccesses"`)) || !bytes.Contains(results.Body.Bytes(), []byte(`"LocalOne"`)) {
		t.Fatalf("deploy results=%d body=%s", results.Code, results.Body.String())
	}

	details := httptest.NewRecorder()
	handler.ServeHTTP(details, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/metadata/deployRequest/"+created.ID+"/deployDetails", nil))
	if details.Code != http.StatusOK || !bytes.Contains(details.Body.Bytes(), []byte(`"componentFailures":[]`)) {
		t.Fatalf("deploy details=%d body=%s", details.Code, details.Body.String())
	}
}

func TestMetadataDeploySelectedFlowNativeRejections(t *testing.T) {
	const fixtures = "../apextest/testdata/conformance"
	for _, tc := range []struct {
		source, member, manifestAPI, problem string
	}{
		// r6flow_expiry/RUN-FACTS.txt:10, Flow 62.0, manifest 50.0, transport 67.0.
		{"r6flow_expiry/api62/force-app/main/default", "R6_Permission", "50.0", "Property 'customErrors' not valid in version 50.0"},
		// api68_native/flow/org.tsv:5.
		{"api68_native/flow/src/vflow67user/force-app/main/default", "CapFlow67User", "67.0", `We can't save the "CapFlow67User" flow. The Explicit User Mode run mode requires API version 68 or later. Select API version 68 or later, or choose a different run mode.`},
	} {
		t.Run(tc.member, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "force-app/main/default"), os.DirFS(filepath.Join(fixtures, tc.source))); err != nil {
				t.Fatal(err)
			}
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0"}`)
			manifest := fmt.Sprintf("<Package><types><members>%s</members><name>Flow</name></types><version>%s</version></Package>", tc.member, tc.manifestAPI)
			writeServerTestFile(t, filepath.Join(root, "manifest/package.xml"), manifest)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			handler := NewWithSource(&org, source)
			t.Cleanup(func() { handler.Close() })
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/metadata/deployRequest", strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
			var job struct {
				Status                                          string
				Success, Done, CheckOnly                        bool
				NumberComponentsTotal, NumberComponentsDeployed int
				ComponentErrors                                 []metadataDeployFailure
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil || rec.Code != http.StatusOK {
				t.Fatalf("deploy HTTP %d: %s", rec.Code, rec.Body)
			}
			if job.Status != "Failed" || job.Success || !job.Done || !job.CheckOnly || job.NumberComponentsDeployed != 0 || job.NumberComponentsTotal != 1 || len(job.ComponentErrors) != 1 {
				t.Fatalf("expected one rejected Flow, got %+v", job)
			}
			failure := job.ComponentErrors[0]
			if failure.ComponentType != "Flow" || failure.FullName != tc.member || failure.Success || failure.Problem != tc.problem {
				t.Errorf("component failure %+v, want %s: %s", failure, tc.member, tc.problem)
			}
		})
	}
}

func TestMetadataDeploySelectedFlowNativeSubflowRejections(t *testing.T) {
	const fixture = "../dml/testdata/conformance/flow_value_boundaries"
	data, err := os.ReadFile(filepath.Join(fixture, "api50/deployment-rejection.json"))
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		API, Outcome string
		Failures     []struct{ ComponentType, FullName, Problem string }
	}
	if err := json.Unmarshal(data, &native); err != nil || native.API != "50.0" || native.Outcome != "deploy-rejected" || len(native.Failures) != 6 {
		t.Fatal("invalid native Flow deployment capture")
	}
	seen := make(map[string]bool, len(native.Failures))
	var members strings.Builder
	for _, failure := range native.Failures {
		if failure.ComponentType != "Flow" || failure.FullName == "" || failure.Problem == "" || seen[failure.FullName] {
			t.Fatalf("invalid native Flow deployment rejection: %+v", failure)
		}
		seen[failure.FullName] = true
		fmt.Fprintf(&members, "<members>%s</members>", failure.FullName)
	}

	root := t.TempDir()
	const sourceRoot = "force-app/main/default"
	if err := os.CopyFS(filepath.Join(root, sourceRoot), os.DirFS(filepath.Join(fixture, "project", sourceRoot))); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(root, "manifest/package.xml"), "<Package><types>"+members.String()+"<name>Flow</name></types><version>"+native.API+"</version></Package>")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	handler := NewWithSource(&org, source)
	t.Cleanup(func() { handler.Close() })

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/metadata/deployRequest", strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
	var job struct {
		Status                                          string
		Success, Done, CheckOnly                        bool
		NumberComponentsTotal, NumberComponentsDeployed int
		ComponentErrors                                 []metadataDeployFailure
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &job); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("deploy HTTP %d: %s", rec.Code, rec.Body)
	}
	if job.Status != "Failed" || job.Success || !job.Done || !job.CheckOnly || job.NumberComponentsDeployed != 0 || job.NumberComponentsTotal != len(native.Failures) || len(job.ComponentErrors) != len(native.Failures) {
		t.Fatalf("unexpected deployment summary: %+v", job)
	}
	for i, failure := range job.ComponentErrors {
		want := native.Failures[i]
		if failure.FullName != want.FullName || failure.ComponentType != want.ComponentType || failure.Success || failure.Problem != want.Problem {
			t.Errorf("Flow failure %d = %+v, want %+v", i+1, failure, want)
		}
	}
}

func TestMetadataDeployFlowStartFilterWithPartialSource(t *testing.T) {
	const v7 = "../automation/testdata/flow_before_save_formula_refs"
	const scalar = "../apextest/testdata/conformance/flow_integer_string_assignment/rejected_formula/api67"
	for _, tc := range []struct{ api, member, flow, field, fullSourceProblem string }{
		{"62.0", "V7", v7 + "/V7.flow-meta.xml", v7 + "/project/force-app/main/default/objects/Account/fields/Fw1__c.field-meta.xml", ""}, // V7 in org.tsv has Calc__c installed on the target.
		// The full ScalarObservation source includes a formula field (rejected_formula/org.tsv).
		{"67.0", "ScalarObservation", scalar + "/flows/ScalarObservation.flow-meta.xml", scalar + "/objects/Account/fields/ScalarText__c.field-meta.xml", `field integrity exception: unknown (When the TriggerType field is set to "RecordBeforeSave", the $Record.ScalarText__c field isn't supported.)`},
	} {
		source := SourceMetadata{Project: project.Project{Root: t.TempDir(), SourceAPIVersion: tc.api, FlowFiles: []string{tc.flow}, FieldFiles: []string{tc.field}}}
		writeServerTestFile(t, filepath.Join(source.Project.Root, "package.xml"), fmt.Sprintf(`<Package><types><members>%s</members><name>Flow</name></types><version>%s</version></Package>`, tc.member, tc.api))
		var job metadataLocalJob
		source.selectDeployComponents(&job)
		if len(job.Failures) != 0 {
			t.Errorf("selected Flow %s: %v", tc.member, job.Failures)
		}
		if tc.fullSourceProblem != "" {
			idx, err := automation.LoadProject(source.Project)
			if got := idx.Diagnostics; err != nil || len(got) != 1 || got[0].Severity != "error" || got[0].File != tc.flow || got[0].Message != tc.fullSourceProblem {
				t.Errorf("compiling %s returned %v (%v), want %s", tc.member, got, err, tc.fullSourceProblem)
			}
		}
	}
}

func TestMetadataDeployUnreadableSelectedFlow(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"68.0"}`)
	writeServerTestFile(t, filepath.Join(root, "package.xml"), `<Package><types><members>CritEA</members><members>Missing</members><name>Flow</name></types><version>50.0</version></Package>`)
	flows := filepath.Join(root, "force-app/main/default/flows")
	writeServerTestFile(t, filepath.Join(flows, "CritEA.flow-meta.xml"), `<Flow><actionCalls><actionType>emailSimple</actionType><flowTransactionModel>Automatic</flowTransactionModel></actionCalls></Flow>`)
	missing := filepath.Join(flows, "Missing.flow-meta.xml")
	writeServerTestFile(t, missing, "<Flow/>")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	handler := NewWithSource(&org, SourceMetadata{Project: p})
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/metadata/deployRequest", strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
	var job struct {
		Status                   string
		NumberComponentsDeployed int
		ComponentErrors          []struct{ FullName, Problem string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &job); err != nil || w.Code != http.StatusOK {
		t.Fatalf("deploy returned %d: %s", w.Code, w.Body.String())
	}
	problems := map[string]string{}
	for _, failure := range job.ComponentErrors {
		problems[failure.FullName] = failure.Problem
	}
	if job.Status != "Failed" || job.NumberComponentsDeployed != 0 || len(job.ComponentErrors) != 2 || problems["CritEA"] != "Property 'flowTransactionModel' not valid in version 50.0" || problems["Missing"] == "" {
		t.Fatalf("deploy status %s, deployed %d, failures %v", job.Status, job.NumberComponentsDeployed, job.ComponentErrors)
	}
}

func TestMetadataRESTJobRoutesValidateBodiesMethodsAndUnknownJobs(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		wantStatus    int
		wantCode      string
		wantAllow     string
		wantMessageIn string
	}{
		{
			name:          "retrieve create malformed json",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/metadata/retrieveRequest",
			body:          `{"packageNames":`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "unexpected EOF",
		},
		{
			name:          "retrieve create method boundary",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/metadata/retrieveRequest",
			wantStatus:    http.StatusMethodNotAllowed,
			wantCode:      "METHOD_NOT_ALLOWED",
			wantAllow:     http.MethodPost,
			wantMessageIn: "method not allowed",
		},
		{
			name:          "retrieve unknown job",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/metadata/retrieveRequest/0Ar000000000999",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "metadata job not found",
		},
		{
			name:          "retrieve results method boundary",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/metadata/retrieveRequest/0Ar000000000001/results",
			body:          `{}`,
			wantStatus:    http.StatusMethodNotAllowed,
			wantCode:      "METHOD_NOT_ALLOWED",
			wantAllow:     http.MethodGet,
			wantMessageIn: "method not allowed",
		},
		{
			name:          "deploy create malformed json",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/metadata/deployRequest",
			body:          `{"deployOptions":`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "unexpected EOF",
		},
		{
			name:          "deploy create method boundary",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/metadata/deployRequest",
			wantStatus:    http.StatusMethodNotAllowed,
			wantCode:      "METHOD_NOT_ALLOWED",
			wantAllow:     http.MethodPost,
			wantMessageIn: "method not allowed",
		},
		{
			name:          "deploy unknown job",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/metadata/deployRequest/0Af000000000999",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "metadata job not found",
		},
		{
			name:          "deploy results method boundary",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/metadata/deployRequest/0Af000000000001/results",
			body:          `{}`,
			wantStatus:    http.StatusMethodNotAllowed,
			wantCode:      "METHOD_NOT_ALLOWED",
			wantAllow:     http.MethodGet,
			wantMessageIn: "method not allowed",
		},
		{
			name:       "unknown metadata endpoint",
			method:     http.MethodGet,
			path:       serverTestDataPath + "/metadata/unknown",
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, tt.wantStatus, tt.wantCode, tt.wantMessageIn)
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func TestApexRestDispatchReturnsStableUnsupportedError(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	for _, path := range []string{"/services/apexrest", "/services/apexrest/widgets/42", "/services/apexrest/widgets/42?mode=%ZZ"} {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete} {
			t.Run(method+" "+path, func(t *testing.T) {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(`{"name":"Acme"}`)))
				assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Apex @RestResource dispatch is not implemented in the local server")
				if rec.Header().Get("Allow") != "" {
					t.Fatalf("unexpected Allow = %q", rec.Header().Get("Allow"))
				}
			})
		}
	}

	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"Widgets.cls": `@RestResource(urlMapping='/widgets/*') global class Widgets { @HttpGet global static void read() {} }`,
	}))
	handler.runtimeErr = errors.New("invalid project runtime")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/widgets/42?mode=%ZZ", nil))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Apex REST runtime setup failed: invalid project runtime")
}

func TestApexRestDispatchRejectsUnsupportedMethodsWithAllowHeader(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodOptions, "/services/apexrest/widgets/42", nil))
	assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got, want := rec.Header().Get("Allow"), "GET, POST, PATCH, PUT, DELETE"; got != want {
		t.Fatalf("Allow = %q, want %q", got, want)
	}
}

func TestApexRestDispatchExecutesProjectResource(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"WidgetResource.cls": `
@RestResource(urlMapping='/widgets/*')
global class WidgetResource {
  @HttpGet global static String getIt() {
    Map<String,String> lowered = new Map<String,String>();
    for (String key : RestContext.request.headers.keySet()) {
      lowered.put(key.toLowerCase(), RestContext.request.headers.get(key));
    }
    return RestContext.request.httpMethod + ':' + RestContext.request.resourcePath + ':' + RestContext.request.params.get('q') + ':' + lowered.get('x-eventid') + ':' + RestContext.request.getHeader('X-EVENTID');
  }
  @HttpPost global static void postIt() {
    RestContext.response.statusCode = 201;
    RestContext.response.addHeader('Content-Type', 'text/plain');
    RestContext.response.responseBody = Blob.valueOf('created:' + RestContext.request.requestURI + ':' + RestContext.request.remoteAddress);
  }
}
`,
	}))

	get := httptest.NewRecorder()
	getReq := httptest.NewRequest(http.MethodGet, "/services/apexrest/widgets/42?q=abc", nil)
	getReq.Header.Set("X-EventId", "local-event")
	handler.ServeHTTP(get, getReq)
	if get.Code != http.StatusOK {
		t.Fatalf("GET status = %d body=%s", get.Code, get.Body.String())
	}
	if got, want := strings.TrimSpace(get.Body.String()), `"GET:/services/apexrest/widgets/*:abc:local-event:local-event"`; got != want {
		t.Fatalf("GET body = %s, want %s", got, want)
	}

	post := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/services/apexrest/widgets/42", strings.NewReader(`{"name":"Acme"}`))
	req.RemoteAddr = "192.0.2.10:4567"
	handler.ServeHTTP(post, req)
	if post.Code != http.StatusCreated {
		t.Fatalf("POST status = %d body=%s", post.Code, post.Body.String())
	}
	if !strings.Contains(post.Body.String(), "created:/widgets/42:192.0.2.10:4567") {
		t.Fatalf("POST body = %s", post.Body.String())
	}
	if got := post.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Fatalf("POST Content-Type = %q, want text/plain", got)
	}
}

func TestApexRestDispatchRejectsOversizeBody(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"WidgetResource.cls": `
@RestResource(urlMapping='/widgets/*')
global class WidgetResource {
  @HttpPost global static void postIt() {}
}
`,
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/widgets/42", strings.NewReader(strings.Repeat("x", maxLocalRequestBodyBytes+1))))
	assertSalesforceError(t, rec, http.StatusRequestEntityTooLarge, "REQUEST_LIMIT_EXCEEDED", "request body too large")
}

func TestApexRestDispatchSerializesNestedMapValues(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"MapResource.cls": `
@RestResource(urlMapping='/maps/*')
global class MapResource {
  @HttpGet global static Map<String,Object> getIt() {
    Map<String,Object> payload = new Map<String,Object>();
    List<String> names = new List<String>();
    names.add('one');
    names.add('two');
    payload.put('names', names);
    return payload;
  }
}
`,
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/maps/1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal: %v body=%s", err, rec.Body.String())
	}
	names, ok := payload["names"].([]any)
	if !ok || len(names) != 2 || names[0] != "one" || names[1] != "two" {
		t.Fatalf("names = %#v body=%s", payload["names"], rec.Body.String())
	}
}

func TestApexRestDispatchRuntimeErrorIncludesRouteAndSourceContext(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"NullResource.cls": `
@RestResource(urlMapping='/nulls/*')
global class NullResource {
  @HttpGet global static String getIt() {
    String name = null;
    return name.toUpperCase();
  }
}
`,
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/nulls/1", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Apex REST execution failed in NullResource.getIt",
		"NullResource.cls",
		"NullPointerException",
		"name.toUpperCase",
		"at NullResource.getIt",
		"VM stack:",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body = %s, want %q", body, want)
		}
	}
}

func TestApexRestDispatchRuntimeErrorIncludesGeneratedSOQL(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"QueryResource.cls": `
@RestResource(urlMapping='/query/*')
global class QueryResource {
  @HttpGet global static String getIt() {
    Database.query('SELECT Missing__c FROM Account');
    return 'ok';
  }
}
`,
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/query/1", nil))
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Apex REST execution failed in QueryResource.getIt",
		"QueryResource.cls",
		"QueryException",
		`generated SOQL \"SELECT Missing__c FROM Account\"`,
		"VM stack:",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("body = %s, want %q", body, want)
		}
	}
}

func TestApexRestDispatchMissingSecondRelationshipIncludesGeneratedSOQL(t *testing.T) {
	org := testOrg()
	storage.EnsureStandardObject(&org, "Case")
	handler := New(&org)
	root := t.TempDir()
	class := filepath.Join(root, "QueryResource.cls")
	writeServerTestFile(t, class, `
@RestResource(urlMapping='/query/*')
global class QueryResource {
  @HttpGet global static String getIt() {
    Database.query('SELECT Account.ProbeRelaton__r.Name FROM Case');
    return 'ok';
  }
}
`)
	handler.SetProjectIndex(typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{class}}, schema.Schema{}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/query/1", nil))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "System.QueryException: Didn't understand relationship 'ProbeRelaton__r' in field path.")
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", `generated SOQL "SELECT Account.ProbeRelaton__r.Name FROM Case"`)
}

func TestApexRestDispatchFencesUnsupportedSignature(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectIndex(writeApexRestProject(t, map[string]string{
		"BadResource.cls": `
@RestResource(urlMapping='/bad/*')
global class BadResource {
  @HttpGet global static String getIt(String name) {
    return name;
  }
}
`,
	}))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/bad/42", nil))
	assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "must be static and take no parameters")
}

func writeApexRestProject(t *testing.T, files map[string]string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	apexFiles := make([]string, 0, len(files))
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		apexFiles = append(apexFiles, path)
	}
	return typesys.Build(project.Project{Root: root, ApexFiles: apexFiles}, schema.Schema{})
}

func TestApexRestNearbyUnknownEndpointUnchanged(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrestish/widgets/42", nil))
	assertSalesforceError(t, rec, http.StatusNotFound, "NOT_FOUND", "unknown endpoint")
	if rec.Header().Get("Allow") != "" {
		t.Fatalf("unexpected Allow = %q", rec.Header().Get("Allow"))
	}
}

func TestGLADEFixtureAndResetEndpointsPersist(t *testing.T) {
	org := testOrg()
	store := &memoryStore{}
	handler := NewWithStore(&org, store)

	seed := httptest.NewRecorder()
	handler.ServeHTTP(seed, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture", strings.NewReader(`{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"alias":"acme","fields":{"Name":{"kind":"string","string":"Acme"}}}]}]
}`)))
	if seed.Code != http.StatusOK {
		t.Fatalf("seed status = %d body=%s", seed.Code, seed.Body.String())
	}
	if store.saves != 1 || len(store.last.Objects["Account"].Records) != 1 {
		t.Fatalf("store after seed = %#v saves=%d", store.last, store.saves)
	}

	exported := httptest.NewRecorder()
	handler.ServeHTTP(exported, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade/fixture", nil))
	if exported.Code != http.StatusOK || !bytes.Contains(exported.Body.Bytes(), []byte(`"Acme"`)) {
		t.Fatalf("export status = %d body=%s", exported.Code, exported.Body.String())
	}

	reset := httptest.NewRecorder()
	handler.ServeHTTP(reset, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset", nil))
	if reset.Code != http.StatusOK {
		t.Fatalf("reset status = %d body=%s", reset.Code, reset.Body.String())
	}
	if len(org.Objects["Account"].Records) != 0 || len(org.Objects["User"].Records) != 1 {
		t.Fatalf("org after reset = %#v", storage.InspectOrg("", org))
	}
}

func TestGLADERootDiscoveryAdvertisesLocalStateRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload gladeDiscoveryPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.LocalOnly || payload.URLs["state"] != serverTestDataPath+"/glade/state" || payload.URLs["fixture"] != serverTestDataPath+"/glade/fixture" || payload.URLs["reset"] != serverTestDataPath+"/glade/reset" {
		t.Fatalf("discovery payload = %#v", payload)
	}

	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade", strings.NewReader(`{}`)))
	assertSalesforceError(t, post, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	if got, want := post.Header().Get("Allow"), "GET"; got != want {
		t.Fatalf("Allow = %q, want %q", got, want)
	}
}

func TestGLADEFixtureUnsupportedVersionIsInvalidFixture(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture", strings.NewReader(`{"version":"glade.storage.v0"}`)))
	assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIXTURE", "unsupported fixture version")
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("account records after rejected fixture load = %d", got)
	}
}

func TestGLADEFixtureReplaceModeClearsPreviousDataAndPersists(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Old")
	storage.EnsureDeterministicPlatformData(&org)
	store := &memoryStore{}
	handler := NewWithStore(&org, store)

	replace := httptest.NewRecorder()
	handler.ServeHTTP(replace, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture?mode=replace", strings.NewReader(`{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"id":"001000000000901","fields":{"Name":{"kind":"string","string":"New"}}}]}]
}`)))
	if replace.Code != http.StatusOK {
		t.Fatalf("replace status = %d body=%s", replace.Code, replace.Body.String())
	}
	if !bytes.Contains(replace.Body.Bytes(), []byte(`"mode":"replace"`)) {
		t.Fatalf("replace response missing mode: %s", replace.Body.String())
	}
	accounts := org.Objects["Account"].Records
	if len(accounts) != 1 {
		t.Fatalf("accounts after replace = %#v", accounts)
	}
	if _, ok := accounts["001000000000001"]; ok {
		t.Fatalf("old account survived replace: %#v", accounts)
	}
	if got := accounts["001000000000901"].Fields["Name"].String; got != "New" {
		t.Fatalf("replacement account name = %q", got)
	}
	if store.saves != 1 || len(store.last.Objects["Account"].Records) != 1 {
		t.Fatalf("store after replace = %#v saves=%d", store.last, store.saves)
	}
}

func TestGLADEFixtureReplacePersistsAcrossSQLiteRestartAndExport(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "glade.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Old")
	handler := NewWithStore(&org, store)

	replace := httptest.NewRecorder()
	handler.ServeHTTP(replace, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture?mode=replace", strings.NewReader(`{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"id":"001000000000901","fields":{"Name":{"kind":"string","string":"Restart New"}}}]}]
}`)))
	if replace.Code != http.StatusOK {
		t.Fatalf("replace status = %d body=%s", replace.Code, replace.Body.String())
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	restartedStore, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restartedStore.Close()
	restartedOrg, err := restartedStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	restarted := NewWithStore(&restartedOrg, restartedStore)

	exported := httptest.NewRecorder()
	restarted.ServeHTTP(exported, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade/fixture", nil))
	if exported.Code != http.StatusOK {
		t.Fatalf("export status = %d body=%s", exported.Code, exported.Body.String())
	}
	if !bytes.Contains(exported.Body.Bytes(), []byte("Restart New")) {
		t.Fatalf("restart export missing replacement record: %s", exported.Body.String())
	}
	if bytes.Contains(exported.Body.Bytes(), []byte("Old")) {
		t.Fatalf("restart export retained replaced record: %s", exported.Body.String())
	}
}

func TestGLADEFixtureModeValidationUsesSalesforceErrorsAndDoesNotMutate(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Old")
	handler := New(&org)

	for _, tt := range []struct {
		name    string
		method  string
		path    string
		body    string
		message string
	}{
		{
			name:    "export rejects load mode",
			method:  http.MethodGet,
			path:    serverTestDataPath + "/glade/fixture?mode=replace",
			message: "fixture export does not accept load mode",
		},
		{
			name:    "load rejects unknown mode",
			method:  http.MethodPost,
			path:    serverTestDataPath + "/glade/fixture?mode=clobber",
			body:    `{"version":"glade.storage.v1","objects":[]}`,
			message: "unknown fixture load mode",
		},
		{
			name:    "load rejects duplicate mode",
			method:  http.MethodPost,
			path:    serverTestDataPath + "/glade/fixture?mode=replace&mode=merge",
			body:    `{"version":"glade.storage.v1","objects":[]}`,
			message: "fixture load mode must be specified once",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIXTURE", tt.message)
			if got := len(org.Objects["Account"].Records); got != 1 {
				t.Fatalf("account records after rejected fixture request = %d", got)
			}
		})
	}
}

func TestGLADEResetBodyValidationUsesSalesforceErrorsAndDoesNotMutate(t *testing.T) {
	for _, tt := range []struct {
		name    string
		path    string
		body    string
		message string
	}{
		{
			name:    "path scope still validates malformed body",
			path:    serverTestDataPath + "/glade/reset/data",
			body:    `{`,
			message: "unexpected EOF",
		},
		{
			name:    "query scope still validates unknown body fields",
			path:    serverTestDataPath + "/glade/reset?scope=data",
			body:    `{"unknown":["data"]}`,
			message: `unknown field "unknown"`,
		},
		{
			name:    "rejects multiple JSON values",
			path:    serverTestDataPath + "/glade/reset",
			body:    `{"scope":"data"} {"scope":"users"}`,
			message: "reset body must contain a single JSON object",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, "001000000000001", "Old")
			handler := New(&org)

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_RESET", tt.message)
			if got := len(org.Objects["Account"].Records); got != 1 {
				t.Fatalf("account records after rejected reset = %d", got)
			}
		})
	}
}

func TestGLADEResetBodyCombinesWithQueryScopes(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Old")
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset?scope=limits", strings.NewReader(`{"scope":"data","scopes":["async"]}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("reset status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("account records after reset = %d", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"scopes":["limits","async","data"]`)) {
		t.Fatalf("combined scopes response = %s", rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"noOpScopes":["limits","async"]`)) {
		t.Fatalf("combined no-op scopes response = %s", rec.Body.String())
	}
}

func TestGLADEScopedResetEndpoints(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	org.Objects["Account"].Records["001000000000001"] = storage.Record{
		ID: "001000000000001",
		Fields: map[string]storage.Value{
			"Id":   storage.StringValue("001000000000001"),
			"Name": storage.StringValue("Acme"),
		},
	}
	userObject := org.Objects["User"]
	userObject.Records["005000000000999"] = storage.Record{
		ID: "005000000000999",
		Fields: map[string]storage.Value{
			"Id":    storage.StringValue("005000000000999"),
			"Alias": storage.StringValue("extra"),
		},
	}
	org.Objects["User"] = userObject
	handler := New(&org)

	resetData := httptest.NewRecorder()
	handler.ServeHTTP(resetData, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset/data", nil))
	if resetData.Code != http.StatusOK {
		t.Fatalf("reset data status = %d body=%s", resetData.Code, resetData.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("account records after data reset = %d", got)
	}
	if got := len(org.Objects["User"].Records); got != 2 {
		t.Fatalf("user records after data reset = %d", got)
	}

	resetUsers := httptest.NewRecorder()
	handler.ServeHTTP(resetUsers, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset", strings.NewReader(`{"scopes":["users","limits","async"]}`)))
	if resetUsers.Code != http.StatusOK {
		t.Fatalf("reset users status = %d body=%s", resetUsers.Code, resetUsers.Body.String())
	}
	if got := len(org.Objects["User"].Records); got != 1 {
		t.Fatalf("user records after users reset = %d", got)
	}
	if !bytes.Contains(resetUsers.Body.Bytes(), []byte(`"scopes":["users","limits","async"]`)) {
		t.Fatalf("reset users response missing scopes: %s", resetUsers.Body.String())
	}
	var usersPayload struct {
		NoOpScopes []string `json:"noOpScopes"`
	}
	if err := json.Unmarshal(resetUsers.Body.Bytes(), &usersPayload); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(usersPayload.NoOpScopes, ","), "limits,async"; got != want {
		t.Fatalf("no-op scopes = %q, want %q", got, want)
	}
}

func TestGLADEStateEndpointReportsSummaryAndResetSupport(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	org.Objects["Account"].Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{
			"Id":   storage.StringValue("001000000000001"),
			"Name": storage.StringValue("Acme"),
		},
	}
	handler := New(&org)

	state := httptest.NewRecorder()
	handler.ServeHTTP(state, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade/state", nil))
	if state.Code != http.StatusOK {
		t.Fatalf("state status = %d body=%s", state.Code, state.Body.String())
	}
	var payload struct {
		LocalOnly   bool                   `json:"localOnly"`
		Summary     storage.InspectSummary `json:"summary"`
		ResetScopes []resetScopeInfo       `json:"resetScopes"`
	}
	if err := json.Unmarshal(state.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.LocalOnly || payload.Summary.ByObject["Account"] != 1 || payload.Summary.Users != 1 {
		t.Fatalf("state payload = %#v", payload)
	}
	if len(payload.ResetScopes) != 6 {
		t.Fatalf("reset scope support = %#v", payload.ResetScopes)
	}
	for _, scope := range payload.ResetScopes {
		if (scope.Name == "limits" || scope.Name == "async") && !scope.NoOp {
			t.Fatalf("scope %q should report no-op: %#v", scope.Name, payload.ResetScopes)
		}
	}
	inspect := httptest.NewRecorder()
	handler.ServeHTTP(inspect, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade/inspect", nil))
	if inspect.Code != http.StatusOK || !bytes.Contains(inspect.Body.Bytes(), []byte(`"resetScopes"`)) {
		t.Fatalf("inspect status = %d body=%s", inspect.Code, inspect.Body.String())
	}
}

func TestGLADEResetScopesPreserveAndClearExpectedState(t *testing.T) {
	// Reset keeps the setup catalog across every supported REST request form.
	tests := []struct {
		name         string
		scope        string
		wantAccounts int
		wantUsers    int
		wantProfiles int
		wantNoOps    string
	}{
		// 38 profiles (profile_usertype): the 13 setup profiles plus the 25 profile-owned sets
		// of the permission_set_inventory capture (API 62.0 and 67.0) that
		// name no setup profile.
		{name: "data", scope: "data", wantAccounts: 0, wantUsers: 2, wantProfiles: 38},
		{name: "users", scope: "users", wantAccounts: 1, wantUsers: 1, wantProfiles: 38},
		{name: "platform", scope: "platform", wantAccounts: 1, wantUsers: 1, wantProfiles: 38},
		{name: "all", scope: "all", wantAccounts: 0, wantUsers: 1, wantProfiles: 38},
		{name: "limits async", scope: "limits,async", wantAccounts: 1, wantUsers: 2, wantProfiles: 38, wantNoOps: "limits,async"},
	}
	for _, api := range storage.SupportedRESTAPIVersions {
		t.Run(api, func(t *testing.T) {
			for _, route := range []string{"path", "query", "body"} {
				t.Run(route, func(t *testing.T) {
					for _, tt := range tests {
						t.Run(tt.name, func(t *testing.T) {
							org := resetScopeTestOrg()
							account := org.Objects["Account"]
							account.SetPurgedID("001000000000099", true)
							org.Objects["Account"] = account
							org.APIVersion = api
							store := &memoryStore{}
							handler := NewWithStore(&org, store)

							reset := httptest.NewRecorder()
							path, body := "/services/data/v"+api+"/glade/reset", ""
							switch route {
							case "path":
								path += "/" + tt.scope
							case "query":
								path += "?scope=" + tt.scope
							case "body":
								body = `{"scope":"` + tt.scope + `"}`
							}
							handler.ServeHTTP(reset, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
							if reset.Code != http.StatusOK {
								t.Fatalf("reset status = %d body=%s", reset.Code, reset.Body.String())
							}
							if store.saves != 1 {
								t.Fatalf("reset saves=%d, want 1", store.saves)
							}
							for name, state := range map[string]storage.OrgState{"memory": org, "persisted": store.last} {
								wantPurged := tt.scope != "all" && tt.scope != "data"
								if got := state.Objects["Account"].PurgedIDs[storage.IDIdentityKey("001000000000099")]; got != wantPurged {
									t.Errorf("%s purged Account after %s reset = %t, want %t", name, tt.scope, got, wantPurged)
								}
								summary := storage.InspectOrg("", state)
								if summary.ByObject["Account"] != tt.wantAccounts || summary.Users != tt.wantUsers || summary.Profiles != tt.wantProfiles {
									t.Fatalf("%s summary: accounts=%d users=%d profiles=%d; want %d/%d/%d", name, summary.ByObject["Account"], summary.Users, summary.Profiles, tt.wantAccounts, tt.wantUsers, tt.wantProfiles)
								}
							}
							var payload struct {
								NoOpScopes []string `json:"noOpScopes"`
							}
							if err := json.Unmarshal(reset.Body.Bytes(), &payload); err != nil {
								t.Fatal(err)
							}
							if got := strings.Join(payload.NoOpScopes, ","); got != tt.wantNoOps {
								t.Fatalf("no-op scopes = %q, want %q", got, tt.wantNoOps)
							}
						})
					}
				})
			}
		})
	}
}

func TestGLADEScopedResetRejectsUnknownScope(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	reset := httptest.NewRecorder()
	handler.ServeHTTP(reset, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset/nope", nil))
	if reset.Code != http.StatusBadRequest {
		t.Fatalf("reset status = %d body=%s", reset.Code, reset.Body.String())
	}
}

func TestGLADEScopedResetDeduplicatesAndAllWins(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	org.Objects["Account"].Records["001000000000001"] = storage.Record{
		ID: "001000000000001",
		Fields: map[string]storage.Value{
			"Id":   storage.StringValue("001000000000001"),
			"Name": storage.StringValue("Acme"),
		},
	}
	handler := New(&org)

	reset := httptest.NewRecorder()
	handler.ServeHTTP(reset, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset?scope=all,data,data", nil))
	if reset.Code != http.StatusOK {
		t.Fatalf("reset status = %d body=%s", reset.Code, reset.Body.String())
	}
	if !bytes.Contains(reset.Body.Bytes(), []byte(`"scopes":["all","data"]`)) {
		t.Fatalf("reset response missing deduplicated scopes: %s", reset.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("account records after reset = %d", got)
	}
	if got := len(org.Objects["User"].Records); got != 1 {
		t.Fatalf("user records after reset = %d", got)
	}
}

func TestGLADEFixtureAndResetDoNotMutateOrgOnStoreFailure(t *testing.T) {
	t.Run("fixture", func(t *testing.T) {
		org := testOrg()
		handler := NewWithStore(&org, &failingStore{})

		seed := httptest.NewRecorder()
		handler.ServeHTTP(seed, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture", strings.NewReader(`{
  "version":"glade.storage.v1",
  "objects":[{"name":"Account","records":[{"alias":"acme","fields":{"Name":{"kind":"string","string":"Acme"}}}]}]
}`)))
		assertSalesforceError(t, seed, http.StatusInternalServerError, "SERVER_ERROR", "store failed")
		if got := len(org.Objects["Account"].Records); got != 0 {
			t.Fatalf("account records after failed fixture load = %d", got)
		}
	})
	t.Run("reset", func(t *testing.T) {
		org := resetScopeTestOrg()
		handler := NewWithStore(&org, &failingStore{})

		reset := httptest.NewRecorder()
		handler.ServeHTTP(reset, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/reset/data", nil))
		assertSalesforceError(t, reset, http.StatusInternalServerError, "SERVER_ERROR", "store failed")
		summary := storage.InspectOrg("", org)
		if summary.ByObject["Account"] != 1 || summary.Users != 2 {
			t.Fatalf("summary after failed reset = %#v", summary)
		}
	})
}

func TestIdentityLimitsDescribeRecentAndNormalRESTPayloads(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"Acme"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}

	identity := httptest.NewRecorder()
	handler.ServeHTTP(identity, httptest.NewRequest(http.MethodGet, "/id/00D000000000mH2/005000000000001", nil))
	if identity.Code != http.StatusOK || !bytes.Contains(identity.Body.Bytes(), []byte(`"user_id"`)) {
		t.Fatalf("identity status = %d body=%s", identity.Code, identity.Body.String())
	}

	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil))
	if userinfo.Code != http.StatusOK || !bytes.Contains(userinfo.Body.Bytes(), []byte(`"preferred_username"`)) {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}

	limits := httptest.NewRecorder()
	handler.ServeHTTP(limits, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/limits", nil))
	if limits.Code != http.StatusOK || !bytes.Contains(limits.Body.Bytes(), []byte(`DailyApiRequests`)) {
		t.Fatalf("limits status = %d body=%s", limits.Code, limits.Body.String())
	}

	describe := httptest.NewRecorder()
	handler.ServeHTTP(describe, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/describe", nil))
	if describe.Code != http.StatusOK || !bytes.Contains(describe.Body.Bytes(), []byte(`"fields"`)) {
		t.Fatalf("describe status = %d body=%s", describe.Code, describe.Body.String())
	}

	recent := httptest.NewRecorder()
	handler.ServeHTTP(recent, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/sobjects/Account/recent", nil))
	if recent.Code != http.StatusOK || !bytes.Contains(recent.Body.Bytes(), []byte(`"Acme"`)) {
		t.Fatalf("recent status = %d body=%s", recent.Code, recent.Body.String())
	}
}

func TestLimitsPayloadIncludesCommonStableKeys(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/limits", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("limits status = %d body=%s", res.Code, res.Body.String())
	}

	var payload map[string]localAPILimit
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		"DailyApiRequests",
		"DailyAsyncApexExecutions",
		"ConcurrentAsyncGetReportInstances",
		"ConcurrentSyncReportRuns",
		"DailyBulkApiBatches",
		"DailyBulkV2QueryJobs",
		"DailyDurableGenericStreamingApiEvents",
		"DailyStreamingApiEvents",
		"DataStorageMB",
		"FileStorageMB",
		"HourlyAsyncReportRuns",
		"HourlyDashboardRefreshes",
		"HourlyDashboardResults",
		"HourlyDashboardStatuses",
		"HourlyLongTermIdMapping",
		"HourlyODataCallout",
		"HourlyPublishedPlatformEvents",
		"HourlyPublishedStandardVolumePlatformEvents",
		"MassEmail",
		"Package2VersionCreates",
		"PermissionSets",
		"SingleEmail",
		"StreamingApiConcurrentClients",
	} {
		limit, ok := payload[key]
		if !ok {
			t.Fatalf("limits payload missing %s in %#v", key, payload)
		}
		if limit.Max <= 0 || limit.Remaining != limit.Max {
			t.Fatalf("limit %s = %#v, want positive Max with Remaining == Max", key, limit)
		}
	}

	if payload["DataStorageMB"].Max != 512 || payload["StreamingApiConcurrentClients"].Max != 20 {
		t.Fatalf("representative limits changed: DataStorageMB=%#v StreamingApiConcurrentClients=%#v", payload["DataStorageMB"], payload["StreamingApiConcurrentClients"])
	}
}

func TestLocalUserContextDefaultsToDeterministicUser(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000009", "other@example.test", "other@example.test", "Other User")
	handler := New(&org)

	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil))
	if userinfo.Code != http.StatusOK {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(userinfo.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["user_id"] != storage.DefaultUserID || payload["preferred_username"] != "system@example.invalid" {
		t.Fatalf("userinfo payload = %#v", payload)
	}
}

func TestLocalUserContextAuthorizationBearerSelectsUser(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "ada@example.test", "ada.alias@example.test", "Ada Trail")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil)
	req.Header.Set("Authorization", "Bearer 005000000000123")
	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, req)
	if userinfo.Code != http.StatusOK {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(userinfo.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["user_id"] != "005000000000123" || payload["preferred_username"] != "ada@example.test" || payload["email"] != "ada.alias@example.test" || payload["name"] != "Ada Trail" {
		t.Fatalf("userinfo payload = %#v", payload)
	}
}

func TestLocalUserContextHeaderSelectsUserForIdentity(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "ada@example.test", "ada.alias@example.test", "Ada Trail")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodGet, "/id/00D000000000mH2/005000000000001", nil)
	req.Header.Set("X-GLADE-User-Id", "005000000000123")
	identity := httptest.NewRecorder()
	handler.ServeHTTP(identity, req)
	if identity.Code != http.StatusOK {
		t.Fatalf("identity status = %d body=%s", identity.Code, identity.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(identity.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["user_id"] != "005000000000123" || payload["username"] != "ada@example.test" || payload["display_name"] != "Ada Trail" {
		t.Fatalf("identity payload = %#v", payload)
	}
}

func TestLocalUserContextUnknownHeaderFallsBackToDeterministicDefault(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "ada@example.test", "ada.alias@example.test", "Ada Trail")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil)
	req.Header.Set("X-GLADE-User-Id", "005999999999999")
	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, req)
	if userinfo.Code != http.StatusOK {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(userinfo.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["user_id"] != storage.DefaultUserID {
		t.Fatalf("userinfo payload = %#v", payload)
	}
}

func TestLocalUserContextUsesLexicographicUserWhenDefaultMissing(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	userObject := org.Objects["User"]
	delete(userObject.Records, storage.DefaultUserID)
	userObject.Records["005000000000200"] = userRecordForTest("005000000000200", "zulu@example.test", "zulu@example.test", "Zulu User")
	userObject.Records["005000000000100"] = userRecordForTest("005000000000100", "alpha@example.test", "alpha@example.test", "Alpha User")
	org.Objects["User"] = userObject
	handler := New(&org)

	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil))
	if userinfo.Code != http.StatusOK {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(userinfo.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["user_id"] != "005000000000100" || payload["preferred_username"] != "alpha@example.test" {
		t.Fatalf("userinfo payload = %#v", payload)
	}
}

func TestIdentityAndUserInfoExposeConservativeOpenIDShape(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "ada@example.test", "ada.alias@example.test", "Ada Trail")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil)
	req.Header.Set("Authorization", "Bearer 005000000000123")
	userinfo := httptest.NewRecorder()
	handler.ServeHTTP(userinfo, req)
	if userinfo.Code != http.StatusOK {
		t.Fatalf("userinfo status = %d body=%s", userinfo.Code, userinfo.Body.String())
	}
	var userPayload map[string]any
	if err := json.Unmarshal(userinfo.Body.Bytes(), &userPayload); err != nil {
		t.Fatal(err)
	}
	if userPayload["sub"] != "005000000000123" || userPayload["profile"] == "" || userPayload["email_verified"] != true || userPayload["zoneinfo"] != "UTC" || userPayload["locale"] != "en_US" {
		t.Fatalf("userinfo OpenID payload = %#v", userPayload)
	}
	if urls, ok := userPayload["urls"].(map[string]any); !ok || urls["rest"] == "" || urls["query"] == "" {
		t.Fatalf("userinfo urls = %#v", userPayload["urls"])
	}

	identityReq := httptest.NewRequest(http.MethodGet, "/id/00D000000000mH2/005000000000123", nil)
	identity := httptest.NewRecorder()
	handler.ServeHTTP(identity, identityReq)
	if identity.Code != http.StatusOK {
		t.Fatalf("identity status = %d body=%s", identity.Code, identity.Body.String())
	}
	var identityPayload map[string]any
	if err := json.Unmarshal(identity.Body.Bytes(), &identityPayload); err != nil {
		t.Fatal(err)
	}
	urls, ok := identityPayload["urls"].(map[string]any)
	if !ok || urls["enterprise"] == "" || urls["sobjects"] == "" || identityPayload["active"] != true {
		t.Fatalf("identity payload = %#v", identityPayload)
	}
}

func TestOAuthUnsupportedStubsAreExplicit(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)

	for _, tc := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "introspect", method: http.MethodPost, path: "/services/oauth2/introspect"},
		{name: "authorize", method: http.MethodGet, path: "/services/oauth2/authorize?response_type=code&client_id=local&redirect_uri=http://localhost/callback"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", "Full OAuth flows are not implemented")
		})
	}
}

func TestOAuthTokenReturnsRandomLocalBearer(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	addUser(&org, "005000000000123", "ada@example.test", "ada.alias@example.test", "Ada Trail")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodPost, "/services/oauth2/token", strings.NewReader("grant_type=password"))
	req.Header.Set("X-GLADE-User-Id", "005000000000123")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("token status = %d body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	tok, _ := payload["access_token"].(string)
	if user, ok := issuedTokenUser(tok); !ok || user != "005000000000123" || len(tok) < 43 || strings.HasPrefix(tok, "local-") || payload["token_type"] != "Bearer" || payload["issued_at"] != "0" {
		t.Fatalf("token payload = %#v", payload)
	}
	if !strings.Contains(payload["id"].(string), "/id/00D000000000mH2/005000000000123") || payload["instance_url"] == "" {
		t.Fatalf("token identity payload = %#v", payload)
	}
}

func TestOAuthUnsupportedStubsMethodHandling(t *testing.T) {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	handler := New(&org)

	for _, tc := range []struct {
		name        string
		method      string
		path        string
		allowHeader string
	}{
		{name: "token-get", method: http.MethodGet, path: "/services/oauth2/token", allowHeader: http.MethodPost},
		{name: "introspect-get", method: http.MethodGet, path: "/services/oauth2/introspect", allowHeader: http.MethodPost},
		{name: "authorize-post", method: http.MethodPost, path: "/services/oauth2/authorize", allowHeader: http.MethodGet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			assertSalesforceError(t, rec, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			if got := rec.Header().Get("Allow"); got != tc.allowHeader {
				t.Fatalf("Allow = %q, want %q", got, tc.allowHeader)
			}
		})
	}
}

func TestToolingExecuteAnonymousAndCompositeSObjects(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	exec := httptest.NewRecorder()
	handler.ServeHTTP(exec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"insert new Account(Name = 'From Apex'); System.debug('ok');"}`)))
	if exec.Code != http.StatusOK || !bytes.Contains(exec.Body.Bytes(), []byte(`"success":true`)) || !bytes.Contains(exec.Body.Bytes(), []byte(`"ok"`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", exec.Code, exec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("records after executeAnonymous = %#v", org.Objects["Account"].Records)
	}

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "allOrNone": true,
  "records": [
    {"attributes":{"type":"Account"},"Name":"Composite"}
  ]
}`)))
	if composite.Code != http.StatusOK || !bytes.Contains(composite.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
}

func TestToolingExecuteAnonymousLocalEventBusAndConnectApiStubs(t *testing.T) {
	org := testOrg()
	org.OrgID = "00DLOCAL00000001"
	handler := New(&org)

	body := `{"anonymousBody":"EventBus.publish(new Account(Name = 'Local Event'));"}`
	exec := httptest.NewRecorder()
	handler.ServeHTTP(exec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(body)))
	var eventResult map[string]any
	if err := json.Unmarshal(exec.Body.Bytes(), &eventResult); err != nil {
		t.Fatalf("decode executeAnonymous EventBus response: %v", err)
	}
	// A39 R170/S001: API 62/67 reject a typed Account publish at compile time.
	if exec.Code != http.StatusOK || eventResult["compiled"] != false || eventResult["success"] != false || eventResult["compileProblem"] != "Argument must be a Platform Event sObject type." {
		t.Fatalf("executeAnonymous event/connect status = %d body=%s", exec.Code, exec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatalf("EventBus publish should not persist event payload locally: %#v", org.Objects["Account"].Records)
	}

	connect := httptest.NewRecorder()
	connectBody := `{"anonymousBody":"ConnectApi.OrganizationSettings settings = ConnectApi.Organization.getSettings(); System.assertEquals('00DLOCAL00000001', settings.orgId);"}`
	handler.ServeHTTP(connect, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(connectBody)))
	if connect.Code != http.StatusOK || !bytes.Contains(connect.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("executeAnonymous ConnectApi status = %d body=%s", connect.Code, connect.Body.String())
	}
}

func TestCompositeSObjectsEchoesReferenceIDAndPreservesOrder(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "records": [
    {"attributes":{"type":"Account","referenceId":"first"},"Name":"First"},
    {"attributes":{"type":"Account","referenceId":"second"},"Name":"Second"}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	var results []map[string]any
	if err := json.Unmarshal(composite.Body.Bytes(), &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("results = %#v", results)
	}
	firstID, firstOK := results[0]["id"].(string)
	if results[0]["referenceId"] != "first" || !firstOK || !strings.HasPrefix(firstID, "001") {
		t.Fatalf("first result = %#v", results[0])
	}
	secondID, secondOK := results[1]["id"].(string)
	if results[1]["referenceId"] != "second" || !secondOK || !strings.HasPrefix(secondID, "001") || secondID == firstID {
		t.Fatalf("second result = %#v", results[1])
	}
}

func TestCompositeSObjectsValidatesEdgeEnvelopes(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		wantStatus    int
		wantCode      string
		wantMessageIn string
	}{
		{
			name:          "generic malformed",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite",
			body:          `{"compositeRequest":`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "unexpected EOF",
		},
		{
			name:          "batch malformed",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite/batch",
			body:          `{"batchRequests":`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "unexpected EOF",
		},
		{
			name:          "missing records",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite/sobjects",
			body:          `{"allOrNone":true}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "REQUIRED_FIELD_MISSING",
			wantMessageIn: "records is required",
		},
		{
			name:          "empty records",
			method:        http.MethodPatch,
			path:          serverTestDataPath + "/composite/sobjects",
			body:          `{"records":[]}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "REQUIRED_FIELD_MISSING",
			wantMessageIn: "records is required",
		},
		{
			name:          "malformed attributes",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite/sobjects",
			body:          `{"records":[{"attributes":"Account","Name":"Bad"}]}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "attributes must be a JSON object",
		},
		{
			name:          "malformed reference id",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite/sobjects",
			body:          `{"records":[{"attributes":{"type":"Account","referenceId":7},"Name":"Bad"}]}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "records[0].attributes.referenceId must be a string",
		},
		{
			name:          "blank reference id",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/composite/sobjects",
			body:          `{"records":[{"attributes":{"type":"Account","referenceId":" "},"Name":"Bad"}]}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "REQUIRED_FIELD_MISSING",
			wantMessageIn: "records[0].attributes.referenceId is required when provided",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, tt.wantStatus, tt.wantCode, tt.wantMessageIn)
		})
	}
}

func TestCompositeSObjectsPartialFailureCommitsSuccessWithRowError(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "records": [
    {"attributes":{"type":"Account","referenceId":"good"},"Name":"Good"},
    {"attributes":{"type":"Account","referenceId":"bad"}}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("partial composite status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("partial composite committed records = %d", got)
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != false {
		t.Fatalf("partial composite rows = %#v", rows)
	}
	errors, ok := rows[1]["errors"].([]any)
	if !ok || len(errors) != 1 {
		t.Fatalf("partial composite errors = %#v", rows[1]["errors"])
	}
	firstError, ok := errors[0].(map[string]any)
	fields, fieldsOK := firstError["fields"].([]any)
	if !ok || firstError["statusCode"] != "REQUIRED_FIELD_MISSING" || !strings.Contains(firstError["message"].(string), "Name") || !fieldsOK || len(fields) != 1 || fields[0] != "Name" {
		t.Fatalf("partial composite error row = %#v", firstError)
	}
}

func TestCompositeSObjectsAllOrNoneRollsBackSuccessfulRows(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "allOrNone": true,
  "records": [
    {"attributes":{"type":"Account","referenceId":"good"},"Name":"Good"},
    {"attributes":{"type":"Account","referenceId":"bad"}}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("allOrNone rollback left records = %d", got)
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"good"`)) || !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"bad"`)) {
		t.Fatalf("composite reference ids missing: %s", composite.Body.String())
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`ALL_OR_NONE_OPERATION_ROLLED_BACK`)) {
		t.Fatalf("rollback row error missing: %s", composite.Body.String())
	}
}

func TestCompositeSObjectsUpdateSuccess(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Before One")
	addAccountForTest(&org, "001000000000002", "Before Two")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "records": [
    {"attributes":{"type":"Account","referenceId":"upper"},"Id":"001000000000001","Name":"After One"},
    {"attributes":{"type":"Account","referenceId":"lower"},"id":"001000000000002","Description":"Second description"}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if got := org.Objects["Account"].Records["001000000000001"].Fields["Name"].String; got != "After One" {
		t.Fatalf("updated name = %q", got)
	}
	if got := org.Objects["Account"].Records["001000000000002"].Fields["Description"].String; got != "Second description" {
		t.Fatalf("updated description = %q", got)
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"upper"`)) || !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"lower"`)) {
		t.Fatalf("reference ids missing: %s", composite.Body.String())
	}
}

func TestCompositeSObjectsUpdateIgnoresDuplicateIDCaseFields(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Before")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "records": [
    {"attributes":{"type":"Account"},"Id":"001000000000001","id":"001000000000999","Name":"After"}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if got := org.Objects["Account"].Records["001000000000001"].Fields["Name"].String; got != "After" {
		t.Fatalf("updated name = %q", got)
	}
	if bytes.Contains(composite.Body.Bytes(), []byte("unknown field Account.id")) {
		t.Fatalf("lowercase id leaked into field validation: %s", composite.Body.String())
	}
}

func TestCompositeSObjectsUpdateAllOrNoneRollsBack(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Before")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "allOrNone": true,
  "records": [
    {"attributes":{"type":"Account","referenceId":"good"},"Id":"001000000000001","Name":"After"},
    {"attributes":{"type":"Missing__c","referenceId":"bad"},"Id":"001000000000999","Name":"Bad"}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if got := org.Objects["Account"].Records["001000000000001"].Fields["Name"].String; got != "Before" {
		t.Fatalf("allOrNone rollback changed name = %q", got)
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"good"`)) || !bytes.Contains(composite.Body.Bytes(), []byte(`"referenceId":"bad"`)) {
		t.Fatalf("reference ids missing: %s", composite.Body.String())
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`ALL_OR_NONE_OPERATION_ROLLED_BACK`)) {
		t.Fatalf("rollback row error missing: %s", composite.Body.String())
	}
}

func TestCompositeSObjectsUpdatePartialFailureCommitsSuccessfulRows(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Before")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects", strings.NewReader(`{
  "allOrNone": false,
  "records": [
    {"attributes":{"type":"Account","referenceId":"good"},"Id":"001000000000001","Description":"After"},
    {"attributes":{"type":"Account","referenceId":"bad"},"Id":"001000000000999","Name":"Bad"}
  ]
}`)))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if got := org.Objects["Account"].Records["001000000000001"].Fields["Description"].String; got != "After" {
		t.Fatalf("partial update did not commit successful row = %q", got)
	}
	var rows []map[string]any
	if err := json.Unmarshal(composite.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != false || rows[0]["referenceId"] != "good" || rows[1]["referenceId"] != "bad" {
		t.Fatalf("partial update rows = %#v", rows)
	}
}

func TestCompositeSObjectsDeleteSuccessLocatesObjectsByID(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Delete One")
	addAccountForTest(&org, "001000000000002", "Delete Two")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/composite/sobjects?ids=001000000000001,001000000000002&allOrNone=true", nil))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if !org.Objects["Account"].Records["001000000000001"].System.IsDeleted || !org.Objects["Account"].Records["001000000000002"].System.IsDeleted {
		t.Fatalf("records were not soft deleted: %#v", org.Objects["Account"].Records)
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`"id":"001000000000001"`)) || !bytes.Contains(composite.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("delete result shape = %s", composite.Body.String())
	}
}

func TestCompositeSObjectsDeleteAllOrNoneRollsBackMissingRecord(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Keep One")
	addAccountForTest(&org, "001000000000002", "Keep Two")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/composite/sobjects?ids=001000000000001,001000000000999&allOrNone=true", nil))
	// Native mixed collection delete at APIs 62.0 and 67.0 returns 200.
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if org.Objects["Account"].Records["001000000000001"].System.IsDeleted || org.Objects["Account"].Records["001000000000002"].System.IsDeleted {
		t.Fatalf("allOrNone rollback soft deleted records: %#v", org.Objects["Account"].Records)
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`"id":"001000000000999"`)) || !bytes.Contains(composite.Body.Bytes(), []byte(`INVALID_CROSS_REFERENCE_KEY`)) {
		t.Fatalf("missing delete result shape = %s", composite.Body.String())
	}
	if !bytes.Contains(composite.Body.Bytes(), []byte(`ALL_OR_NONE_OPERATION_ROLLED_BACK`)) {
		t.Fatalf("rollback row error missing: %s", composite.Body.String())
	}
}

func TestCompositeSObjectsDeletePartialFailureCommitsSuccessfulRows(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Delete One")
	addAccountForTest(&org, "001000000000002", "Keep Two")
	handler := New(&org)

	composite := httptest.NewRecorder()
	handler.ServeHTTP(composite, httptest.NewRequest(http.MethodDelete, serverTestDataPath+"/composite/sobjects?ids=001000000000001,001000000000999&allOrNone=false", nil))
	if composite.Code != http.StatusOK {
		t.Fatalf("composite status = %d body=%s", composite.Code, composite.Body.String())
	}
	if !org.Objects["Account"].Records["001000000000001"].System.IsDeleted || org.Objects["Account"].Records["001000000000002"].System.IsDeleted {
		t.Fatalf("partial delete state = %#v", org.Objects["Account"].Records)
	}
	var rows []map[string]any
	if err := json.Unmarshal(composite.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != false {
		t.Fatalf("partial delete rows = %#v", rows)
	}
}

func TestCompositeSObjectTypedRetrieveReturnsRecords(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "One")
	addAccountForTest(&org, "001000000000002", "Two")
	object := org.Objects["Account"]
	first := object.Records["001000000000001"]
	first.Fields["Description"] = storage.StringValue("First description")
	object.Records["001000000000001"] = first
	second := object.Records["001000000000002"]
	second.Fields["External_Id__c"] = storage.StringValue("ext-two")
	object.Records["001000000000002"] = second
	org.Objects["Account"] = object
	handler := New(&org)

	rec := httptest.NewRecorder()
	// NATIVE testdata/conformance/collection_versions/org.tsv "2 get two" 50.0 to 68.0.
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/composite/sobjects/Account?ids=001000000000001,001000000000002&fields=Name,Description,External_Id__c", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("retrieve status = %d body=%s", rec.Code, rec.Body.String())
	}
	var records []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %#v", records)
	}
	if records[0]["Id"] != "001000000000001" || records[0]["Name"] != "One" || records[0]["Description"] != "First description" {
		t.Fatalf("first record = %#v", records[0])
	}
	if records[1]["Id"] != "001000000000002" || records[1]["External_Id__c"] != "ext-two" {
		t.Fatalf("second record = %#v", records[1])
	}
}

func TestCompositeSObjectTypedRetrieveProjectsFields(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Projected")
	object := org.Objects["Account"]
	record := object.Records["001000000000001"]
	record.Fields["Description"] = storage.StringValue("Shown")
	record.Fields["External_Id__c"] = storage.StringValue("hidden")
	object.Records["001000000000001"] = record
	org.Objects["Account"] = object
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverAlternateDataPath+"/composite/sobjects/Account?ids=001000000000001&fields=Name,Description", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("retrieve status = %d body=%s", rec.Code, rec.Body.String())
	}
	// NATIVE testdata/conformance/collection_versions/org.tsv "2 get two" 50.0 to 68.0.
	var records []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("records = %#v", records)
	}
	row := records[0]
	if row["Id"] != "001000000000001" || row["Name"] != "Projected" || row["Description"] != "Shown" {
		t.Fatalf("projected row = %#v", row)
	}
	if _, ok := row["External_Id__c"]; ok {
		t.Fatalf("projection included External_Id__c: %#v", row)
	}
	if _, ok := row["Description"]; !ok {
		t.Fatalf("projection omitted requested description: %#v", row)
	}
	attrs, ok := row["attributes"].(map[string]any)
	if !ok || attrs["url"] != serverAlternateDataPath+"/sobjects/Account/001000000000001" {
		t.Fatalf("attributes = %#v", row["attributes"])
	}
}

func TestCompositeSObjectTypedRetrieveValidatesRequest(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantCode   string
	}{
		{
			name:       "missing ids",
			path:       serverTestDataPath + "/composite/sobjects/Account",
			wantStatus: http.StatusBadRequest,
			wantCode:   "REQUIRED_FIELD_MISSING",
		},
		{
			name:       "empty id",
			path:       serverTestDataPath + "/composite/sobjects/Account?ids=001000000000001,&fields=Name",
			wantStatus: http.StatusBadRequest,
			wantCode:   "MALFORMED_ID",
		},
		{
			name:       "unknown field",
			path:       serverTestDataPath + "/composite/sobjects/Account?ids=001000000000001&fields=Nope__c",
			wantStatus: http.StatusBadRequest,
			wantCode:   "INVALID_FIELD",
		},
		{
			name:       "unknown object",
			path:       serverTestDataPath + "/composite/sobjects/Missing__c?ids=a00000000000001",
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			addAccountForTest(&org, "001000000000001", "One")
			addAccountForTest(&org, "001000000000002", "Deleted")
			object := org.Objects["Account"]
			deleted := object.Records["001000000000002"]
			deleted.System.IsDeleted = true
			object.Records["001000000000002"] = deleted
			org.Objects["Account"] = object
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			assertSalesforceError(t, rec, tt.wantStatus, tt.wantCode, "")
		})
	}
}

// NATIVE testdata/conformance/collection_versions/org.tsv "3 get without fields" 62.0. No
// row has a blank parameter: it names no field either.
func TestCompositeSObjectTypedRetrieveNeedsFields(t *testing.T) {
	org := testOrg()
	addAccountForTest(&org, "001000000000001", "Full")
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/composite/sobjects/Account?ids=001000000000001&fields=%20", nil))
	assertSalesforceError(t, rec, http.StatusBadRequest, "REQUIRED_FIELD_MISSING", "At least 1 Field is required.")
}

func TestCompositeSObjectTypedUpsertCreatesAndUpdates(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "records": [
    {"attributes":{"referenceId":"created"},"Name":"Created","External_Id__c":"ext-1"}
  ]
}`)))
	if create.Code != http.StatusOK {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	var createResults []map[string]any
	if err := json.Unmarshal(create.Body.Bytes(), &createResults); err != nil {
		t.Fatal(err)
	}
	if len(createResults) != 1 || createResults[0]["success"] != true || createResults[0]["created"] != true || createResults[0]["referenceId"] != "created" {
		t.Fatalf("create results = %#v", createResults)
	}
	id, _ := createResults[0]["id"].(string)
	if id == "" {
		t.Fatalf("created id missing: %#v", createResults[0])
	}

	update := httptest.NewRecorder()
	handler.ServeHTTP(update, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "records": [
    {"attributes":{"referenceId":"updated"},"Name":"Updated","External_Id__c":"EXT-1"}
  ]
}`)))
	if update.Code != http.StatusOK {
		t.Fatalf("update status = %d body=%s", update.Code, update.Body.String())
	}
	var updateResults []map[string]any
	if err := json.Unmarshal(update.Body.Bytes(), &updateResults); err != nil {
		t.Fatal(err)
	}
	if len(updateResults) != 1 || updateResults[0]["success"] != true || updateResults[0]["created"] != false || updateResults[0]["id"] != id || updateResults[0]["referenceId"] != "updated" {
		t.Fatalf("update results = %#v", updateResults)
	}
	if got := org.Objects["Account"].Records[storage.ID(id)].Fields["Name"].String; got != "Updated" {
		t.Fatalf("updated name = %q", got)
	}
}

func TestCompositeSObjectTypedUpsertAllOrNoneRollsBack(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "allOrNone": true,
  "records": [
    {"attributes":{"referenceId":"good"},"Name":"Good","External_Id__c":"good-1"},
    {"attributes":{"referenceId":"bad"},"External_Id__c":"bad-1"}
  ]
}`)))
	// Native mixed collection upsert at APIs 62.0 and 67.0 returns 200.
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("allOrNone rollback left records = %d", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"good"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"referenceId":"bad"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`REQUIRED_FIELD_MISSING`)) {
		t.Fatalf("upsert rollback body = %s", rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`ALL_OR_NONE_OPERATION_ROLLED_BACK`)) {
		t.Fatalf("rollback row error missing: %s", rec.Body.String())
	}
}

func TestCompositeSObjectTypedUpsertMissingExternalIDReturnsRowError(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "records": [
    {"attributes":{"referenceId":"missing"},"Name":"Missing External"}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("missing external id status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("missing external id inserted records = %d", got)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"success":false`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`MISSING_ARGUMENT`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`External_Id__c`)) {
		t.Fatalf("missing external id body = %s", rec.Body.String())
	}
}

func TestCompositeSObjectTypedUpsertPartialFailureCommitsSuccessfulRows(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "records": [
    {"attributes":{"referenceId":"good"},"Name":"Good","External_Id__c":"good-1"},
    {"attributes":{"referenceId":"bad"},"External_Id__c":"bad-1"}
  ]
}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := len(org.Objects["Account"].Records); got != 1 {
		t.Fatalf("partial upsert committed records = %d", got)
	}
	var rows []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0]["success"] != true || rows[1]["success"] != false || rows[0]["created"] != true || rows[1]["created"] != true {
		t.Fatalf("partial upsert rows = %#v", rows)
	}
}

func TestCompositeSObjectTypedUpsertRejectsMalformedAttributes(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/External_Id__c", strings.NewReader(`{
  "records": [
    {"attributes":{"referenceId":42},"Name":"Bad","External_Id__c":"bad-1"}
  ]
}`)))
	assertSalesforceError(t, rec, http.StatusBadRequest, "JSON_PARSER_ERROR", "records[0].attributes.referenceId must be a string")
}

func TestCompositeSObjectTypedUpsertRejectsNonExternalField(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/Description", strings.NewReader(`{"records":[]}`)))
	assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIELD", "not an external id")
}

func TestCompositeSObjectTypedUpsertRejectsUnknownExternalField(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, serverTestDataPath+"/composite/sobjects/Account/Missing_Key__c", strings.NewReader(`{"records":[]}`)))
	assertSalesforceError(t, rec, http.StatusBadRequest, "INVALID_FIELD", "unknown external id field")
}

func TestCompositeNamespaceDiscoveryListsSupportedGenericRoutes(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/composite", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("discovery status = %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"batch"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"tree"`)) {
		t.Fatalf("discovery body = %s", rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte(`"unsupported":["batch"`)) {
		t.Fatalf("batch should not be listed as unsupported: %s", rec.Body.String())
	}
}

func TestCompositeNamespaceUnsupportedStubs(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		wantMessageIn string
	}{
		{
			name:          "composite sobject typed collection delete",
			method:        http.MethodDelete,
			path:          serverTestDataPath + "/composite/sobjects/Account",
			wantMessageIn: "Composite sObject collection delete routes",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, http.StatusNotImplemented, "UNSUPPORTED_FEATURE", tt.wantMessageIn)
		})
	}
}

func TestToolingExecuteAnonymousUsesServerLimitMode(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.LimitMode = vm.LimitModeStrict
	handler.LimitCaps = vm.LimitCaps{
		Queries:       100,
		QueryRows:     50000,
		DMLStatements: 150,
		DMLRows:       10000,
		HeapSize:      6000000,
		CPUTimeMS:     0,
		FutureCalls:   50,
		QueueableJobs: 50,
		BatchJobs:     5,
		ScheduledJobs: 100,
		AsyncJobs:     50,
		EmailInvokes:  10,
		Callouts:      100,
	}

	exec := httptest.NewRecorder()
	handler.ServeHTTP(exec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"System.debug('limited');"}`)))
	if exec.Code != http.StatusOK || !bytes.Contains(exec.Body.Bytes(), []byte(`"success":false`)) || !bytes.Contains(exec.Body.Bytes(), []byte(`System.LimitException`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", exec.Code, exec.Body.String())
	}
}

func TestToolingExecuteAnonymousUsesLimitProfileWithExplicitCaps(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.LimitProfile = "strict-async"
	handler.LimitCaps = vm.LimitCaps{
		Queries:             7,
		QueryRows:           50000,
		DMLStatements:       150,
		DMLRows:             10000,
		HeapSize:            12 * 1024 * 1024,
		CPUTimeMS:           60000,
		Callouts:            100,
		AsyncJobs:           50,
		FutureCalls:         50,
		QueueableJobs:       50,
		BatchJobs:           5,
		ScheduledJobs:       100,
		EmailInvokes:        10,
		SOSLQueries:         20,
		QueryLocatorRows:    10000,
		RunAs:               100,
		Savepoints:          5,
		SavepointRollbacks:  100,
		PublishImmediateDML: 150,
	}

	exec := httptest.NewRecorder()
	handler.ServeHTTP(exec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"System.assertEquals(7, Limits.getLimitQueries());"}`)))
	if exec.Code != http.StatusOK || !bytes.Contains(exec.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", exec.Code, exec.Body.String())
	}
}

func TestToolingExecuteAnonymousAcceptsFormAnonymousBody(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	form := url.Values{"anonymousBody": {"System.debug('form body');"}}
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) || !bytes.Contains(rec.Body.Bytes(), []byte("form body")) {
		t.Fatalf("executeAnonymous form status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolingExecuteAnonymousAcceptsFormSourceFallback(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	form := url.Values{"source": {"System.debug('form source');"}}
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) || !bytes.Contains(rec.Body.Bytes(), []byte("form source")) {
		t.Fatalf("executeAnonymous form source status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolingExecuteAnonymousMalformedJSONReportsCompileProblem(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body := rec.Body.Bytes()
	if rec.Code != http.StatusOK ||
		!bytes.Contains(body, []byte(`"success":false`)) ||
		!bytes.Contains(body, []byte(`"compiled":false`)) ||
		!bytes.Contains(body, []byte(`"compileProblem":"unexpected`)) ||
		bytes.Contains(body, []byte("anonymousBody is required")) {
		t.Fatalf("executeAnonymous malformed JSON status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolingExecuteAnonymousValidatesBodyEdges(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		content  string
		contains []string
	}{
		{
			name:    "missing GET body",
			method:  http.MethodGet,
			path:    serverTestDataPath + "/tooling/executeAnonymous",
			content: "",
			contains: []string{
				`"compiled":false`,
				`"success":false`,
				`"compileProblem":"Unexpected token '\u003cEOF\u003e'."`,
			},
		},
		{
			name:    "missing JSON field",
			method:  http.MethodPost,
			path:    serverTestDataPath + "/tooling/executeAnonymous",
			body:    `{}`,
			content: "application/json",
			contains: []string{
				`"compiled":false`,
				`"success":false`,
				"anonymousBody is required",
			},
		},
		{
			name:    "malformed form",
			method:  http.MethodPost,
			path:    serverTestDataPath + "/tooling/executeAnonymous",
			body:    "anonymousBody=%ZZ",
			content: "application/x-www-form-urlencoded",
			contains: []string{
				`"compiled":false`,
				`"success":false`,
				"invalid URL escape",
			},
		},
		{
			name:   "malformed body without content type",
			method: http.MethodPost,
			path:   serverTestDataPath + "/tooling/executeAnonymous",
			body:   "anonymousBody=%ZZ",
			contains: []string{
				`"compiled":false`,
				`"success":false`,
				"invalid URL escape",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.content != "" {
				req.Header.Set("Content-Type", tt.content)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("executeAnonymous status = %d body=%s", rec.Code, rec.Body.String())
			}
			for _, want := range tt.contains {
				if !bytes.Contains(rec.Body.Bytes(), []byte(want)) {
					t.Fatalf("executeAnonymous body missing %q: %s", want, rec.Body.String())
				}
			}
			if got := len(org.Objects["Account"].Records); got != 0 {
				t.Fatalf("validation failure committed %d records", got)
			}
		})
	}
}

func TestToolingExecuteAnonymousRejectsOversizePostBody(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	body := `{"anonymousBody":"` + strings.Repeat("x", maxLocalRequestBodyBytes+1) + `"}`
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assertSalesforceError(t, rec, http.StatusRequestEntityTooLarge, "REQUEST_LIMIT_EXCEEDED", "request body too large")
	if got := len(org.Objects["Account"].Records); got != 0 {
		t.Fatalf("oversize executeAnonymous committed %d records", got)
	}
}

func TestToolingExecuteAnonymousStillAcceptsGetAnonymousBody(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	query := url.Values{"anonymousBody": {"System.debug('get body');"}}
	req := httptest.NewRequest(http.MethodGet, serverTestDataPath+"/tooling/executeAnonymous?"+query.Encode(), nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) || !bytes.Contains(rec.Body.Bytes(), []byte("get body")) {
		t.Fatalf("executeAnonymous GET status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolingExecuteAnonymousStillAcceptsJSONWithoutContentType(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"System.debug('json body');"}`))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) || !bytes.Contains(rec.Body.Bytes(), []byte("json body")) {
		t.Fatalf("executeAnonymous JSON without content type status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestToolingExecuteAnonymousPersistsAcrossSQLiteBackedCalls(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "glade.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	userID := storage.ID("005000000000779")
	addUser(&org, userID, "sqlite@example.test", "sqlite-email@example.test", "SQLite User")
	handler := NewWithStore(&org, store)

	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"insert new Account(Name = 'SQLite One');"}`))
	firstReq.Header.Set("Authorization", "Bearer "+string(userID))
	handler.ServeHTTP(first, firstReq)
	if first.Code != http.StatusOK || !bytes.Contains(first.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("first executeAnonymous status = %d body=%s", first.Code, first.Body.String())
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	restartedStore, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer restartedStore.Close()
	restartedOrg, err := restartedStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	restarted := NewWithStore(&restartedOrg, restartedStore)

	secondBody := `{
  "anonymousBody": "List<Account> rows = [SELECT Id, Name, CreatedById, OwnerId FROM Account WHERE Name = 'SQLite One']; System.assertEquals(1, rows.size()); Account row = rows.get(0); System.assertEquals('005000000000779', row.CreatedById); System.assertEquals('005000000000779', row.OwnerId); row.Name = 'SQLite Two'; update row;"
}`
	second := httptest.NewRecorder()
	restarted.ServeHTTP(second, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(secondBody)))
	if second.Code != http.StatusOK || !bytes.Contains(second.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("second executeAnonymous status = %d body=%s", second.Code, second.Body.String())
	}

	query := httptest.NewRecorder()
	restarted.ServeHTTP(query, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/query?q=SELECT%20Id,%20Name%20FROM%20Account%20WHERE%20Name%20=%20'SQLite%20Two'", nil))
	if query.Code != http.StatusOK || !bytes.Contains(query.Body.Bytes(), []byte(`"totalSize":1`)) || !bytes.Contains(query.Body.Bytes(), []byte("SQLite Two")) {
		t.Fatalf("query after restart status = %d body=%s", query.Code, query.Body.String())
	}

	identityReq := httptest.NewRequest(http.MethodGet, "/services/oauth2/userinfo", nil)
	identityReq.Header.Set("Authorization", "Bearer "+string(userID))
	identity := httptest.NewRecorder()
	restarted.ServeHTTP(identity, identityReq)
	if identity.Code != http.StatusOK || !bytes.Contains(identity.Body.Bytes(), []byte(`"user_id":"005000000000779"`)) || !bytes.Contains(identity.Body.Bytes(), []byte(`"preferred_username":"sqlite@example.test"`)) {
		t.Fatalf("userinfo after executeAnonymous status = %d body=%s", identity.Code, identity.Body.String())
	}
}

func TestToolingExecuteAnonymousFailureShapesDoNotCommit(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		limitMode  vm.LimitMode
		limitCaps  vm.LimitCaps
		want       []string
		notCreated string
	}{
		{
			name: "compile error",
			body: `{"anonymousBody":"Account a = ; insert new Account(Name = 'Compile Edge');"}`,
			want: []string{
				`"compiled":false`,
				`"success":false`,
				`"exceptionMessage":null`,
				`"compileProblem":`,
			},
			notCreated: "Compile Edge",
		},
		{
			name: "runtime error",
			body: `{"anonymousBody":"insert new Account(Name = 'Runtime Edge'); System.debug('before runtime'); System.assert(false);"}`,
			want: []string{
				`"compiled":true`,
				`"success":false`,
				`"compileProblem":null`,
				`"exceptionMessage":`,
				"before runtime",
			},
			notCreated: "Runtime Edge",
		},
		{
			name:      "strict limit",
			body:      `{"anonymousBody":"for (Integer i = 0; i < 151; i++) { insert new Account(Name = 'Limit Rollback'); }"}`,
			limitMode: vm.LimitModeStrict,
			limitCaps: vm.LimitCaps{
				Queries:       100,
				QueryRows:     50000,
				DMLStatements: 150,
				DMLRows:       10000,
				HeapSize:      6000000,
				CPUTimeMS:     10000,
				FutureCalls:   50,
				QueueableJobs: 50,
				BatchJobs:     5,
				ScheduledJobs: 100,
				AsyncJobs:     50,
				EmailInvokes:  10,
				Callouts:      100,
			},
			want: []string{
				`"compiled":true`,
				`"success":false`,
				`"compileProblem":null`,
				"System.LimitException",
				"Too many dmlStatements",
			},
			notCreated: "Limit Rollback",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			if tt.limitMode != "" {
				handler.LimitMode = tt.limitMode
				handler.LimitCaps = tt.limitCaps
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(tt.body)))
			if rec.Code != http.StatusOK {
				t.Fatalf("executeAnonymous status = %d body=%s", rec.Code, rec.Body.String())
			}
			for _, want := range tt.want {
				if !bytes.Contains(rec.Body.Bytes(), []byte(want)) {
					t.Fatalf("executeAnonymous body missing %q: %s", want, rec.Body.String())
				}
			}
			for _, record := range org.Objects["Account"].Records {
				if record.Fields["Name"].String == tt.notCreated {
					t.Fatalf("%s committed failed record %#v", tt.name, record)
				}
			}
		})
	}
}

func TestServerRollsBackFailedRequestTransactions(t *testing.T) {
	org := testOrg()
	handler := New(&org)

	exec := httptest.NewRecorder()
	handler.ServeHTTP(exec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(`{"anonymousBody":"insert new Account(Name = 'Transient'); System.assert(false);"}`)))
	if exec.Code != http.StatusOK || !bytes.Contains(exec.Body.Bytes(), []byte(`"success":false`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", exec.Code, exec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatalf("executeAnonymous rollback left records = %#v", org.Objects["Account"].Records)
	}

	store := &failingStore{}
	handler = NewWithStore(&org, store)
	create := httptest.NewRecorder()
	handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"PersistFail"}`)))
	if create.Code != http.StatusInternalServerError {
		t.Fatalf("create status = %d body=%s", create.Code, create.Body.String())
	}
	if len(org.Objects["Account"].Records) != 0 {
		t.Fatalf("persist failure rollback left records = %#v", org.Objects["Account"].Records)
	}
}

func TestExecuteAnonymousUsesHeaderUserContext(t *testing.T) {
	org := testOrg()
	userID := storage.ID("005000000000777")
	addUser(&org, userID, "trail@example.test", "trail-email@example.test", "Trail User")
	handler := New(&org)

	payload, err := json.Marshal(map[string]string{"anonymousBody": `
// A30 J016 and A26 R008 (API 62/67): UserInfo.getUserId() returns 18 characters.
System.assert('005000000000777AAA'.equals(UserInfo.getUserId()));
System.assertEquals('trail@example.test', UserInfo.getUserName());
System.assertEquals('trail-email@example.test', UserInfo.getUserEmail());
insert new Account(Name = 'Header User');
`})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(string(payload)))
	req.Header.Set("X-GLADE-User-Id", string(userID))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", rec.Code, rec.Body.String())
	}

	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("account records = %d, want 1", len(org.Objects["Account"].Records))
	}
	for _, record := range org.Objects["Account"].Records {
		if record.System.CreatedByID != userID || record.System.OwnerID != userID {
			t.Fatalf("system user fields = %#v, want CreatedById/OwnerId %s", record.System, userID)
		}
	}
}

func TestExecuteAnonymousUsesBearerUserContext(t *testing.T) {
	org := testOrg()
	userID := storage.ID("005000000000778")
	addUser(&org, userID, "bearer@example.test", "bearer-email@example.test", "Bearer User")
	handler := New(&org)

	payload, err := json.Marshal(map[string]string{"anonymousBody": `
// A30 J016 and A26 R008 (API 62/67): UserInfo.getUserId() returns 18 characters.
System.assert('005000000000778AAA'.equals(UserInfo.getUserId()));
System.assertEquals('bearer@example.test', UserInfo.getUserName());
System.assertEquals('bearer-email@example.test', UserInfo.getUserEmail());
`})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/tooling/executeAnonymous", strings.NewReader(string(payload)))
	req.Header.Set("Authorization", "Bearer "+string(userID))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"success":true`)) {
		t.Fatalf("executeAnonymous status = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRESTDMLUsesBearerUserContext(t *testing.T) {
	org := testOrg()
	userID := storage.ID("005000000000779")
	addUser(&org, userID, "rest@example.test", "rest-email@example.test", "REST User")
	handler := New(&org)

	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"Bearer REST"}`))
	req.Header.Set("Authorization", "Bearer "+string(userID))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	if len(org.Objects["Account"].Records) != 1 {
		t.Fatalf("account records = %d, want 1", len(org.Objects["Account"].Records))
	}
	for _, record := range org.Objects["Account"].Records {
		if record.System.CreatedByID != userID || record.System.OwnerID != userID || record.System.LastModifiedByID != userID {
			t.Fatalf("system user fields = %#v, want bearer user %s", record.System, userID)
		}
	}
}

func TestServerSerializesConcurrentMutations(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	const requests = 8
	var wg sync.WaitGroup
	ids := make(chan storage.ID, requests)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			create := httptest.NewRecorder()
			handler.ServeHTTP(create, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/sobjects/Account", strings.NewReader(`{"Name":"Concurrent"}`)))
			if create.Code != http.StatusCreated {
				t.Errorf("create status = %d body=%s", create.Code, create.Body.String())
				return
			}
			var payload struct {
				ID storage.ID `json:"id"`
			}
			if err := json.Unmarshal(create.Body.Bytes(), &payload); err != nil {
				t.Errorf("decode create body: %v", err)
				return
			}
			ids <- payload.ID
		}()
	}
	wg.Wait()
	close(ids)
	seen := make(map[storage.ID]bool)
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate id %s", id)
		}
		seen[id] = true
	}
	if len(seen) != requests {
		t.Fatalf("created ids = %d, want %d", len(seen), requests)
	}
	if len(org.Objects["Account"].Records) != requests {
		t.Fatalf("stored records = %d, want %d", len(org.Objects["Account"].Records), requests)
	}
}

func TestUnsupportedRESTNamespaceMethodBoundary(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		wantStatus    int
		wantCode      string
		wantAllow     string
		wantMessageIn string
	}{
		{
			name:          "get root remains unsupported",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/connect",
			wantStatus:    http.StatusNotImplemented,
			wantCode:      "UNSUPPORTED_FEATURE",
			wantMessageIn: "Connect REST namespace",
		},
		{
			name:          "get subroute remains unsupported",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/quickActions/Account/NewTask",
			wantStatus:    http.StatusNotImplemented,
			wantCode:      "UNSUPPORTED_FEATURE",
			wantMessageIn: "QuickActions REST namespace",
		},
		{
			name:       "post root method not allowed",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/actions",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet,
		},
		{
			name:       "patch subroute method not allowed",
			method:     http.MethodPatch,
			path:       serverTestDataPath + "/metadata/deployRequest/0Af000000000001",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet,
		},
		{
			name:       "unknown namespace still not found",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/notANamespace",
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(tt.method, tt.path, nil))
			assertSalesforceError(t, res, tt.wantStatus, tt.wantCode, tt.wantMessageIn)
			if got := res.Header().Get("Allow"); got != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func TestBulkJobResultRoutesPinMissingJobAndMethodErrors(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		wantStatus    int
		wantCode      string
		wantAllow     string
		wantMessageIn string
	}{
		{
			name:          "query results with locator",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/jobs/query/750000000000001/results?locator=abc&maxRecords=2",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "Bulk API v2 query job not found",
		},
		{
			name:       "query unknown result subroute",
			method:     http.MethodGet,
			path:       serverTestDataPath + "/jobs/query/750000000000001/failedResults",
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
		{
			name:          "ingest successful results",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/jobs/ingest/750000000000001/successfulResults",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "The requested resource does not exist",
		},
		{
			name:          "ingest failed results",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/jobs/ingest/750000000000001/failedResults",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "The requested resource does not exist",
		},
		{
			name:          "ingest unprocessed records lowercase",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/jobs/ingest/750000000000001/unprocessedrecords",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "The requested resource does not exist",
		},
		{
			name:       "ingest result method",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/jobs/ingest/750000000000001/failedResults",
			body:       `{}`,
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := New(&org)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, rec, tt.wantStatus, tt.wantCode, tt.wantMessageIn)
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func TestSalesforceErrorResponses(t *testing.T) {
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		store         interface{ Save(storage.OrgState) error }
		wantStatus    int
		wantCode      string
		wantAllow     string
		wantMessageIn string
	}{
		{
			name:       "unknown route",
			method:     http.MethodGet,
			path:       serverTestDataPath + "/nope",
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
		{
			name:       "method not allowed",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/limits",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet,
		},
		{
			name:       "object method not allowed",
			method:     http.MethodPut,
			path:       serverTestDataPath + "/sobjects/Account",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet + ", " + http.MethodPost,
		},
		{
			name:          "unknown object resource",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/sobjects/Missing__c",
			wantStatus:    http.StatusNotFound,
			wantCode:      "NOT_FOUND",
			wantMessageIn: "unknown object",
		},
		{
			name:       "record method not allowed",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/sobjects/Account/001000000000001",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet + ", " + http.MethodPatch + ", " + http.MethodDelete,
		},
		{
			name:       "metadata method not allowed",
			method:     http.MethodPost,
			path:       serverTestDataPath + "/sobjects/Account/compactLayouts",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet,
		},
		{
			name:       "composite root method not allowed",
			method:     http.MethodDelete,
			path:       serverTestDataPath + "/composite",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet + ", " + http.MethodPost,
		},
		{
			name:       "composite sobjects method not allowed",
			method:     http.MethodGet,
			path:       serverTestDataPath + "/composite/sobjects",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodPost + ", " + http.MethodPatch + ", " + http.MethodDelete,
		},
		{
			name:       "composite sobjects child method not allowed",
			method:     http.MethodPut,
			path:       serverTestDataPath + "/composite/sobjects/Account/External_Id__c",
			wantStatus: http.StatusMethodNotAllowed,
			wantCode:   "METHOD_NOT_ALLOWED",
			wantAllow:  http.MethodGet + ", " + http.MethodPost + ", " + http.MethodPatch + ", " + http.MethodDelete,
		},
		{
			name:          "invalid json",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/sobjects/Account",
			body:          `{"Name":`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "JSON_PARSER_ERROR",
			wantMessageIn: "unexpected EOF",
		},
		{
			name:          "malformed query",
			method:        http.MethodGet,
			path:          serverTestDataPath + "/query?q=SELECT%20FROM",
			wantStatus:    http.StatusBadRequest,
			wantCode:      "MALFORMED_QUERY",
			wantMessageIn: "SELECT requires at least one field",
		},
		{
			name:          "dml required field",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/sobjects/Account",
			body:          `{}`,
			wantStatus:    http.StatusBadRequest,
			wantCode:      "REQUIRED_FIELD_MISSING",
			wantMessageIn: "Name",
		},
		{
			name:          "store failure",
			method:        http.MethodPost,
			path:          serverTestDataPath + "/sobjects/Account",
			body:          `{"Name":"PersistFail"}`,
			store:         &failingStore{},
			wantStatus:    http.StatusInternalServerError,
			wantCode:      "SERVER_ERROR",
			wantMessageIn: "store failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			org := testOrg()
			handler := NewWithStore(&org, tt.store)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
			assertSalesforceError(t, res, tt.wantStatus, tt.wantCode, tt.wantMessageIn)
			if tt.wantAllow != "" && res.Header().Get("Allow") != tt.wantAllow {
				t.Fatalf("Allow = %q, want %q", res.Header().Get("Allow"), tt.wantAllow)
			}
		})
	}
}

func decodeRecentItems(t *testing.T, res *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var items []map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &items); err != nil {
		t.Fatal(err)
	}
	return items
}

func assertSalesforceError(t *testing.T, res *httptest.ResponseRecorder, status int, code, messageContains string) {
	t.Helper()
	if res.Code != status {
		t.Fatalf("status = %d body=%s", res.Code, res.Body.String())
	}
	if got := res.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q", got)
	}
	var errors []salesforceError
	if err := json.Unmarshal(res.Body.Bytes(), &errors); err != nil {
		t.Fatal(err)
	}
	if len(errors) != 1 || errors[0].ErrorCode != code || errors[0].Message == "" {
		t.Fatalf("errors = %#v", errors)
	}
	if messageContains != "" && !strings.Contains(errors[0].Message, messageContains) {
		t.Fatalf("message = %q, want to contain %q", errors[0].Message, messageContains)
	}
}

type memoryStore struct {
	saves int
	last  storage.OrgState
}

func (s *memoryStore) Save(org storage.OrgState) error {
	s.saves++
	s.last = org.Clone()
	return nil
}

type failingStore struct{}

func (s *failingStore) Save(storage.OrgState) error {
	return errors.New("store failed")
}

func TestServerConstructorsAcceptNilOrg(t *testing.T) {
	for _, tc := range []struct {
		name string
		new  func() *Server
	}{
		{"New", func() *Server { return New(nil) }},
		{"NewWithStore", func() *Server { return NewWithStore(nil, &memoryStore{}) }},
		{"NewWithSource", func() *Server { return NewWithSource(nil, SourceMetadata{}) }},
		{"NewWithStoreAndSource", func() *Server {
			return NewWithStoreAndSource(nil, &memoryStore{}, SourceMetadata{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := tc.new()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("API discovery status = %d, want %d", rec.Code, http.StatusOK)
			}
		})
	}
}

func testOrg() storage.OrgState {
	org := storage.NewOrgState()
	org.Objects["Account"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   "Account",
			KeyPrefix: "001",
			Fields: map[string]storage.Field{
				"Name":           {APIName: "Name", Type: storage.FieldString, Required: true},
				"Description":    {APIName: "Description", Type: storage.FieldString},
				"External_Id__c": {APIName: "External_Id__c", Type: storage.FieldString, ExternalID: true, Unique: true},
				"Formula__c":     {APIName: "Formula__c", Type: storage.FieldCalculated},
			},
		},
		Records: make(map[storage.ID]storage.Record),
	}
	return org
}

func addExternalIDFieldForTest(org *storage.OrgState) {
	object := org.Objects["Account"]
	object.Definition.Fields["External_Id__c"] = storage.Field{APIName: "External_Id__c", Type: storage.FieldString, ExternalID: true, Unique: true}
	org.Objects["Account"] = object
}

func addAccountForTest(org *storage.OrgState, id storage.ID, name string) {
	object := org.Objects["Account"]
	object.Records[id] = storage.Record{
		ID:     id,
		Object: "Account",
		Fields: map[string]storage.Value{
			"Name": storage.StringValue(name),
		},
	}
	org.Objects["Account"] = object
}

func addOrderChildForCompositeTreeTest(org *storage.OrgState) {
	account := org.Objects["Account"]
	account.Definition.Relations = append(account.Definition.Relations, storage.Relationship{
		Field:              "Account__c",
		ParentObjects:      []string{"Account"},
		ParentRelationship: "Account__r",
		ChildRelationship:  "Orders__r",
	})
	org.Objects["Account"] = account
	org.Objects["Order__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   "Order__c",
			Label:     "Order",
			KeyPrefix: "a00",
			Fields: map[string]storage.Field{
				"Name":       {APIName: "Name", Type: storage.FieldString, Required: true},
				"Account__c": {APIName: "Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account__r"},
			},
		},
		Records: make(map[storage.ID]storage.Record),
	}
}

func addContactChildForCompositeTreeTest(org *storage.OrgState) {
	account := org.Objects["Account"]
	account.Definition.Relations = append(account.Definition.Relations, storage.Relationship{
		Field:             "AccountId",
		ParentObjects:     []string{"Account"},
		ChildRelationship: "Contacts",
		CascadeDelete:     true,
	})
	org.Objects["Account"] = account
	org.Objects["Contact"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   "Contact",
			Label:     "Contact",
			KeyPrefix: "003",
			Fields: map[string]storage.Field{
				"FirstName": {APIName: "FirstName", Type: storage.FieldString},
				"LastName":  {APIName: "LastName", Type: storage.FieldString, Required: true},
				"AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"},
				"Email":     {APIName: "Email", Type: storage.FieldString},
			},
		},
		Records: make(map[storage.ID]storage.Record),
	}
}

func resetScopeTestOrg() storage.OrgState {
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	org.Objects["Account"].Records["001000000000001"] = storage.Record{
		ID:     "001000000000001",
		Object: "Account",
		Fields: map[string]storage.Value{
			"Id":   storage.StringValue("001000000000001"),
			"Name": storage.StringValue("Acme"),
		},
	}
	userObject := org.Objects["User"]
	userObject.Records["005000000000999"] = storage.Record{
		ID:     "005000000000999",
		Object: "User",
		Fields: map[string]storage.Value{
			"Id":       storage.StringValue("005000000000999"),
			"Username": storage.StringValue("extra@example.test"),
			"Alias":    storage.StringValue("extra"),
			"Email":    storage.StringValue("extra@example.test"),
			"IsActive": storage.BooleanValue(true),
			"UserType": storage.StringValue("Standard"),
		},
	}
	org.Objects["User"] = userObject
	return org
}

func addUser(org *storage.OrgState, id storage.ID, username, email, name string) {
	storage.EnsureDeterministicPlatformData(org)
	userObject := org.Objects["User"]
	userObject.Records[id] = userRecordForTest(id, username, email, name)
	org.Objects["User"] = userObject
}

func userRecordForTest(id storage.ID, username, email, name string) storage.Record {
	return storage.Record{
		ID:     id,
		Object: "User",
		Fields: map[string]storage.Value{
			"Username": storage.StringValue(username),
			"Email":    storage.StringValue(email),
			"Name":     storage.StringValue(name),
			"IsActive": storage.BooleanValue(true),
			"UserType": storage.StringValue("Standard"),
		},
	}
}

func TestMetadataDeployEmailActionSkipsInstalledDependency(t *testing.T) {
	const flow = `<Flow><actionCalls><name>a</name><actionType>emailSimple</actionType><offset>0</offset></actionCalls></Flow>`
	root := t.TempDir()
	own := filepath.Join(root, "force-app", "main", "default", "flows", "Own.flow-meta.xml")
	dep := filepath.Join(root, ".glade-deps", "pkg", "flows", "Dep.flow-meta.xml")
	for _, path := range []string{own, dep} {
		writeServerTestFile(t, path, flow)
	}
	writeServerTestFile(t, filepath.Join(root, "package.xml"), `<Package><types><members>Own</members><members>Dep</members><name>Flow</name></types><version>58.0</version></Package>`)
	source := SourceMetadata{Project: project.Project{Root: root, SourceAPIVersion: "58.0", FlowFiles: []string{own, dep}}}
	var job metadataLocalJob
	source.selectDeployComponents(&job)
	if len(job.Failures) != 1 || job.Failures[0].FileName != own {
		t.Fatalf("failures = %v, want only the project flow", job.Failures)
	}
}
