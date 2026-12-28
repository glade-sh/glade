package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// Share capture readers and versioned project copies with the HTTP replay,
// which lives in the external test package so it can import server.
var ReadNativeRouteTSV = readNativeTSV
var CopyNativeRouteProject = copyTree
var NativeRoutePositions = routeRowsPositions

// routeRowsFixture runs the cases of a capture directory (cases.tsv, org.tsv,
// project/, anonymous/) and renders Glade's answer in the notation of the
// capture's outcome column.
type routeRowsFixture struct {
	t      *testing.T
	dir    string
	api    string
	root   string
	index  typesys.Index
	runner *conformanceRunner
}

// routeRow is one org.tsv row with its 1-based file line.
type routeRow struct {
	line   int
	fields map[string]string
}

func (r routeRow) cite(behavior, dir string) string {
	return "NATIVE " + behavior + " " + filepath.ToSlash(filepath.Join(dir, "org.tsv")) + ":" + strconv.Itoa(r.line) + " " + r.fields["route"] + " " + r.fields["api"]
}

func readRouteRows(t *testing.T, dir string) []routeRow {
	t.Helper()
	var rows []routeRow
	for i, fields := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		fields["outcome"] = strings.ReplaceAll(strings.ReplaceAll(fields["outcome"], "&#124;", "|"), `\n`, "\n")
		rows = append(rows, routeRow{line: i + 2, fields: fields})
	}
	return rows
}

func routeRowFor(t *testing.T, rows []routeRow, id, api string) routeRow {
	t.Helper()
	for _, row := range rows {
		if row.fields["id"] == id && row.fields["api"] == api {
			return row
		}
	}
	t.Fatalf("no native row for %s at %s", id, api)
	return routeRow{}
}

func newRouteRowsFixture(t *testing.T, dir, api string, configure ...func(root string)) *routeRowsFixture {
	t.Helper()
	root := t.TempDir()
	copyTree(t, filepath.Join(dir, "project"), root, api)
	for _, step := range configure {
		step(root)
	}
	f := &routeRowsFixture{t: t, dir: dir, api: api, root: root}
	f.index = loadTestIndex(t, root)
	return f
}

// projectErrors lists the error diagnostics of the saved project.
func (f *routeRowsFixture) projectErrors() []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	deployed, _ := sema.AnalyzeDeployment(f.index, sema.AnalyzeOptions{Diagnostics: true})
	analyzed := deployed.Diagnostics
	for _, d := range append(append([]diagnostic.Diagnostic{}, f.index.Diagnostics...), sema.DeployedSourcePositions(f.index, nil, analyzed)...) {
		if d.Severity == diagnostic.Error {
			out = append(out, d)
		}
	}
	return out
}

// machine gives the caller a machine until its test ends.
func (f *routeRowsFixture) machine() *vm.VM {
	f.t.Helper()
	machine, release := f.rowMachine()
	f.t.Cleanup(release)
	return machine
}

