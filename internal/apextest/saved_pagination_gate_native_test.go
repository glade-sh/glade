package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

const g2pArchiveDir = "testdata/conformance/g2p_pagination"

type g2pArchiveSpec struct {
	APIs                           []string
	Route, Mode, RunAPI, TestClass string
	APIOverrides                   map[string]string
}

func TestSavedPaginationSurfaceNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	rows := readReleaseGateTSV(t, filepath.Join(g2pArchiveDir, "saved", "org.tsv"), neighborProbeNativeHeader)
	if len(rows) != 378 {
		t.Fatalf("expected 378 native rows, got %d", len(rows))
	}
	seen := make(map[[2]string]bool)
	for i, row := range rows {
		id, api, route := row[0], row[1], row[2]
		key := [2]string{id, api}
		if seen[key] {
			t.Fatalf("duplicate native row %v", key)
		}
		seen[key] = true
		citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/saved/org.tsv:%d %s %s", id, g2pArchiveDir, i+2, route, api)
		t.Run(id+"/"+api, func(t *testing.T) {
			t.Log(citation)
			parts := strings.SplitN(id, "-", 3)
			if len(parts) != 3 || parts[0] != "G3" {
				t.Fatalf("unexpected case %q", id)
			}
			dir := filepath.Join(g2pArchiveDir, "G3-"+parts[1], parts[2])
			raw, err := os.ReadFile(filepath.Join(dir, "spec.json"))
			if err != nil {
				t.Fatal(err)
			}
			var spec g2pArchiveSpec
			if err = json.Unmarshal(raw, &spec); err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(spec.APIs, api) || spec.Route != route {
				t.Fatalf("case specification differs from native row %+v", row)
			}
			if spec.RunAPI == "" {
				spec.RunAPI = api
			}
			index, driver := g2pArchiveProject(t, dir, api, spec, row)
			var problems []string
			analysis := sema.AnalyzeWithOptions(index, sema.AnalyzeOptions{Diagnostics: true, SuppressPerformanceDiagnostics: true})
			for _, group := range [][]diagnostic.Diagnostic{index.Diagnostics, analysis.Diagnostics} {
				for _, d := range group {
					if d.Severity != diagnostic.Error {
						continue
					}
					var position diagnostic.Position
					if d.Range != nil {
						position = d.Range.Start
					}
					if d.NativePosition != nil {
						position = *d.NativePosition
					}
					if d.NativeLine != nil {
						position.Line = *d.NativeLine
					}
					message := d.Message
					if d.NativeMessage != "" {
						message = d.NativeMessage
					}
					base := filepath.Base(d.File)
					problems = append(problems, fmt.Sprintf("%s: %d:%d %s", strings.TrimSuffix(base, filepath.Ext(base)), position.Line, position.Column, message))
				}
			}
			if row[3] == "false" {
				if row[4] != "false" || !slices.Equal(problems, []string{row[5]}) {
					t.Fatalf("native rejection %q, Glade diagnostics %q", row[5], problems)
				}
				return
			}
			if row[3] != "true" || row[4] != "true" || len(problems) != 0 {
				t.Fatalf("native %v, Glade diagnostics %q", row[3:6], problems)
			}
			switch spec.Mode {
			case "compile":
				if row[5] != "accepted" || row[8] != "n/a" {
					t.Fatalf("unexpected compile-only observation %v", row)
				}
			case "test":
				name := strings.ReplaceAll(spec.TestClass, "VERSION", strings.TrimSuffix(api, ".0"))
				run := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved test, got %+v", run.Summary())
				}
				c := run.Suites[0].Cases[0]
				want := "Assertion Failed: G3OUT=" + row[5]
				if c.ClassName != name || c.MethodName != "probe" || c.Status != testreport.StatusFail || c.Problem == nil ||
					c.Problem.Type != "System.AssertException" || c.Problem.ResultMessage() != want {
					t.Fatalf("native %q, Glade %+v, problem %+v", want, c, c.Problem)
				}
			case "exec":
				if driver == "" {
					t.Fatal("missing original Execute Anonymous driver")
				}
				org := orgFromIndex(index)
				accountCount, contactCount := len(org.Objects["Account"].Records), len(org.Objects["Contact"].Records)
				machine, err := NewProjectRuntimeForRequest(index)
				if err != nil {
					t.Fatal(err)
				}
				machine.SetOrg(&org)
				machine.SetToolingExecuteAnonymous(true)
				result, err := runAnonymousObservationOnMachine(t, machine, index, driver, spec.RunAPI)
				want := "G3OUT=" + row[5]
				if err != nil || !slices.Equal(result.Debug, []string{want}) {
					t.Fatalf("native %q, Glade %q, error %v", want, result.Debug, err)
				}
				if row[8] == "0" && (len(org.Objects["Account"].Records) != accountCount || len(org.Objects["Contact"].Records) != contactCount) {
					t.Fatal("driver left synthetic records after rollback")
				}
			default:
				t.Fatalf("unknown capture mode %q", spec.Mode)
			}
		})
	}
}

func g2pArchiveProject(t *testing.T, dir, api string, spec g2pArchiveSpec, row []string) (typesys.Index, string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"namespace":"","packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, spec.RunAPI))
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	major := strings.TrimSuffix(api, ".0")
	var driver string
	var classVersions, triggerVersions []string
	for _, entry := range files {
		template := entry.Name()
		if template == "spec.json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, template))
		if err != nil {
			t.Fatal(err)
		}
		source := strings.ReplaceAll(string(b), "VERSION", major)
		if template == "run.apex" {
			driver = source
			continue
		}
		ext := filepath.Ext(template)
		v := spec.APIOverrides[strings.TrimSuffix(template, ext)]
		if v == "" {
			v = api
		}
		var folder, tag string
		switch ext {
		case ".cls":
			tag, folder = "ApexClass", "classes"
			classVersions = append(classVersions, v)
		case ".trigger":
			tag, folder = "ApexTrigger", "triggers"
			triggerVersions = append(triggerVersions, v)
		default:
			t.Fatalf("unexpected source %s", template)
		}
		name := strings.ReplaceAll(template, "VERSION", major)
		path := filepath.Join(root, "force-app", "main", "default", folder, name)
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", fmt.Sprintf(`<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%s>`, tag, v, tag))
	}
	if row[3] == "true" {
		for i, versions := range [][]string{classVersions, triggerVersions} {
			slices.Sort(versions)
			reported := strings.Join(slices.Compact(versions), ",")
			if reported == "" {
				reported = "n/a"
			}
			if reported != row[6+i] {
				t.Fatalf("metadata version %q differs from native %q", reported, row[6+i])
			}
		}
	}
	return loadTestIndex(t, root), driver
}
