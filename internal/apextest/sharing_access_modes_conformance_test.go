package apextest

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Native sharing_access_* rows: a Standard User (or Minimum Access user) in
// System.runAs runs explicit USER_MODE DML on readable objects without the
// operation's grant, DML on records hidden by sharing, async callbacks with
// each sharing keyword, runAs governor counting, object-denial query shapes,
// stripInaccessible, mode conflicts and the user-mode DML exception type by
// source API. Each org.tsv row captures a named test or anonymous compile
// observation at one source API.
func TestSharingAccessModesNativeConformance(t *testing.T) {
	runSharingAccessFamily(t, "sharing_access_modes", "SamProbe", 19*147)
}

func TestSharingAccessGateNativeConformance(t *testing.T) {
	runSharingAccessFamily(t, "sharing_access_gate", "SamGate", 238)
}

func TestSharingAccessExtraNativeConformance(t *testing.T) {
	runSharingAccessFamily(t, "sharing_access_extra", "SamExtra", 124)
}

func TestSharingAccessFollowNativeConformance(t *testing.T) {
	runSharingAccessFamily(t, "sharing_access_follow", "SamFollow", 513)
}

func runSharingAccessFamily(t *testing.T, name, prefix string, count int) {
	t.Helper()
	family := filepath.Join("testdata/conformance", name)
	raw, err := os.Open(filepath.Join(family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+count || strings.Join(rows[0], ",") != "api,method,observation" {
		t.Fatalf("incomplete native rows: %d", len(rows))
	}
	root := t.TempDir()
	project := filepath.Join(family, "project")
	err = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if name == "sharing_access_modes" {
		writeSharingAccessModeVersions(t, family, root, rows[1:])
	} else {
		writeSharingAccessFamilyVersions(t, root, prefix, rows[1:])
	}
	index := loadTestIndex(t, root)
	resultsForAPI := sharingAccessResultsByAPI(index, rows[1:], prefix, vm.LimitModeStrict)
	for i, row := range rows[1:] {
		api, method, want := row[0], row[1], row[2]
		line := i + 2
		t.Run(api+"/"+method, func(t *testing.T) {
			var got string
			if file, ok := strings.CutPrefix(method, "anonymous:"); ok {
				source, err := os.ReadFile(filepath.Join(family, "anonymous", file+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				got = "compiled"
				for _, d := range sema.AnalyzeAnonymous(index, string(source), api).Diagnostics {
					if d.Severity != "error" {
						continue
					}
					message := d.NativeMessage
					if message == "" {
						message = d.Message
					}
					position := ""
					if d.Range != nil {
						position = fmt.Sprintf("%d:%d", d.Range.Start.Line, d.Range.Start.Column)
					}
					got = "compile " + position + " " + message
					break
				}
			} else {
				result, ok := resultsForAPI(t, api)[strings.ToLower(method)]
				if !ok || result.Problem == nil {
					t.Fatalf("missing runner observation for %s at API %s", method, api)
				}
				problem := result.Problem
				if _, after, ok := strings.Cut(problem.Message, " => "); ok {
					got = strings.TrimSpace(after)
				} else {
					message := problem.Message
					if problem.Type != "" && !strings.HasPrefix(message, problem.Type) {
						message = problem.Type + ": " + message
					}
					got = "RAW " + strings.TrimSpace(message)
				}
			}
			if got != strings.TrimSpace(want) {
				t.Fatalf("NATIVE %s %s/org.tsv:%d istest %s\nnative=%q\nglade =%q", method, name, line, api, want, got)
			}
		})
	}
}

// The native capture reuses the API 62 class sources at each missing version.
// Only the versioned classes change. The mixed-version inheritance helpers
// and the formatting and logging classes keep their checked-in metadata.
func writeSharingAccessModeVersions(t *testing.T, family, root string, rows [][]string) {
	t.Helper()
	methods := make(map[string]map[string]bool)
	for _, row := range rows {
		api, method := row[0], row[1]
		if methods[api] == nil {
			methods[api] = make(map[string]bool)
		}
		methods[api][method] = true
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		if len(methods[api]) != 147 || !maps.Equal(methods[api], methods["62.0"]) {
			t.Fatalf("expected the same 147 native methods at API %s and 62.0", api)
		}
	}
	classes := filepath.Join(root, "force-app/main/default/classes")
	templates, err := filepath.Glob(filepath.Join(classes, "*62.cls*"))
	if err != nil {
		t.Fatal(err)
	}
	identifier := regexp.MustCompile(`\b(Sam[A-Za-z]+)62\b`)
	for _, probe := range readNativeTSV(t, filepath.Join(family, "cases.tsv")) {
		if _, err := os.Stat(filepath.Join(classes, probe["file"]+".cls")); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		version := strings.TrimSuffix(probe["api"], ".0")
		for _, path := range templates {
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			name := strings.Replace(filepath.Base(path), "62.cls", version+".cls", 1)
			source := identifier.ReplaceAllString(string(body), "${1}"+version)
			source = strings.ReplaceAll(source, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+probe["api"]+"</apiVersion>")
			writeFile(t, filepath.Join(classes, name), source)
		}
	}
}

func writeSharingAccessFamilyVersions(t *testing.T, root, prefix string, rows [][]string) {
	t.Helper()
	classes := filepath.Join(root, "force-app/main/default/classes")
	templateVersion := "62"
	if prefix == "SamGate" {
		templateVersion = "55"
	}
	template := prefix + templateVersion
	for _, row := range rows {
		if strings.HasPrefix(row[1], "anonymous:") {
			continue
		}
		api := row[0]
		class := prefix + strings.TrimSuffix(api, ".0")
		if _, err := os.Stat(filepath.Join(classes, class+".cls")); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		for _, extension := range []string{".cls", ".cls-meta.xml"} {
			source, err := os.ReadFile(filepath.Join(classes, template+extension))
			if err != nil {
				t.Fatal(err)
			}
			text := strings.ReplaceAll(string(source), template, class)
			text = strings.ReplaceAll(text, "<apiVersion>"+templateVersion+".0</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
			writeFile(t, filepath.Join(classes, class+extension), text)
		}
	}
}

func sharingAccessResultsByAPI(index typesys.Index, rows [][]string, prefix string, mode vm.LimitMode) func(*testing.T, string) map[string]testreport.Case {
	// Run each API's captured methods together. The runner still gives every
	// method a private VM and test org, while sharing one project startup.
	methodsByAPI := make(map[string]map[string]bool)
	for _, row := range rows {
		api, method := row[0], row[1]
		if strings.HasPrefix(method, "anonymous:") {
			continue
		}
		if methodsByAPI[api] == nil {
			methodsByAPI[api] = make(map[string]bool)
		}
		methodsByAPI[api][strings.ToLower(method)] = true
	}
	resultsByAPI := make(map[string]map[string]testreport.Case)
	return func(t *testing.T, api string) map[string]testreport.Case {
		t.Helper()
		if results, ok := resultsByAPI[api]; ok {
			return results
		}
		class := prefix + strings.TrimSuffix(api, ".0")
		opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1, LimitMode: mode}
		wanted := methodsByAPI[api]
		var cases []TestCase
		for _, c := range Discover(index, opts) {
			if wanted[strings.ToLower(c.MethodName)] {
				cases = append(cases, c)
			}
		}
		if len(cases) != len(wanted) {
			t.Fatalf("discovered %d methods for API %s, want %d", len(cases), api, len(wanted))
		}
		run := RunCasesContext(t.Context(), index, opts, cases)
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(cases) {
			t.Fatalf("missing runner observations for API %s: %+v", api, run.Summary())
		}
		results := make(map[string]testreport.Case, len(cases))
		for _, result := range run.Suites[0].Cases {
			results[strings.ToLower(result.MethodName)] = result
		}
		resultsByAPI[api] = results
		return results
	}
}

// A dynamic query with a WITH USER_MODE or WITH SYSTEM_MODE clause and an
// AccessLevel argument is refused, whatever the two modes, the method and the
// running user.
//
// NATIVE access_level_clause_conflict internal/apextest/testdata/conformance/access_level_clause_conflict/org.tsv:2-10 istest 50.0 54.0 57.0 58.0 61.0 62.0 66.0-68.0
func TestAccessLevelClauseConflictNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "access_level_clause_conflict")
	const class = "ClauseArgProbeTest"
	source := filepath.Join(dir, "project", "force-app", "main", "default", "classes", class+".cls")
	for _, row := range readRouteRows(t, dir) {
		api := row.fields["api"]
		t.Run(api, func(t *testing.T) {
			body, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			writeFile(t, filepath.Join(classes, class+".cls"), string(body))
			writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			result := sharingAccessResult(t, loadTestIndex(t, root), class, "observe")
			_, got, _ := strings.Cut(result, "OBS#")
			_, want, _ := strings.Cut(row.fields["outcome"], "OBS#")
			if want == "" || got != want {
				t.Errorf("%s\nGlade  %q\nnative %q", row.cite("access_level_clause_conflict", dir), got, want)
			}
		})
	}
}

// sharingAccessResult is the failure text of one test method.
func sharingAccessResult(t *testing.T, index typesys.Index, class, method string) string {
	t.Helper()
	opts := Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1}
	run := RunCasesContext(t.Context(), index, opts, Discover(index, opts))
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if strings.EqualFold(c.MethodName, method) && c.Problem != nil {
				return c.Problem.Message
			}
		}
	}
	t.Fatalf("no failure of %s.%s: %+v", class, method, run.Summary())
	return ""
}

