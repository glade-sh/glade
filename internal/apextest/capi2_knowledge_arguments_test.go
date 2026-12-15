package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestCapi2KnowledgeArguments(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "capi2_knowledge_arguments")
	rows := testutil.ReadCaptureTSV(t, filepath.Join(dir, "org.tsv"))
	if !slices.Equal(rows[0], []string{"api", "route", "case", "result"}) {
		t.Fatalf("unexpected native header %q", rows[0])
	}
	byAPI := make(map[string]map[string]string)
	for _, row := range rows[1:] {
		api, id := row[0], row[2]
		if byAPI[api] == nil {
			byAPI[api] = make(map[string]string)
		}
		if _, exists := byAPI[api][id]; exists || row[1] != "istest" {
			t.Fatalf("unexpected or duplicate native row %q", row)
		}
		byAPI[api][id] = row[3]
	}
	apis := testutil.ApexCaptureAPIs()
	if len(byAPI) != len(apis) {
		t.Fatalf("captured %d APIs in %d Knowledge rows, want %d APIs", len(byAPI), len(rows)-1, len(apis))
	}

	source, err := os.ReadFile(filepath.Join(dir, "KnowledgeArgsTest.cls"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "..", "capi2_argument_prefixes", "prefixes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var prefixes []string
	if err := json.Unmarshal(data, &prefixes); err != nil {
		t.Fatal(err)
	}
	if len(prefixes) != 785 {
		t.Fatalf("got %d prefix candidates, want the 785 used in the capture", len(prefixes))
	}
	probe := strings.ReplaceAll(string(source), "{{PREFIXES}}", strings.Join(prefixes, ","))
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			native := byAPI[api]
			if len(native) != 29 {
				t.Fatalf("captured %d Knowledge argument rows, want 29", len(native))
			}
			check := func(id, got string) {
				t.Helper()
				want, ok := native[id]
				if !ok {
					t.Fatalf("missing native row or duplicate observation for %s", id)
				}
				if got != want {
					t.Errorf("%s: got %q, want %q", id, got, want)
				}
				delete(native, id)
			}
			p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			p.writeClass("KnowledgeArgsTest", probe)
			writeFile(t, filepath.Join(p.root, "force-app/main/classes/KnowledgeArgsTest.cls-meta.xml"), gapClassMeta(api))
			for _, suite := range p.run().Suites {
				for _, c := range suite.Cases {
					if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" {
						t.Fatalf("%s: status=%s problem=%#v", c.MethodName, c.Status, c.Problem)
					}
					switch c.MethodName {
					case "arguments", "prefixes":
						for _, row := range knowledgeAssertionRows(t, c.Problem.Message) {
							if len(row) != 2 {
								t.Fatalf("%s: invalid observation %q", c.MethodName, row)
							}
							check(row[0], row[1])
						}
					case "missingTrending", "missingTrendingTopic":
						id := "all.Knowledge.getTrendingArticles(String,Integer)|communityId=null"
						if c.MethodName == "missingTrendingTopic" {
							id = "all.Knowledge.getTrendingArticlesForTopic(String,String,Integer)|topicId=topic"
						}
						message, ok := strings.CutPrefix(c.Problem.Message, "Assertion Failed: ")
						if !ok {
							t.Fatalf("%s: unexpected failure %q", c.MethodName, c.Problem.Message)
						}
						check(id, message)
					default:
						t.Fatalf("unexpected test method %q", c.MethodName)
					}
				}
			}
			for id := range native {
				t.Errorf("missing observation for %s", id)
			}
		})
	}
}
