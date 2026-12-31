package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
)

type pausedPDF struct{ started, resume chan struct{} }

func (p pausedPDF) RenderPDF(context.Context, string, string) ([]byte, error) {
	close(p.started)
	<-p.resume
	return []byte("%PDF-1.4 done"), nil
}

func TestRestartDuringPDFRender(t *testing.T) {
	h := newRestartTest(t)
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/pages/Edit.page"), `<apex:page><apex:form>Edit</apex:form></apex:page>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	start := h.start
	h.start = func() (*Server, error) {
		s, err := start()
		if err == nil {
			s.Source = source
			s.VisualforceHTMLUserID = storage.DefaultUserID
		}
		return s, err
	}
	org := testOrg()
	storage.EnsureDeterministicPlatformData(&org)
	if err := h.peer.Save(org); err != nil {
		t.Fatal(err)
	}
	first := httptest.NewRecorder()
	h.ServeHTTP(first, httptest.NewRequest("GET", "/apex/Edit", nil))
	field := visualforce.ViewStateFormFieldName()
	state := extractHTMLInput(first.Body.String(), field)
	csrf := extractHTMLInput(first.Body.String(), "__vf_csrf")
	if first.Code != 200 || state == "" || csrf == "" {
		t.Fatalf("missing form, HTTP %d", first.Code)
	}
	old := h.current
	pdf := pausedPDF{make(chan struct{}), make(chan struct{})}
	defer visualforce.SetPDFRendererForTest(pdf)()
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/apex/Edit?renderAs=pdf", nil))
		done <- rec
	}()
	select {
	case <-pdf.started:
	case rec := <-done:
		t.Fatalf("renderer not called, HTTP %d", rec.Code)
	case <-time.After(5 * time.Second):
		close(pdf.resume)
		t.Fatal("renderer did not start")
	}
	h.addByPeer("001000000000777", "Peer")
	result := make(chan *httptest.ResponseRecorder, 1)
	go func() { result <- h.insert(strings.NewReader(`{"Name":"During render"}`)) }()
	select {
	case rec := <-result:
		if rec.Code != http.StatusCreated || old == h.current {
			t.Errorf("insert during render = HTTP %d", rec.Code)
		}
	case <-time.After(2 * time.Second):
		close(pdf.resume)
		<-done
		<-result
		t.Fatal("renderer blocked the next request")
	}
	close(pdf.resume)
	if rec := <-done; rec.Code != 200 || rec.Body.String() != "%PDF-1.4 done" {
		t.Errorf("old renderer response = HTTP %d", rec.Code)
	}
	h.wantSaved("Peer", "During render")
	form := url.Values{field: {state}, "__vf_csrf": {csrf}}
	accept := ""
	post := func(handler http.Handler) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/apex/Edit", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", accept)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	if got := post(h); got.Code < 400 || !strings.Contains(got.Body.String(), errViewStateBeforeRestart.Error()) {
		t.Errorf("old form = HTTP %d: %s", got.Code, got.Body)
	}
	accept, form["page:name"] = "text/html", []string{"Typed"}
	if got := post(h); got.Code != http.StatusConflict || !strings.Contains(got.Body.String(), errViewStateBeforeRestart.Error()) || !strings.Contains(got.Body.String(), "Typed") {
		t.Errorf("old form in a browser = HTTP %d: %s", got.Code, got.Body)
	}
}
