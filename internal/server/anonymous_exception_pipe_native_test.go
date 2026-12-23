package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Keep the original Tooling REST and SOAP assertion-message regression case.
func TestAnonymousExceptionMessageKeepsRawPipe(t *testing.T) {
	handler := anonymousObservationServer(t, "../apextest/testdata/conformance", "")
	t.Cleanup(func() { handler.Close() })
	const body = "System.assert(false, 'AURA_OB_OBS|ping=str:x');"
	const want = "System.AssertException: Assertion Failed: AURA_OB_OBS|ping=str:x"
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0"} {
		for _, route := range []string{"anonymous", "apex-soap"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				stage, value := executeAnonymousObservation(t, handler, route, api, body)
				if stage != "exception" || value != want {
					t.Errorf("response = %s %q, want exception %q", stage, value, want)
				}
			})
		}
	}
}

func TestAnonymousExceptionPipeNativeConformance(t *testing.T) {
	const capture = "internal/apextest/testdata/conformance/s043_anon_exception_pipe/org.tsv"
	f, err := os.Open(filepath.Join("../..", capture))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	header := []string{"id", "api", "route", "compiled", "success", "outcome", "class_api", "trigger_api", "residue"}
	if len(rows) != 31 || !slices.Equal(rows[0], header) {
		t.Fatal("expected native TSV header and 30 capture rows")
	}

	bodies := map[string]string{
		"caught_custom": `try {
    throw new P11PipeException('a|b');
} catch (Exception e) {
    System.debug('P11|caught_custom|' + e.getTypeName() + '|' + e.getMessage());
}`,
		"caught_assert": `try {
    System.assert(false, 'a|b');
} catch (Exception e) {
    System.debug(e.getMessage());
}`,
		"uncaught_custom":  `throw new P11PipeException('a|b');`,
		"uncaught_assert":  `System.assert(false, 'a|b');`,
		"uncaught_builtin": `throw new CalloutException('a|b|c');`,
	}
	for index, row := range rows[1:] {
		id, api, route, classAPI := row[0], row[1], row[2], row[6]
		t.Run(id+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE %s %s:%d %s %s", id, capture, index+2, route, api)
			body, ok := bodies[id]
			if !ok || route != "anonymous" {
				t.Fatalf("no anonymous Apex source for %s on %s", id, route)
			}
			handler := newAnonymousExceptionPipeServer(t, classAPI)
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+url.Values{"anonymousBody": {body}}.Encode(), nil)
			handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("executeAnonymous status = %d, body = %s", recorder.Code, recorder.Body)
			}
			var got struct {
				Compiled, Success                json.RawMessage
				CompileProblem, ExceptionMessage *string
				Logs                             string
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !strings.EqualFold(string(got.Compiled), row[3]) || !strings.EqualFold(string(got.Success), row[4]) || got.CompileProblem != nil {
				t.Fatalf("executeAnonymous response = %s, want compiled=%s and success=%s", recorder.Body, row[3], row[4])
			}
			if row[4] == "True" {
				// The captured debug-log payload escapes its pipe separators.
				want := strings.ReplaceAll(row[5], "&#124;", "|")
				if got.ExceptionMessage != nil || got.Logs != want {
					t.Errorf("executeAnonymous response = %s, want debug output %q", recorder.Body, want)
				}
			} else if got.ExceptionMessage == nil || *got.ExceptionMessage != row[5] {
				t.Errorf("executeAnonymous response = %s, want exception %q", recorder.Body, row[5])
			}
		})
	}
}

func TestAnonymousCalloutExceptionPOSTMatchesOriginMain(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	request := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/tooling/executeAnonymous",
		strings.NewReader(`{"anonymousBody":"throw new CalloutException('a|b|c');"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	// This uncaptured POST neighbor uses the origin/main response as its oracle.
	const want = `{"column":1,"compileProblem":null,"compiled":true,"exceptionMessage":"CalloutException: a|b|c","exceptionStackTrace":null,"line":1,"logs":"","success":false}` + "\n"
	if recorder.Code != http.StatusOK || recorder.Body.String() != want {
		t.Fatalf("executeAnonymous = HTTP %d %q, want HTTP 200 %q", recorder.Code, recorder.Body, want)
	}
}

func newAnonymousExceptionPipeServer(t *testing.T, classAPI string) *Server {
	t.Helper()
	if classAPI == "n/a" {
		org := testOrg()
		handler := New(&org)
		t.Cleanup(func() { handler.Close() })
		return handler
	}
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	classPath := filepath.Join(root, "force-app/main/default/classes/P11PipeException.cls")
	writeServerTestFile(t, classPath, "public class P11PipeException extends Exception {}")
	writeServerTestFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+classAPI+"</apiVersion><status>Active</status></ApexClass>")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	org := apextest.OrgFromIndex(index)
	handler := NewWithSource(&org, source)
	t.Cleanup(func() { handler.Close() })
	handler.SetProjectIndex(index)
	if handler.runtimeErr != nil {
		t.Fatal(handler.runtimeErr)
	}
	return handler
}
