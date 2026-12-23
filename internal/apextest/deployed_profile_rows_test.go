package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// deployedProfileProject writes a project whose class DpAcc reports what the
// test methods m0 (Standard User) and m1 (Marketing User) see, and the methods
// of extra.
func deployedProfileProject(t *testing.T, namespace string, profiles map[string]string, extra string) string {
	t.Helper()
	root := t.TempDir()
	main := filepath.Join(root, "force-app", "main", "default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"namespace":%q,"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`, namespace))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(main, "objects/Account/fields/Tag__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Tag__c</fullName><label>Tag</label><length>20</length><type>Text</type></CustomField>`)
	for file, objects := range profiles {
		var body strings.Builder
		for _, entry := range strings.Fields(objects) {
			object, flags, _ := strings.Cut(entry, "=")
			fmt.Fprintf(&body, "<objectPermissions><allowCreate>%t</allowCreate><allowDelete>%t</allowDelete><allowEdit>%t</allowEdit><allowRead>%t</allowRead><modifyAllRecords>false</modifyAllRecords><object>%s</object><viewAllRecords>false</viewAllRecords></objectPermissions>",
				flags[1] == '1', flags[3] == '1', flags[2] == '1', flags[0] == '1', object)
		}
		writeFile(t, filepath.Join(main, "profiles", file+".profile-meta.xml"),
			`<Profile xmlns="http://soap.sforce.com/2006/04/metadata"><custom>false</custom>`+body.String()+`<userLicense>Salesforce</userLicense></Profile>`)
	}
	writeFile(t, filepath.Join(main, "classes/DpAcc.cls-meta.xml"), fmt.Sprintf(nullOrderMeta, "62.0"))
	writeFile(t, filepath.Join(main, "classes/DpAcc.cls"), `@IsTest private class DpAcc {
 static Integer n=0;
 static String b(Boolean v){ return v==true?'1':'0'; }
 static User mk(String p){ n++; User u=new User(Alias='d'+n,Email='d@example.invalid',EmailEncodingKey='UTF-8',LastName='D',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='d'+n+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); insert u; return u; }
 static User me(){ return [SELECT Id FROM User WHERE Id=:UserInfo.getUserId()]; }
 static String d(String o){ Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(o).getDescribe(); return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable()); }
 static String campaign(User u){ String s; System.runAs(u){ s=b(Campaign.SObjectType.getDescribe().isCreateable()); try{ insert as user new Campaign(Name='c'); s+=' ok'; }catch(Exception e){ s+=' refused'; } } return s; }
 static void go(String p){ User u=mk(p); List<String> r=new List<String>(); List<String> names=new List<String>{'Account','Campaign','Contact','Product2'};
  for(String o:names){ List<ObjectPermissions> rows=[SELECT PermissionsRead,PermissionsCreate,PermissionsEdit,PermissionsDelete FROM ObjectPermissions WHERE Parent.Profile.Name=:p AND Parent.IsOwnedByProfile=true AND SobjectType=:o]; String s=o+' rows='+rows.size(); if(rows.size()==1){ ObjectPermissions one=[SELECT PermissionsRead,PermissionsCreate,PermissionsEdit,PermissionsDelete FROM ObjectPermissions WHERE Parent.Profile.Name=:p AND Parent.IsOwnedByProfile=true AND SobjectType=:o]; s+=':'+b(one.PermissionsRead)+b(one.PermissionsCreate)+b(one.PermissionsEdit)+b(one.PermissionsDelete); } System.runAs(u){ s+=' '+d(o); } r.add(s); }
  System.runAs(u){ try{ insert as user new Account(Name='x'); r.add('insert ok'); }catch(Exception e){ r.add('insert refused'); } }
  System.assert(false,String.join(r,'\n')); }
 `+extra+`
}`)
	return root
}

// deployedProfileMessages runs every test of the project and returns what each
// method reported.
func deployedProfileMessages(t *testing.T, root string) map[string]string {
	t.Helper()
	messages := map[string]string{}
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 2}).Suites {
		for _, result := range suite.Cases {
			if result.Problem == nil {
				t.Fatalf("%s reported nothing", result.MethodName)
			}
			messages[result.MethodName] = strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
		}
	}
	return messages
}

func compareMessages(t *testing.T, got, want map[string]string) {
	t.Helper()
	for method, message := range want {
		if got[method] != message {
			t.Errorf("%s:\n%s\nwant\n%s", method, got[method], message)
		}
	}
}

