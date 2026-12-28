package apextest

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

var queryErrorText = regexp.MustCompile(`System\.QueryException (?s:.)*?(sObject type '\w+' is not supported\.)[^;]*`)

// NATIVE limited_profile_baseline_access/org.tsv:106-120 R2AccCus and R2AccMin,
// R2AccStd kOrganization and kProfile. The refusal of a custom profile is of a
// user who holds no user permission. No row holds one who does: that user keeps
// the answer of Glade 0.5.4. Asset and Contract are refused to a user with a
// permission too: restricted_user_routes/more.tsv d.Asset and d.Contract, RtCus.
func TestCustomProfileRefusalNeedsNoUserPermission(t *testing.T) {
	const probes = `
 static void probe(String profile, String setName) {
     User actor = mk(profile);
     if (setName != null) insert new PermissionSetAssignment(AssigneeId=actor.Id,
         PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id);
     List<String> r = new List<String>();
     System.runAs(actor) {
         for (String kind : new List<String>{'Organization', 'Profile'}) {
             try { r.add(kind + '=' + Database.query('SELECT Id FROM ' + kind + 'MODE LIMIT 1').size()); }
             catch (Exception e) { r.add(e.getTypeName() + ' ' + e.getMessage()); }
         }
         r.add(d('Organization') + '/' + d('Holiday') + '/' + d('Asset'));
     }
     System.assert(false, String.join(r, '; '));
 }
 @IsTest static void bare() { probe('Bare', null); }
 @IsTest static void bareWithSet() { probe('Bare', 'ApiOnly'); }
 @IsTest static void profileFlag() { probe('Api', null); }
 @IsTest static void standard() { probe('Standard User', null); }
 @IsTest static void minimum() { probe('Minimum Access - Salesforce', null); }
`
	const refused = "System.QueryException sObject type 'Organization' is not supported.; System.QueryException sObject type 'Profile' is not supported.; 0000/1000/0000"
	want := map[string]string{
		"bare":        refused,
		"minimum":     refused,
		"bareWithSet": "Organization=1; Profile=1; 1000/1111/0000",
		"profileFlag": "Organization=1; Profile=1; 1000/1111/0000",
		"standard":    "Organization=1; Profile=1; 1000/1000/1111",
	}
	const main = "force-app/main/default"
	const api = "<userPermissions><enabled>true</enabled><name>ApiEnabled</name></userPermissions>"
	for _, version := range []string{"62.0", "67.0"} {
		// Below 67.0 a query asks for user mode; from 67.0 it is the default.
		mode := ""
		if version == "62.0" {
			mode = " WITH USER_MODE"
		}
		root := deployedProfileProject(t, "", nil, strings.Replace(probes, "MODE", mode, 1))
		for name, body := range map[string]string{"Bare": "", "Api": api} {
			writeFile(t, filepath.Join(root, main, "profiles", name+".profile-meta.xml"),
				`<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><custom>true</custom><userLicense>Salesforce</userLicense>`+body+`</Profile>`)
		}
		writeFile(t, filepath.Join(root, main, "permissionsets/ApiOnly.permissionset-meta.xml"),
			`<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>ApiOnly</label>`+api+`</PermissionSet>`)
		writeFile(t, filepath.Join(root, main, "classes/DpAcc.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, version))
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(version+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				got := deployedProfileMessages(t, root)
				for method, message := range got {
					// The query error has a caret before its text and advice after it.
					got[method] = queryErrorText.ReplaceAllString(message, "System.QueryException $1")
				}
				compareMessages(t, got, want)
			})
		}
	}
}
