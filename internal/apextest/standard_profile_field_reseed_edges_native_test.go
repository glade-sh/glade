package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	standardProfileFieldReseedEdgesFixture = "testdata/conformance/standard_profile_field_reseed_edges"
	standardProfileFieldReseedFlagsFixture = "testdata/conformance/standard_profile_field_reseed_flags"
)

// runFieldReseedTestClass deploys the fixture's profiles and test class at api
// through Run and returns the cells of the probe's Actual text.
func runFieldReseedTestClass(t *testing.T, fixture, api, class, citation string) map[string]string {
	t.Helper()
	root := standardUserFieldReseedProject(t, fixture, api, true, class)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("%s: probe did not report: %+v", citation, run.Suites)
	}
	return deployedProfileRunAsActual(t, run.Suites[0].Cases[0].Problem.Message)
}

// A Standard User profile deployed with Contact.Fax, Contact.HomePhone and all
// eight seeded Product2 fields neither readable nor editable, and an Admin
// profile deployed with Contact.Title the same: after the runner's reseed the
// running administrator reads Contact.Title 000 and, under runAs, the
// Standard User reads Fax, HomePhone, Family and ProductCode 000 and the
// untouched Contact.Phone 111. The probe asserted the earlier Glade value, so
// the native Actual text is the expected one.
func TestStandardProfileFieldReseedEdgesRunAsNative(t *testing.T) {
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileFieldReseedEdgesFixture, "reseed_edge_runas") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-field-reseed-edges internal/apextest/%s/org.tsv:%d istest %s", standardProfileFieldReseedEdgesFixture, row.line, row.api)
			native := deployedProfileRunAsActual(t, row.body)
			if len(native) != 6 {
				t.Fatalf("%s: native entries = %d; want 6", citation, len(native))
			}
			got := runFieldReseedTestClass(t, standardProfileFieldReseedEdgesFixture, row.api, "SynthReseedEdgeTest", citation)
			for cell, want := range native {
				if got[cell] != want {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], want)
				}
			}
		})
	}
}

// The same deploys, read by a second probe: the administrator's Contact.Title
// reads 000 while its untouched Contact.Fax and Product2.Family read 111;
// under runAs the Standard User reads Product2.Description, Family and
// StockKeepingUnit 000 and the untouched Contact.Title 111.
func TestStandardProfileFieldReseedFlagsRunAsNative(t *testing.T) {
	cells := []string{"SA.Contact.Title", "SA.Contact.Fax", "SA.Product2.Family", "SU.Contact.Title",
		"SU.Product2.Description", "SU.Product2.Family", "SU.Product2.StockKeepingUnit"}
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileFieldReseedFlagsFixture, "reseed_flag_runas") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-field-reseed-flags internal/apextest/%s/org.tsv:%d istest %s", standardProfileFieldReseedFlagsFixture, row.line, row.api)
			native := deployedProfileRunAsActual(t, row.body)
			got := runFieldReseedTestClass(t, standardProfileFieldReseedFlagsFixture, row.api, "SynthReseedFlagTest", citation)
			for _, cell := range cells {
				if native[cell] == "" || got[cell] != native[cell] {
					t.Errorf("%s: %s = %q; want %q", citation, cell, got[cell], native[cell])
				}
			}
		})
	}
}

// stripSetTags drops the probe's D/O profile tags from a "field|n|flags" cell.
func stripSetTags(cell string) string {
	parts := strings.Split(cell, "|")
	if len(parts) != 3 || parts[2] == "" {
		return cell
	}
	flags := strings.Split(parts[2], ",")
	for i, f := range flags {
		flags[i] = strings.TrimLeft(f, "DO")
	}
	return parts[0] + "|" + parts[1] + "|" + strings.Join(flags, ",")
}