// A deployed Standard User and Marketing User file that allows, narrows and
// denies objects leaves one row, or none, for each profile and object, and
// every run gives the same access. The rule is the one of
// deployed_profile_object_access/org.tsv.
func TestDeployedProfileRowsReplaceStockRows(t *testing.T) {
	const methods = `@IsTest static void m0() { go('Standard User'); } @IsTest static void m1() { go('Marketing User'); }`
	for _, tc := range []struct {
		name, namespace, standard, marketing string
		want                                 map[string]string
	}{
		{"mixed", "", "Account=1000 Contact=1110 Product2=0000 Campaign=1111", "Account=0000 Contact=1111 Product2=1110 Campaign=1000", map[string]string{
			"m0": "Account rows=1:1000 1000\nCampaign rows=1:1111 1000\nContact rows=1:1110 1110\nProduct2 rows=0 0000\ninsert refused",
			"m1": "Account rows=0 0000\nCampaign rows=1:1000 1000\nContact rows=1:1111 1111\nProduct2 rows=1:1110 1110\ninsert refused",
		}},
		{"crossed", "", "Account=0000 Contact=0000 Product2=1111 Campaign=0000", "Account=1110 Contact=0000 Product2=1000 Campaign=0000", map[string]string{
			"m0": "Account rows=0 0000\nCampaign rows=0 0000\nContact rows=0 0000\nProduct2 rows=1:1111 1111\ninsert refused",
			"m1": "Account rows=1:1110 1110\nCampaign rows=0 0000\nContact rows=0 0000\nProduct2 rows=1:1000 1000\ninsert ok",
		}},
		// No capture covers a deployed stock profile in a project with a
		// namespace: the objects both files list answer as in Glade 0.4.3. An
		// object the file leaves out follows the captured rows of the profile
		// without a file, so its access can differ from Glade 0.4.3.
		{"namespace", "myns", "Account=1000 Contact=1110 Product2=0000 Campaign=1111", "Account=0000 Contact=1111 Product2=1110 Campaign=1000", map[string]string{
			"m0": "Account rows=1:1111 1111\nCampaign rows=1:1000 1000\nContact rows=1:1111 1111\nProduct2 rows=1:1000 1000\ninsert ok",
			"m1": "Account rows=1:1111 1111\nCampaign rows=1:1000 1000\nContact rows=1:1111 1111\nProduct2 rows=1:1110 1110\ninsert ok",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := deployedProfileProject(t, tc.namespace, map[string]string{"Standard": tc.standard, "MarketingProfile": tc.marketing}, methods)
			for range 20 {
				compareMessages(t, deployedProfileMessages(t, root), tc.want)
				if t.Failed() {
					return
				}
			}
		})
	}
}

// NATIVE PfSelf and PfObj m shipped_profile_access/org.tsv istest 50.0-68.0: a
// Campaign needs the Marketing User flag, which the org's first user has. The
// flag counts as it is stored when the check runs. In a project with a
// namespace the first user has it only once a test writes it.
func TestCampaignFollowsTheStoredMarketingFlag(t *testing.T) {
	const methods = `
 @IsTest static void first() { System.assert(false,campaign(me())); }
 @IsTest static void written() { User u=me(); u.UserPermissionsMarketingUser=true; update u; System.assert(false,campaign(me())); }
 @IsTest static void cleared() { User u=me(); u.UserPermissionsMarketingUser=false; update u; System.assert(false,campaign(me())); }
 @IsTest static void touched() { User u=me(); u.Title='t'; update u; System.assert(false,campaign(me())); }
 @IsTest static void other() { User u=mk('Marketing User'); String s=campaign(u); u.UserPermissionsMarketingUser=true; update u; System.assert(false,s+'; '+campaign(u)); }
 @IsTest static void within() { User u=mk('System Administrator'); String s=''; System.runAs(u){ s=b(Campaign.SObjectType.getDescribe().isCreateable()); u.UserPermissionsMarketingUser=true; update u; s+=b(Campaign.SObjectType.getDescribe().isCreateable()); insert as system new Campaign(Name='s'); } System.assert(false,s); }`
	for namespace, want := range map[string]map[string]string{
		"":     {"first": "1 ok", "written": "1 ok", "cleared": "0 refused", "touched": "1 ok", "other": "0 refused; 1 ok", "within": "01"},
		"myns": {"first": "0 refused", "written": "1 ok", "cleared": "0 refused", "touched": "0 refused", "other": "0 refused; 1 ok", "within": "01"},
	} {
		t.Run("namespace "+namespace, func(t *testing.T) {
			t.Parallel()
			compareMessages(t, deployedProfileMessages(t, deployedProfileProject(t, namespace, nil, methods)), want)
		})
	}
}
