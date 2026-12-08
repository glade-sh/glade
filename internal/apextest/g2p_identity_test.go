package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestIdentityFieldMapBySourceAPINative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_identity"
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(body))
	}
	fieldMap := read("templates/field-map.apex")
	source := func(template, api string) string {
		return strings.NewReplacer("API", api, "// FIELD_MAP", fieldMap).Replace(template)
	}
	named := read("templates/named.cls.in")
	trigger := read("templates/trigger.trigger.in")
	callerMethod := read("templates/caller-method.apex.in")
	type observation struct {
		want, citation string
	}
	rows := map[string]map[string]observation{}
	lines := strings.Split(read("org.tsv"), "\n")
	if len(lines) < 2 || lines[0] != "shape\tapi\troute\tcaller_api\tobservation" {
		t.Fatal("invalid identity field map fixture")
	}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 5 {
			t.Fatalf("invalid native observation on line %d", i+2)
		}
		shape, api, route, caller := row[0], strings.TrimSuffix(row[1], ".0"), row[2], strings.TrimSuffix(row[3], ".0")
		key := "G2pIdentityNamed" + api + ".capture"
		if route == "test-trigger" {
			key = "G2pIdentityCaller" + caller + ".capture" + api
		} else if route != "saved-test" || caller != api {
			t.Fatalf("invalid identity route on line %d", i+2)
		}
		if rows[shape] == nil {
			rows[shape] = map[string]observation{}
		}
		if _, exists := rows[shape][key]; exists {
			t.Fatalf("duplicate %s %s", shape, key)
		}
		rows[shape][key] = observation{
			want:     row[4],
			citation: fmt.Sprintf("NATIVE Contact and Lead field-map membership internal/apextest/%s/org.tsv:%d %s %s", fixture, i+2, route, row[1]),
		}
	}
	for shape, expected := range rows {
		t.Run(shape, func(t *testing.T) {
			if len(expected) != 3*19 {
				t.Fatalf("got %d rows for %s, want 19 saved and 38 trigger observations", len(expected), shape)
			}
			root := t.TempDir()
			declarations := map[string]string{
				"developer":         `{"orgName":"Identity probe","edition":"Developer"}`,
				"enterprise":        `{"orgName":"Identity probe","edition":"Enterprise"}`,
				"developer-feature": `{"orgName":"Identity probe","edition":"Developer","settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`,
			}
			definition, ok := declarations[shape]
			if !ok {
				t.Fatalf("unknown captured shape %s", shape)
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"66.0"}`)
			writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), definition)
			component := func(name, kind, ext, folder, api, body string) {
				base := filepath.Join(root, "force-app", "main", "default", folder, name+"."+ext)
				writeFile(t, base, body+"\n")
				writeFile(t, base+"-meta.xml", fmt.Sprintf(`<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s.0</apiVersion><status>Active</status></%s>`, kind, api, kind))
			}
			var methods strings.Builder
			var selected []string
			for version := 50; version <= 68; version++ {
				api := strconv.Itoa(version)
				name := "G2pIdentityNamed" + api
				component(name, "ApexClass", "cls", "classes", api, source(named, api))
				selected = append(selected, name)
				component("G2pIdentityTrigger"+api, "ApexTrigger", "trigger", "triggers", api, source(trigger, api))
				methods.WriteString(source(callerMethod, api) + "\n")
			}
			for _, api := range []string{"50", "57"} {
				name := "G2pIdentityCaller" + api
				component(name, "ApexClass", "cls", "classes", api, "@IsTest private class "+name+" {\n"+methods.String()+"}")
				selected = append(selected, name)
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					key := result.ClassName + "." + result.MethodName
					obs, ok := expected[key]
					if !ok {
						t.Fatalf("no native row for %s", key)
					}
					if result.Problem == nil {
						t.Errorf("%s: %s did not return an observation", obs.citation, key)
					} else if _, got, ok := strings.Cut(result.Problem.Message, "G2PID|"); !ok || got != obs.want {
						t.Errorf("%s: %s got %q, want %s", obs.citation, key, result.Problem.Message, obs.want)
					}
					delete(expected, key)
				}
			}
			for key, obs := range expected {
				t.Errorf("%s: %s did not execute", obs.citation, key)
			}
		})
	}
}
