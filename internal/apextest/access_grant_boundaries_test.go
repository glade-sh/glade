package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE psg_recalculation_roles/org.tsv:2-3 and activity_assignment_expiry/org.tsv:3-5.
// The remaining component and an independent direct assignment still grant writes.
// Preserve the earlier global reads alongside access_neighbors/org.tsv:15-16.
func TestProjectGrantPrecedence(t *testing.T) {
	root := deployedProfileProject(t, "", nil, `
 static String activities(User actor) {
     String flags;
     System.runAs(actor) {
         flags = b(Task.SObjectType.getDescribe().isCreateable()) + b(Event.SObjectType.getDescribe().isCreateable());
     }
     return flags;
 }
 static void removeTask(Boolean direct) {
     User actor = mk('Minimum Access - Salesforce');
     Id groupId = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName='ActivityEditors'].Id;
     Id taskSet = [SELECT Id FROM PermissionSet WHERE Name='WriteTask'].Id;
     insert new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetGroupId=groupId,
         ExpirationDate=System.now().addDays(2));
     if (direct) insert new PermissionSetAssignment(AssigneeId=actor.Id, PermissionSetId=taskSet);
     String before = activities(actor);
     PermissionSetGroupComponent member = [SELECT Id FROM PermissionSetGroupComponent
         WHERE PermissionSetGroupId=:groupId AND PermissionSetId=:taskSet];
     delete member;
     Test.calculatePermissionSetGroup(groupId);
     System.assert(false, before + '/' + activities(actor));
 }
 @IsTest static void removed() { removeTask(false); }
 @IsTest static void independent() { removeTask(true); }
 static void sales(String profile) {
     User actor = mk(profile);
     System.runAs(actor) {
         System.assert(false, d('Asset') + '/' + d('Contract'));
     }
 }
 @IsTest static void globalRead() { sales('PermView'); }
 @IsTest static void noGrant() { sales('PermBare'); }
`)
	const main = "force-app/main/default"
	for _, dir := range []string{"permissionsets", "permissionsetgroups"} {
		copyTreePlain(t, filepath.Join("testdata/conformance/activity_assignment_expiry", main, dir), filepath.Join(root, main, dir))
	}
	for _, file := range []string{"PermView.profile-meta.xml", "PermBare.profile-meta.xml"} {
		copyTreePlain(t, filepath.Join("testdata/conformance/custom_profile_access", main, "profiles", file), filepath.Join(root, main, "profiles", file))
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		writeFile(t, filepath.Join(root, main, "classes/DpAcc.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, api))
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				compareMessages(t, deployedProfileMessages(t, root), map[string]string{
					"removed":     "11/01",
					"independent": "11/11",
					"globalRead":  "1111/1111", // No row for these writes: as Glade 0.5.4.
					"noGrant":     "0000/0000",
				})
			})
		}
	}
}

// NATIVE activity_edit_grants/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// NATIVE assigned_activity_access/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// NATIVE activity_assignment_expiry/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// NATIVE inherited_edit_dml/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// NATIVE record_access_predicates/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// NATIVE record_access_disjoint/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
func TestAccessGrantBoundaries(t *testing.T) {
	for _, family := range []string{
		"activity_edit_grants", "assigned_activity_access", "activity_assignment_expiry",
		"inherited_edit_dml",
		"record_access_predicates", "record_access_disjoint",
	} {
		dir := filepath.Join("testdata", "conformance", family)
		rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
		if len(rows) != 4 {
			t.Fatalf("%s: got %d versions", family, len(rows))
		}
		for _, row := range rows {
			api := row["api"]
			if row["compiled"] != "true" || row["class_api"] != api || row["residue"] != "n/a" {
				t.Fatalf("%s %s: invalid capture", family, api)
			}
			root := profileAccessProject(t, dir, "", api)
			if family == "inherited_edit_dml" {
				writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  hierarchyAccessObjects: [JgNO__c]\n")
			}
			for _, tier := range []string{"interpreter", "bound"} {
				t.Run(family+"/"+api+"/"+tier, func(t *testing.T) {
					defer vm.SetBoundTier(tier == "bound")()
					got := deployedProfileMessages(t, root)
					for _, observation := range strings.Split(row["outcome"], "; ") {
						method, want, ok := strings.Cut(observation, "=Fail System.AssertException: Assertion Failed: ")
						if !ok || want == "" {
							t.Fatalf("missing observation: %s", observation)
						}
						t.Run(method, func(t *testing.T) {
							if got[method] != want {
								t.Errorf("got %s\nwant %s", got[method], want)
							}
						})
					}
				})
			}
		}
	}
}

// NATIVE record_access_overflow/org.tsv:2-5 istest 50.0,62.0,67.0,68.0.
// Salesforce rejects both inline queries before it sees any bind values.
// Check the same diagnostic at execution, where Glade knows the principal.
func TestInlineRecordAccessPredicates(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "record_access_overflow")
	inline := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	dynamic := readNativeTSV(t, filepath.Join(dir, "..", "record_access_disjoint", "org.tsv"))
	if len(inline) != 4 || len(dynamic) != len(inline) {
		t.Fatal("missing filter controls")
	}
	for i, row := range inline {
		api := row["api"]
		message, ok := strings.CutPrefix(row["outcome"], row["id"]+": ")
		control, found := strings.CutPrefix(dynamic[i]["outcome"], "combinations=Fail System.AssertException: Assertion Failed: ")
		if !ok || !found || row["compiled"] != "false" || dynamic[i]["api"] != api {
			t.Fatalf("invalid capture at %s", api)
		}
		want := control + "/listFirst=" + message + "/listLast=" + message
		root := profileAccessProject(t, dir, "", api)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				compareMessages(t, deployedProfileMessages(t, root), map[string]string{"combinations": want})
			})
		}
	}
}
