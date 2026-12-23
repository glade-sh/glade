package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const unassignedRecordTypeFixture = "testdata/conformance/standard_recordtype_unassigned"

var describedRecordTypeID = regexp.MustCompile(`\b012[A-Za-z0-9]{12}(?:[A-Za-z0-9]{3})?\b`)

// writeUnassignedRecordTypeProject copies the fixture project at api. extra
// adds or replaces project files (relative to the project root).
func writeUnassignedRecordTypeProject(t *testing.T, api, gladeYML string, extra map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"V","edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`)
	if gladeYML != "" {
		writeFile(t, filepath.Join(root, "glade.yml"), gladeYML)
	}
	source := filepath.Join(unassignedRecordTypeFixture, "project")
	err := filepath.WalkDir(filepath.Join(source, "force-app"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, name), strings.ReplaceAll(string(body), "__API__", api))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range extra {
		writeFile(t, filepath.Join(root, name), strings.ReplaceAll(body, "__API__", api))
	}
	return root
}

func runUnassignedRecordTypeClassProbe(t *testing.T, root, api, call string) string {
	t.Helper()
	got := runAnonymousRouteProbe(t, loadTestIndex(t, root), api, "System.debug("+call+");")
	return describedRecordTypeID.ReplaceAllString(strings.TrimPrefix(got, "Assertion Failed: "), "<rtid>")
}

// NATIVE rows: testdata/conformance/standard_recordtype_unassigned/org.tsv
// (route anonymous-class, APIs 50.0-68.0, debug and exception channels).
// A BusinessLicenseApplication record type deployed to a Developer scratch
// org that no profile or assigned permission set grants is not the running
// user's. Anonymous Apex calling a class:
//   - explicit RecordTypeId: inserts and takes the record type's Category
//     default (License) at 50.0-66.0; INVALID_CROSS_REFERENCE_KEY on
//     RecordTypeId at 67.0 and 68.0.
//   - omitted RecordTypeId: Master, so no Category default, and the required
//     Category fails with REQUIRED_FIELD_MISSING at 50.0-68.0.
func TestStandardRecordTypeUnassignedNativeConformance(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(unassignedRecordTypeFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]map[string]string{}
	for line, row := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 6 || cols[2] != "anonymous-class" {
			t.Fatalf("invalid native row %d: %s", line+2, row)
		}
		if want[cols[1]] == nil {
			want[cols[1]] = map[string]string{}
		}
		if previous, ok := want[cols[1]][cols[0]]; ok && previous != cols[4] {
			t.Fatalf("native channels disagree for %s %s", cols[0], cols[1])
		}
		want[cols[1]][cols[0]] = cols[4]
	}
	versions := make([]string, 0, len(want))
	for api, rows := range want {
		if len(rows) != 2 {
			t.Fatalf("incomplete native cases for API %s", api)
		}
		versions = append(versions, api)
	}
	slices.Sort(versions)
	if len(versions) != 19 {
		t.Fatalf("native APIs = %v, want 50.0-68.0", versions)
	}
	for _, api := range versions {
		root := writeUnassignedRecordTypeProject(t, api, "", nil)
		for _, id := range []string{"bla_rt", "bla_nort"} {
			t.Run(api+"/"+id, func(t *testing.T) {
				if got := runUnassignedRecordTypeClassProbe(t, root, api, "BlaRtProbe."+id+"()"); got != want[api][id] {
					t.Fatalf("NATIVE standard_recordtype_unassigned/org.tsv %s %s anonymous-class:\nwant %q\nGlade %q", api, id, want[api][id], got)
				}
			})
		}
	}
}

// Boundary: an assigned permission set that grants the record type keeps
// the granted outcome (standard_recordtype_picklist_default rows): both
// inserts take Category=License at every API.
func TestStandardRecordTypeUnassignedBoundaryGranted(t *testing.T) {
	for _, api := range []string{"50.0", "66.0", "67.0", "68.0"} {
		root := writeUnassignedRecordTypeProject(t, api, "test:\n  permissionSets: [RTP]\n", nil)
		for _, id := range []string{"bla_rt", "bla_nort"} {
			if got, want := runUnassignedRecordTypeClassProbe(t, root, api, "BlaRtProbe."+id+"()"), "R5|"+id+"|Category=License"; got != want {
				t.Errorf("%s %s with RTP assigned = %q, want %q", api, id, got, want)
			}
		}
	}
}

// Boundary: other standard objects are not captured and keep their baseline.
// An ungranted Case record type is still accepted and still supplies the
// omitted default at 68.0.
func TestStandardRecordTypeUnassignedBoundaryOtherStandardObject(t *testing.T) {
	extra := map[string]string{
		"force-app/main/default/objects/Case/recordTypes/RT.recordType-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>RT</fullName><active>true</active><label>RT</label><picklistValues><picklist>Origin</picklist><values><fullName>Web</fullName><default>true</default></values><values><fullName>Phone</fullName><default>false</default></values></picklistValues></RecordType>`,
		"force-app/main/default/classes/CaseRtProbe.cls-meta.xml": `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>__API__</apiVersion><status>Active</status></ApexClass>`,
		"force-app/main/default/classes/CaseRtProbe.cls": `public class CaseRtProbe {
  public static String explicit() {
    try {
      Id rt = Schema.SObjectType.Case.getRecordTypeInfosByDeveloperName().get('RT').getRecordTypeId();
      Case c = new Case(Subject='s', RecordTypeId=rt); insert c;
      return 'Origin=' + [SELECT Origin FROM Case WHERE Id=:c.Id].Origin;
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
  public static String omitted() {
    try {
      Case c = new Case(Subject='s'); insert c;
      Case r = [SELECT Origin, RecordType.DeveloperName FROM Case WHERE Id=:c.Id];
      return 'Origin=' + r.Origin + '|rt=' + r.RecordType.DeveloperName;
    } catch (Exception e) { return 'EXC|' + e.getMessage(); }
  }
}`,
	}
	root := writeUnassignedRecordTypeProject(t, "68.0", "", extra)
	for call, want := range map[string]string{
		"CaseRtProbe.explicit()": "Origin=Web",
		"CaseRtProbe.omitted()":  "Origin=Web|rt=RT",
	} {
		if got := runUnassignedRecordTypeClassProbe(t, root, "68.0", call); got != want {
			t.Errorf("%s = %q, want merge-base %q", call, got, want)
		}
	}
}

// Boundary: a scratch definition other than Developer is not captured and
// keeps the record type's baseline availability.
func TestStandardRecordTypeUnassignedBoundaryNonDeveloperEdition(t *testing.T) {
	root := writeUnassignedRecordTypeProject(t, "68.0", "", nil)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"V","edition":"Enterprise","features":["PublicSectorAccess","RecordTypes"]}`)
	for _, id := range []string{"bla_rt", "bla_nort"} {
		if got, want := runUnassignedRecordTypeClassProbe(t, root, "68.0", "BlaRtProbe."+id+"()"), "R5|"+id+"|Category=License"; got != want {
			t.Errorf("Enterprise %s = %q, want merge-base %q", id, got, want)
		}
	}
}
