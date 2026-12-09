package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"golang.org/x/net/html"
)

func TestHandledExceptionActionMessagesNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_handled_actions"
	const oracle = "internal/apextest/testdata/conformance/g2p_handled_actions/org.tsv"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	source := filepath.Join(root, "force-app/main/default")
	class, page := read("Controller.cls.in"), read("Action.page.in")
	const ns = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	seen := map[[2]string]bool{}
	for v := 50; v <= 68; v++ {
		version := strconv.Itoa(v)
		apiTag := "<apiVersion>" + version + ".0</apiVersion>"
		controller := filepath.Join(source, "classes", "G2ActionV"+version+".cls")
		writeServerTestFile(t, controller, strings.ReplaceAll(class, "@VERSION@", version))
		writeServerTestFile(t, controller+"-meta.xml", "<ApexClass"+ns+">"+apiTag+"<status>Active</status></ApexClass>")
		pageName := "G2PageV" + version
		pagePath := filepath.Join(source, "pages", pageName+".page")
		writeServerTestFile(t, pagePath, strings.ReplaceAll(page, "@VERSION@", version))
		writeServerTestFile(t, pagePath+"-meta.xml", "<ApexPage"+ns+">"+apiTag+"<label>"+pageName+"</label></ApexPage>")
		for _, route := range []string{"aura", "lwc", "vf"} {
			seen[[2]string{version + ".0", route}] = false
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sm, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	sc, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	org.APIVersion = "68.0"
	server := newVisualforceHTMLTestServer(t, &org, sm)
	server.SetProjectIndex(typesys.Build(p, sc))
	if server.runtimeErr != nil {
		t.Fatal(server.runtimeErr)
	}
	lines := strings.Split(strings.TrimSuffix(read("org.tsv"), "\n"), "\n")
	if lines[0] != "source_api\troute\tobservation" {
		t.Fatalf("unexpected oracle header %q", lines[0])
	}
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			t.Fatalf("malformed row %s:%d", oracle, i+2)
		}
		api, route := fields[0], fields[1]
		key := [2]string{api, route}
		used, ok := seen[key]
		if !ok || used {
			t.Fatalf("unexpected or duplicate row at %s:%d", oracle, i+2)
		}
		seen[key] = true
		t.Run(route+"/"+api, func(t *testing.T) {
			cite := fmt.Sprintf("NATIVE AuraHandledException Apex accessors before and after local catch %s:%d %s %s", oracle, i+2, route, api)
			t.Log(cite)
			version := strings.TrimSuffix(api, ".0")
			var result string
			if route == "aura" {
				machine, err := server.visualforceRuntime()
				if err != nil {
					t.Fatalf("%s: %v", cite, err)
				}
				action, err := machine.InvokeAuraAction("G2ActionV"+version, "auraAction", nil)
				if err != nil || !action.Success || action.Error != nil {
					t.Fatalf("%s: Aura action failed: %v, %v", cite, action.Error, err)
				}
				var ok bool
				result, ok = action.ReturnValue.(string)
				if !ok {
					t.Fatalf("%s: unexpected Aura return type %T", cite, action.ReturnValue)
				}
			} else {
				method, path, body := http.MethodPost, "/lightning/apex/G2ActionV"+version+"/lwcAction", "{}"
				if route == "vf" {
					method, path, body = http.MethodGet, "/apex/G2PageV"+version, ""
				}
				req := httptest.NewRequest(method, path, strings.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				server.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("%s: HTTP %d: %s", cite, rec.Code, rec.Body.String())
				}
				if route == "vf" {
					dom, err := html.Parse(rec.Body)
					if err != nil {
						t.Fatal(err)
					}
					marker := v16Find(dom, "id", "vf-"+version)
					if marker == nil {
						t.Fatalf("%s: missing rendered page action", cite)
					}
					result = v16Text(marker)
				} else {
					var out lwcbrowser.WireResponse
					if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
						t.Fatalf("%s: %v", cite, err)
					}
					var ok bool
					result, ok = out.Data.(string)
					if !ok || out.Error != nil {
						t.Fatalf("%s: unexpected response %+v", cite, out)
					}
				}
			}
			var want, got map[string]any
			if err := json.Unmarshal([]byte(fields[2]), &want); err != nil {
				t.Fatalf("%s: invalid native JSON: %v", cite, err)
			}
			if err := json.Unmarshal([]byte(result), &got); err != nil {
				t.Fatalf("%s: invalid action JSON %q: %v", cite, result, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: got %v, want %v", cite, got, want)
			}
		})
	}
	for key, used := range seen {
		if !used {
			t.Errorf("missing native observation for %s %s", key[1], key[0])
		}
	}
}