// After the same deploys the Standard User profile-owned sets list no row for
// a deployed field: every native entry left is the seeded 11 of another set.
// The System Administrator Contact.Title row stays at 11, as at merge base
// (its profile owns one set, standard_profile_admin_field_row_owner). A field
// the deploys do not name keeps its one seeded 11 row.
//
// Not compared: Product2.ProductCode, whose native entries read 10 although
// the seed and the runAs describe (000) do not; the profile counts.
func TestStandardProfileFieldReseedFlagsRowsNative(t *testing.T) {
	deployed := []string{"SU.Contact.Fax", "SU.Contact.HomePhone", "SU.Product2.Description", "SU.Product2.DisplayUrl",
		"SU.Product2.ExternalDataSourceId", "SU.Product2.ExternalId", "SU.Product2.Family",
		"SU.Product2.QuantityUnitOfMeasure", "SU.Product2.StockKeepingUnit"}
	exact := []string{"SA.Contact.Title"}
	untouched := []string{"SU.Contact.Phone", "SU.Contact.Title", "SA.Contact.Fax", "SA.Product2.Family"}
	probe, err := os.ReadFile(filepath.Join(standardProfileFieldReseedFlagsFixture, "source/synth_reseed_flag_rows.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range readStandardUserFieldReseedRows(t, standardProfileFieldReseedFlagsFixture, "reseed_flag_rows") {
		row := row
		t.Run(row.api, func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE standard-profile-field-reseed-flags internal/apextest/%s/org.tsv:%d anonymous %s", standardProfileFieldReseedFlagsFixture, row.line, row.api)
			body, ok := strings.CutPrefix(row.body, "OBS ")
			if !ok {
				t.Fatalf("%s: no observation", citation)
			}
			native := standardUserFieldCells(t, body)
			got := standardUserFieldCells(t, runFieldReseedAnonymousProbe(t, standardProfileFieldReseedFlagsFixture, string(probe), row.api, true))
			for _, field := range deployed {
				if want := standardUserDeployedSetCell(t, stripSetTags(native[field]), "11"); stripSetTags(got[field]) != want {
					t.Errorf("%s: %s = %q; want %q (native %q)", citation, field, got[field], want, native[field])
				}
			}
			for _, field := range exact {
				if native[field] == "" || got[field] != native[field] {
					t.Errorf("%s: %s = %q; want %q", citation, field, got[field], native[field])
				}
			}
			for _, field := range untouched {
				if standardUserDeployedSetCell(t, stripSetTags(native[field]), "11") != field+"|0|" {
					t.Fatalf("%s: native %s = %q lists an entry other than 11", citation, field, native[field])
				}
				if want := field + "|1|11"; stripSetTags(got[field]) != want {
					t.Errorf("%s: %s = %q; want %q", citation, field, got[field], want)
				}
			}
		})
	}
}

const reseedAdminDescribeProbe = `Schema.DescribeFieldResult d = Schema.SObjectType.Contact.fields.Title;
List<FieldPermissions> rows = [SELECT PermissionsRead, PermissionsEdit FROM FieldPermissions
    WHERE Parent.IsOwnedByProfile = true AND Parent.Profile.Name = 'System Administrator' AND Field = 'Contact.Title'];
List<String> flags = new List<String>();
for (FieldPermissions r : rows) flags.add((r.PermissionsRead ? '1' : '0') + (r.PermissionsEdit ? '1' : '0'));
System.debug('OBS ' + (d.isAccessible() ? '1' : '0') + (d.isUpdateable() ? '1' : '0') + (d.isCreateable() ? '1' : '0') + '|' + rows.size() + '|' + String.join(flags, ','));`

// writeReseedPinProject writes a project at api with one profile file.
func writeReseedPinProject(t *testing.T, api, profileFile, profile string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "force-app/main/default/profiles", profileFile), profile)
	return root
}

// Boundaries of the rule, which no native row covers.
func TestStandardProfileFieldReseedUncapturedBoundaries(t *testing.T) {
	const api = "68.0"
	// MERGE-BASE PIN: an Admin profile entry that is readable but not
	// editable has no capture; the seeded 11 row and 111 stay.
	t.Run("administrator readable not editable", func(t *testing.T) {
		root := writeReseedPinProject(t, api, "Admin.profile-meta.xml", `<?xml version="1.0" encoding="UTF-8"?>
<Profile xmlns="http://soap.sforce.com/2006/04/metadata">
    <fieldPermissions>
        <editable>false</editable>
        <field>Contact.Title</field>
        <readable>true</readable>
    </fieldPermissions>
</Profile>
`)
		if got := runAnonymousProbeInProject(t, root, reseedAdminDescribeProbe, api); got != "111|1|11" {
			t.Fatalf("administrator Contact.Title = %q; want 111|1|11", got)
		}
	})
	// MERGE-BASE PIN: only describe is captured. Under runAs a Standard User
	// whose deploy emptied the Product2 rows still keeps Family through
	// stripInaccessible, as at merge base, where the seeded row stayed.
	t.Run("standard user strip inaccessible", func(t *testing.T) {
		root := standardUserFieldReseedProject(t, standardProfileFieldReseedEdgesFixture, api, true, "")
		writeFile(t, filepath.Join(root, "force-app/main/default/classes/SynthReseedStripPinTest.cls"), `@IsTest
private class SynthReseedStripPinTest {
    @IsTest
    static void stripKeepsFamily() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
        User u = new User(ProfileId = p.Id, LastName = 'SynthRsp', Email = 'synthrsp@example.test', Username = 'synthrsp@example.test',
            Alias = 'srsp', TimeZoneSidKey = 'GMT', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        System.runAs(u) {
            SObjectAccessDecision d = Security.stripInaccessible(AccessType.READABLE, new List<Product2>{new Product2(Name = 'x', Family = 'y')});
            System.assertEquals(true, d.getRecords()[0].isSet('Family'));
        }
    }
}
`)
		writeFile(t, filepath.Join(root, "force-app/main/default/classes/SynthReseedStripPinTest.cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
			t.Fatalf("pin did not run: %+v", run.Suites)
		}
		if problem := run.Suites[0].Cases[0].Problem; problem != nil {
			t.Fatalf("stripInaccessible pin failed: %s", problem.Message)
		}
	})
}
