package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE testdata/conformance/g2p_annotations/org.tsv:158-423 saved class and saved test class 50.0-68.0
// NATIVE testdata/conformance/g2p_email/org.tsv:80-269 anonymous and future via istest 50.0-68.0
// NATIVE testdata/conformance/g2p_site/org.tsv:195-384 anonymous, istest and queueable via istest 50.0-68.0
// NATIVE testdata/conformance/g2p_knowledge/org.tsv:41-78 anonymous 50.0-68.0
// Each case has two independently recorded observations per API, 50.0 through 68.0.
func TestNeighborVersionNativeConformance(t *testing.T) {
	for _, suite := range []struct {
		family string
		cases  int
	}{{"annotations", 7}, {"email", 5}, {"site", 5}, {"knowledge", 1}} {
		family := suite.family
		dir := filepath.Join("testdata/conformance", "g2p_"+family)
		cases, err := readTSV(filepath.Join(dir, "cases.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		if len(cases)-1 != suite.cases {
			t.Fatalf("%s: got %d cases, want %d", family, len(cases)-1, suite.cases)
		}
		rows, err := readTSV(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		type cell struct{ id, route, api, run string }
		observations := make(map[cell]string)
		for _, row := range rows[1:] {
			if len(row) != 6 {
				t.Fatalf("%s: expected six observation columns, got %q", family, row)
			}
			// This matrix replays the independent capture with the additional controls.
			if row[5] == "historical" || row[5] == "1" || row[5] == "2" {
				continue
			}
			key := cell{row[0], row[2], row[3], row[5]}
			if _, exists := observations[key]; exists {
				t.Fatalf("duplicate %s row %+v", family, key)
			}
			observations[key] = row[4]
		}
		if len(observations) != (len(cases)-1)*19*2 {
			t.Fatalf("%s has %d observations for %d cases", family, len(observations), len(cases)-1)
		}
		for _, c := range cases[1:] {
			for version := 50; version <= 68; version++ {
				api := fmt.Sprintf("%d.0", version)
				t.Run(strings.Join([]string{family, c[0], c[1], api}, "/"), func(t *testing.T) {
					got := runNeighborVersionCase(t, dir, family, c, api)
					for _, run := range []string{"3", "4"} {
						want, ok := observations[cell{c[0], c[1], api, run}]
						if !ok || got != want {
							t.Errorf("run %s: Glade %q, native %q", run, got, want)
						}
					}
				})
			}
		}
	}
}

func runNeighborVersionCase(t *testing.T, dir, family string, c []string, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	metadata := filepath.Join(root, "force-app/main/default")
	writeClass := func(name, source string) {
		path := filepath.Join(metadata, "classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	route, config, source := c[1], c[2], c[3]
	if family == "annotations" {
		writeClass(config, source)
		if strings.HasSuffix(c[0], "-present") {
			writeClass("NeighborReference", "public class NeighborReference {}")
			writeFile(t, filepath.Join(metadata, "triggers", "NeighborReferenceTrigger.trigger"), "trigger NeighborReferenceTrigger on Account (before insert) {}")
		}
		return neighborClassDiagnostics(t, root)
	}
	if family == "site" {
		for _, name := range []string{"NeighborActive", "NeighborInactive"} {
			active := name == "NeighborActive" && config == "mixed"
			writeFile(t, filepath.Join(metadata, "sites", name+".site-meta.xml"), fmt.Sprintf("<CustomSite><active>%t</active><masterLabel>%s</masterLabel><siteType>Visualforce</siteType></CustomSite>", active, name))
		}
	}
	if family == "knowledge" {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","settings":{"knowledgeSettings":{"enableKnowledge":true}}}`)
	}
	path := filepath.Join(dir, source)
	if route != "anonymous" {
		var selected string
		if route == "future via istest" {
			selected = config
			for _, name := range []string{"NeighborFuture", selected} {
				writeClass(name, readTestFile(t, filepath.Join(path, name+".cls")))
			}
		} else {
			selected = strings.TrimSuffix(filepath.Base(path), ".cls")
			writeClass(selected, readTestFile(t, path))
		}
		return neighborTestResult(t, root, selected)
	}
	program, err := vm.CompileAnonymousWithOptions(readTestFile(t, path), vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndexLazy(loadTestIndex(t, root))
	org.APIVersion = api
	if family == "email" && config == "populated" {
		storage.EnsureStandardObject(&org, "OrgWideEmailAddress")
		object := org.Objects["OrgWideEmailAddress"]
		const other = storage.ID("0D2000000000002")
		object.Records = map[storage.ID]storage.Record{other: {ID: other, Object: "OrgWideEmailAddress"}}
		org.Objects["OrgWideEmailAddress"] = object
	}
	machine := vm.New(nil)
	machine.SetOrg(&org)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	if family == "knowledge" {
		fields := []string{"ListView.SobjectType", "ListViewChart.SobjectType", "Macro.StartingContext", "ObjectPermissions.SobjectType", "RecordType.SobjectType", "UserListView.SobjectType", "WebLink.PageOrSobjectType"}
		var values []string
		for _, line := range result.Debug {
			field, _, _ := strings.Cut(line, "=")
			if slices.Contains(fields, field) {
				values = append(values, line)
			}
		}
		return strings.Join(values, ";")
	}
	if len(result.Debug) != 1 {
		t.Fatal(result.Debug)
	}
	return result.Debug[0]
}

func neighborClassDiagnostics(t *testing.T, root string) string {
	t.Helper()
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	var diagnostics []string
	for _, d := range sema.Analyze(index).Diagnostics {
		if d.Severity == diagnostic.Error {
			if d.Range == nil {
				t.Fatal(d)
			}
			message := d.NativeMessage
			if message == "" {
				message = d.Message
			}
			diagnostics = append(diagnostics, fmt.Sprintf("%s @ %d:%d", message, d.Range.Start.Line, d.Range.Start.Column))
		}
	}
	if len(diagnostics) == 0 {
		return "COMPILED"
	}
	return strings.Join(diagnostics, " | ")
}

func neighborTestResult(t *testing.T, root, selected string) string {
	t.Helper()
	report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{selected}, NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected test report %+v", report.Summary())
	}
	result := report.Suites[0].Cases[0]
	if result.Status == "pass" {
		return "PASS"
	}
	if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
		t.Fatalf("unexpected test failure %+v", result)
	}
	_, obs, ok := strings.Cut(result.Problem.Message, "OBS|")
	if !ok {
		t.Fatal(result.Problem.Message)
	}
	return "OBS|" + obs
}
