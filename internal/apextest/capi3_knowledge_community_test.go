package apextest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Compare the checked-in Apex probes with the independently captured native
// rows. Each Network shape has its own observations, including uncatchable
// missing-test-result failures for valid Knowledge trending calls.
func TestCapi3KnowledgeCommunityIDs(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "capi3_knowledge_community")
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	type key struct{ api, org string }
	byOrg := map[key]map[string]string{}
	lines := strings.Split(strings.TrimSuffix(read("org.tsv"), "\n"), "\n")
	for _, line := range lines[1:] {
		p := strings.Split(line, "\t")
		if len(p) != 4 {
			t.Fatalf("invalid org.tsv row %q", line)
		}
		k := key{p[0], p[1]}
		if byOrg[k] == nil {
			byOrg[k] = map[string]string{}
		}
		if _, ok := byOrg[k][p[2]]; ok {
			t.Fatalf("%v: duplicate %s", k, p[2])
		}
		byOrg[k][p[2]] = p[3]
	}
	literals := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(read("internal.tsv"), "\n"), "\n") {
		p := strings.Split(line, "\t")
		if len(p) != 5 || p[2] != "top" {
			t.Fatalf("invalid internal.tsv row %q", line)
		}
		if literals[p[0]] == nil {
			literals[p[0]] = map[string]string{}
		}
		literals[p[0]][p[3]] = p[4]
	}

	const knowledge = `{"features":["Knowledge"],"settings":{"knowledgeSettings":{"enableKnowledge":true}}}`
	const networks = `{"features":["Knowledge","Communities"],"settings":{"knowledgeSettings":{"enableKnowledge":true},"communitiesSettings":{"enableNetworksEnabled":true}}}`
	const enterprise = `{"edition":"Enterprise","features":["Knowledge"],"settings":{"knowledgeSettings":{"enableKnowledge":true}}}`
	shapes := []struct {
		label, name, scratchDef string
		site                    bool
	}{
		{"Developer scratch: knowledgeSettings.enableKnowledge only", "knowledge-only", knowledge, false},
		{"Developer scratch: knowledge + communitiesSettings.enableNetworksEnabled, no site", "networks-no-site", networks, false},
		{"Developer scratch: knowledge + networks setting + one site (Synthetic Portal)", "networks-site", networks, true},
		{"Enterprise trial org (no Network object)", "unspecified", "", false},
		{"Enterprise scratch: knowledge enabled, no Network object", "enterprise-scratch", enterprise, false},
	}
	networkXML, err := os.ReadFile(filepath.Join("testdata", "conformance", "network_configuration", "Synthetic Portal.network-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	netProbe, literalProbe := read("KnowNetTest.cls"), read("KnowInternalTest.cls")
	for v := 50; v <= 68; v++ {
		api := fmt.Sprintf("%d.0", v)
		historical := v == 62 || v == 67 || v == 68
		if historical && len(literals[api]) != 7 {
			t.Fatalf("%s: expected 7 literal rows, got %d", api, len(literals[api]))
		}
		for _, shape := range shapes {
			if shape.name == "enterprise-scratch" && historical || shape.name == "unspecified" && !historical {
				continue
			}
			t.Run(api+"/"+shape.name, func(t *testing.T) {
				want := byOrg[key{api, shape.label}]
				needed := 11
				if shape.site {
					needed = 15
				}
				if len(want) != needed {
					t.Fatalf("expected %d org.tsv rows, got %d", needed, len(want))
				}
				p := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				if shape.scratchDef != "" {
					writeFile(t, filepath.Join(p.root, "config/project-scratch-def.json"), shape.scratchDef)
				}
				if shape.site {
					writeFile(t, filepath.Join(p.root, "force-app/main/default/networks/Synthetic Portal.network-meta.xml"), string(networkXML))
				}
				p.writeClass("KnowNetTest", netProbe)
				writeFile(t, filepath.Join(p.root, "force-app/main/classes/KnowNetTest.cls-meta.xml"), gapClassMeta(api))
				if historical {
					p.writeClass("KnowInternalTest", literalProbe)
					writeFile(t, filepath.Join(p.root, "force-app/main/classes/KnowInternalTest.cls-meta.xml"), gapClassMeta(api))
				}
				got := map[string]string{}
				var seen int
				for _, suite := range p.run().Suites {
					for _, result := range suite.Cases {
						seen++
						if result.Status != testreport.StatusFail || result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
							t.Fatalf("%s: status=%s problem=%#v", result.MethodName, result.Status, result.Problem)
						}
						msg := result.Problem.Message
						if result.ClassName == "KnowInternalTest" {
							gotLiterals := map[string]string{}
							for _, row := range knowledgeAssertionRows(t, msg) {
								if len(row) != 3 || row[0] != "top" {
									t.Fatalf("unexpected literal row %q", row)
								}
								gotLiterals[row[1]] = row[2]
							}
							if !maps.Equal(gotLiterals, literals[api]) {
								t.Errorf("literal observations %v, want %v", gotLiterals, literals[api])
							}
							continue
						}
						knowledgeProbeRows(t, result.MethodName, msg, shape.site, got)
					}
				}
				methodCount := 4
				if historical {
					methodCount++
				}
				if seen != methodCount || !maps.Equal(got, want) {
					t.Errorf("got %d methods and %v; want %d methods and %v", seen, got, methodCount, want)
				}
			})
		}
	}
}

func knowledgeAssertionRows(t *testing.T, message string) [][]string {
	t.Helper()
	payload, ok := strings.CutPrefix(message, "Assertion Failed: ROWS\n")
	if !ok || !strings.HasSuffix(payload, "\nEND") {
		t.Fatalf("unexpected probe failure %q", message)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(payload, "\nEND"), "\n") {
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

func knowledgeProbeRows(t *testing.T, method, message string, site bool, got map[string]string) {
	t.Helper()
	if method == "observeTop" {
		const siloed = "System.UnsupportedOperationException|ConnectApi methods are not supported in data siloed tests. Please use @IsTest(SeeAllData=true)."
		for _, row := range knowledgeAssertionRows(t, message) {
			switch {
			case len(row) == 2 && row[0] == "networkCount":
				got[row[0]] = row[1]
			case len(row) == 3 && row[0] == "top":
				value := row[2]
				if value == siloed {
					value = "SILOED"
				}
				got["top."+row[1]] = value
			default:
				t.Fatalf("unexpected top row %q", row)
			}
		}
		return
	}
	cases := map[string]string{
		"observeTrendingFake":   "getTrendingArticles.fake0DB15",
		"observeTrendingReal":   "getTrendingArticles.realId18",
		"observeTrendTopicReal": "getTrendingArticlesForTopic.realId18",
	}
	name, ok := cases[method]
	if !ok {
		t.Fatalf("unknown probe method %q", method)
	}
	if !site && method != "observeTrendingFake" {
		kind := "trendingReal"
		if method == "observeTrendTopicReal" {
			kind = "trendTopicReal"
		}
		if message != "Assertion Failed: ROWS\n"+kind+"\tno-network\nEND" {
			t.Fatalf("%s unexpected probe failure %q", method, message)
		}
		return
	}
	call, _, _ := strings.Cut(name, ".")
	if !strings.HasPrefix(message, "Assertion Failed: No matching test result found for Knowledge."+call+"(") {
		t.Fatalf("%s unexpected probe failure %q", method, message)
	}
	got[name] = "NO_MATCHING_TEST_RESULT"
}
