package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/lwcbrowser"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
)

// Native anonymous, named-test and REST controls for missing page content
// are retained at page_error_host_routes/org.tsv, APIs 50 through 68.
func TestPageErrorHostRoutesNative(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "page_error_host_routes")
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			type anonymousObservation struct{ Outcome, Value, Message string }
			anonymous := map[string]anonymousObservation{}
			namedValues := map[string]string{}
			expected := map[string]struct {
				HTTP int `json:"http"`
				Body any `json:"body"`
			}{}
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
				row := strings.SplitN(line, "\t", 4)
				if len(row) != 4 || row[0] != api {
					continue
				}
				if row[1] == "anonymous" {
					var observed anonymousObservation
					if err := json.Unmarshal([]byte(row[3]), &observed); err != nil {
						t.Fatal(err)
					}
					if _, duplicate := anonymous[row[2]]; duplicate {
						t.Fatalf("duplicate anonymous observation: %s", line)
					}
					anonymous[row[2]] = observed
				}
				if row[1] == "isTest" {
					var observed struct{ Outcome, Value string }
					if err := json.Unmarshal([]byte(row[3]), &observed); err != nil || observed.Outcome != "returned" || observed.Value == "" {
						t.Fatalf("invalid named observation: %s", line)
					}
					namedValues[row[2]] = observed.Value
				}
				if row[1] == "rest" {
					var v struct {
						HTTP int `json:"http"`
						Body any `json:"body"`
					}
					if err := json.Unmarshal([]byte(row[3]), &v); err != nil {
						t.Fatal(err)
					}
					expected[row[2]] = v
				}
			}
			if len(anonymous) != 2 {
				t.Fatal("expected two native anonymous observations")
			}
			if len(expected) != 2 {
				t.Fatal("missing native REST observations")
			}
			root := t.TempDir()
			src := filepath.Join(fixture, "project")
			writePageErrorProject(t, src, root, api)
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
			storage.EnsureDeterministicPlatformData(&org)
			host := newLightningTestServer(t, &org, source)
			host.VisualforceHTMLUserID = storage.DefaultUserID
			host.SetProjectIndex(idx)
			baselineEnvironments := visualforce.VMRenderEnvironmentCountForTest()
			version := strings.TrimSuffix(api, ".0")
			t.Run("named", func(t *testing.T) {
				if len(namedValues) != 2 {
					t.Fatal("missing native named-test observations")
				}
				run := apextest.Run(idx, apextest.Options{SelectedClasses: []string{"PageErrorHostTestV" + version}, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
					t.Fatalf("unexpected named results: %+v", run.Summary())
				}
				for _, result := range run.Suites[0].Cases {
					want, ok := namedValues[result.MethodName]
					if !ok || result.Problem == nil || result.Problem.Type != "System.AssertException" || result.Problem.ResultMessage() != "Assertion Failed: CAPTURE|"+want {
						t.Fatalf("%s: expected capture %q, got %+v", result.MethodName, want, result.Problem)
					}
				}
			})
			for _, kind := range []string{"html", "pdf"} {
				t.Run(kind, func(t *testing.T) {
					templateVersion := "62"
					if version == "67" {
						templateVersion = "67"
					}
					source, err := os.ReadFile(filepath.Join(fixture, "anon", "pagehost-anon-"+templateVersion+"-"+kind+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					program := strings.ReplaceAll(string(source), templateVersion, version)
					post, err := json.Marshal(map[string]string{"anonymousBody": program})
					if err != nil {
						t.Fatal(err)
					}
					title := strings.ToUpper(kind[:1]) + kind[1:]
					routes := []struct{ name, method, path, body string }{
						{"tooling-anonymous/POST", http.MethodPost, "/services/data/v67.0/tooling/executeAnonymous", string(post)},
						{"tooling-anonymous/GET", http.MethodGet, "/services/data/v" + api + "/tooling/executeAnonymous?anonymousBody=" + url.QueryEscape(program), ""},
						{"vf", http.MethodGet, "/apex/PageError" + title + "V" + version, ""},
						{"rest", http.MethodGet, "/services/apexrest/page-error-" + kind + "-" + version + "/", ""},
						{"lwc-wire", http.MethodPost, "/lightning/wire/apex", `{"className":"PageErrorHostV` + version + `","method":"` + kind + `","params":{}}`},
						{"lwc-imperative", http.MethodPost, "/lightning/apex/PageErrorHostV" + version + "/" + kind, `{}`},
					}
					for _, route := range routes {
						if route.name != "rest" && route.name != "tooling-anonymous/GET" && api != "62.0" && api != "67.0" {
							continue
						}
						t.Run(route.name, func(t *testing.T) {
							for _, phase := range []string{"cold", "warm"} {
								rec := httptest.NewRecorder()
								req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
								if route.name != "tooling-anonymous/GET" {
									req.Header.Set("Content-Type", "application/json")
								}
								host.ServeHTTP(rec, req)
								if got := visualforce.VMRenderEnvironmentCountForTest(); got != baselineEnvironments {
									t.Fatalf("%s leaked render environments: got %d want %d", phase, got, baselineEnvironments)
								}
								if route.name == "tooling-anonymous/GET" || route.name == "tooling-anonymous/POST" {
									want, ok := anonymous[kind]
									if !ok {
										t.Fatalf("missing anonymous %s observation", kind)
									}
									var got map[string]any
									if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil {
										t.Fatalf("%s tooling HTTP %d: %s", phase, rec.Code, rec.Body.String())
									}
									if got["compiled"] != true {
										t.Fatalf("%s tooling compile failure: %v", phase, got)
									}
									switch want.Outcome {
									case "returned":
										if want.Value == "" || got["success"] != true || got["logs"] != "CAPTURE|"+want.Value {
											t.Fatalf("%s tooling: want %+v, got %v", phase, want, got)
										}
									case "uncaught":
										if want.Message == "" || got["success"] != false || got["exceptionMessage"] != want.Message {
											t.Fatalf("%s tooling: want %+v, got %v", phase, want, got)
										}
									default:
										t.Fatalf("unknown anonymous outcome %q", want.Outcome)
									}
									continue
								}
								if route.name == "rest" {
									var got any
									if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
										t.Fatalf("%s: %v; body=%s", phase, err, rec.Body.String())
									}
									want := expected[kind]
									if rec.Code != want.HTTP || !reflect.DeepEqual(got, want.Body) {
										t.Fatalf("%s native HTTP %d body=%v; Glade HTTP %d body=%v", phase, want.HTTP, want.Body, rec.Code, got)
									}
									continue
								}
								if route.name == "vf" {
									if kind == "html" {
										want := expected[kind].Body.(string)
										if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
											t.Fatalf("%s VF HTML HTTP %d: %s", phase, rec.Code, rec.Body.String())
										}
									} else if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Visualforce render error") || !strings.Contains(rec.Body.String(), "Page MissingHostPage does not exist") {
										// Local VF retains its existing HTTP 200 error-page contract.
										// Native VF status was not captured; fault text comes from
										// the independent anonymous and REST observations.
										t.Fatalf("%s VF PDF HTTP %d: %s", phase, rec.Code, rec.Body.String())
									}
									continue
								}
								var result lwcbrowser.WireResponse
								if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
									t.Fatalf("%s: %v; body=%s", phase, err, rec.Body.String())
								}
								if kind == "html" {
									if result.Error != nil || result.Data != expected[kind].Body {
										t.Fatalf("%s native=%v; Glade=%+v", phase, expected[kind].Body, result)
									}
								} else if result.Error == nil || !strings.Contains(result.Error.Message, "Page MissingHostPage does not exist") {
									t.Fatalf("%s PDF error missing: %+v", phase, result)
								}
							}
						})
					}
				})
			}
		})
	}
}

func writePageErrorProject(t *testing.T, src, root, api string) {
	t.Helper()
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
		if api != "62.0" && api != "67.0" {
			if strings.Contains(rel, "67") {
				return nil
			}
			version := strings.TrimSuffix(api, ".0")
			rel = strings.ReplaceAll(rel, "62", version)
			data = []byte(strings.NewReplacer("62", version, "59.0", api, "67.0", api).Replace(string(data)))
		}
		writeServerTestFile(t, filepath.Join(root, rel), string(data))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
