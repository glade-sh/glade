package apextest_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/config"
	"github.com/glade-sh/glade/internal/vm"
)

func TestGridR3CapturePayloadNativeConformance(t *testing.T) {
	conformance := filepath.Join("testdata", "conformance")
	grid := filepath.Join(conformance, "grid_r3_capture_payload")
	rows, order, err := c14ReadTwoColumnRows(c12Read(t, filepath.Join(grid, "org.tsv")))
	if err != nil || len(rows) != 54 {
		t.Fatalf("expected 54 native observations, got %d: %v", len(rows), err)
	}
	for _, key := range order {
		t.Run(key, func(t *testing.T) {
			api, methodKey, _ := strings.Cut(key, "/")
			class, method, _ := strings.Cut(methodKey, ".")
			if class == "zeroWeek" || class == "emptyRange" {
				got := gridR3DateLiteralPayload(t, grid, api, class, method)
				if want := rows[key]; !reflect.DeepEqual(got, want) {
					t.Fatalf("native=%v; Glade=%v", want, got)
				}
				return
			}
			var family, classes, marker string
			switch methodKey {
			case "GapProbe62.ties":
				family = "soql_gapprobe_c14"
				classes = "force-app/main/default/classes"
				marker = "ties"
			case "C11Q3A62C1.positiveChildProjection":
				family = "c11sharing_child_denied"
				classes = "packet/classes"
				marker = "c11.Q3.admin.api62|Q3.positiveChildProjection"
			default:
				t.Fatalf("unknown probe %s", methodKey)
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(conformance, family, "project"))); err != nil {
				t.Fatal(err)
			}
			for _, rel := range []string{"sfdx-project.json", filepath.Join(classes, class+".cls-meta.xml")} {
				path := filepath.Join(root, rel)
				body := strings.ReplaceAll(string(c12Read(t, path)), "62.0", api)
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			index := c12LoadIndex(t, root)
			c12VerifyContext(t, index, class, "", api)
			run := apextest.Run(index, apextest.Options{
				SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("missing selected Apex test: %+v", run.Summary())
			}
			raw, err := c12CapturePayload(run.Suites[0].Cases[0], class, method, marker)
			if err != nil {
				t.Fatal(err)
			}
			got, err := c12JSONObject(raw)
			if err != nil {
				t.Fatal(err)
			}
			if method == "ties" {
				// Case-equivalent names have a total order only with the Id key.
				got = map[string]any{"ascIdDesc": got["ascIdDesc"]}
			} else {
				err := c11q345Project(got, c11q345Case{
					Route: "grid-q3-admin", Arm: "admin", Method: method,
					Paths: []string{
						"/orgId", "/userId", "/profileId", "/expectedParentId",
						"/expectedVisibleChildId", "/expectedHiddenChildId",
						"/childProjection/0/parentId", "/childProjection/0/childIds/0",
						"/childProjection/0/childIds/1",
					},
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			if want := rows[key]; !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v; Glade=%v", want, got)
			}
		})
	}
}

func gridR3DateLiteralPayload(t *testing.T, grid, api, probe, route string) map[string]any {
	t.Helper()
	const clock = "2026-11-26T12:00:00Z"
	const locale = "en_US"
	const zone = "America/Los_Angeles"
	const marker = "gridR3DateLiteral"
	const class = "GridR3DateLiteralTest"
	const method = "observe"
	body := string(c12Read(t, filepath.Join(grid, probe+".apex")))
	root := t.TempDir()
	write := func(rel, value string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("sfdx-project.json", fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	write("glade.yml", fmt.Sprintf("test:\n  clock:\n    start: '%s'\n  user:\n    timeZone: %s\n    locale: %s\n    language: %s\n", clock, zone, locale, locale))
	prefix := "CAPTURE|" + marker + "|"
	var raw []byte
	var err error
	switch route {
	case "anonymous":
		index := c12LoadIndex(t, root)
		org, err := apextest.OrgFromIndexWithConfiguredPermissions(index)
		if err != nil {
			t.Fatal(err)
		}
		machine := vm.New(nil)
		machine.SetOrg(&org)
		machine.SetToolingExecuteAnonymous(true)
		if err := machine.ConfigureTestEnvironment(config.TestConfig{
			Clock: config.TestClockConfig{Start: clock},
			User:  config.TestUserConfig{TimeZone: zone, Locale: locale, Language: locale},
		}); err != nil {
			t.Fatal(err)
		}
		program, err := vm.CompileAnonymousWithOptions(body+"System.debug('"+prefix+"'+JSON.serialize(out));", vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range result.Debug {
			if value, ok := strings.CutPrefix(line, prefix); ok {
				if raw != nil {
					t.Fatal("duplicate date literal observation")
				}
				raw = []byte(value)
			}
		}
	case "istest":
		path := filepath.Join("force-app", "main", "default", "classes", class+".cls")
		write(path, "@IsTest private class "+class+" { @IsTest static void "+method+"() {\n"+body+
			"System.assert(false,'"+prefix+"'+JSON.serialize(out));\n} }")
		write(path+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
		index := c12LoadIndex(t, root)
		c12VerifyContext(t, index, class, "", api)
		run := apextest.Run(index, apextest.Options{
			SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1,
		})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("missing selected Apex test: %+v", run.Summary())
		}
		raw, err = c12CapturePayload(run.Suites[0].Cases[0], class, method, marker)
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("unknown date literal route %q", route)
	}
	got, err := c12JSONObject(raw)
	if err != nil {
		t.Fatalf("invalid date literal observation: %v", err)
	}
	return got
}
