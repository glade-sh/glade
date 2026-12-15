package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// The native anonymous, named test and Apex REST controls agree on the same
// defaults and strip result at APIs 50–68 (default_host_routes/org.tsv).
func TestLoadedDefaultsHostRoutesNative(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "default_host_routes")
	body, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	observations := make(map[string]map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 3)
		if len(row) != 3 {
			t.Fatalf("invalid native row %q", line)
		}
		api, route := row[0], row[1]
		if observations[api] == nil {
			observations[api] = make(map[string]string)
		}
		var value string
		if err := json.Unmarshal([]byte(row[2]), &value); err != nil {
			t.Fatal(err)
		}
		if _, exists := observations[api][route]; exists {
			t.Fatalf("duplicate native row %s/%s", api, route)
		}
		observations[api][route] = value
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			native := observations[api]
			want := native["rest"]
			if len(native) != 3 || want == "" || native["anonymous"] != want || native["isTest"] != want {
				t.Fatalf("expected matching native observations on all three routes: %v", native)
			}
			root := t.TempDir()
			src := filepath.Join(fixture, "project")
			if err := filepath.WalkDir(src, func(path string, e fs.DirEntry, err error) error {
				if err != nil || e.IsDir() {
					return err
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(src, path)
				if err != nil {
					return err
				}
				writeServerTestFile(t, filepath.Join(root, rel), string(data))
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if api != "62.0" && api != "67.0" {
				version := strings.TrimSuffix(api, ".0")
				files := []string{
					"classes/DefaultHostV67.cls", "classes/DefaultHostV67.cls-meta.xml",
					"classes/DefaultHostRestV67.cls", "classes/DefaultHostRestV67.cls-meta.xml",
					"classes/DefaultHostTestV67.cls", "classes/DefaultHostTestV67.cls-meta.xml",
					"pages/DefaultHostPageV67.page", "pages/DefaultHostPageV67.page-meta.xml",
				}
				for _, rel := range files {
					folder := filepath.Join(root, "force-app/main/default")
					data, err := os.ReadFile(filepath.Join(folder, rel))
					if err != nil {
						t.Fatal(err)
					}
					source := strings.NewReplacer("V67", "V"+version, "default-host-67", "default-host-"+version).Replace(string(data))
					if strings.HasSuffix(rel, ".cls-meta.xml") {
						source = strings.Replace(source, "<apiVersion>67.0", "<apiVersion>"+api, 1)
					}
					writeServerTestFile(t, filepath.Join(folder, strings.Replace(rel, "V67", "V"+version, 1)), source)
				}
			}
			writeServerTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			sch, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			idx := typesys.Build(p, sch)
			if a := sema.Analyze(idx); idx.HasErrors() || a.HasErrors() {
				t.Fatalf("project diagnostics: %v %v", idx.Diagnostics, a.Diagnostics)
			}
			source, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			org.APIVersion = api
			storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(p))
			host := newLightningTestServer(t, &org, source)
			configureVisualforceTestPrincipal(t, host)
			profiles := host.Org.Objects["Profile"]
			profile := profiles.Records[visualforceTestProfileID]
			profile.Fields["Name"] = storage.StringValue("System Administrator")
			profiles.Records[visualforceTestProfileID] = profile
			host.Org.Objects["Profile"] = profiles
			host.SetProjectIndex(idx)
			version := strings.TrimSuffix(api, ".0")
			routes := []struct{ name, method, path, body string }{
				{"vf", http.MethodGet, "/apex/DefaultHostPageV" + version, ""},
				{"rest", http.MethodGet, "/services/apexrest/default-host-" + version + "/", ""},
				{"lwc-wire", http.MethodPost, "/lightning/wire/apex", `{"className":"DefaultHostV` + version + `","method":"observe","params":{}}`},
				{"lwc-imperative", http.MethodPost, "/lightning/apex/DefaultHostV" + version + "/observe", `{}`},
			}
			for _, route := range routes {
				t.Run(route.name, func(t *testing.T) {
					for _, phase := range []string{"cold", "warm"} {
						rec := httptest.NewRecorder()
						req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
						req.Header.Set("Content-Type", "application/json")
						host.ServeHTTP(rec, req)
						if rec.Code != http.StatusOK {
							t.Fatalf("%s HTTP %d: %s", phase, rec.Code, rec.Body.String())
						}
						if route.name == "vf" || route.name == "rest" {
							if !strings.Contains(rec.Body.String(), want) {
								t.Fatalf("%s native=%q response=%q", phase, want, rec.Body.String())
							}
							continue
						}
						var got lwcbrowser.WireResponse
						if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
							t.Fatal(err)
						}
						if got.Error != nil || got.Data != want {
							t.Fatalf("%s native=%q response=%+v", phase, want, got)
						}
					}
				})
			}
		})
	}
}
