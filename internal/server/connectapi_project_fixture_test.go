package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestProjectConnectAPIFixtureRoutes(t *testing.T) {
	const example = "../../testdata/local-tests/connectapi-service-fixtures"
	newHost := func() (*Server, string) {
		t.Helper()
		root := t.TempDir()
		if err := os.CopyFS(root, os.DirFS(example)); err != nil {
			t.Fatal(err)
		}
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewSourceMetadataFromProject(p)
		if err != nil {
			t.Fatal(err)
		}
		projectSchema, err := schema.LoadProject(p)
		if err != nil {
			t.Fatal(err)
		}
		index := typesys.Build(p, projectSchema)
		org := apextest.OrgFromIndex(index)
		host := newLightningTestServer(t, &org, source)
		configureVisualforceTestPrincipal(t, host)
		host.SetProjectIndex(index)
		if host.runtimeErr != nil {
			t.Fatal(host.runtimeErr)
		}
		return host, filepath.Join(root, ".glade", "responses.json")
	}
	action := func(host *Server, method, language string) (lwcbrowser.WireResponse, string) {
		t.Helper()
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/lightning/apex/ServiceFixturePreview/"+method, strings.NewReader(`{"language":"`+language+`"}`))
		req.Header.Set("Content-Type", "application/json")
		host.ServeHTTP(recorder, req)
		var out lwcbrowser.WireResponse
		if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != http.StatusOK {
			t.Fatalf("status=%d response=%+v", recorder.Code, out)
		}
		return out, recorder.Header().Get(connectAPIFixtureHeader)
	}
	assertAction := func(host *Server, method, language, fixtureID, expected string) {
		t.Helper()
		got, id := action(host, method, language)
		if got.Error != nil {
			t.Fatalf("%s(%s) returned %v (fixture %q)", method, language, *got.Error, id)
		}
		if got.Data != expected || id != fixtureID {
			t.Fatalf("%s(%s) = %+v (fixture %q), want %q (fixture %q)", method, language, got, id, expected, fixtureID)
		}
	}
	assertError := func(host *Server, language, fixtureID, expected string) {
		t.Helper()
		got, id := action(host, "renderPrompt", language)
		if got.Error == nil || !strings.Contains(got.Error.Message, expected) || id != fixtureID {
			var message string
			if got.Error != nil {
				message = got.Error.Message
			}
			t.Fatalf("renderPrompt(%s) error = %q (fixture %q), want error containing %q (fixture %q)", language, message, id, expected, fixtureID)
		}
	}
	assertPage := func(host *Server, title string) {
		t.Helper()
		recorder := httptest.NewRecorder()
		host.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/apex/ServiceFixturePreview", nil))
		if body := recorder.Body.String(); recorder.Code != http.StatusOK ||
			!strings.Contains(body, title+" (fr)") || recorder.Header().Get(connectAPIFixtureHeader) != "welcome-fr" {
			t.Fatalf("VF status=%d headers=%v body=%s", recorder.Code, recorder.Header(), body)
		}
	}

	host, fixtures := newHost()
	assertAction(host, "renderPrompt", "en", "greeting-en", "Hello from the workshop.")
	assertAction(host, "renderPrompt", "fr", "greeting-fr", "Bonjour de l’atelier.")
	assertAction(host, "renderVersionedPrompt", "en", "greeting-default-version", "Hello from the default version.")
	assertError(host, "offline", "greeting-error", "The local prompt is temporarily unavailable.")
	assertError(host, "private-prompt-value", "", "no local ConnectApi fixture matches")
	if out, _ := action(host, "renderPrompt", "private-prompt-value"); strings.Contains(out.Error.Message, "private-prompt-value") {
		t.Fatalf("unmatched diagnostic exposed the request arguments: %s", out.Error.Message)
	}
	assertAction(host, "renderContent", "en", "welcome-missing", "No content.")
	assertPage(host, "Bienvenue")

	other, _ := newHost()
	data, err := os.ReadFile(fixtures)
	if err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, fixtures, strings.NewReplacer("Hello from the workshop.", "Hello after editing.", "Bienvenue", "Salut").Replace(string(data)))
	assertAction(host, "renderPrompt", "en", "greeting-en", "Hello after editing.")
	assertPage(host, "Salut")
	assertAction(other, "renderPrompt", "en", "greeting-en", "Hello from the workshop.")
	assertPage(other, "Bienvenue")
	if err := os.Remove(fixtures); err != nil {
		t.Fatal(err)
	}
	assertError(host, "en", "", "invalid local ConnectApi fixture config")
}
