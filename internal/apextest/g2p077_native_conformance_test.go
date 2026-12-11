package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// g2p077 replays the neighbor-probe captures of gate 2 batch 077. Each family
// directory keeps the synthetic sources the native run deployed (project/),
// the case table (cases.tsv) and the scrubbed native rows (org.tsv).
type g2p077Row struct {
	Line                     int
	ID, API, Route, Compiled string
	Success, Outcome         string
	CaseFile                 string
}

type g2p077Result struct {
	Compiled bool
	Fault    string // uncaught fault text, empty when the run completed
	Obs      string // OBS| payload
}

func g2p077Dir(family string) string {
	return filepath.Join("testdata", "conformance", family)
}

func g2p077Rows(t *testing.T, family string) []g2p077Row {
	t.Helper()
	dir := g2p077Dir(family)
	read := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		reader.LazyQuotes = true
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	files := map[string][]string{}
	for _, row := range read("cases.tsv")[1:] {
		files[row[0]] = row
	}
	var out []g2p077Row
	for i, row := range read("org.tsv")[1:] {
		c, ok := files[row[0]]
		if !ok || len(row) < 6 {
			t.Fatalf("%s: org.tsv row %d has no case", family, i+2)
		}
		if len(row) > 8 && strings.HasPrefix(row[8], "tainted") {
			// Records left by another run may have changed the outcome.
			continue
		}
		r := g2p077Row{Line: i + 2, ID: row[0], API: row[1], Route: row[2], Compiled: row[3], Success: row[4], Outcome: html.UnescapeString(row[5]), CaseFile: c[2]}
		out = append(out, r)
	}
	return out
}

// g2p077Access names the permission sets and groups the native run assigned.
type g2p077Access struct{ Sets, Groups []string }

