package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/visualforce"
)

func TestHandleVisualforcePageGetRetainsAcceptedChildAfterRejectedUpdate(t *testing.T) {
	org := testOrg()
	source := testSourceMetadata(t)
	pages := filepath.Join(source.Project.Root, "force-app/main/default/pages")
	child := filepath.Join(pages, "Child.page")
	update := func(api, marker string) {
		t.Helper()
		writeServerTestFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/>`+marker+`</apex:page>`)
		writeServerTestFile(t, child+"-meta.xml", `<ApexPage><apiVersion>`+api+`</apiVersion></ApexPage>`)
	}
	writeServerTestFile(t, filepath.Join(pages, "Invoice.page"), `<apex:page>ParentMarker<apex:include pageName="Child"/></apex:page>`)
	writeServerTestFile(t, filepath.Join(pages, "Invoice.page-meta.xml"), `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	update("65.0", "DeployedMarker")
	p, err := project.Load(source.Project.Root)
	if err != nil {
		t.Fatal(err)
	}
	if names, rejected := visualforce.PageNamesWithDiagnostics(p, nil); !slices.Contains(names, "Invoice") || !slices.Contains(names, "Child") {
		t.Fatalf("initial registration = %v, rejected = %v", names, rejected)
	}
	source, err = NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	handler := newVisualforceHTMLTestServer(t, &org, source)
	update("65.0", "UpdatedMarker")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/apex/Invoice", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "UpdatedMarker") {
		t.Fatalf("GET did not render the accepted API 65 edit, status %d", rec.Code)
	}
	update("64.0", "RejectedMarker")
	writeServerTestFile(t, child+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion><confirmationTokenRequired>true</confirmationTokenRequired></ApexPage>`)
	names, rejected := visualforce.PageNamesWithDiagnostics(p, nil)
	if !slices.Contains(names, "Child") || !slices.Contains(names, "Invoice") || !slices.ContainsFunc(rejected, func(r visualforce.PageRejection) bool {
		return r.File == child && strings.Contains(r.Message, "requires API version 65")
	}) {
		t.Fatalf("registration after downgrade = %v, rejected = %v", names, rejected)
	}
	for _, name := range []string{"Invoice", "Child"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/apex/"+name, nil))
		body := rec.Body.String()
		if rec.Code != http.StatusOK || !strings.Contains(body, "UpdatedMarker") || strings.Contains(body, "DeployedMarker") || strings.Contains(body, "RejectedMarker") || name == "Invoice" && !strings.Contains(body, "ParentMarker") {
			t.Errorf("GET /apex/%s status %d, parent=%t updated=%t rejected=%t", name, rec.Code, strings.Contains(body, "ParentMarker"), strings.Contains(body, "UpdatedMarker"), strings.Contains(body, "RejectedMarker"))
		}
	}
}
