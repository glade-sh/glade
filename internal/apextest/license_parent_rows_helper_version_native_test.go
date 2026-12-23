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

const licenseParentRowsHelperVersionFixture = "testdata/conformance/license_parent_rows_helper_version"

type licenseParentRowsHelperVersionRow struct {
	line                       int
	id, api, route, result, ob string
}

func readLicenseParentRowsHelperVersionRows(t *testing.T, id string) []licenseParentRowsHelperVersionRow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(licenseParentRowsHelperVersionFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []licenseParentRowsHelperVersionRow
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) < 6 || !strings.EqualFold(cols[3], "true") {
			t.Fatalf("invalid native row %d", i+2)
		}
		if cols[0] == id {
			rows = append(rows, licenseParentRowsHelperVersionRow{line: i + 2, id: cols[0], api: cols[1], route: cols[2], result: cols[4], ob: html.UnescapeString(cols[5])})
		}
	}
	if len(rows) != 4 {
		t.Fatalf("native %s rows = %d; want APIs 50.0, 62.0, 63.0 and 68.0", id, len(rows))
	}
	return rows
}

// licenseParentRowsHelperVersionProject writes the captured helpers as the
// capture deployed them: SynthLicHo (without sharing) and SynthLicHw (with
// sharing), each saved at 62.0 and at 68.0 under a _62 and _68 name. With
// test set it also writes the captured @IsTest class saved at api.
func licenseParentRowsHelperVersionProject(t *testing.T, api string, test bool) string {
	t.Helper()
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	meta := func(version string) string {
		return fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, version)
	}
	for _, helper := range []string{"SynthLicHo", "SynthLicHw"} {
		source, err := os.ReadFile(filepath.Join(licenseParentRowsHelperVersionFixture, "source/classes", helper+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		for _, version := range []string{"62", "68"} {
			name := helper + "_" + version
			writeFile(t, filepath.Join(base, name+".cls"), strings.Replace(string(source), "class "+helper+" ", "class "+name+" ", 1))
			writeFile(t, filepath.Join(base, name+".cls-meta.xml"), meta(version+".0"))
		}
	}
	if test {
		source, err := os.ReadFile(filepath.Join(licenseParentRowsHelperVersionFixture, "source/classes/SynthLicXverTest.cls"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(base, "SynthLicXverTest.cls"), string(source))
		writeFile(t, filepath.Join(base, "SynthLicXverTest.cls-meta.xml"), meta(api))
	}
	return root
}

// licenseHelperCells splits "Ho62=total/license/count ..." into cells.
func licenseHelperCells(t *testing.T, body string) map[string][3]int {
	t.Helper()
	cells := map[string][3]int{}
	for _, cell := range strings.Fields(body) {
		name, counts, ok := strings.Cut(cell, "=")
		if !ok {
			t.Fatalf("invalid cell %q", cell)
		}
		var v [3]int
		if _, err := fmt.Sscanf(counts, "%d/%d/%d", &v[0], &v[1], &v[2]); err != nil {
			t.Fatalf("invalid cell %q: %v", cell, err)
		}
		cells[name] = v
	}
	return cells
}

var licenseHelperCellNames = []string{"Ho62", "Ho68", "Hw62", "Hw68"}

// The saved version of the class that runs the query decides whether
// ObjectPermissions lists license-parented rows, whatever the request's
// version: anonymous Apex at 50.0, 62.0, 63.0 and 68.0 calling a helper saved
// at 62.0 gets none, and calling one saved at 68.0 gets 82, with or without
// sharing.
func TestLicenseParentRowsHelperVersionNative(t *testing.T) {
	const probeFile = "source/synth_lic_xver.apex"
	probe, err := os.ReadFile(filepath.Join(licenseParentRowsHelperVersionFixture, probeFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range readLicenseParentRowsHelperVersionRows(t, "lic_xver_anon") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE license-parent-rows-helper-version internal/apextest/%s/org.tsv:%d anonymous %s", licenseParentRowsHelperVersionFixture, row.line, row.api)
			body, ok := strings.CutPrefix(row.ob, "OBS ")
			if !ok {
				t.Fatalf("%s: no observation", citation)
			}
			native := licenseHelperCells(t, body)
			index := loadTestIndex(t, licenseParentRowsHelperVersionProject(t, row.api, false))
			org := orgFromIndex(index)
			org.APIVersion = row.api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(string(probe), vm.CompileOptions{APIVersion: row.api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string][3]int
			for _, line := range result.Debug {
				if rest, ok := strings.CutPrefix(line, "OBS"); ok {
					got = licenseHelperCells(t, rest)
				}
			}
			if got == nil {
				t.Fatalf("%s: probe printed no observation: %q", citation, result.Debug)
			}
			for _, name := range licenseHelperCellNames {
				if got[name][0] != native[name][0] {
					t.Errorf("%s: %s total = %d; want %d", citation, name, got[name][0], native[name][0])
				}
				if got[name][1] != native[name][1] {
					t.Errorf("%s: %s license rows = %d; want %d", citation, name, got[name][1], native[name][1])
				}
				if got[name][0] != got[name][2] {
					t.Errorf("%s: %s static total %d differs from dynamic COUNT() %d", citation, name, got[name][0], got[name][2])
				}
			}
			for _, h := range []string{"Ho", "Hw"} {
				if g, n := got[h+"68"][0]-got[h+"62"][0], native[h+"68"][0]-native[h+"62"][0]; g != n {
					t.Errorf("%s: %s total at 68.0 less total at 62.0 = %d; want %d", citation, h, g, n)
				}
			}
		})
	}
}

// The same holds for an @IsTest class saved at 50.0, 62.0, 63.0 or 68.0: the
// probe asserts no license rows through the 62.0 helpers and 82 through the
// 68.0 helpers, and passed natively.
func TestLicenseParentRowsHelperVersionNativeIsTest(t *testing.T) {
	for _, row := range readLicenseParentRowsHelperVersionRows(t, "lic_istest_relay") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE license-parent-rows-helper-version internal/apextest/%s/org.tsv:%d istest %s", licenseParentRowsHelperVersionFixture, row.line, row.api)
			if row.result != "Passed" {
				t.Fatalf("%s: native result %q; want Passed", citation, row.result)
			}
			run := Run(loadTestIndex(t, licenseParentRowsHelperVersionProject(t, row.api, true)), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("%s: probe did not run: %+v", citation, run.Suites)
			}
			if problem := run.Suites[0].Cases[0].Problem; problem != nil {
				t.Fatalf("%s: probe failed: %s", citation, problem.Message)
			}
		})
	}
}