// rowMachine gives one row a machine, to be released with the row. Each holds
// an org of its own: kept until the test ends, those of a long capture took
// over ten gigabytes and ended the CI runner.
func (f *routeRowsFixture) rowMachine() (machine *vm.VM, release func()) {
	f.t.Helper()
	if f.runner == nil {
		org := orgFromIndex(f.index)
		org.APIVersion = f.api
		// config/project-scratch-def.json is the capture's scratch definition.
		storage.ApplyProjectOrgShape(&org, project.StandardFieldPolicyFeatures(loadProjectForTest(f.t, f.root)))
		// glade.yml names the permission sets the capture assigned to the
		// running user (assign-permsets in RUN-FACTS.txt).
		if err := applyConfiguredTestPermissions(&org, loadProjectForTest(f.t, f.root)); err != nil {
			f.t.Fatal(err)
		}
		// The request compiler registers triggers as an anonymous request does.
		runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(f.index, nil)
		if err != nil {
			f.t.Fatal(err)
		}
		f.runner = newConformanceRunner(f.t, f.index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	}
	machine = f.runner.newMachine()
	// PageReference.getContent renders the project's own pages.
	visualforce.SetVMRenderEnvironment(machine, loadProjectForTest(f.t, f.root))
	return machine, func() { visualforce.ClearVMRenderEnvironment(machine) }
}

// anonymousDiagnostics returns the compile errors of one anonymous case, on
// the glade exec compile route: fields the running user has no grant on are
// absent from the analysis.
func (f *routeRowsFixture) anonymousDiagnostics(source string) []diagnostic.Diagnostic {
	return f.anonymousDiagnosticsIn(f.index, source)
}

func (f *routeRowsFixture) anonymousDiagnosticsIn(index typesys.Index, source string) []diagnostic.Diagnostic {
	machine, release := f.rowMachine()
	visible := sema.WithoutAnonymousHiddenFields(index, machine.AnonymousPolicyHiddenFields(f.api, source))
	release()
	var out []diagnostic.Diagnostic
	for _, d := range sema.AnalyzeAnonymous(visible, source, f.api).Diagnostics {
		if d.Severity == diagnostic.Error {
			out = append(out, d)
		}
	}
	return out
}

// routeRowsDiagnosticText is the compile message as the native routes print it.
func routeRowsDiagnosticText(d diagnostic.Diagnostic) string {
	if d.NativeMessage != "" {
		return d.NativeMessage
	}
	return d.Message
}

// routeRowsDiagnosticPosition is the caret an executeAnonymous or deploy
// response reports for d.
func routeRowsDiagnosticPosition(d diagnostic.Diagnostic) string {
	if d.Range == nil && d.NativePosition == nil {
		return "none"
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
	return strconv.Itoa(position.Line) + ":" + strconv.Itoa(position.Column)
}

func (f *routeRowsFixture) anonymousSource(file string) string {
	f.t.Helper()
	body, err := os.ReadFile(filepath.Join(f.dir, "anonymous", file))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(body)
}

// anonymous answers one anonymous case: whether it compiled, and either the
// compile message, the "P|" debug lines, or "Type: message" of the fault.
func (f *routeRowsFixture) anonymous(file string) (compiled bool, outcome string) {
	f.t.Helper()
	// The anonymous rows were captured with sf apex run (SOAP).
	source := f.anonymousSource(file)
	if errs := f.anonymousDiagnostics(source); len(errs) > 0 {
		return false, routeRowsDiagnosticText(errs[0])
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api})
	if err != nil {
		return false, err.Error()
	}
	machine, release := f.rowMachine()
	defer release()
	machine.SetSOAPExecuteAnonymous(true)
	result, err := machine.Execute(program)
	if err != nil {
		return true, api68RuntimeErrorText(err)
	}
	var lines []string
	for _, line := range result.Debug {
		if _, payload, ok := strings.Cut(line, "P|"); ok {
			lines = append(lines, "P|"+payload)
		}
	}
	return true, strings.Join(lines, "\n")
}

// istest runs one test class and answers per method "Pass" or
// "Fail Type: message".
func (f *routeRowsFixture) istest(class string) map[string]string {
	f.t.Helper()
	report := Run(f.index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	out := make(map[string]string)
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil {
				out[c.MethodName] = "Pass"
				continue
			}
			out[c.MethodName] = "Fail " + strings.TrimSuffix(c.Problem.Type+": "+c.Problem.ResultMessage(), ": ")
			if c.Problem.Type == "" {
				out[c.MethodName] = "Fail " + c.Problem.ResultMessage()
			}
		}
	}
	return out
}

