package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The shipped defaults of an ungranted profile do not take access from a user
// who has Modify All Data or View All Data, from the profile or from a set.
// Profile files follow custom_profile_access. No row holds the principals with
// an all-data permission, so their answers are those of Glade 0.5.4. The profile
// without one (noData) keeps what the rows of such a profile close, which 0.5.4
// left open:
// NATIVE internal/apextest/testdata/conformance/access_neighbors/org.tsv:15 NbBare, Asset, Contract, Task, Event
// NATIVE internal/apextest/testdata/conformance/limited_profile_baseline_access/org.tsv:106-120 R2AccCus, Profile, Organization, Holiday
func TestProjectDefaultsKeepAllDataAccess(t *testing.T) {
	root := deployedProfileProject(t, "", nil, `
 static void probe(String profile, String setName) {
     User actor = mk(profile);
     if (setName != null) insert new PermissionSetAssignment(AssigneeId=actor.Id,
         PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id);
     List<String> r = new List<String>();
     System.runAs(actor) {
         for (String o : new List<String>{'Asset','Contract','Profile','Organization','Holiday','Task','Event','Solution','Idea','PricebookEntry','Group'}) r.add(o + '=' + d(o));
         try { Database.insert(new Asset(Name='a', AccountId=null, ContactId=null), AccessLevel.USER_MODE); r.add('asset ok'); }
         catch (Exception e) { r.add(e.getMessage().containsIgnoreCase('access') ? 'asset refused' : 'asset checked'); }
         try { List<Profile> p = [SELECT Id FROM Profile WITH USER_MODE LIMIT 1]; r.add('profile read'); }
         catch (Exception e) { r.add('profile refused'); }
     }
     System.assert(false, String.join(r, ' '));
 }
 @IsTest static void noData() { probe('PermBare', null); }
 @IsTest static void adminClone() { probe('AdminClone', null); }
 @IsTest static void viewAll() { probe('ViewClone', null); }
 @IsTest static void modifySet() { probe('PermBare', 'ModifyAll'); }
 @IsTest static void viewSet() { probe('PermBare', 'ViewAll'); }
 @IsTest static void platformModify() { probe('Standard Platform User', 'ModifyAll'); }
 @IsTest static void standardModify() { probe('Standard User', 'ModifyAll'); }
 @IsTest static void minimumModify() { probe('Minimum Access - Salesforce', 'ModifyAll'); }
 @IsTest static void minimumView() { probe('Minimum Access - Salesforce', 'ViewAll'); }
`)
	const main = "force-app/main/default"
	flags := func(names ...string) string {
		out := ""
		for _, name := range names {
			out += "<userPermissions><enabled>true</enabled><name>" + name + "</name></userPermissions>"
		}
		return out
	}
	all := flags("ModifyAllData", "ViewAllData", "ViewSetup")
	view := flags("ViewAllData", "ViewSetup")
	for name, body := range map[string]string{"AdminClone": all, "ViewClone": view} {
		writeFile(t, filepath.Join(root, main, "profiles", name+".profile-meta.xml"),
			`<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><custom>true</custom><userLicense>Salesforce</userLicense>`+body+`</Profile>`)
	}
	for name, body := range map[string]string{"ModifyAll": all, "ViewAll": view} {
		writeFile(t, filepath.Join(root, main, "permissionsets", name+".permissionset-meta.xml"),
			`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>`+name+`</label>`+body+`</PermissionSet>`)
	}
	copyTreePlain(t, filepath.Join("testdata/conformance/custom_profile_access", main, "profiles", "PermBare.profile-meta.xml"), filepath.Join(root, main, "profiles", "PermBare.profile-meta.xml"))
	want := map[string]string{
		"noData":         "Asset=0000 Contract=0000 Profile=0000 Organization=0000 Holiday=1000 Task=1000 Event=1000 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset refused profile refused",
		"adminClone":     "Asset=1111 Contract=1111 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
		"minimumModify":  "Asset=0000 Contract=0000 Profile=0000 Organization=0000 Holiday=1000 Task=1000 Event=1000 Solution=0000 Idea=0000 PricebookEntry=0000 Group=1001 asset refused profile refused",
		"minimumView":    "Asset=0000 Contract=0000 Profile=0000 Organization=0000 Holiday=1000 Task=1000 Event=1000 Solution=0000 Idea=0000 PricebookEntry=0000 Group=1001 asset refused profile refused",
		"modifySet":      "Asset=1111 Contract=1111 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
		"platformModify": "Asset=1111 Contract=0000 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
		"standardModify": "Asset=1111 Contract=1111 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
		"viewAll":        "Asset=1111 Contract=1111 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
		"viewSet":        "Asset=1111 Contract=1111 Profile=1000 Organization=1000 Holiday=1111 Task=1111 Event=1111 Solution=1111 Idea=1111 PricebookEntry=1111 Group=1111 asset checked profile read",
	}
	for _, api := range []string{"62.0", "67.0"} {
		writeFile(t, filepath.Join(root, main, "classes/DpAcc.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, api))
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				compareMessages(t, deployedProfileMessages(t, root), want)
			})
		}
	}
}
