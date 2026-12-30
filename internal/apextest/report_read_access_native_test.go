package apextest

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

const reportReadAccessUser = "acc2@example.invalid"

// A report is refused to a user without read on its object, also its
// description, and leaves out the column of a field that the user may not read.
// It lists what the user can open. A gaps.tsv would hold each part of an answer
// that differs, with the exact text of both sides.
//
// NATIVE report_read_access/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestReportReadAccessNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/report_read_access"
	type part struct{ id, state, name, api string }
	native := map[string]map[part]string{}
	add := func(into map[part]string, id, state, api, outcome string) {
		text, observed := strings.CutPrefix(strings.TrimSpace(outcome), "OBS ")
		if !observed {
			into[part{id, state, "", api}] = text
			return
		}
		for piece := range strings.SplitSeq(text, " | ") {
			name, answer, _ := strings.Cut(piece, "=")
			if before, refusal, found := strings.Cut(piece, " start "); found {
				name, answer = before+" start", refusal
			}
			into[part{id, state, name, api}] = answer
		}
	}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,state,route,compiled,success,outcome") {
		if native[row[1]] == nil {
			native[row[1]] = map[part]string{}
		}
		add(native[row[1]], row[0], row[2], row[1], row[6])
	}
	gaps := map[part][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,state,part,apis,native,glade") {
			for api := range strings.FieldsSeq(row[3]) {
				gaps[part{row[0], row[1], row[2], api}] = [2]string{row[4], row[5]}
			}
		}
	}
	runConformanceAPIVersions(t, slices.Sorted(maps.Keys(native)), func(t *testing.T, api string) {
		index := loadTestIndex(t, reportReadAccessProject(t, dir, api))
		glade := map[part]string{}
		today := ""
		{
			org := orgFromIndex(index)
			program, err := vm.CompileAnonymousWithOptions("System.debug(String.valueOf(Date.today()));", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).execute(program)
			if err != nil || len(result.Debug) != 1 {
				t.Fatal(result.Debug, err)
			}
			today = result.Debug[0]
		}
		cases := map[[2]string]bool{}
		for key := range native[api] {
			cases[[2]string{key.id, key.state}] = true
		}
		for one := range cases {
			org := orgFromIndex(index)
			org.APIVersion = api
			seedReportReadAccess(t, &org, one[1], today)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(one[0]+"();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program, func(machine *vm.VM) {
				machine.EnableTestContext()
				machine.SetTestSeeAllData(true)
			})
			outcome := "passed"
			var failed *vm.RuntimeError
			if errors.As(err, &failed) {
				name := failed.Type
				if !strings.Contains(name, ".") {
					name = "System." + name
				}
				outcome = strings.TrimPrefix(name+": "+failed.ExceptionMessage(), "System.AssertException: Assertion Failed: ")
			} else if err != nil {
				outcome = err.Error()
			}
			add(glade, one[0], one[1], api, outcome)
		}
		keys := maps.Clone(native[api])
		maps.Copy(keys, glade)
		for key := range gaps { // Also a listed part that no side answers.
			if key.api == api {
				keys[key] = ""
			}
		}
		for key := range keys {
			want, asked := native[api][key]
			got, answered := glade[key]
			if !asked {
				want = "(no answer)"
			}
			if !answered {
				got = "(no answer)"
			}
			gap, listed := gaps[key]
			switch {
			case listed && want == got:
				t.Errorf("%v: listed in gaps.tsv and answers like Salesforce: %q", key, got)
			case listed && gap != [2]string{want, got}, !listed && want != got:
				t.Errorf("DIFFERS\t%s\t%s\t%s\t%s\t%s\t%s", key.id, key.state, key.name, api, strconv.Quote(want), strconv.Quote(got))
			}
		}
	})
}

