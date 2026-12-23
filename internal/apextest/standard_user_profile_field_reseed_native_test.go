package apextest

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const (
	standardUserUnreadableFieldReseedFixture = "testdata/conformance/standard_user_unreadable_field_reseed"
	standardUserEditableOverReadOnlyFixture  = "testdata/conformance/standard_user_editable_over_read_only_seed"
)

type standardUserFieldReseedRow struct {
	line          int
	api, body     string
	route, result string
}

// readStandardUserFieldReseedRows returns the fixture's rows for id at APIs
// 50.0, 62.0 and 68.0.
func readStandardUserFieldReseedRows(t *testing.T, fixture, id string) []standardUserFieldReseedRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []standardUserFieldReseedRow
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 || !strings.EqualFold(cols[3], "true") {
			t.Fatalf("invalid native row %d", i+2)
		}
		if cols[0] == id {
			rows = append(rows, standardUserFieldReseedRow{line: i + 2, api: cols[1], route: cols[2], result: cols[4], body: html.UnescapeString(cols[5])})
		}
	}
	if len(rows) != 3 || rows[0].api != "50.0" || rows[1].api != "62.0" || rows[2].api != "68.0" {
		t.Fatalf("native %s rows = %+v; want APIs 50.0, 62.0 and 68.0", id, rows)
	}
	return rows
}

