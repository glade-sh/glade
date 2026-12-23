package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// A minimal anonymous form of psa_loaded_anon. It assigns no set, so the
// first row error is the one the capture reports for its null row.
const permissionSetAssignmentLoadedAnonymousSource = `
String tag = 'Anon';
PermissionSetAssignment a = (PermissionSetAssignment) PermissionSetAssignment.SObjectType.newSObject(null, true);
a.AssigneeId = UserInfo.getUserId();
String outcome;
try { insert new List<PermissionSetAssignment>{a}; outcome = 'ok'; } catch (DmlException e) { outcome = e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ',') + ':' + e.getDmlMessage(0); }
SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
g.put('DeveloperName', 'SyntheticGroup' + tag);
g.put('MasterLabel', 'SyntheticGroup' + tag);
String groupOutcome;
try { insert g; groupOutcome = 'ok'; } catch (DmlException e) { groupOutcome = e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ',') + ':' + e.getDmlMessage(0); }
PermissionSet p = new PermissionSet(Name = 'SyntheticSet' + tag, Label = 'SyntheticSet' + tag);
insert p;
Database.SaveResult renamed = Database.update(new PermissionSet(Id = p.Id, Name = 'zz null probe'), false);
String nameOutcome = renamed.isSuccess() ? 'ok' : String.valueOf(renamed.getErrors()[0].getStatusCode()) + ':' + renamed.getErrors()[0].getMessage();
System.debug('OBS psa=' + outcome + '|psg=' + groupOutcome + '|name=' + nameOutcome);
`

