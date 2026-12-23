package apextest

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const standardPermissionSetRowsFixture = "testdata/conformance/standard_permission_set_rows"

type standardPermissionSetRowsCapture struct {
	line int
	api  string
	obs  []string
}

func readStandardPermissionSetRowsCapture(t *testing.T) []standardPermissionSetRowsCapture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(standardPermissionSetRowsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var captures []standardPermissionSetRowsCapture
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 || cols[2] != "anonymous" || cols[3] != "True" || cols[4] != "True" {
			t.Fatalf("invalid native row %d", i+2)
		}
		outcome, ok := strings.CutPrefix(html.UnescapeString(cols[5]), "OBS ")
		if !ok {
			t.Fatalf("native row %d has no observation", i+2)
		}
		captures = append(captures, standardPermissionSetRowsCapture{line: i + 2, api: cols[1], obs: strings.Split(outcome, ";OBS ")})
	}
	if len(captures) != 4 {
		t.Fatalf("native rows = %d; want APIs 50.0, 62.0, 63.0 and 68.0", len(captures))
	}
	return captures
}

// seededStandardPermissionSetNames lists the non-profile permission sets the
// seeded inventory holds.
func seededStandardPermissionSetNames() map[string]bool {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	names := map[string]bool{}
	for _, record := range org.Objects["PermissionSet"].Records {
		if !record.Fields["IsOwnedByProfile"].Boolean {
			names[record.Fields["Name"].String] = true
		}
	}
	return names
}

// standardPermissionSetRowsExpected checks that Glade seeds every standard set
// the native rows name, and counts the rows whose parent is a license
// (N:...), which Glade lists from API 63.0.
func standardPermissionSetRowsExpected(t *testing.T, native []string) (want []string, licenseRows int) {
	t.Helper()
	seeded := seededStandardPermissionSetNames()
	for _, line := range native {
		kind, parent, _ := strings.Cut(line, "|")
		parent, _, _ = strings.Cut(parent, "|")
		if strings.HasPrefix(parent, "N:") {
			if kind != "OP" {
				t.Fatalf("license-parented %s row is outside the modeled split: %s", kind, line)
			}
			licenseRows++
		}
		if name, standard := strings.CutPrefix(parent, "S:"); standard && !seeded[name] {
			t.Fatalf("standard set %s is not seeded: %s", name, line)
		}
	}
	return native, licenseRows
}

func standardPermissionSetRowsObserved(t *testing.T, debug []string) []string {
	t.Helper()
	var got []string
	for _, line := range debug {
		if rest, ok := strings.CutPrefix(line, "OBS "); ok {
			got = append(got, rest)
		}
	}
	if len(got) == 0 {
		t.Fatalf("probe printed no observations: %q", debug)
	}
	return got
}

