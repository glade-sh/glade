package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAnonymousTriggerHomonym(t *testing.T) {
	root := t.TempDir()
	p := project.Project{Root: root, SourceAPIVersion: "67.0"}
	for name, source := range map[string]string{
		"Widget.cls":     "public class Widget { public static Boolean ok() { return true; } }",
		"Broken.cls":     "public class Broken { public static void run() { Object d = Date.today(); d.addDays(1); } }",
		"Widget.trigger": "trigger Widget on Account (before insert) { Broken.run(); }",
	} {
		path := filepath.Join(root, name)
		writeServerTestFile(t, path, source)
		p.ApexFiles = append(p.ApexFiles, path)
	}
	org := storage.NewOrgState()
	s := New(&org)
	t.Cleanup(func() { s.Close() })
	s.SetProjectIndex(typesys.Build(p, schema.Schema{}))
	for _, tc := range []struct {
		body  string
		valid bool
	}{
		{"System.assert(Widget.ok());", true},
		{"Object value = Widget.ok(); value.addDays(1);", false},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			endpoint := "/services/data/v67.0/tooling/executeAnonymous"
			var data []byte
			if method == http.MethodPost {
				var err error
				data, err = json.Marshal(map[string]string{"anonymousBody": tc.body})
				if err != nil {
					t.Fatal(err)
				}
			} else {
				endpoint += "?anonymousBody=" + url.QueryEscape(tc.body)
			}
			r := httptest.NewRequest(method, endpoint, strings.NewReader(string(data)))
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			var got struct {
				Compiled, Success bool
				CompileProblem    string
			}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusOK || got.Compiled != tc.valid || got.Success != tc.valid || !tc.valid && got.CompileProblem != "Method does not exist or incorrect signature: void addDays(Integer) from the type Object" {
				t.Errorf("%s %s: status %d, response %s", method, tc.body, w.Code, w.Body)
			}
		}
	}
}