var routeRowsMethodStart = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=(Pass|Fail)`)

// nativeTestMethods splits an istest outcome ("a=Pass; b=Fail Type: text").
func nativeTestMethods(outcome string) map[string]string {
	out := make(map[string]string)
	last := ""
	for _, part := range strings.Split(outcome, "; ") {
		if routeRowsMethodStart.MatchString(part) {
			name, answer, _ := strings.Cut(part, "=")
			out[name], last = answer, name
		} else if last != "" {
			out[last] += "; " + part
		}
	}
	return out
}

// routeRowsPositions reads positions.tsv: "id/api" to the "line:column"
// carets of that case's compile failure, in file order.
func routeRowsPositions(t *testing.T, dir string) map[string][]string {
	t.Helper()
	out := make(map[string][]string)
	path := filepath.Join(dir, "positions.tsv")
	if _, err := os.Stat(path); err != nil {
		return out
	}
	for _, row := range readNativeTSV(t, path) {
		key := row["id"] + "/" + row["api"]
		out[key] = append(out[key], row["line"]+":"+row["column"])
	}
	return out
}

// compareRouteRows runs every anonymous and istest case of a capture
// directory at each API and compares Glade with the native row: the compiled
// flag, the outcome text and, for a compile failure with a recorded caret,
// the position. The HTTP tests compare Tooling rows.
func compareRouteRows(t *testing.T, behavior string, apis []string, configure ...func(root string)) {
	t.Helper()
	compareSomeRouteRows(t, behavior, apis, func(string) bool { return true }, configure...)
}

// compareSomeRouteRows is compareRouteRows for the cases that keep accepts.
func compareSomeRouteRows(t *testing.T, behavior string, apis []string, keep func(id string) bool, configure ...func(root string)) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", behavior)
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	rows := readRouteRows(t, dir)
	positions := routeRowsPositions(t, dir)
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			f := newRouteRowsFixture(t, dir, api, configure...)
			if errs := f.projectErrors(); len(errs) > 0 {
				t.Fatalf("native saved the project: %v", errs)
			}
			seen := 0
			for _, c := range cases {
				if c["route"] != "anonymous" && c["route"] != "istest" && c["route"] != "saved" {
					continue
				}
				if !keep(c["id"]) || !strings.Contains(" "+c["api"]+" ", " "+api+" ") {
					continue
				}
				row := routeRowFor(t, rows, c["id"], api)
				seen++
				t.Run(c["id"], func(t *testing.T) {
					want := row.fields["outcome"]
					cite := row.cite(behavior, dir)
					if name, body, ok := routeRowsSavedSource(t, dir, c); ok {
						// The org refused to save this class: the row is the first
						// deploy problem, positions.tsv every problem's caret.
						errs := routeRowsSavedErrors(t, dir, api, name, body, configure...)
						if want == "class deployed" {
							// The org saved this class at this API.
							if len(errs) > 0 {
								t.Errorf("%s\nGlade refused %s: %v\nnative %q", cite, name, errs, want)
							}
							return
						}
						if len(errs) == 0 {
							t.Fatalf("%s\nGlade saved %s\nnative %q", cite, name, want)
						}
						if got := name + ": " + compileGateProblems(errs)[0].Message; got != want {
							t.Errorf("%s\nGlade %q\nnative %q", cite, got, want)
						}
						var got []string
						for _, d := range errs {
							got = append(got, routeRowsDiagnosticPosition(d))
						}
						if carets := positions[c["id"]+"/"+api]; len(carets) > 0 && strings.Join(got, " ") != strings.Join(carets, " ") {
							t.Errorf("%s (positions.tsv)\nGlade carets %v\nnative carets %v", cite, got, carets)
						}
						return
					}
					if c["route"] == "anonymous" {
						wantCompiled := row.fields["compiled"] == "True"
						compiled, got := f.anonymous(c["file"])
						if compiled && got == "" {
							// The capture writes "ok" for a run that finished without a
							// fault and printed no "P|" line.
							got = "ok"
						}
						if compiled != wantCompiled || got != want {
							t.Errorf("%s\nGlade compiled=%v %q\nnative compiled=%v %q", cite, compiled, got, wantCompiled, want)
						}
						if carets := positions[c["id"]+"/"+api]; len(carets) > 0 && !compiled {
							got := routeRowsDiagnosticPosition(f.anonymousDiagnostics(f.anonymousSource(c["file"]))[0])
							if got != carets[0] {
								t.Errorf("%s (positions.tsv)\nGlade caret %s\nnative caret %s", cite, got, carets[0])
							}
						}
						return
					}
					got := f.istest(c["file"])
					native := nativeTestMethods(want)
					if len(native) == 0 || len(got) != len(native) {
						t.Fatalf("%s: Glade ran %d methods, native %d: %v", cite, len(got), len(native), got)
					}
					for method, answer := range native {
						if got[method] != answer {
							t.Errorf("%s %s\nGlade %q\nnative %q", cite, method, got[method], answer)
						}
					}
				})
			}
			if seen == 0 {
				t.Fatalf("compared no case at %s", api)
			}
		})
	}
}

// routeRowsSavedSource returns the class of a case the org refused to save:
// saved/<file> for the saved route, saved/<class>.json for a test class.
func routeRowsSavedSource(t *testing.T, dir string, c map[string]string) (name, body string, ok bool) {
	t.Helper()
	file := c["file"]
	if c["route"] == "istest" {
		file += ".json"
	} else if c["route"] != "saved" {
		return "", "", false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "saved", file))
	if err != nil {
		if c["route"] == "saved" {
			t.Fatal(err)
		}
		return "", "", false
	}
	var source struct {
		Name  string `json:"name"`
		Class string `json:"class"`
	}
	if err := json.Unmarshal(raw, &source); err != nil {
		t.Fatal(err)
	}
	return source.Name, source.Class, true
}

// routeRowsSavedErrors saves one more class into the capture's project and
// returns that class's compile errors in source order.
func routeRowsSavedErrors(t *testing.T, dir, api, name, body string, configure ...func(root string)) []diagnostic.Diagnostic {
	t.Helper()
	steps := append(append([]func(string){}, configure...), func(root string) {
		classes := filepath.Join(root, "force-app", "main", "default", "classes")
		writeFile(t, filepath.Join(classes, name+".cls"), body)
		writeFile(t, filepath.Join(classes, name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>`+api+`</apiVersion>
    <status>Active</status>
</ApexClass>
`)
	})
	var out []diagnostic.Diagnostic
	for _, d := range newRouteRowsFixture(t, dir, api, steps...).projectErrors() {
		if strings.HasSuffix(filepath.ToSlash(d.File), "/"+name+".cls") {
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Range, out[j].Range
		if a == nil || b == nil {
			return false
		}
		if a.Start.Line != b.Start.Line {
			return a.Start.Line < b.Start.Line
		}
		return a.Start.Column < b.Start.Column
	})
	return out
}
