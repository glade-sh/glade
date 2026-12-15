package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestNetworkExternalUserAccessNativeProjectRoutes(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	const fixture = "../apextest/testdata/conformance/network_external_user_access"
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	readRows := func(name string) [][]string {
		t.Helper()
		reader := csv.NewReader(strings.NewReader(read(name)))
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := readRows("org.tsv")
	expressions := map[string]string{}
	for _, row := range readRows("cases.tsv")[1:] {
		expressions[row[0]] = row[1]
	}
	want := map[string]map[string]string{}
	for _, row := range rows[1:] {
		key := row[0] + "/" + row[1]
		if want[key] == nil {
			want[key] = map[string]string{}
		}
		if _, duplicate := want[key][row[2]]; duplicate {
			t.Fatalf("duplicate native cell: %s/%s", key, row[2])
		}
		want[key][row[2]] = row[3]
	}
	const versionCount = 68 - 50 + 1
	if len(rows) != 1+8*versionCount || len(want) != 2*versionCount {
		t.Fatal("incomplete native API/route matrix")
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, shape := range []string{"default", "scratch_definition"} {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			if shape == "scratch_definition" {
				writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), read("project/config/project-scratch-def.json"))
			}
			if version < 54 {
				for _, route := range []string{"anonymous", "istest"} {
					cases := want[api+"/"+route]
					if len(cases) != 4 {
						t.Fatalf("incomplete compiler matrix at %s/%s", api, route)
					}
					for id, observation := range cases {
						expression, ok := expressions[id]
						message, rejected := strings.CutPrefix(observation, "COMPILE_ERROR|")
						if !ok || !rejected {
							t.Fatalf("invalid compile observation at %s/%s/%s", api, route, id)
						}
						t.Run(api+"/"+route+"/"+shape+"/"+id, func(t *testing.T) {
							assertNetworkExternalUserCompileError(t, root, api, route, expression, message)
						})
					}
				}
				continue
			}
			templateVersion := "62.0"
			if api == "67.0" {
				templateVersion = api
			}
			name := "ExternalUserAccessProbe" + strings.TrimSuffix(templateVersion, ".0")
			for _, class := range []string{name, name + "Test"} {
				path := "force-app/main/default/classes/" + class + ".cls"
				writeTestFile(t, filepath.Join(root, path), read("project/"+path))
				writeTestFile(t, filepath.Join(root, path+"-meta.xml"), strings.ReplaceAll(read("project/"+path+"-meta.xml"), "<apiVersion>"+templateVersion+"</apiVersion>", "<apiVersion>"+api+"</apiVersion>"))
			}
			for _, route := range []string{"anonymous", "istest"} {
				t.Run(api+"/"+route+"/"+shape, func(t *testing.T) {
					if len(want[api+"/"+route]) != 4 {
						t.Fatal("missing native runtime observations")
					}
					observed := ""
					var stdout, stderr bytes.Buffer
					if route == "anonymous" {
						body := "System.debug('OBS|' + " + name + ".observe());"
						code := Run(context.Background(), []string{"exec", "--project", root, "--json", body}, &stdout, &stderr)
						var envelope struct{ Data struct{ Debug []string } }
						if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil || code != 0 || len(envelope.Data.Debug) != 1 {
							t.Fatalf("missing anonymous observation: exit=%d stdout=%s stderr=%s error=%v", code, stdout.String(), stderr.String(), err)
						}
						_, observed, _ = strings.Cut(envelope.Data.Debug[0], "OBS|")
					} else {
						code := Run(context.Background(), []string{"test", "--project", root, "--class", name + "Test", "--method", "observe", "--no-cache", "--no-serve", "--no-progress", "--parallelism", "1", "--json"}, &stdout, &stderr)
						run, err := decodeTestRunJSON(stdout.Bytes())
						if err != nil || code != 100 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
							t.Fatalf("expected one test observation: exit=%d stdout=%s stderr=%s error=%v", code, stdout.String(), stderr.String(), err)
						}
						problem := run.Suites[0].Cases[0].Problem
						if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
							t.Fatalf("missing assertion transport: %+v", problem)
						}
						_, observed, _ = strings.Cut(problem.Message, "OBS|")
					}
					var got map[string]string
					if err := json.Unmarshal([]byte(observed), &got); err != nil || len(got) != 4 {
						t.Fatalf("invalid observation %q: %v", observed, err)
					}
					for id, expected := range want[api+"/"+route] {
						if got[id] != expected {
							t.Errorf("%s: native=%q; Glade=%q", id, expected, got[id])
						}
					}
				})
			}
		}
	}
}

func assertNetworkExternalUserCompileError(t *testing.T, root, api, route, expression, message string) {
	t.Helper()
	const diagnosticPrefix = "GLADESEMA028: "
	body := "String observed = " + expression + ";"
	if route == "anonymous" {
		err := runExec(context.Background(), []string{"--project", root, "--json", body}, io.Discard)
		if err == nil || err.Error() != diagnosticPrefix+message {
			t.Fatalf("native compile error=%q; Glade=%v", message, err)
		}
		return
	}
	const name = "NetworkExternalUserCompileProbe"
	path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
	writeTestFile(t, path, "@IsTest private class "+name+" { @IsTest static void observe() { "+body+" } }")
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"test", "--project", root, "--class", name, "--method", "observe", "--no-cache", "--no-serve", "--no-progress", "--json"}, &stdout, &stderr)
	var report struct {
		Summary testreport.Summary
		Tests   []struct{ Problem *testreport.Problem }
	}
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || code != 1 || report.Summary.Total != 1 || report.Summary.CompileErrors != 1 || len(report.Tests) != 1 || report.Tests[0].Problem == nil {
		t.Fatalf("expected one saved test compile error: exit=%d stdout=%s stderr=%s error=%v", code, stdout.String(), stderr.String(), err)
	}
	if !strings.HasSuffix(report.Tests[0].Problem.Message, diagnosticPrefix+message) {
		t.Fatalf("native compile error=%q; Glade=%q", message, report.Tests[0].Problem.Message)
	}
}
