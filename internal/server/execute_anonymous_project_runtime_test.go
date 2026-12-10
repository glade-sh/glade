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
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The tooling executeAnonymous route runs anonymous Apex against the project's
// classes in the org namespace, as glade exec does. Native rows:
// testdata/conformance/namespace_anonymous_owner (Type.forName returns the
// namespace-qualified name; project classes are callable unqualified).
func TestToolingExecuteAnonymousUsesProjectRuntimeAndNamespace(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"namespace":"gladens004","sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/Greeter.cls"), `public class Greeter { public static String hi() { return 'hi'; } }`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/Greeter.cls-meta.xml"), `<ApexClass><apiVersion>67.0</apiVersion></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.Namespace = "gladens004"
	srv := newLightningTestServer(t, &org, source)
	srv.SetProjectIndex(typesys.Build(p, schema))
	if srv.runtimeErr != nil {
		t.Fatal(srv.runtimeErr)
	}
	rec := httptest.NewRecorder()
	body := `{"anonymousBody":"System.debug('OBS|' + Greeter.hi() + '|' + String.valueOf(Type.forName('Greeter')));"}`
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/data/v67.0/tooling/executeAnonymous", strings.NewReader(body)))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"success":true`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "OBS|hi|gladens004.Greeter") {
		t.Fatalf("logs lack project class result and namespace: %s", rec.Body.String())
	}
}

func TestToolingExecuteAnonymousKeepsTransientClassesRequestLocal(t *testing.T) {
	org := testOrg()
	handler := New(&org)
	handler.SetProjectRuntime(typesys.Index{}, vm.New(nil), nil)

	for _, tc := range []struct {
		name   string
		source string
	}{
		{"declares and uses classes", `interface RequestContract { String value(); }
class RequestValue implements RequestContract {
	public String value() { return 'ok'; }
}
RequestContract probe = new RequestValue();
System.assertEquals('ok', probe.value());`},
		{"later request has no class", `System.assertEquals(null, Type.forName('RequestValue'));`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := url.Values{"anonymousBody": {tc.source}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), nil))
			var result struct {
				Compiled bool
				Success  bool
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || !result.Compiled || !result.Success {
				t.Fatalf("status=%d body=%s err=%v", rec.Code, rec.Body.String(), err)
			}
		})
	}
}

func TestToolingExecuteAnonymousPreservesProjectEnumWithTransientType(t *testing.T) {
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/LoggingLevel.cls"), `public enum LoggingLevel { ProjectOnly }`)
	writeServerTestFile(t, filepath.Join(root, "force-app/main/default/classes/LoggingLevel.cls-meta.xml"), `<ApexClass><apiVersion>67.0</apiVersion></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	srv := newLightningTestServer(t, &org, SourceMetadata{})
	srv.SetProjectIndex(typesys.Build(p, gladeschema.Schema{}))
	if srv.runtimeErr != nil {
		t.Fatal(srv.runtimeErr)
	}
	t.Cleanup(func() { srv.Close() })

	const body = `List<LoggingLevel> levels = LoggingLevel.values();
System.assertEquals(1, levels.size());
System.assertEquals(LoggingLevel.ProjectOnly, levels[0]);`
	for _, tc := range []struct{ name, prefix string }{
		{"project-only", ""},
		{"with-transient-type", "class Helper {}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := toolingDeclarationResponse(t, srv, "tooling-rest", "67.0", []byte(tc.prefix+body))
			if got["compiled"] != "true" || got["success"] != "true" {
				t.Fatalf("Tooling response = %v, want only the project enum value", got)
			}
		})
	}
}

func TestToolingExecuteAnonymousUsesVerifiedClassBody(t *testing.T) {
	for _, target := range []string{"Account", "AuthProvider"} {
		t.Run(target, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			class := filepath.Join(root, "force-app/main/default/classes/Factory.cls")
			writeFactory := func(object string) {
				writeServerTestFile(t, class, "public class Factory { public static void hint() { "+object+" link; Snapshot__c row = new Snapshot__c(Link__c = link.Id); } }")
			}
			writeFactory(target)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			handler := New(&org)
			index := typesys.Build(p, gladeschema.Schema{Objects: []gladeschema.Object{{Name: "Snapshot__c", Partial: true}}})
			handler.SetProjectIndex(index)
			if handler.runtimeErr != nil {
				t.Fatal(handler.runtimeErr)
			}
			if target == "Account" {
				writeFactory("AuthProvider")
			} else {
				writeFactory("Account")
			}
			body := []byte("Snapshot__c row = null; if (false) { insert row.Link__r; }")
			got := toolingDeclarationResponse(t, handler, "tooling-rest", "67.0", body)
			if target == "Account" && (got["compiled"] != "true" || got["success"] != "true") {
				t.Fatalf("verified Account relationship rejected: %v", got)
			}
			if target == "AuthProvider" && (got["compiled"] != "false" || got["compileProblem"] != "DML operation Insert not allowed on AuthProvider") {
				t.Fatalf("want verified AuthProvider refusal: %v", got)
			}
			previous := handler.runtime
			if err := handler.SetProjectIndex(*handler.Index); err == nil || !strings.Contains(err.Error(), "source snapshot mismatch") {
				t.Errorf("different index and runtime source generations: %v", err)
			}
			writeFactory(target)
			writeServerTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
			if err := handler.SetProjectIndex(*handler.Index); err == nil || !strings.Contains(err.Error(), class+"-meta.xml") {
				t.Fatalf("different index and runtime API generations: %v", err)
			}
			if handler.runtime != previous || handler.runtimeErr != nil || handler.runtime == nil {
				t.Fatal("snapshot drift replaced the last valid runtime")
			}
			fresh := New(&org)
			defer fresh.Close()
			if err := fresh.SetProjectIndex(index); err != nil || fresh.runtime == nil || fresh.runtimeErr != nil {
				t.Fatalf("first installation after save: %v, runtime error: %v", err, fresh.runtimeErr)
			}
		})
	}
}
