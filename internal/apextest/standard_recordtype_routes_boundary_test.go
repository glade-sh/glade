package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The unavailable-record-type rule is pinned only where
// standard_recordtype_routes/org.tsv and standard_recordtype_unassigned/org.tsv
// have rows: APIs 50.0-68.0, a Developer scratch definition with the
// RecordTypes feature, no deployed profile, and Apex insert, update and
// describe. These boundary tests hold each uncaptured input from the review at
// its merge-base outcome.

const recordTypeBoundaryDescribe = "System.debug('available=' + Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('RT').isAvailable());"

func readRecordTypeRouteFile(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(recordTypeRoutesFixture, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

// Boundary: API 49.0 is below the captured range (the earliest NATIVE row is
// toplevel_bla_rt standard_recordtype_routes/org.tsv:2 anonymous 50.0), so the
// record type stays available for top-level anonymous code sent at 49.0. A
// class or test saved at 49.0 runs at 50.0 (docs/RELEASE_POLICY.md) and gets no
// Category default from it.
func TestStandardRecordTypeBoundaryAPI49(t *testing.T) {
	const api = "49.0"
	index := loadTestIndex(t, recordTypeRouteProject(t, api))
	for name, c := range map[string]struct{ source, want string }{
		"topExplicit":  {readRecordTypeRouteFile(t, "toplevel_bla_rt.apex"), "R5|bla_rt|Category=License"},
		"topOmitted":   {readRecordTypeRouteFile(t, "toplevel_bla_nort.apex"), "R5|bla_nort|Category=License"},
		"savedOmitted": {"System.debug(BlaRtProbe.bla_nort());", "R5|bla_nort|EXC|Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Category]: [Category]"},
		"describe":     {recordTypeBoundaryDescribe, "available=true"},
		"update":       {readRecordTypeRouteFile(t, "toplevel_update.apex"), "R5|update|insertedRtIsNull=false|update=OK|rtIsRT=true|Category=License|formula=[RT]"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, index, api, c.source)); got != c.want {
				t.Errorf("API 49.0 %s = %q, want %q", name, got, c.want)
			}
		})
	}
	for method, want := range map[string]string{
		"istest_bla_rt":   "R5|bla_rt|Category=License",
		"istest_bla_nort": "R5|bla_nort|EXC|Insert failed. First exception on row 0; first error: REQUIRED_FIELD_MISSING, Required fields are missing: [Category]: [Category]",
	} {
		if got := scrubRecordTypeRouteOutcome(runIsTestRouteProbe(t, index, "BlaRtRouteTest", method)); got != want {
			t.Errorf("API 49.0 %s = %q, want %q", method, got, want)
		}
	}
}

// Boundary: upsert is not captured and keeps the merge-base default record
// type at 68.0 (the captured insert at NATIVE toplevel_bla_nort
// standard_recordtype_routes/org.tsv:39 anonymous 68.0 fails instead).
func TestStandardRecordTypeBoundaryUpsert(t *testing.T) {
	const api = "68.0"
	source := strings.Replace(readRecordTypeRouteFile(t, "toplevel_bla_nort.apex"), "insert b;", "upsert b;", 1)
	if !strings.Contains(source, "upsert b;") {
		t.Fatal("fixture source has no insert b;")
	}
	got := scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, loadTestIndex(t, writeUnassignedRecordTypeProject(t, api, "", nil)), api, source))
	if want := "R5|bla_nort|Category=License"; got != want {
		t.Errorf("upsert = %q, want merge-base %q", got, want)
	}
}

// Boundary: org shapes other than the captured one (Developer edition,
// RecordTypes feature, no deployed profile) keep the merge-base outcome at
// 68.0. A profile that hides the record type keeps the merge-base profile
// rule; a profile that shows it, another edition, or a scratch definition
// without RecordTypes leaves the record type available.
func TestStandardRecordTypeBoundaryOrgShapes(t *testing.T) {
	const (
		api     = "68.0"
		admin   = "force-app/main/default/profiles/Admin.profile-meta.xml"
		invalid = "EXC|Insert failed. First exception on row 0; first error: INVALID_CROSS_REFERENCE_KEY, Record Type ID: this ID value isn't valid for the user: <rtid>: [RecordTypeId]"
	)
	hidden := "available=false;R5|bla_nort|" + invalid + ";R5|bla_rt|" + invalid
	visible := "available=true;R5|bla_nort|Category=License;R5|bla_rt|Category=License"
	for _, c := range []struct{ name, edition, features, profileVisible, want string }{
		{"EnterpriseHidden", "Enterprise", `["PublicSectorAccess","RecordTypes"]`, "false", hidden},
		{"EnterprisePlain", "Enterprise", `["PublicSectorAccess","RecordTypes"]`, "", visible},
		{"DeveloperHidden", "Developer", `["PublicSectorAccess","RecordTypes"]`, "false", hidden},
		{"DeveloperAdminVisible", "Developer", `["PublicSectorAccess","RecordTypes"]`, "true", visible},
		{"NoRecordTypesFeature", "Developer", `["PublicSectorAccess"]`, "", visible},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := writeUnassignedRecordTypeProject(t, api, "", nil)
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"orgName":"V","edition":"`+c.edition+`","features":`+c.features+`}`)
			if c.profileVisible != "" {
				writeFile(t, filepath.Join(root, admin), `<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><recordTypeVisibilities><recordType>BusinessLicenseApplication.RT</recordType><visible>`+c.profileVisible+`</visible><default>false</default></recordTypeVisibilities></Profile>`)
			}
			index := loadTestIndex(t, root)
			got := make([]string, 0, 3)
			for _, source := range []string{recordTypeBoundaryDescribe, "System.debug(BlaRtProbe.bla_nort());", "System.debug(BlaRtProbe.bla_rt());"} {
				got = append(got, scrubRecordTypeRouteOutcome(runAnonymousRouteProbe(t, index, api, source)))
			}
			if joined := strings.Join(got, ";"); joined != c.want {
				t.Errorf("%s:\ngot  %q\nwant merge-base %q", c.name, joined, c.want)
			}
		})
	}
}
