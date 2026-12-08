package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

const g2pApexRoot = "../apextest/testdata/conformance/g2p_apex"

type g2pInput struct {
	Ledger, Case, OrgDefault, Method, Body, API string
}

type g2pApexRow struct {
	line                                           int
	ledger, api, route, key, state, outcome, value string
}

func (row g2pApexRow) cite() string {
	return fmt.Sprintf("NATIVE %s_%s_%s %s/org.tsv:%d %s %s", row.key, row.state, row.outcome, g2pApexRoot, row.line, row.route, row.api)
}

func g2pApexProject(t *testing.T, inputs []g2pInput, versions ...string) project.Project {
	t.Helper()
	root := t.TempDir()
	target := filepath.Join(root, "force-app")
	if err := os.CopyFS(target, os.DirFS(filepath.Join(g2pApexRoot, "fixture", "force-app"))); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	for _, version := range versions {
		major := strings.TrimSuffix(version, ".0")
		name := "G2pTest" + major
		var cls strings.Builder
		fmt.Fprintf(&cls, "@IsTest private class %s {\n", name)
		for _, in := range inputs {
			if in.API != "" && in.API != version {
				continue
			}
			fmt.Fprintf(&cls, "@IsTest static void %s(){\n%s\n}\n", in.Method, in.Body)
		}
		cls.WriteString("}\n")
		file := filepath.Join(target, "main/default/classes", name+".cls")
		writeServerTestFile(t, file, cls.String())
		writeServerTestFile(t, file+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+version+`</apiVersion><status>Active</status></ApexClass>`)
		for _, saved := range []string{"20", "22"} {
			for _, ext := range []string{".page", ".page-meta.xml"} {
				oldName := "G2pPage67C" + saved
				newName := "G2pPage" + major + "C" + saved
				data, err := os.ReadFile(filepath.Join(g2pApexRoot, "fixture", "pages", oldName+ext))
				if err != nil {
					t.Fatal(err)
				}
				page := strings.ReplaceAll(string(data), oldName, newName)
				page = strings.ReplaceAll(page, "<apiVersion>67.0<", "<apiVersion>"+version+"<")
				writeServerTestFile(t, filepath.Join(target, "main/default/pages", newName+ext), page)
			}
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func g2pApexGET(t *testing.T, srv *Server, path string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func TestG2PLegacyHierarchyNeighborRows(t *testing.T) {
	fd, err := os.Open(filepath.Join(g2pApexRoot, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer fd.Close()
	reader := csv.NewReader(fd)
	reader.Comma = '\t'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) < 2 || strings.Join(records[0], "|") != "ledger|api|route|case|org_default|outcome|observation" {
		t.Fatal("missing or incompatible native rows")
	}
	data, err := os.ReadFile(filepath.Join(g2pApexRoot, "fixture", "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var inputs []g2pInput
	if err := json.Unmarshal(data, &inputs); err != nil {
		t.Fatal(err)
	}
	byCase := map[string]g2pInput{}
	for _, in := range inputs {
		byCase[in.Ledger+"/"+in.Case+"/"+in.OrgDefault] = in
	}
	byAPI := map[string][]g2pApexRow{}
	seen := map[string]bool{}
	for i, record := range records[1:] {
		r := g2pApexRow{i + 2, record[0], record[1], record[2], record[3], record[4], record[5], record[6]}
		id := strings.Join(record[:5], "/")
		if seen[id] {
			t.Fatal("duplicate native row", id)
		}
		seen[id] = true
		byAPI[r.api] = append(byAPI[r.api], r)
	}
	var versions []string
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		want := 73
		if major == 67 {
			want += 4 // Queueable and Batch execute with absent and seeded settings.
		}
		if len(byAPI[api]) != want {
			t.Fatalf("incomplete API %s matrix: %d rows", api, len(byAPI[api]))
		}
		versions = append(versions, api)
	}
	p := g2pApexProject(t, inputs, versions...)
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, build := typesys.BuildWithArtifacts(p, objects)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(index)
	srv := newVisualforceHTMLTestServer(t, &org, source)
	srv.SetProjectIndex(index)
	for _, api := range versions {
		major := strings.TrimSuffix(api, ".0")
		captured := byAPI[api]
		t.Run(api, func(t *testing.T) {
			srv.Org.APIVersion = api
			report := apextest.Run(index, apextest.Options{SelectedClasses: []string{"G2pTest" + major}, BuildArtifacts: &build, SourceDigests: build.SourceDigests, NoDiskCache: true})
			methods := map[string]string{}
			for _, suite := range report.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						methods[strings.ToLower(c.MethodName)] = c.Problem.Message
					}
				}
			}
			for _, r := range captured {
				t.Run(r.ledger+"/"+r.route+"/"+r.key+"/"+r.state, func(t *testing.T) {
					t.Log(r.cite())
					in, ok := byCase[r.ledger+"/"+r.key+"/"+r.state]
					if !ok && (r.route == "anonymous" || r.route == "isTest") {
						t.Fatal("missing synthetic source", r.cite())
					}
					switch r.route {
					case "isTest":
						got := methods[strings.ToLower(in.Method)]
						if r.outcome != "value" || !strings.HasSuffix(got, "G2P113OBS|"+r.value+"|STOP") {
							t.Fatalf("%s: expected marker %q, got %q", r.cite(), r.value, got)
						}
					case "anonymous":
						var result struct {
							Compiled, Success                bool
							CompileProblem, ExceptionMessage string
						}
						path := "/services/data/v" + api + "/tooling/executeAnonymous/?anonymousBody=" + url.QueryEscape(in.Body)
						if err := json.Unmarshal([]byte(g2pApexGET(t, srv, path)), &result); err != nil {
							t.Fatal(err)
						}
						if r.outcome == "compileError" {
							if result.Compiled || result.CompileProblem != r.value {
								t.Fatalf("%s: got %+v", r.cite(), result)
							}
						} else if r.outcome != "value" || !result.Compiled || result.Success || !strings.HasSuffix(result.ExceptionMessage, "G2P113OBS|"+r.value+"|STOP") {
							t.Fatalf("%s: expected marker %q, got %+v", r.cite(), r.value, result)
						}
					case "Visualforce":
						saved := strings.TrimPrefix(r.key, "getter")
						page := g2pApexGET(t, srv, "/apex/G2pPage"+major+"C"+saved)
						if r.outcome != "value" || !strings.Contains(page, "G2PVF_"+r.value+"_END") {
							t.Fatalf("%s: expected rendered marker for %q", r.cite(), r.value)
						}
					case "tooling/query":
						statement := "SELECT count() FROM ApexClass WHERE NamespacePrefix != null"
						switch r.key {
						case "namespacedClassInventory":
						case "namespacedClassMissingApiVersion":
							statement += " AND ApiVersion = null"
						default:
							t.Fatalf("unexpected inventory case: %s", r.cite())
						}
						var result struct{ TotalSize *int }
						path := "/services/data/v" + api + "/tooling/query?q=" + url.QueryEscape(statement)
						if err := json.Unmarshal([]byte(g2pApexGET(t, srv, path)), &result); err != nil {
							t.Fatal(err)
						}
						if r.outcome != "count" || result.TotalSize == nil || strconv.Itoa(*result.TotalSize) != r.value {
							t.Fatalf("%s: native inventory count %s, local %+v", r.cite(), r.value, result)
						}
					default:
						t.Fatalf("native outcome requires replay: %s", r.cite())
					}
				})
			}
		})
	}
}