// g2p077Replay compiles the family project at the row's API and runs the case.
// The results are keyed by test method; other routes use the empty key.
func g2p077Replay(t *testing.T, family string, row g2p077Row, access g2p077Access) map[string]g2p077Result {
	t.Helper()
	dir := g2p077Dir(family)
	root := t.TempDir()
	project := filepath.Join(dir, "project")
	err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(string(body), "__API__", row.API)
		if name == "sfdx-project.json" {
			text = strings.ReplaceAll(text, "62.0", row.API)
		}
		writeFile(t, filepath.Join(root, name), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var anonymous string
	if row.Route == "anonymous" || row.Route == "saved" {
		// A saved case is an anonymous driver that calls a class in project/.
		body, err := os.ReadFile(filepath.Join(dir, row.CaseFile))
		if err != nil {
			t.Fatal(err)
		}
		anonymous = string(body)
	}
	if len(access.Sets)+len(access.Groups) > 0 {
		writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: ["+strings.Join(access.Sets, ", ")+"]\n  permissionSetGroups: ["+strings.Join(access.Groups, ", ")+"]\n")
	}
	index := loadTestIndex(t, root)
	if index.HasErrors() || sema.Analyze(index).HasErrors() {
		return map[string]g2p077Result{"": {Compiled: false, Fault: fmt.Sprint(index.Diagnostics)}}
	}
	if row.Route == "istest" {
		run := Run(index, Options{SelectedClasses: []string{row.CaseFile}, NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) < 1 {
			t.Fatalf("no test result: %+v", run.Summary())
		}
		results := map[string]g2p077Result{}
		for _, testCase := range run.Suites[0].Cases {
			result := g2p077Result{Compiled: true}
			if problem := testCase.Problem; problem != nil {
				if strings.HasSuffix(problem.Type, "AssertException") {
					_, result.Obs, _ = strings.Cut(problem.Message, "OBS|")
				} else if problem.Type == "" {
					result.Fault = problem.Message
				} else {
					result.Fault = problem.Type + ": " + problem.Message
				}
			}
			results[testCase.MethodName] = result
		}
		return results
	}
	return map[string]g2p077Result{"": g2p077Anonymous(t, index, anonymous, row)}
}

func g2p077Anonymous(t *testing.T, index typesys.Index, anonymous string, row g2p077Row) g2p077Result {
	t.Helper()
	analysis := sema.AnalyzeAnonymous(index, anonymous, row.API)
	program, err := vm.CompileAnonymousWithOptions(anonymous, vm.CompileOptions{APIVersion: row.API})
	if analysis.HasErrors() || err != nil {
		return g2p077Result{Compiled: false, Fault: fmt.Sprint(analysis.Diagnostics, err)}
	}
	org := capturedFixtureOrg(t, index, row.API)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, failures := compileProjectTriggers(index)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	for _, trigger := range triggers {
		if err := runner.base.RegisterTrigger(trigger); err != nil {
			t.Fatal(err)
		}
	}
	result, err := runner.execute(program)
	if err != nil {
		var fault *vm.RuntimeError
		if e, ok := err.(*vm.RuntimeError); ok {
			fault = e
		}
		if fault != nil && fault.PlatformFault && !fault.ReportsPlatformFaultType() {
			return g2p077Result{Compiled: true, Fault: fault.Message}
		}
		if fault != nil {
			return g2p077Result{Compiled: true, Fault: fault.Type + ": " + fault.Message}
		}
		return g2p077Result{Compiled: true, Fault: err.Error()}
	}
	var obs []string
	for _, line := range result.Debug {
		if at := strings.Index(line, "OBS|"); at >= 0 {
			obs = append(obs, line[at+len("OBS|"):])
		}
	}
	return g2p077Result{Compiled: true, Obs: strings.Join(obs, ";")}
}

var (
	g2p077Outcome   = regexp.MustCompile(`(?:^|; )(\w+)=(Pass|Fail )`)
	g2p077FaultCode = regexp.MustCompile(`: [0-9]+-[0-9]+ \(-?[0-9]+\) \(-?[0-9]+\)`)
)

// An interpreter fault in anonymous Apex ends the native request with a SOAP
// fault, so the row has no compile or success value.
const g2p077HostFault = "failed: Unexpected error while executing anonymous apex"

// g2p077Native decodes a native row into the same shape as a Glade result.
func g2p077Native(t *testing.T, row g2p077Row) map[string]g2p077Result {
	t.Helper()
	if strings.EqualFold(row.Compiled, "false") {
		return map[string]g2p077Result{"": {Fault: row.Outcome}}
	}
	if row.Route != "istest" {
		result := g2p077Result{Compiled: true}
		switch {
		case strings.HasPrefix(row.Outcome, g2p077HostFault):
			result.Fault = "Internal Salesforce Error"
		case strings.EqualFold(row.Success, "true"):
			result.Obs = strings.ReplaceAll(strings.TrimPrefix(row.Outcome, "OBS|"), ";OBS|", ";")
		default:
			result.Fault = row.Outcome
		}
		return map[string]g2p077Result{"": result}
	}
	results := map[string]g2p077Result{}
	marks := g2p077Outcome.FindAllStringSubmatchIndex(row.Outcome, -1)
	if len(marks) == 0 {
		t.Fatalf("no test outcome in row %d", row.Line)
	}
	for i, mark := range marks {
		end := len(row.Outcome)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		name, text := row.Outcome[mark[2]:mark[3]], row.Outcome[mark[1]:end]
		result := g2p077Result{Compiled: true}
		if row.Outcome[mark[4]:mark[5]] != "Pass" {
			if _, obs, ok := strings.Cut(text, "OBS|"); ok && strings.Contains(text, "AssertException") {
				result.Obs = obs
			} else {
				result.Fault = text
			}
		}
		results[name] = result
	}
	return results
}

// g2p077Normalize drops the incident reference and fault code. The captures
// return different codes for one fault, so only the text is compared. The
// rows write a line break as \n.
func g2p077Normalize(text string) string {
	return g2p077FaultCode.ReplaceAllString(strings.ReplaceAll(strings.TrimSpace(text), "\n", `\n`), "")
}

func g2p077Describe(r g2p077Result) string {
	if !r.Compiled {
		return "compile error " + r.Fault
	}
	if r.Fault != "" {
		return "fault " + g2p077Normalize(r.Fault)
	}
	return "observed " + r.Obs
}

// g2p077Check runs every selected row of a family and compares each test
// method the native row reports.
func g2p077Check(t *testing.T, family string, access g2p077Access, filter func(g2p077Row) bool) {
	t.Helper()
	count := 0
	for _, row := range g2p077Rows(t, family) {
		if filter != nil && !filter(row) {
			continue
		}
		count++
		t.Run(fmt.Sprintf("%s/%s/%s", row.ID, row.API, row.Route), func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/testdata/conformance/%s/org.tsv:%d %s %s", row.ID, family, row.Line, row.Route, row.API)
			glade := g2p077Replay(t, family, row, access)
			for method, native := range g2p077Native(t, row) {
				got, ok := glade[method]
				if !ok {
					got = glade[""]
				}
				if !g2p077Exact(native, got) {
					t.Errorf("%s: native=%s; Glade=%s", method, g2p077Describe(native), g2p077Describe(got))
				}
			}
		})
	}
	if count == 0 {
		t.Fatalf("%s: no rows", family)
	}
}

// g2p077Exact compares compile status, fault text and observed values.
func g2p077Exact(native, glade g2p077Result) bool {
	if native.Compiled != glade.Compiled {
		return false
	}
	if !native.Compiled {
		return true
	}
	if native.Fault != "" || glade.Fault != "" {
		return g2p077Normalize(native.Fault) == g2p077Normalize(glade.Fault)
	}
	var a, b any
	if json.Unmarshal([]byte(native.Obs), &a) == nil && json.Unmarshal([]byte(glade.Obs), &b) == nil {
		return fmt.Sprint(a) == fmt.Sprint(b)
	}
	return native.Obs == glade.Obs
}

// The archived observations and both independent API 50.0–68.0 passes are
// replayed from org.tsv. Each subtest cites the specific row it checks.
func TestG2P077CaseFieldGrants(t *testing.T) {
	g2p077Check(t, "g2p_case_grants", g2p077Access{Sets: []string{"PsCaseRO", "PsCaseRW"}, Groups: []string{"PgCase"}}, nil)
}
