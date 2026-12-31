package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestPageSaysWhatAReloadLeftOut(t *testing.T) {
	handler := New(&storage.OrgState{})
	page := func() string {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/apex", nil))
		return recorder.Body.String()
	}
	const mark = "data-glade-reload-notice"
	for _, step := range []struct {
		event DevRunEvent
		want  string
	}{
		{DevRunEvent{ID: "1", Status: "running"}, ""},
		{DevRunEvent{ID: "1", Status: "error", Error: "broken <file>"}, "broken &lt;file&gt;"},
		{DevRunEvent{ID: "2", Status: "running"}, "broken &lt;file&gt;"},
		{DevRunEvent{ID: "2", Status: "success", Message: "restart it"}, "restart it"},
		{DevRunEvent{ID: "3", Status: "success"}, ""},
	} {
		handler.RecordDevRun(step.event)
		got := page()
		if strings.Contains(got, mark) != (step.want != "") || !strings.Contains(got, step.want) {
			t.Errorf("after %+v the page is %s", step.event, got)
		}
		if at := strings.Index(got, mark); at >= 0 && at < strings.Index(got, "<body>") {
			t.Error("the notice is not in the body")
		}
	}
}
