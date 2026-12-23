package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	standardProfileAdminFieldRowOwnerFixture     = "testdata/conformance/standard_profile_admin_field_row_owner"
	standardProfileAdminFieldDeniedRoutesFixture = "testdata/conformance/standard_profile_admin_field_denied_routes"
)

// adminDenialCells splits a "name|rest;name|rest" observation into cells
// keyed by name.
func adminDenialCells(t *testing.T, body, sep string) map[string]string {
	t.Helper()
	cells := map[string]string{}
	for _, cell := range strings.Split(body, ";") {
		name, _, ok := strings.Cut(cell, sep)
		if !ok {
			t.Fatalf("invalid cell %q in %q", cell, body)
		}
		cells[name] = cell
	}
	return cells
}

func readAdminDenialProbe(t *testing.T, fixture, file string) string {
	t.Helper()
	probe, err := os.ReadFile(filepath.Join(fixture, "source", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(probe)
}

// An Admin profile deployed with Contact.Title neither readable nor editable
// leaves the profile's one owned set with its Contact.Title row at 11, beside
// the untouched Contact.Department and Product2.Family rows.
//
// Not compared: Contact.Fax, which the native set lists three times; Glade
// lists it once at merge base and at this head.
func TestStandardProfileAdminFieldRowOwnerNative(t *testing.T) {
	probe := readAdminDenialProbe(t, standardProfileAdminFieldRowOwnerFixture, "synth_sa_set_owner.apex")
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileAdminFieldRowOwnerFixture, "sa_set_owner") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-admin-field-row-owner internal/apextest/%s/org.tsv:%d anonymous %s", standardProfileAdminFieldRowOwnerFixture, row.line, row.api)
			body, ok := strings.CutPrefix(row.body, "OBS ")
			if !ok {
				t.Fatalf("%s: no observation", citation)
			}
			native := adminDenialCells(t, body, "|")
			if native["SA.Contact.Title"] != "SA.Contact.Title|1|S0:11" {
				t.Fatalf("%s: native Contact.Title = %q", citation, native["SA.Contact.Title"])
			}
			got := adminDenialCells(t, runFieldReseedAnonymousProbe(t, standardProfileAdminFieldRowOwnerFixture, probe, row.api, true), "|")
			for _, cell := range []string{"SASETS", "SA.Contact.Title", "SA.Contact.Department", "SA.Product2.Family"} {
				if native[cell] == "" || got[cell] != native[cell] {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], native[cell])
				}
			}
		})
	}
}

// The same Admin deploy read on other routes. Anonymous Apex lists the kept
// Contact.Title row 11 and reads the untouched Contact.Fax 111. In @IsTest the
// running administrator reads Contact.Title 000 through the typed and the
// dynamic describe, lists the row 11, and an inserted administrator under
// System.runAs reads 000 too; Contact.Fax reads 111 on every route. The
// @IsTest probe asserted those values, so Passed confirms them.
//
// Not compared: the anonymous describe map, which natively omits
// Contact.Title (D=absent). Glade lists it 111 at merge base and at this head;
// anonymous Apex is outside this rule.
func TestStandardProfileAdminFieldDeniedRoutesNative(t *testing.T) {
	probe := readAdminDenialProbe(t, standardProfileAdminFieldDeniedRoutesFixture, "synth_adm_anon_describe.apex")
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileAdminFieldDeniedRoutesFixture, "adm_anon_describe") {
		row := row
		t.Run("anonymous/"+row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-admin-field-denied-routes internal/apextest/%s/org.tsv:%d anonymous %s", standardProfileAdminFieldDeniedRoutesFixture, row.line, row.api)
			body, ok := strings.CutPrefix(row.body, "OBS ")
			if !ok {
				t.Fatalf("%s: no observation", citation)
			}
			native := adminDenialCells(t, body, "=")
			got := adminDenialCells(t, runFieldReseedAnonymousProbe(t, standardProfileAdminFieldDeniedRoutesFixture, probe, row.api, true), "=")
			for _, cell := range []string{"F", "ROWS"} {
				if native[cell] == "" || got[cell] != native[cell] {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], native[cell])
				}
			}
		})
	}
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileAdminFieldDeniedRoutesFixture, "adm_denied_matrix") {
		row := row
		t.Run("istest/"+row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-admin-field-denied-routes internal/apextest/%s/org.tsv:%d istest %s", standardProfileAdminFieldDeniedRoutesFixture, row.line, row.api)
			if row.result != "Passed" {
				t.Fatalf("%s: native result = %q; want Passed", citation, row.result)
			}
			root := standardUserFieldReseedProject(t, standardProfileAdminFieldDeniedRoutesFixture, row.api, true, "SynthAdmDeniedMatrixTest")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("%s: probe did not run: %+v", citation, run.Suites)
			}
			if problem := run.Suites[0].Cases[0].Problem; problem != nil {
				t.Fatalf("%s: %s", citation, problem.Message)
			}
		})
	}
}

// Conditions of the administrator describe rule that no native row covers
// keep the merge-base outcome.
func TestStandardProfileAdminFieldDenialUncapturedBoundaries(t *testing.T) {
	const api = "68.0"
	runPin := func(t *testing.T, extra map[string]string, class, body string) {
		t.Helper()
		root := standardUserFieldReseedProject(t, standardProfileAdminFieldDeniedRoutesFixture, api, true, "")
		base := filepath.Join(root, "force-app/main/default")
		for path, content := range extra {
			if path == "glade.yml" {
				writeFile(t, filepath.Join(root, path), content)
				continue
			}
			writeFile(t, filepath.Join(base, path), content)
		}
		writeFile(t, filepath.Join(base, "classes", class+".cls"), body)
		writeFile(t, filepath.Join(base, "classes", class+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("pin did not run: %+v", run.Suites)
		}
		if problem := run.Suites[0].Cases[0].Problem; problem != nil {
			t.Fatalf("pin failed: %s", problem.Message)
		}
	}
	// MERGE-BASE PIN: only describe is captured. stripInaccessible in the
	// same @IsTest keeps Contact.Title, as at merge base.
	t.Run("strip inaccessible keeps the field", func(t *testing.T) {
		runPin(t, nil, "SynthAdmStripPinTest", `@IsTest
private class SynthAdmStripPinTest {
    @IsTest
    static void stripKeepsTitle() {
        SObjectAccessDecision d = Security.stripInaccessible(AccessType.READABLE, new List<Contact>{new Contact(LastName = 'x', Title = 'y')});
        System.assertEquals(true, d.getRecords()[0].isSet('Title'));
    }
}
`)
	})
	// MERGE-BASE PIN: no capture assigns the running administrator a
	// permission set that grants the field; the grant keeps the describe at
	// 111.
	t.Run("assigned permission set grant", func(t *testing.T) {
		permset := `<?xml version="1.0" encoding="UTF-8"?>
<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <fieldPermissions>
        <editable>true</editable>
        <field>Contact.Title</field>
        <readable>true</readable>
    </fieldPermissions>
    <label>SynthAdmTitleGrant</label>
</PermissionSet>
`
		runPin(t, map[string]string{"permissionsets/SynthAdmTitleGrant.permissionset-meta.xml": permset, "glade.yml": "test:\n  permissionSets: [SynthAdmTitleGrant]\n"}, "SynthAdmGrantPinTest", `@IsTest
private class SynthAdmGrantPinTest {
    @IsTest
    static void grantKeepsTitle() {
        Schema.DescribeFieldResult d = Schema.SObjectType.Contact.fields.Title;
        System.assertEquals('111', (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0'));
    }
}
`)
	})
}
