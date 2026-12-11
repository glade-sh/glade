package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

const insertNeighborFixture = "testdata/conformance/g2p_insert_neighbors"

type insertNeighborRow struct {
	line                                                                    int
	probe, api, route, name, outcome, observation, sourceLine, sourceColumn string
}

func (r insertNeighborRow) cite() string {
	return fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", r.name, insertNeighborFixture, r.line, r.route, r.api)
}

func TestInsertNeighborsNativeConformance(t *testing.T) {
	file, err := os.Open(filepath.Join(insertNeighborFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1793 || strings.Join(records[0], ",") != "ledger_row,api,route,case,outcome,observation,source_line,source_column" {
		t.Fatal("invalid native evidence")
	}
	byAPI := make(map[string][]insertNeighborRow)
	for i, r := range records[1:] {
		row := insertNeighborRow{i + 2, r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7]}
		byAPI[row.api] = append(byAPI[row.api], row)
	}
	shape, err := os.ReadFile("testdata/conformance/org_commerce_b2b/shapes/b2b.json")
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			rows := byAPI[api]
			if len(rows) == 0 {
				t.Fatal("missing native API")
			}
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join(insertNeighborFixture, "project"))); err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(shape))
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			base := loadTestIndex(t, root)
			org := orgFromIndex(base)
			org.APIVersion = api
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(base, nil)
			if err != nil {
				t.Fatal(err)
			}
			runner := newConformanceRunner(t, base, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			classes := make(map[string][]insertNeighborRow)
			for _, row := range rows {
				if row.route == "isTest" {
					family, _, _ := strings.Cut(row.name, "_")
					class := "G2PDml" + family + strconv.Itoa(version)
					classes[class] = append(classes[class], row)
					continue
				}
				if row.route != "anonymous" {
					t.Fatal(row.cite())
				}
				t.Run(row.route+"/"+row.name, func(t *testing.T) {
					bytes, err := os.ReadFile(filepath.Join(insertNeighborFixture, "anonymous", row.name+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					source := string(bytes)
					diagnostics := sema.AnalyzeAnonymous(base, source, api).Diagnostics
					program, compileErr := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
					if row.outcome == "COMPILE" {
						messages := insertNeighborDiagnostics(diagnostics)
						if compileErr != nil {
							msg := compileErr.Error()
							var syntax *vm.ApexSyntaxError
							if errors.As(compileErr, &syntax) && syntax.NativeMessage != "" {
								msg = syntax.NativeMessage
							}
							messages = append(messages, msg)
						}
						insertNeighborCompare(t, row, messages)
						return
					}
					if compileErr != nil || nativeObservationHasErrors(diagnostics) {
						t.Fatalf("%s: %v %v", row.cite(), compileErr, diagnostics)
					}
					_, err = runner.execute(program)
					var failure *vm.RuntimeError
					if !errors.As(err, &failure) || failure.Type != "System.AssertException" {
						t.Fatalf("%s: unexpected execution result %v", row.cite(), err)
					}
					insertNeighborObserve(t, row, failure.ExceptionMessage())
				})
			}
			insertNeighborSaved(t, root, version, api, classes)
		})
	}
}

// Compile the saved probes together by API. Native-rejected classes get a
// separate project so their diagnostics cannot mask runtime observations.
func insertNeighborSaved(t *testing.T, root string, version int, api string, classes map[string][]insertNeighborRow) {
	t.Helper()
	rejected := t.TempDir()
	if err := os.CopyFS(rejected, os.DirFS(root)); err != nil {
		t.Fatal(err)
	}
	var accepted []string
	for class, rows := range classes {
		dir := root
		if rows[0].outcome == "COMPILE" {
			dir = rejected
		} else {
			accepted = append(accepted, class)
		}
		classDir := filepath.Join(dir, "force-app", "main", "default", "classes")
		family := strings.TrimSuffix(class, strconv.Itoa(version))
		if version < 62 && family == "G2PDmlLists" {
			family += "Early"
		}
		source, err := os.ReadFile(filepath.Join(insertNeighborFixture, "classes", family+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(classDir, class+".cls"), strings.ReplaceAll(string(source), "__CLASS_NAME__", class))
		writeFile(t, filepath.Join(classDir, class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	invalid := loadTestIndex(t, rejected)
	diagnostics := append(append([]diagnostic.Diagnostic{}, invalid.Diagnostics...), sema.Analyze(invalid).Diagnostics...)
	type diagnosticSite struct{ message, line, column string }
	measured := make(map[string][]diagnosticSite)
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		message := d.NativeMessage
		if message == "" {
			message = d.Message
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
		measured[class] = append(measured[class], diagnosticSite{message, strconv.Itoa(pos.Line), strconv.Itoa(pos.Column)})
	}
	for class, rows := range classes {
		if rows[0].outcome != "COMPILE" {
			continue
		}
		sites := measured[class]
		if len(sites) != len(rows) {
			t.Errorf("%s: native diagnostic count %d, Glade %d", rows[0].cite(), len(rows), len(sites))
		}
		for _, row := range rows {
			t.Run("isTest/"+row.name, func(t *testing.T) {
				for _, site := range sites {
					if site.message == row.observation && (row.sourceLine == "-" || (site.line == row.sourceLine && site.column == row.sourceColumn)) {
						return
					}
				}
				t.Errorf("%s: native diagnostic %q at %s:%s, Glade %v", row.cite(), row.observation, row.sourceLine, row.sourceColumn, sites)
			})
		}
	}
	sort.Strings(accepted)
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("saved cases accepted at API %s: %v %v", api, index.Diagnostics, analysis.Diagnostics)
	}
	report := Run(index, Options{SelectedClasses: accepted, NoDiskCache: true, Parallelism: 1})
	observed := make(map[string]string)
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				observed[c.ClassName+"."+c.MethodName] = c.Problem.Type + ": " + c.Problem.Message
			}
		}
	}
	for _, class := range accepted {
		for _, row := range classes[class] {
			_, method, _ := strings.Cut(row.name, "_")
			t.Run("isTest/"+row.name, func(t *testing.T) {
				value := observed[class+"."+method]
				if !strings.HasPrefix(value, "System.AssertException: ") {
					t.Fatalf("%s: %s", row.cite(), value)
				}
				insertNeighborObserve(t, row, value)
			})
		}
	}
}

func insertNeighborDiagnostics(diagnostics []diagnostic.Diagnostic) []string {
	var messages []string
	for _, item := range diagnostics {
		if item.Severity == diagnostic.Error {
			msg := item.NativeMessage
			if msg == "" {
				msg = item.Message
			}
			messages = append(messages, msg)
		}
	}
	return messages
}

func insertNeighborCompare(t *testing.T, row insertNeighborRow, messages []string) {
	t.Helper()
	// Execute Anonymous reports the first compiler error.
	if len(messages) == 0 || messages[0] != row.observation {
		t.Errorf("%s: native first diagnostic %q, Glade %q", row.cite(), row.observation, messages)
	}
}

func insertNeighborObserve(t *testing.T, row insertNeighborRow, message string) {
	t.Helper()
	_, value, found := strings.Cut(message, "G2P|")
	if !found || row.outcome != "OBS" || value != row.observation {
		t.Errorf("%s\nnative: %s\nGlade: %s", row.cite(), row.observation, message)
	}
}
