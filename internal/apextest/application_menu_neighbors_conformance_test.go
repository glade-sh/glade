package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestApplicationMenuNeighborsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_application_menu"
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	byAPI := make(map[string][]int)
	for i, row := range rows {
		byAPI[row["api"]] = append(byAPI[row["api"]], i)
	}
	var apis []string
	for api := range byAPI {
		apis = append(apis, api)
	}
	sort.Strings(apis)
	t.Run("coverage", func(t *testing.T) {
		templates, err := filepath.Glob(filepath.Join(fixture, "cases", "*.cls"))
		if err != nil {
			t.Fatal(err)
		}
		if len(templates) != 24 || len(apis) != 19 {
			t.Fatalf("expected 24 menu cases at 19 source APIs, found %d cases and %d APIs", len(templates), len(apis))
		}
		for version := 50; version <= 68; version++ {
			api := fmt.Sprintf("%d.0", version)
			if len(byAPI[api]) != len(templates) {
				t.Fatalf("API %s: found %d of %d native cases", api, len(byAPI[api]), len(templates))
			}
		}
	})
	classDeclaration := regexp.MustCompile(`\bclass (\w+APINUM) \{`)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(fixture, "project"), root)
			classDir := filepath.Join(root, "force-app/main/default/classes")
			var classes []string
			byClass := make(map[string]int)
			for _, i := range byAPI[api] {
				row := rows[i]
				caseName := row["case"]
				template, err := os.ReadFile(filepath.Join(fixture, "cases", caseName+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				match := classDeclaration.FindStringSubmatch(string(template))
				if match == nil {
					t.Fatalf("case %s: missing class declaration", caseName)
				}
				apiNum := strings.TrimSuffix(api, ".0")
				name := strings.ReplaceAll(match[1], "APINUM", apiNum)
				if _, exists := byClass[name]; exists {
					t.Fatalf("duplicate native case %s", name)
				}
				source := strings.ReplaceAll(string(template), match[1], name)
				path := filepath.Join(classDir, name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				classes = append(classes, name)
				byClass[name] = i
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			results := map[string]testreport.Case{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.MethodName == "observe" {
						results[c.ClassName] = c
					}
				}
			}
			rejects := map[string]string{}
			for _, ex := range run.ExcludedClasses {
				rejects[ex.ClassName] = ex.Message
			}
			for _, name := range classes {
				i := byClass[name]
				row := rows[i]
				t.Run(row["case"], func(t *testing.T) {
					cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row["case"], fixture, i+2, row["route"], api)
					t.Log(cite)
					want := row["outcome"]
					if row["route"] == "saved-test-deploy" {
						if got := rejects[name]; got != want {
							t.Errorf("%s: native %q; Glade %q", cite, want, got)
						}
						return
					}
					if row["route"] != "saved-test" {
						t.Fatal("unknown native route " + row["route"])
					}
					c, ok := results[name]
					if !ok || c.Problem == nil {
						t.Fatalf("%s: missing observation for %s (%s)", cite, name, c.Status)
					}
					got := c.Problem.Type + ": " + c.Problem.NativeResultMessage()
					if strings.HasPrefix(want, "OBS{") {
						want = name + ".ObservationException: " + want
					}
					if got != want {
						t.Errorf("%s: native %q; Glade %q", cite, want, got)
					}
				})
			}
		})
	}
}