// Shapes next to the captured sharing_access_* rows keep their earlier
// behavior for API 54.0 Database.insert,
// explicit user-mode upserts of hidden or create-only records, COUNT() with a
// LIKE or a compound filter,
// UPDATABLE stripping of an unreadable child and READABLE stripping outside
// runAs, Search.suggest with fixed search results, a Batchable enqueued in
// runAs and drained outside it, and an administrator's undelete. expected.tsv
// also checks the API 54.0 statement denials captured in sharing_access_gate
// (d5_01_ins_user and d5_05_account_no_name) and
// access_denial_source_versions/direct-neighbors.tsv, read-only inserts
// (d1_01_ins_user at 54.0 and 58.0), hidden updates (d2_upd_W_usr at 54.0,
// 58.0 and 61.0) and the system-mode delete (d2_del_W_sys at 58.0).
// The clause conflicts follow access_level_clause_conflict/org.tsv.
// The insert and delete observations overlap sharing_access_version_grid.
// The neighbor methods format the exception before the native probe appends
// its separate post-write query result.
// n_batch_stop_outside is a native answer (two orgs, 2026-12-24): from API 59 a
// batch runs as the user of the runAs block (test-late-jobs LjeUserTest.batchStop).
func TestSharingAccessUncapturedNeighborsKeepBase(t *testing.T) {
	neighbors := "testdata/sharing_access_neighbors"
	raw, err := os.Open(filepath.Join(neighbors, "expected.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 66 || strings.Join(rows[0], ",") != "api,method,observation" {
		t.Fatalf("incomplete neighbor rows: %d", len(rows))
	}
	root := t.TempDir()
	for _, source := range []struct{ from, to string }{
		{"testdata/conformance/sharing_access_modes/project", ""},
		{filepath.Join(neighbors, "classes"), "force-app/main/default/classes"},
	} {
		err := filepath.WalkDir(source.from, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(source.from, path)
			if err != nil {
				return err
			}
			writeFile(t, filepath.Join(root, source.to, rel), string(body))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	index := loadTestIndex(t, root)
	resultsForAPI := sharingAccessResultsByAPI(index, rows[1:], "SamNeighbor", "")
	for _, row := range rows[1:] {
		api, method, want := row[0], row[1], row[2]
		t.Run(api+"/"+method, func(t *testing.T) {
			result, exists := resultsForAPI(t, api)[strings.ToLower(method)]
			if !exists || result.Problem == nil {
				t.Fatalf("missing runner observation for %s at API %s", method, api)
			}
			_, got, ok := strings.Cut(result.Problem.Message, " => ")
			if !ok || strings.TrimSpace(got) != want {
				t.Fatalf("base=%q\nglade=%q", want, result.Problem.Message)
			}
		})
	}
}

// Native permset_in_test rows: a permission set that a test assigns to the
// running user does not apply outside System.runAs. It applies inside a runAs
// block entered after the assignment and is gone when the block ends, whether
// the assignment came from the test method, a runAs block, @TestSetup or
// Test.startTest. A block that makes the assignment does not see it itself.
// Another user's assignment applies in that user's runAs block.
func TestPermissionSetAssignedInTestNativeConformance(t *testing.T) {
	runPermissionSetInTestFamily(t, "permset_in_test", 108)
}

// The same rule for a set that grants an Account custom field together with a
// tab, an Apex class, a user permission, Account object access or a second
// field, and for a runAs block of the same user.
func TestPermissionSetAssignedInTestAccountFieldNativeConformance(t *testing.T) {
	apis := nativeAPIs50Through68()
	runPermissionSetInTestFamily(t, "permset_in_test_account", 11*len(apis), apis...)
}

func runPermissionSetInTestFamily(t *testing.T, name string, count int, accountAPIs ...string) {
	t.Helper()
	family := filepath.Join("testdata/conformance", name)
	raw, err := os.Open(filepath.Join(family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+count || strings.Join(rows[0], ",") != "api,method,observation" {
		t.Fatalf("incomplete native rows: %d", len(rows))
	}
	root := t.TempDir()
	project := filepath.Join(family, "project")
	err = filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, rel), string(body))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(accountAPIs) != 0 {
		classes := filepath.Join(root, "force-app", "main", "default", "classes")
		probe, err := os.ReadFile(filepath.Join(classes, "NpA62.cls"))
		if err != nil {
			t.Fatal(err)
		}
		metadata, err := os.ReadFile(filepath.Join(classes, "NpA62.cls-meta.xml"))
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range accountAPIs {
			if api == "62.0" || api == "67.0" {
				continue
			}
			class := "NpA" + strings.TrimSuffix(api, ".0")
			writeFile(t, filepath.Join(classes, class+".cls"), strings.ReplaceAll(string(probe), "NpA62", class))
			writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), strings.ReplaceAll(string(metadata), "62.0", api))
		}
	}
	index := loadTestIndex(t, root)
	for i, row := range rows[1:] {
		api, method, want := row[0], row[1], row[2]
		line := i + 2
		t.Run(api+"/"+method, func(t *testing.T) {
			prefix, name, _ := strings.Cut(method, ".")
			class := prefix + strings.TrimSuffix(api, ".0")
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: name, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing runner observation %+v", run.Summary())
			}
			_, got, _ := strings.Cut(run.Suites[0].Cases[0].Problem.Message, " => ")
			if strings.TrimSpace(got) != strings.TrimSpace(want) {
				t.Fatalf("NATIVE %s %s/org.tsv:%d istest %s\nnative=%q\nglade =%q", method, name, line, api, want, strings.TrimSpace(got))
			}
		})
	}
}

