package apextest

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// licenseCounts replaces the counts of a message, which depend on the org: 0 stays,
// n is the first count and every equal one, and more is another count above zero.
func licenseCounts(message string) string {
	_, text, ok := strings.Cut(message, "R|")
	if !ok {
		return message
	}
	parts := strings.Split(text, "|")
	first := parts[0]
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		switch {
		case err != nil:
			return message
		case n == 0:
		case part == first:
			parts[i] = "n"
		default:
			parts[i] = "more"
		}
	}
	return strings.Join(parts, " ")
}

// A test without SeeAllData never gets the License of a permission set, and a
// filter that names it finds nothing unless it stands under NOT.
//
// NATIVE heap6 heap7 testdata/conformance/permission_set_license_in_test/org.tsv isTest 50.0,62.0,66.0-68.0
func TestPermissionSetLicenseInTestNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_set_license_in_test"
	sources := map[string]string{}
	for _, class := range []string{"Hp6License", "Hp6LicenseAll", "Hp7License", "Hp7Helper"} {
		sources[class] = readFixtureFile(t, filepath.Join(dir, class+".cls"))
	}
	native := map[string]map[string]string{}
	var apis []string
	for _, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if r["route"] != "istest" {
			continue
		}
		if native[r["api"]] == nil {
			native[r["api"]], apis = map[string]string{}, append(apis, r["api"])
		}
		native[r["api"]][r["id"]] = r["outcome"]
	}
	slices.Sort(apis)
	runConformanceAPIVersions(t, apis, func(t *testing.T, api string) {
		got := map[string]string{}
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		for class, source := range sources {
			path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion></ApexClass>`)
		}
		for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					got[c.ClassName+"."+c.MethodName] = c.Problem.Message
				}
			}
		}
		for id, want := range native[api] {
			if licenseCounts(got[id]) != licenseCounts(want) {
				t.Errorf("NATIVE permission_set_license_in_test %s: %q, native %q", id, got[id], want)
			}
		}
	})
}

// Anonymous Apex gets the license, as a test with SeeAllData does.
//
// NATIVE heap6 testdata/conformance/permission_set_license_in_test/org.tsv anonymous 50.0,62.0,66.0-68.0
func TestPermissionSetLicenseAnonymousNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/permission_set_license_in_test"
	source := readFixtureFile(t, filepath.Join(dir, "Hp6Anonymous.apex"))
	for _, r := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		if r["route"] != "anonymous" {
			continue
		}
		// R|rows|with a license|with a LicenseId|dynamic n|named n|Salesforce n
		if parts := strings.Split(r["outcome"], "|"); len(parts) != 7 || parts[2] != parts[1] || parts[4] != "dynamic "+parts[1] || parts[5] != "named "+parts[1] {
			t.Fatalf("%s: %q", r["api"], r["outcome"])
		}
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+r["api"]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		index := loadTestIndex(t, root)
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: r["api"]})
		if err != nil {
			t.Fatal(err)
		}
		org := orgFromIndex(index)
		org.APIVersion = r["api"]
		_, err = newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine().Execute(program)
		if err == nil {
			t.Fatalf("%s: no message", r["api"])
		}
		_, message, _ := strings.Cut(err.Error(), "R|")
		parts := strings.Split(strings.TrimSpace(message), "|")
		if len(parts) != 6 || parts[0] == "0" || parts[1] != parts[0] || parts[2] != parts[0] || parts[3] != "dynamic "+parts[0] || parts[4] != "named "+parts[0] || parts[5] == "Salesforce 0" {
			t.Errorf("NATIVE permission_set_license_in_test anonymous %s: %q, native %q", r["api"], err, r["outcome"])
		}
	}
}

// Where no row shows a hidden License, the answer of 0.5.5 stays: in a TYPEOF,
// in a comparison with null and in code saved before API 50. A path that names
// the queried object first is the same filter.
func TestPermissionSetLicenseOutsideTheRows(t *testing.T) {
	source := `@IsTest private class LicenseEdge {
  @IsTest static void typeOfLicense() { Integer n = 0; for (PermissionSet p : [SELECT Id, TYPEOF License WHEN UserLicense THEN Name END FROM PermissionSet]) if (p.License != null) n++; System.assertNotEquals(0, n); }
  @IsTest static void qualified() { System.assertEquals(0, [SELECT Id FROM PermissionSet WHERE PermissionSet.License.Name != null].size()); }
  @IsTest static void withoutLicense() { insert new PermissionSet(Name = 'LicenseEdge', Label = 'LicenseEdge'); System.assertEquals(1, [SELECT Id FROM PermissionSet WHERE License.Name = null AND Name = 'LicenseEdge'].size()); }
}`
	old := `@IsTest private class LicenseOld {
  @IsTest static void shown() { System.assertNotEquals(null, [SELECT Id, License.Name FROM PermissionSet WHERE License.Name != null LIMIT 1].License); }
}`
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for class, text := range map[string][2]string{"LicenseEdge": {source, "62.0"}, "LicenseOld": {old, "45.0"}} {
		path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
		writeFile(t, path, text[0])
		writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+text[1]+`</apiVersion></ApexClass>`)
	}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 4 || summary.Passed != 4 {
		t.Fatalf("%+v %s", summary, firstRunProblem(run))
	}
}