// NATIVE psa-loaded-anon internal/apextest/testdata/conformance/permission_set_assignment_loaded/org.tsv:7-11 anonymous 50.0,62.0,66.0,67.0,68.0
// Anonymous Apex does not check the loaded fields at any captured API. The
// API name rule applies there too.
func TestPermissionSetAssignmentLoadedAnonymousNative(t *testing.T) {
	file, err := os.Open(filepath.Join(permissionSetAssignmentLoadedFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	count := regexp.MustCompile(`^OBS psa=\d+:`)
	seen := 0
	for _, row := range rows[1:] {
		if row[0] != "psa_loaded_anon" {
			continue
		}
		seen++
		api := row[1]
		want := count.ReplaceAllString(strings.ReplaceAll(strings.TrimSpace(row[5]), "&#124;", "|"), "OBS psa=")
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			machine.SetToolingExecuteAnonymous(true)
			program, err := vm.CompileAnonymousWithOptions(permissionSetAssignmentLoadedAnonymousSource, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			var got string
			for _, line := range result.Debug {
				if i := strings.Index(line, "OBS psa="); i >= 0 {
					got = line[i:]
				}
			}
			if got != want {
				t.Fatalf("\n got    %q\n native %q", got, want)
			}
		})
	}
	if seen != 5 {
		t.Fatalf("expected 5 anonymous native rows, got %d", seen)
	}
}

const permissionSetLoadedBoundaryUtil = `
public class SyntheticPsUtil {
    public static Boolean armed = false;
    public static String trig;
    public static String thrown(List<SObject> rows) {
        try { insert rows; return 'ok'; } catch (DmlException e) { return e.getDmlType(0) + ':' + String.join(e.getDmlFieldNames(0), ','); }
    }
    public static String result(Database.SaveResult r) {
        return r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + ':' + String.join(r.getErrors()[0].getFields(), ',');
    }
    public static SObject loadedGroup(String tag) {
        SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
        g.put('DeveloperName', 'SyntheticGroup' + tag);
        g.put('MasterLabel', 'SyntheticGroup' + tag);
        return g;
    }
    public static SObject loadedAssignment() {
        SObject a = PermissionSetAssignment.SObjectType.newSObject(null, true);
        a.put('AssigneeId', UserInfo.getUserId());
        return a;
    }
    public static String both(String tag) {
        return 'psg=' + thrown(new List<SObject>{loadedGroup(tag)}) + '|psa=' + thrown(new List<SObject>{loadedAssignment()});
    }
}`

const permissionSetLoadedBoundaryTest = `
@IsTest private class SyntheticLoadedBoundaryTest {
    @IsTest static void sameUser() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) { out = SyntheticPsUtil.both('S'); }
        System.debug('OBS|sameUser|' + out);
    }
    @IsTest static void otherUser() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User u = new User(Alias = 'synadm', Email = 'synthetic.admin@example.com', EmailEncodingKey = 'UTF-8',
            LastName = 'Synthetic', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', UserName = 'synthetic.admin.boundary@example.com');
        insert u;
        String out;
        System.runAs(u) { out = SyntheticPsUtil.both('O'); }
        System.debug('OBS|otherUser|' + out);
    }
    @IsTest static void nestedRunAs() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.runAs(new User(Id = UserInfo.getUserId())) { out = SyntheticPsUtil.both('N'); }
        }
        System.debug('OBS|nestedRunAs|' + out);
    }
    @IsTest static void triggerOrigin() {
        SyntheticPsUtil.armed = true;
        update new User(Id = UserInfo.getUserId(), Title = 'SyntheticTrigger');
        System.debug('OBS|triggerOrigin|' + SyntheticPsUtil.trig);
    }
}`

const permissionSetLoadedBoundaryTrigger = `
trigger SyntheticPsUserTrigger on User (after update) {
    if (SyntheticPsUtil.armed) {
        SyntheticPsUtil.armed = false;
        // The DML runs in the trigger body, as in the captured probe.
        List<Database.SaveResult> g = Database.insert(new List<SObject>{SyntheticPsUtil.loadedGroup('T')}, false);
        List<Database.SaveResult> a = Database.insert(new List<SObject>{SyntheticPsUtil.loadedAssignment()}, false);
        SyntheticPsUtil.trig = 'psg=' + SyntheticPsUtil.result(g[0]) + '|psa=' + SyntheticPsUtil.result(a[0]);
    }
}`

// The loaded-field insert check beyond the plain saved test follows the
// captured routes only.
//
// NATIVE psa-loaded-runas internal/apextest/testdata/conformance/permission_set_loaded_routes/org.tsv:10-11 istest 67.0,68.0
// NATIVE psa-loaded-trigger internal/apextest/testdata/conformance/permission_set_loaded_routes/org.tsv:12-13 istest 62.0,68.0
// NATIVE psa-loaded-runas-edges internal/apextest/testdata/conformance/permission_set_loaded_route_edges/org.tsv:7,9 istest 66.0,68.0
// NATIVE psa-loaded-trigger-edges internal/apextest/testdata/conformance/permission_set_loaded_route_edges/org.tsv:7-9 istest 66.0,67.0,68.0
// NATIVE psa-loaded-runas-other-admin internal/apextest/testdata/conformance/permission_set_loaded_route_other_admin/org.tsv:2 istest 67.0
//
// Native cells: same-user runAs at 66.0, 67.0 and 68.0, runAs as another
// administrator at 67.0 and 68.0, and the trigger at 66.0, 67.0 and 68.0. Cells with
// no row pin the merge-base result: runAs as another administrator at 66.0,
// a nested runAs, and a runAs relay through a helper at another source API.
func TestPermissionSetLoadedRouteBoundaries(t *testing.T) {
	const (
		rejected  = "psg=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:Status|psa=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:IsRevoked,IsActive"
		mergeBase = "psg=ok|psa=INVALID_CROSS_REFERENCE_KEY:"
	)
	files := map[string]string{
		"classes/SyntheticPsUtil.cls":             permissionSetLoadedBoundaryUtil,
		"classes/SyntheticLoadedBoundaryTest.cls": permissionSetLoadedBoundaryTest,
		"triggers/SyntheticPsUserTrigger.trigger": permissionSetLoadedBoundaryTrigger,
	}
	for _, tc := range []struct {
		name string
		api  string
		apis map[string]string
		want map[string]string
	}{
		{name: "68.0", api: "68.0", want: map[string]string{"sameUser": rejected, "otherUser": rejected, "nestedRunAs": mergeBase, "triggerOrigin": rejected}},
		{name: "67.0", api: "67.0", want: map[string]string{"sameUser": rejected, "otherUser": rejected, "triggerOrigin": rejected}},
		{name: "66.0", api: "66.0", want: map[string]string{"sameUser": mergeBase, "otherUser": mergeBase, "triggerOrigin": mergeBase}},
		{name: "relay 68.0 to 62.0", api: "68.0", apis: map[string]string{"classes/SyntheticPsUtil.cls": "62.0"},
			want: map[string]string{"sameUser": mergeBase}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, debug := runPermissionSetProject(t, tc.api, files, tc.apis, []string{"SyntheticLoadedBoundaryTest"})
			for method, want := range tc.want {
				key := "SyntheticLoadedBoundaryTest." + method
				got, ok := permissionSetObservation(debug[key], method)
				if !ok {
					t.Errorf("%s: no observation (status %s, debug %q)", method, status[key], debug[key])
					continue
				}
				if got != want {
					t.Errorf("%s:\n got  %q\n want %q", method, got, want)
				}
			}
		})
	}
}