func reportStandardPermissionSetRowsDiff(t *testing.T, citation string, got, want []string) {
	t.Helper()
	if reflect.DeepEqual(got, want) {
		return
	}
	gotSet := map[string]bool{}
	for _, line := range got {
		gotSet[line] = true
	}
	wantSet := map[string]bool{}
	for _, line := range want {
		wantSet[line] = true
	}
	var missing, extra []string
	for _, line := range want {
		if !gotSet[line] {
			missing = append(missing, line)
		}
	}
	for _, line := range got {
		if !wantSet[line] {
			extra = append(extra, line)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	clip := func(lines []string) []string {
		if len(lines) > 8 {
			return append(lines[:8:8], fmt.Sprintf("... %d more", len(lines)-8))
		}
		return lines
	}
	t.Fatalf("%s: %d lines, want %d\nmissing %q\nextra %q", citation, len(got), len(want), clip(missing), clip(extra))
}

func standardPermissionSetRowsProject(t *testing.T, api string, test bool) string {
	t.Helper()
	probe, err := os.ReadFile(filepath.Join(standardPermissionSetRowsFixture, "source/stdperm_rows.apex"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if test {
		class := "@IsTest\nprivate class SynthStdPermRowsTest {\n    @IsTest\n    static void probe() {\n" + string(probe) + "\n    }\n}\n"
		writeFile(t, filepath.Join(base, "classes/SynthStdPermRowsTest.cls"), class)
		writeFile(t, filepath.Join(base, "classes/SynthStdPermRowsTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
		// A deployed, unassigned permission set lists no Account or Contact row.
		writeFile(t, filepath.Join(base, "permissionsets/SynthStdPermUnassigned.permissionset-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><hasActivationRequired>false</hasActivationRequired><label>SynthStdPermUnassigned</label></PermissionSet>`)
	}
	return root
}

func runStandardPermissionSetRowsAnonymous(t *testing.T, api string) []string {
	t.Helper()
	root := standardPermissionSetRowsProject(t, api, false)
	probe, err := os.ReadFile(filepath.Join(standardPermissionSetRowsFixture, "source/stdperm_rows.apex"))
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(string(probe), vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return standardPermissionSetRowsObserved(t, result.Debug)
}

func runStandardPermissionSetRowsTest(t *testing.T, api string) []string {
	t.Helper()
	root := standardPermissionSetRowsProject(t, api, true)
	var debug []string
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, lines []string) {
		if class == "SynthStdPermRowsTest" && method == "probe" {
			debug = append([]string(nil), lines...)
		}
	}})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem != nil {
		t.Fatalf("probe test did not pass: %+v", run.Suites)
	}
	return standardPermissionSetRowsObserved(t, debug)
}

// The native org lists the Account and Contact ObjectPermissions and
// FieldPermissions rows of the standard permission sets and of every
// profile-owned set. The rows are the same at every captured API, except
// that from API 63.0 ObjectPermissions also lists rows whose parent is a
// permission set license or a user license. Their Parent is null.
func TestStandardPermissionSetRowsNative(t *testing.T) {
	for _, capture := range readStandardPermissionSetRowsCapture(t) {
		capture := capture
		t.Run(capture.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-permission-set-rows internal/apextest/%s/org.tsv:%d anonymous %s", standardPermissionSetRowsFixture, capture.line, capture.api)
			want, _ := standardPermissionSetRowsExpected(t, capture.obs)
			reportStandardPermissionSetRowsDiff(t, citation, runStandardPermissionSetRowsAnonymous(t, capture.api), want)
		})
	}
}

// The @IsTest route reads the same seeded rows. The grid observes the per-set
// field row counts from @IsTest methods at every API from 50.0 to 68.0:
// NATIVE grid recapture-loose-9a1b149bd87deab4f9de4014|62.0 (s0 fields),
// NATIVE grid recapture-loose-1e1d7131ae65255a97746c0c|62.0 (s2 fields),
// NATIVE grid recapture-loose-9675ce7a7423167bf5642e61|68.0 (s2 fields) and
// NATIVE grid recapture-loose-769f16c827ba7c94e6a86ec3|68.0 (s2 objects).
// The full row text comes from the anonymous capture.
func TestStandardPermissionSetRowsNativeIsTest(t *testing.T) {
	for _, capture := range readStandardPermissionSetRowsCapture(t) {
		capture := capture
		t.Run(capture.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-permission-set-rows internal/apextest/%s/org.tsv:%d test %s", standardPermissionSetRowsFixture, capture.line, capture.api)
			want, _ := standardPermissionSetRowsExpected(t, capture.obs)
			reportStandardPermissionSetRowsDiff(t, citation, runStandardPermissionSetRowsTest(t, capture.api), want)
		})
	}
}

// License-parented ObjectPermissions rows are listed only from API 63.0:
// none through 62.0 and the same rows at 63.0 and 68.0. COUNT() through
// Database.countQuery, a dynamic query, counts the same rows as the static
// query at each API.
func TestStandardPermissionSetRowsLicenseParentsFromAPI63(t *testing.T) {
	captures := readStandardPermissionSetRowsCapture(t)
	totals, want := map[string]int{}, map[string]string{}
	for _, capture := range captures {
		expected, licenseRows := standardPermissionSetRowsExpected(t, capture.obs)
		totals[capture.api] = licenseRows
		for _, line := range expected {
			if value, ok := strings.CutPrefix(line, "OPTOTAL|"); ok {
				want[capture.api] = value
			}
		}
	}
	if totals["50.0"] != 0 || totals["62.0"] != 0 || totals["63.0"] == 0 || totals["63.0"] != totals["68.0"] {
		t.Fatalf("native license-parented rows by API = %v; want none through 62.0 and the same count at 63.0 and 68.0", totals)
	}
	const probe = `Integer n = Database.countQuery('SELECT COUNT() FROM ObjectPermissions WHERE SobjectType IN (\'Account\', \'Contact\')');
System.debug('COUNT|' + n);`
	for _, api := range []string{"62.0", "63.0", "68.0"} {
		root := standardPermissionSetRowsProject(t, api, false)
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
		got := ""
		for _, line := range result.Debug {
			if value, ok := strings.CutPrefix(line, "COUNT|"); ok {
				got = value
			}
		}
		if got != want[api] {
			t.Fatalf("API %s dynamic COUNT() = %q; want the native OPTOTAL %q", api, got, want[api])
		}
	}
}

const standardPermissionSetRunAsFixture = "testdata/conformance/standard_permission_set_runas_fls"

// standardPermissionSetRunAsObservations splits a RUNAS| assertion message into
// profile name and field flags.
func standardPermissionSetRunAsObservations(t *testing.T, message string) map[string]string {
	t.Helper()
	_, body, ok := strings.Cut(message, "RUNAS|")
	if !ok {
		t.Fatalf("no RUNAS observation in %q", message)
	}
	observed := map[string]string{}
	for _, entry := range strings.Split(body, ";") {
		name, flags, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("invalid RUNAS entry %q", entry)
		}
		observed[name] = flags
	}
	return observed
}

// A user of a shipped profile reads its Account and Contact field-level
// security from the field rows of its profile-owned set: a read-only row
// reports not updateable or creatable, and a deployed custom field with no
// row is denied. Profiles whose set lists no Account or Contact row keep
// no access. The System Administrator entry is not asserted: its runAs path
// does not read these rows. It differs from native the same way on the merge
// base: Glade reports CleanStatus and Tradestyle not updateable and grants
// SynthNote__c, where the native administrator can update both and is denied
// the ungranted custom field.
func TestStandardPermissionSetRowsRunAsFieldAccessNative(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(standardPermissionSetRunAsFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(standardPermissionSetRunAsFixture, "source/classes/SynthRunAsFlsTest.cls"))
	if err != nil {
		t.Fatal(err)
	}
	field, err := os.ReadFile(filepath.Join(standardPermissionSetRunAsFixture, "source/objects/Account/fields/SynthNote__c.field-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:]
	if len(lines) != 4 {
		t.Fatalf("native rows = %d; want APIs 50.0, 62.0, 63.0 and 68.0", len(lines))
	}
	for i, line := range lines {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 || cols[2] != "istest" || cols[3] != "true" {
			t.Fatalf("invalid native row %d", i+2)
		}
		api := cols[1]
		native := standardPermissionSetRunAsObservations(t, html.UnescapeString(cols[5]))
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(base, "objects/Account/fields/SynthNote__c.field-meta.xml"), string(field))
			writeFile(t, filepath.Join(base, "classes/SynthRunAsFlsTest.cls"), string(source))
			writeFile(t, filepath.Join(base, "classes/SynthRunAsFlsTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("probe did not report: %+v", run.Suites)
			}
			got := standardPermissionSetRunAsObservations(t, run.Suites[0].Cases[0].Problem.Message)
			if len(native) != 10 {
				t.Fatalf("native profile entries = %d; want 10", len(native))
			}
			names := make([]string, 0, len(native))
			for name := range native {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				if name == "System Administrator" {
					continue
				}
				citation := fmt.Sprintf("NATIVE runas-field-access internal/apextest/%s/org.tsv:%d istest %s", standardPermissionSetRunAsFixture, i+2, api)
				if got[name] != native[name] {
					t.Errorf("%s: %s = %q; want %q", citation, name, got[name], native[name])
				}
			}
		})
	}
}
