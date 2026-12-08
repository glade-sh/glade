package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestEntityProjectionRoutesNativeConformance(t *testing.T) {
	const family = "../apextest/testdata/conformance/g2p_entity_models"
	table := filepath.Join(family, "org.tsv")
	file, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 6
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read native observations: %v", err)
	}
	overlays := map[string][2]string{
		"omitted":     {},
		"transfer":    {"ReadWriteTransfer", "ReadWriteTransfer"},
		"mixed":       {"ReadWrite", "Read"},
		"public":      {"ReadWrite", "ReadWrite"},
		"case-public": {"ReadWrite", "ReadWriteTransfer"},
	}
	// These two source projects contribute to a single deployed org.
	devFeatures := project.StandardFieldPolicyFeatures(project.Project{
		Root: filepath.Join(family, "developer"),
		ManagedPackageDependencies: []project.ManagedPackageDependency{{
			Status: "loaded", Project: &project.Project{Root: filepath.Join(family, "community_dependency")},
		}},
	})
	for i, row := range rows[1:] {
		edition, shape, api, route, control := row[0], row[1], row[2], row[3], row[4]
		run := func(t *testing.T, preloaded bool) {
			want := row[5]
			t.Logf("NATIVE %s %s:%d %s %s", control, table, i+2, route, api)
			org := testOrg()
			org.APIVersion = api
			switch edition {
			case "Developer":
				org.Features = append(org.Features, devFeatures...)
			case "Enterprise":
				org.Features = append(org.Features, project.StandardFieldEditionEnterprise)
			default:
				t.Fatalf("unknown edition %q", edition)
			}
			if preloaded {
				storage.EnsureStandardObject(&org, "EntityDefinition")
			}
			model, exists := overlays[shape]
			if !exists {
				t.Fatalf("unknown overlay %q", shape)
			}
			for n, name := range []string{"Case", "Lead"} {
				object := org.Objects[name]
				object.Definition.APIName = name
				object.Definition.SharingModel = model[n]
				org.Objects[name] = object
			}
			extension, endpoint, param := ".apex", "/tooling/executeAnonymous", "anonymousBody"
			if route == "rest" {
				extension, endpoint, param = ".soql", "/query", "q"
			}
			body, err := os.ReadFile(filepath.Join(family, route+"-"+control+extension))
			if err != nil {
				t.Fatal(err)
			}
			values := url.Values{param: {strings.TrimSuffix(string(body), "\n")}}
			path := "/services/data/v" + api + endpoint + "?" + values.Encode()
			reply := httptest.NewRecorder()
			New(&org).ServeHTTP(reply, httptest.NewRequest(http.MethodGet, path, nil))
			var got string
			switch {
			case route == "rest" && control == "unknown-field":
				var issues []struct{ ErrorCode string }
				if reply.Code != http.StatusBadRequest || json.Unmarshal(reply.Body.Bytes(), &issues) != nil || len(issues) != 1 {
					t.Fatalf("unexpected error response %d %s", reply.Code, reply.Body.String())
				}
				got = issues[0].ErrorCode
			case route == "rest":
				var result struct {
					TotalSize int
					Records   []struct{ QualifiedApiName, InternalSharingModel, ExternalSharingModel string }
				}
				if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &result) != nil || result.TotalSize != 2 || len(result.Records) != 2 {
					t.Fatalf("unexpected query response %d %s", reply.Code, reply.Body.String())
				}
				var pairs []string
				for _, record := range result.Records {
					pairs = append(pairs, record.QualifiedApiName+":"+record.InternalSharingModel+"/"+record.ExternalSharingModel)
				}
				sort.Strings(pairs)
				got = strings.Join(pairs, ",")
			default:
				var result struct {
					Compiled, Success                bool
					CompileProblem, ExceptionMessage string
				}
				if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &result) != nil || result.Success {
					t.Fatalf("unexpected Apex response %d %s", reply.Code, reply.Body.String())
				}
				if route == "static" && control == "unknown-field" {
					if result.Compiled {
						t.Fatalf("expected compile rejection: %s", reply.Body.String())
					}
					if err := json.Unmarshal([]byte(want), &want); err != nil {
						t.Fatal(err)
					}
					got = result.CompileProblem
				} else {
					var found bool
					_, got, found = strings.Cut(result.ExceptionMessage, "G2MODEL|")
					if !result.Compiled || !found {
						t.Fatalf("missing asserted observation: %s", reply.Body.String())
					}
				}
			}
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}
		name := strings.Join(row[:5], "/")
		t.Run(name, func(t *testing.T) {
			run(t, false)
		})
		if route == "static" {
			t.Run(name+"/preloaded", func(t *testing.T) {
				run(t, true)
			})
		}
	}
}

func TestEntityDefinitionProjectionDiagnosticRoutes(t *testing.T) {
	const source = "List<EntityDefinition> entities = [SELECT /* MissingColumn__c */ MissingColumn__c FROM EntityDefinition];"
	const problem = "\nERROR at Row:1:Column:31\nNo such column 'MissingColumn__c'"
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })

	t.Run("Tooling", func(t *testing.T) {
		path := "/services/data/v62.0/tooling/executeAnonymous?" + url.Values{"anonymousBody": {source}}.Encode()
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, httptest.NewRequest(http.MethodGet, path, nil))
		var result struct {
			Compiled       bool
			Line, Column   int
			CompileProblem string
		}
		if reply.Code != http.StatusOK || json.Unmarshal(reply.Body.Bytes(), &result) != nil ||
			result.Compiled || result.Line != 1 || result.Column != 66 || !strings.Contains(result.CompileProblem, problem) {
			t.Fatalf("want compile error at Apex column 66 and query column 31, status=%d body=%s", reply.Code, reply.Body.String())
		}
	})
	t.Run("SOAP", func(t *testing.T) {
		body := soapEnvelope("<apex:executeAnonymous><apex:String>" +
			strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(source) +
			"</apex:String></apex:executeAnonymous>")
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, httptest.NewRequest(http.MethodPost, soapApexTestPath, strings.NewReader(body)))
		result := decodeSOAPResult(t, reply.Body.String())
		if reply.Code != http.StatusOK || result["compiled"] != "false" || result["line"] != "1" ||
			result["column"] != "66" || !strings.Contains(result["compileProblem"], problem) {
			t.Fatalf("want compile error at Apex column 66 and query column 31, status=%d result=%#v", reply.Code, result)
		}
	})
}
