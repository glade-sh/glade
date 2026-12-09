package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Each assertion below carries the route, API, observed behavior and line of
// the native row that it replays. The .apex fixtures are the capture bodies.
func TestG2PBlobPDF(t *testing.T) {
	const fixture = "testdata/conformance/g2p_pdf"
	const rowsPath = fixture + "/org.tsv"
	file, err := os.Open(rowsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type nativePDFRow struct {
		result string
		line   int
	}
	type key struct{ api, route, probe string }
	evidence := map[key]nativePDFRow{}
	for i, row := range rows[1:] {
		k := key{row[0], row[1], row[2]}
		if _, found := evidence[k]; found {
			t.Fatalf("duplicate native row %v", k)
		}
		evidence[k] = nativePDFRow{row[3], i + 2}
	}

	if len(evidence) != 19*14 {
		t.Fatalf("expected 14 native PDF observations per API 50 through 68; got %d rows", len(evidence))
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		for _, calls := range []string{"static", "mixed"} {
			t.Run(api+"/"+calls, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(fixture, calls+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
					`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				classDir := filepath.Join(root, "force-app/main/default/classes")
				writeClass := func(name string, text string) {
					path := filepath.Join(classDir, name+".cls")
					writeFile(t, path, text)
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				}
				writeClass("PdfTest", "@IsTest private class PdfTest { @IsTest static void observe() {"+string(body)+"} }")
				if calls == "static" {
					writeClass("PdfNamed", "public class PdfNamed { public static void observe() {"+string(body)+"} }")
				}
				index := loadTestIndex(t, root)
				check := func(route, probe, got string) {
					t.Helper()
					k := key{api, route, probe}
					row, ok := evidence[k]
					if !ok {
						t.Fatalf("missing native row %v", k)
					}
					cite := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", probe, rowsPath, row.line, route, api)
					t.Log(cite)
					if got != row.result {
						t.Errorf("%s: Glade %q; Salesforce %q", cite, got, row.result)
					}
				}
				run := Run(index, Options{SelectedClasses: []string{"PdfTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
				message := firstRunProblem(run)
				if calls == "mixed" {
					analysis := sema.AnalyzeAnonymous(typesys.Index{Project: index.Project}, string(body), api)
					if len(analysis.Diagnostics) != 1 || !analysis.HasErrors() {
						t.Fatalf("expected one anonymous compiler error, got %v", analysis.Diagnostics)
					}
					check("anonymous", "mixed", "compile-error|"+analysis.Diagnostics[0].Message)
					_, detail, found := strings.Cut(message, "GLADESEMA027: ")
					if !found || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem.Type != "CompileError" {
						t.Fatalf("expected named compile error; got %s", message)
					}
					check("named-test", "mixed", "compile-error|"+detail)
					return
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
				for _, route := range []string{"anonymous", "named", "named-test"} {
					observation := message
					if route != "named-test" {
						source := string(body)
						if route == "named" {
							source = "PdfNamed.observe();"
						}
						program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						_, err = runner.newMachine().Execute(program)
						if err == nil {
							t.Fatal("missing observation exception")
						}
						observation = err.Error()
					}
					prefix := "G2P_PDF|" + strconv.FormatBool(route == "named-test") + "|"
					_, value, ok := strings.Cut(observation, prefix)
					if !ok {
						t.Fatalf("%s: expected observation; got %s", route, observation)
					}
					probes := []string{"plain", "empty", "multipage", "null-control-static"}
					parts := strings.Split(value, ";")
					if len(parts) != len(probes) {
						t.Fatalf("%s: incomplete observation %s", route, observation)
					}
					for i, probe := range probes {
						check(route, probe, parts[i])
					}
				}
			})
		}
	}
}