// reportReadAccessProject makes the methods of the captured test class callable
// for each profile. Glade knows a folder shared with a user only, so the user of
// the reports takes the place of all internal users.
func reportReadAccessProject(t *testing.T, dir, api string) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(filepath.Join(dir, "force-app"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		text := string(body)
		switch {
		case strings.HasSuffix(path, ".cls"):
			text = strings.ReplaceAll(strings.Replace(text, "@IsTest(SeeAllData=true) private class", "public class", 1), "@IsTest static", "public static")
			writeFile(t, filepath.Join(root, rel+"-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		case strings.HasSuffix(path, ".reportFolder-meta.xml"):
			text = strings.NewReplacer("AllInternalUsers", reportReadAccessUser, "<sharedToType>Group<", "<sharedToType>User<").Replace(text)
		}
		writeFile(t, filepath.Join(root, rel), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	return root
}

// seedReportReadAccess adds the user of a state and the records of RUN-FACTS.txt.
// today is the date of the clock that the test runs with.
func seedReportReadAccess(t *testing.T, org *storage.OrgState, state, today string) {
	t.Helper()
	const user, admin = storage.ID("005000000000902"), storage.ID(storage.DefaultUserID)
	put := func(object string, id, owner storage.ID, fields map[string]storage.Value) {
		storage.EnsureStandardObject(org, object)
		table := org.Objects[object]
		table.PutRecord(id, storage.Record{ID: id, Object: object, Fields: fields, System: storage.SystemFields{
			OwnerID: owner, CreatedByID: admin, CreatedDate: "2026-12-28T12:00:00Z",
		}})
		org.Objects[object] = table
	}
	text := storage.StringValue
	fields := map[string]storage.Value{
		"Alias": text("acc2"), "LastName": text("Acc2"), "Username": text(reportReadAccessUser), "UserType": text("Standard"), "IsActive": storage.BooleanValue(true),
		"TimeZoneSidKey": text("America/Los_Angeles"), "LocaleSidKey": text("en_US"), "LanguageLocaleKey": text("en_US"),
	}
	profile := state
	if strings.HasPrefix(state, "Standard User with a role") {
		profile = "Standard User"
		const role = storage.ID("00E000000000901")
		put("UserRole", role, "", map[string]storage.Value{"Name": text("AccRole"), "DeveloperName": text("AccRole"),
			"ContactAccessForAccountOwner": text("None"), "OpportunityAccessForAccountOwner": text("None"), "CaseAccessForAccountOwner": text("None")})
		fields["UserRoleId"] = storage.IDValue(role)
	}
	for id, record := range org.Objects["Profile"].Records {
		if storage.ProfileName(record) == profile {
			fields["ProfileId"] = storage.IDValue(id)
		}
	}
	if fields["ProfileId"].ID == "" {
		t.Fatalf("no profile %s", profile)
	}
	put("User", user, "", fields)
	accounts := map[string]storage.ID{}
	for i, row := range []struct {
		name, number string
		owner        storage.ID
	}{{"Mine", "N1", user}, {"Theirs", "N2", admin}, {"Alone", "", admin}, {"Far", "", admin}, {"Open", "", admin}, {"Lender", "", admin}} {
		id := storage.ID("00100000000090" + strconv.Itoa(i))
		accounts[row.name] = id
		fields := map[string]storage.Value{"Name": text(row.name)}
		if row.number != "" {
			fields["AccountNumber"] = text(row.number)
		}
		put("Account", id, row.owner, fields)
	}
	contacts := map[string]storage.ID{}
	for i, row := range []struct {
		name, account string
		owner         storage.ID
	}{{"Own", "Mine", user}, {"Private", "Mine", admin}, {"Shared", "Mine", admin}, {"Elsewhere", "Theirs", user}, {"NoAccount", "", user}, {"HidF", "Far", admin}, {"HidO", "Open", admin}, {"Lent", "Lender", admin}} {
		id := storage.ID("00300000000090" + strconv.Itoa(i))
		contacts[row.name] = id
		fields := map[string]storage.Value{"LastName": text(row.name)}
		if row.account != "" {
			fields["AccountId"] = storage.IDValue(accounts[row.account])
		}
		put("Contact", id, row.owner, fields)
	}
	for i, name := range []string{"Shared", "Lent"} {
		put("ContactShare", storage.ID("03s00000000090"+strconv.Itoa(i)), "", map[string]storage.Value{
			"ContactId": storage.IDValue(contacts[name]), "UserOrGroupId": storage.IDValue(user), "ContactAccessLevel": text("Read"), "RowCause": text("Manual")})
	}
	put("AccountShare", "00r000000000901", "", map[string]storage.Value{
		"AccountId": storage.IDValue(accounts["Open"]), "UserOrGroupId": storage.IDValue(user), "AccountAccessLevel": text("Read"),
		"OpportunityAccessLevel": text("None"), "ContactAccessLevel": text("None"), "RowCause": text("Manual")})
	// The Opportunity report takes the current quarter.
	for i, owner := range []storage.ID{user, admin} {
		put("Opportunity", storage.ID("00600000000090"+strconv.Itoa(i)), owner, map[string]storage.Value{
			"Name": text([]string{"OwnOpp", "PrivateOpp"}[i]), "Amount": storage.DecimalValue(strconv.Itoa(i + 1)), "StageName": text("Prospecting"), "CloseDate": storage.DateValue(today)})
	}
}