// standardUserFieldReseedProject writes a project at api with the fixture's
// profiles when deploy is set, and its test class when test is
// non-empty.
func standardUserFieldReseedProject(t *testing.T, fixture, api string, deploy bool, test string) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if deploy {
		profiles, err := filepath.Glob(filepath.Join(fixture, "source/profiles/*.profile-meta.xml"))
		if err != nil || len(profiles) == 0 {
			t.Fatalf("fixture %s has no profiles: %v", fixture, err)
		}
		for _, path := range profiles {
			profile, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(base, "profiles", filepath.Base(path)), string(profile))
		}
	}
	if test != "" {
		source, err := os.ReadFile(filepath.Join(fixture, "source/classes", test+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(base, "classes", test+".cls"), string(source))
		writeFile(t, filepath.Join(base, "classes", test+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	return root
}

// runStandardUserSeededFlsRows runs the captured anonymous probe on the
// project org, which the runner builds with its reseed after the deploy, and
// returns one "field|count|flags" cell per field.
func runStandardUserSeededFlsRows(t *testing.T, api string, deploy bool) map[string]string {
	t.Helper()
	probe, err := os.ReadFile(filepath.Join(standardUserUnreadableFieldReseedFixture, "source/synth_su_seeded_fls_rows.apex"))
	if err != nil {
		t.Fatal(err)
	}
	return standardUserFieldCells(t, runFieldReseedAnonymousProbe(t, standardUserUnreadableFieldReseedFixture, string(probe), api, deploy))
}

// runFieldReseedAnonymousProbe runs probe as anonymous Apex on the org the
// runner builds for the fixture project, and returns the text after "OBS ".
func runFieldReseedAnonymousProbe(t *testing.T, fixture, probe, api string, deploy bool) string {
	t.Helper()
	return runAnonymousProbeInProject(t, standardUserFieldReseedProject(t, fixture, api, deploy, ""), probe, api)
}

// runAnonymousProbeInProject runs probe as anonymous Apex on the org the
// runner builds for the project at root, and returns the text after "OBS ".
func runAnonymousProbeInProject(t *testing.T, root, probe, api string) string {
	t.Helper()
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(probe, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range result.Debug {
		if body, ok := strings.CutPrefix(line, "OBS "); ok {
			return body
		}
	}
	t.Fatalf("probe printed no observation: %q", result.Debug)
	return ""
}

func standardUserFieldCells(t *testing.T, body string) map[string]string {
	t.Helper()
	cells := map[string]string{}
	for _, cell := range strings.Split(body, ";") {
		field, _, ok := strings.Cut(cell, "|")
		if !ok {
			t.Fatalf("invalid cell %q", cell)
		}
		cells[field] = cell
	}
	return cells
}

// standardUserDeployedSetCell narrows a native "field|count|flags,..." cell to
// the profile-owned set the deploy wrote. Every other native set of Standard
// User keeps the seeded flags, so the deployed set's entries are those that
// differ from seedFlags; a removed row leaves none.
func standardUserDeployedSetCell(t *testing.T, native, seedFlags string) string {
	t.Helper()
	parts := strings.Split(native, "|")
	if len(parts) != 3 {
		t.Fatalf("invalid native cell %q", native)
	}
	var flags []string
	if parts[2] != "" {
		flags = strings.Split(parts[2], ",")
	}
	if parts[1] != fmt.Sprint(len(flags)) {
		t.Fatalf("native cell %q counts %s rows but lists %d", native, parts[1], len(flags))
	}
	var deployed []string
	for _, f := range flags {
		if f != seedFlags {
			deployed = append(deployed, f)
		}
	}
	if len(deployed) > 1 {
		t.Fatalf("native cell %q has %d entries other than the seeded %s; want at most 1", native, len(deployed), seedFlags)
	}
	return fmt.Sprintf("%s|%d|%s", parts[0], len(deployed), strings.Join(deployed, ","))
}

var standardUserSeededFlsFields = []string{"Account.Phone", "Case.Subject", "Lead.Title"}

// A Standard User profile deployed with Account.Phone and Lead.Title neither
// readable nor editable, and Case.Subject readable and not editable: after
// the runner's reseed the profile-owned set lists no Account.Phone or
// Lead.Title row and a 10 Case.Subject row.
func TestStandardUserUnreadableFieldReseedRowsNative(t *testing.T) {
	for _, row := range readStandardUserFieldReseedRows(t, standardUserUnreadableFieldReseedFixture, "su_seeded_fls_rows") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-user-unreadable-field-reseed internal/apextest/%s/org.tsv:%d anonymous %s", standardUserUnreadableFieldReseedFixture, row.line, row.api)
			body, ok := strings.CutPrefix(row.body, "OBS ")
			if !ok {
				t.Fatalf("%s: no observation", citation)
			}
			native := standardUserFieldCells(t, body)
			seeded := runStandardUserSeededFlsRows(t, row.api, false)
			got := runStandardUserSeededFlsRows(t, row.api, true)
			for _, field := range standardUserSeededFlsFields {
				if seeded[field] != field+"|1|11" {
					t.Fatalf("%s: seeded %s = %q; want %s|1|11", citation, field, seeded[field], field)
				}
				if want := standardUserDeployedSetCell(t, native[field], "11"); got[field] != want {
					t.Errorf("%s: %s = %q; want %q (native %q)", citation, field, got[field], want, native[field])
				}
			}
		})
	}
}

// Under runAs a Standard User reads the deployed field-level security after
// the test runner's reseed: Account.Phone 000, Case.Subject 100 and
// Lead.Title 000. The captured probe asserted the earlier Glade value, so
// the native Actual text is the expected one.
func TestStandardUserUnreadableFieldReseedRunAsNative(t *testing.T) {
	for _, row := range readStandardUserFieldReseedRows(t, standardUserUnreadableFieldReseedFixture, "su_seeded_fls_runas") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-user-unreadable-field-reseed internal/apextest/%s/org.tsv:%d istest %s", standardUserUnreadableFieldReseedFixture, row.line, row.api)
			native := deployedProfileRunAsActual(t, row.body)
			root := standardUserFieldReseedProject(t, standardUserUnreadableFieldReseedFixture, row.api, true, "SynthSuSeededFlsTest")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("%s: probe did not report: %+v", citation, run.Suites)
			}
			got := deployedProfileRunAsActual(t, run.Suites[0].Cases[0].Problem.Message)
			if len(native) != 3 {
				t.Fatalf("%s: native runAs entries = %d; want 3", citation, len(native))
			}
			for _, cell := range []string{"SU.Account.Phone", "SU.Case.Subject", "SU.Lead.Title"} {
				if got[cell] != native[cell] {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], native[cell])
				}
			}
		})
	}
}

// A Standard User profile deployed with Case.AccountId readable and editable
// over the seeded read-only row: under runAs the user reads 111. The probe
// asserts 111 and passed natively.
func TestStandardUserEditableOverReadOnlySeedRunAsNative(t *testing.T) {
	for _, row := range readStandardUserFieldReseedRows(t, standardUserEditableOverReadOnlyFixture, "su_edit_up_runas") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-user-editable-over-read-only-seed internal/apextest/%s/org.tsv:%d istest %s", standardUserEditableOverReadOnlyFixture, row.line, row.api)
			if row.result != "Passed" {
				t.Fatalf("%s: native result %q; want Passed", citation, row.result)
			}
			root := standardUserFieldReseedProject(t, standardUserEditableOverReadOnlyFixture, row.api, true, "SynthSuEditUpTest")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("%s: probe did not run: %+v", citation, run.Suites)
			}
			if problem := run.Suites[0].Cases[0].Problem; problem != nil {
				t.Fatalf("%s: probe failed: %s", citation, problem.Message)
			}
		})
	}
}