// Shapes next to the permset_in_test rows keep their earlier behavior: another
// user's runAs still sees the assignment at once, and the administrator's
// update, list insert and default-mode insert below API 62.0 still pass without
// a field grant. They have no native rows. An asynchronous job and a Version
// runAs read through the same lookup as the captured custom-permission and field
// reads (residuals.tsv), so their describe reads here are hidden too.
// expected.tsv records the base results.
func TestPermissionSetAssignedInTestUncapturedNeighborsKeepBase(t *testing.T) {
	neighbors := "testdata/permset_in_test_neighbors"
	raw, err := os.Open(filepath.Join(neighbors, "expected.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	reader := csv.NewReader(raw)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = 3
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 || strings.Join(rows[0], ",") != "api,method,observation" {
		t.Fatalf("incomplete neighbor rows: %d", len(rows))
	}
	root := t.TempDir()
	for _, source := range []struct{ from, to string }{
		{"testdata/conformance/permset_in_test/project", ""},
		{filepath.Join(neighbors, "classes"), "force-app/main/default/classes"},
	} {
		err := filepath.WalkDir(source.from, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(source.from, path)
			if err != nil {
				return err
			}
			writeFile(t, filepath.Join(root, source.to, rel), string(body))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	index := loadTestIndex(t, root)
	for _, row := range rows[1:] {
		api, method, want := row[0], row[1], row[2]
		t.Run(api+"/"+method, func(t *testing.T) {
			run := Run(index, Options{SelectedClasses: []string{"PfNeighbor" + strings.TrimSuffix(api, ".0")}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing runner observation %+v", run.Summary())
			}
			_, got, ok := strings.Cut(run.Suites[0].Cases[0].Problem.Message, " => ")
			if !ok || strings.TrimSpace(got) != want {
				t.Fatalf("base=%q\nglade=%q", want, run.Suites[0].Cases[0].Problem.Message)
			}
		})
	}
}
