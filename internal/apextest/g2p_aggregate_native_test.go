package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PAggregateSetupNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_aggregate"
	const native = fixture + "/org.tsv"
	data := readReleaseGateTSV(t, native, "ledger,api,route,case,observation")
	type observation struct {
		value    string
		citation string
	}
	type key struct{ route, name string }
	versions := map[string]map[key]observation{}
	for i, row := range data {
		api, route, name, value := row[1], row[2], row[3], row[4]
		if versions[api] == nil {
			versions[api] = map[key]observation{}
		}
		id := key{route, name}
		if _, found := versions[api][id]; found || value == "" {
			t.Fatalf("duplicate or empty native row at line %d", i+2)
		}
		versions[api][id] = observation{value, fmt.Sprintf("NATIVE %s %s %s:%d %s %s", name, value, "internal/apextest/"+native, i+2, route, api)}
	}
	templates, err := os.ReadDir(filepath.Join(fixture, "fixtures"))
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 19 || len(versions) != 19 {
		t.Fatalf("incomplete saved-class matrix with %d source templates, %d APIs", len(templates), len(versions))
	}
	for v := 50; v <= 68; v++ {
		short := strconv.Itoa(v)
		api := short + ".0"
		t.Run(api, func(t *testing.T) {
			expected := versions[api]
			if len(expected) == 0 {
				t.Fatal("missing native source API")
			}
			seen := map[key]bool{}
			check := func(id key, got string) {
				t.Helper()
				row, found := expected[id]
				if !found || seen[id] {
					t.Errorf("unexpected or duplicate %s %s at %s", id.route, id.name, api)
					return
				}
				t.Log(row.citation)
				if got != row.value {
					t.Errorf("%s; Glade %q", row.citation, got)
				}
				seen[id] = true
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Enterprise","features":["B2BCommerce","Communities","ApexIntegrationTests"]}`)
			classes := map[string]string{}
			for _, entry := range templates {
				file := entry.Name()
				ext := filepath.Ext(file)
				folder, kind := "classes", "ApexClass"
				if ext == ".trigger" {
					folder, kind = "triggers", "ApexTrigger"
				} else if ext != ".cls" {
					t.Fatalf("unexpected template %s", file)
				}
				base := strings.TrimSuffix(file, ext) + short
				path := filepath.Join(root, "force-app/main/default", folder, base+ext)
				source, err := os.ReadFile(filepath.Join(fixture, "fixtures", file))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, path, strings.ReplaceAll(string(source), "{{api}}", short))
				writeFile(t, path+"-meta.xml", "<"+kind+"><apiVersion>"+api+"</apiVersion><status>Active</status></"+kind+">")
				if ext == ".cls" {
					classes[base] = path
				}
			}

			// Compare every saved component, including low-version native rejections.
			compile := sema.Analyze(loadTestIndex(t, root))
			messages := map[string][]string{}
			for _, d := range compile.Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				unit := strings.TrimSuffix(filepath.Base(d.File), filepath.Ext(d.File))
				if classes[unit] == "" {
					t.Errorf("unexpected Glade diagnostic for %s: %s", unit, d.Message)
					continue
				}
				msg := d.NativeMessage
				if msg == "" {
					msg = d.Message
				}
				var pos diagnostic.Position
				if d.Range != nil {
					pos = d.Range.Start
				}
				if d.NativePosition != nil {
					pos = *d.NativePosition
				}
				if d.NativeLine != nil {
					pos.Line = *d.NativeLine
				}
				messages[unit] = append(messages[unit], fmt.Sprintf("%d,%d %s", pos.Line, pos.Column, msg))
			}
			var standard, integration []string
			for name, path := range classes {
				id := key{"deploy", name}
				msg := "deployed"
				if errors := messages[name]; len(errors) > 0 {
					msg = strings.Join(errors, " | ")
				}
				check(id, msg)
				if expected[id].value == "deployed" {
					if name == "G2AggIntegration"+short {
						integration = append(integration, name)
					} else {
						standard = append(standard, name)
					}
				} else {
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
					if err := os.Remove(path + "-meta.xml"); err != nil {
						t.Fatal(err)
					}
				}
			}

			index := loadTestIndex(t, root)
			run := func(route string, opts Options) {
				opts.LimitMode = vm.LimitModeStrict
				opts.NoDiskCache = true
				result := Run(index, opts)
				for _, suite := range result.Suites {
					for _, method := range suite.Cases {
						name := method.ClassName + "." + method.MethodName
						got := string(method.Status)
						switch method.Status {
						case testreport.StatusPass:
							got = "Pass"
							if method.Problem != nil {
								t.Errorf("passing method %s returned a problem", name)
							}
						case testreport.StatusFail:
							got = "Fail"
							if method.Problem != nil {
								got += " | "
								// The integration result's Message contains the
								// assertion text alone. The named unit-test result
								// includes the platform exception type.
								if route != "integration" && method.Problem.Type != "" {
									got += method.Problem.Type + ": "
								}
								got += method.Problem.NativeResultMessage()
							}
						}
						check(key{route, name}, got)
					}
				}
			}
			sort.Strings(standard)
			run("istest", Options{SelectedClasses: standard, Parallelism: 2})
			if len(integration) != 0 {
				run("integration", Options{SelectedClasses: integration, Parallelism: 1})
			}
			single := "G2AggParA" + short
			if expected[key{"deploy", single}].value == "deployed" {
				run("istest-single", Options{SelectedClasses: []string{single}, SelectedMethod: "first", Parallelism: 1})
			}
			for id, row := range expected {
				if !seen[id] {
					t.Errorf("missing Glade observation for %s", row.citation)
				}
			}
		})
	}
}
