package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func runSharingCheck(t *testing.T, body string) {
	t.Helper()
	runSharingSetup(t, "", body)
}

func runSharingSetup(t *testing.T, setup, body string) {
	t.Helper()
	runSharingProgram(t, nil, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() { JsKit.setup(); `+setup+` }
 @IsTest static void checkRows() {
 User actor = JsKit.u();
 System.runAs(actor) { verify(); }
 }
 static void verify() {`+body+`}
 }`)
}

func runSharingProgram(t *testing.T, configure func(string), source string) {
	t.Helper()
	for _, api := range []string{"62.0", "68.0"} {
		project := sharingProbeProject(t, filepath.Join("testdata", "conformance", "job_sharing"), api)
		base := filepath.Join(project, "force-app", "main", "default", "classes", "SharingCheck.cls")
		if configure != nil {
			configure(project)
		}
		writeFile(t, base, source)
		writeFile(t, base+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		index := loadTestIndex(t, project)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				report := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"SharingCheck"}})
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							t.Error(c.Problem.Message)
						}
					}
				}
				if summary := report.Summary(); summary.Total != 1 || summary.Passed != 1 {
					t.Fatalf("sharing check: %+v", summary)
				}
			})
		}
	}
}

// NATIVE job_sharing/org.tsv:317,321 ikid, ikidr, ikido, ilook and ishr.
// Partial saves keep the positions and Ids of the rows that succeeded.
func TestInsertSharingPartialRows(t *testing.T) {
	runSharingCheck(t, `
 Id hidden = JsKit.id('JsP__c','adm1');
 Id readable = JsKit.id('JsP__c','read');
 Id editable = JsKit.id('JsP__c','edit');
 Id own = JsKit.id('JsP__c','own1');
 String denied = 'INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY';
 List<JsC__c> kids = new List<JsC__c>{
 new JsC__c(Name='mine', P__c=own), new JsC__c(Name='hidden', P__c=hidden),
 new JsC__c(Name='read', P__c=readable), new JsC__c(Name='edit', P__c=editable)};
 List<Database.SaveResult> saves = Database.insert(kids,false);
 System.assertEquals(4,saves.size());
 System.assertEquals('ok', JsKit.sr(saves[0]));
 System.assertEquals(denied, JsKit.sr(saves[1]));
 System.assertEquals(denied, JsKit.sr(saves[2]));
 System.assertEquals('ok', JsKit.sr(saves[3]));
 System.assertEquals(null,kids[1].Id);
 System.assertEquals(null,kids[2].Id);
 System.assertEquals(saves[3].getId(),kids[3].Id);
 SObject lookup = new JsL__c(Name='hidden');
 lookup.put('P__c',hidden);
 saves = Database.insert(new List<SObject>{lookup,new JsL__c(Name='read',P__c=readable),
 new JsL__c(Name='empty',P__c=null),new JsL__c(Name='omitted')},false,AccessLevel.SYSTEM_MODE);
 System.assertEquals(denied,JsKit.sr(saves[0]));
 for (Integer i=1;i<4;i++) System.assertEquals('ok',JsKit.sr(saves[i]));
 System.assertEquals(denied,JsKit.sr(Database.insert(new JsP__Share(
 ParentId=hidden,UserOrGroupId=UserInfo.getUserId(),AccessLevel='Edit'),false)));
 try {
 insert new List<JsC__c>{new JsC__c(Name='rollback',P__c=own),new JsC__c(Name='bad',P__c=hidden)};
 System.assert(false);
 } catch (DmlException e) { System.assertEquals(denied,String.valueOf(e.getDmlType(0))); }
 System.assertEquals(0,[SELECT COUNT() FROM JsC__c WHERE Name='rollback']);
 `)
}

// NATIVE w24-moment/org-w1.tsv:344. The caller resumes after the role
// change with a User instance that still names its original role.
func TestSharingRoleChangeInNestedRunAs(t *testing.T) {
	runSharingProgram(t, func(project string) {
		roles := filepath.Join("force-app", "main", "default", "roles")
		copyTreePlain(t, filepath.Join("testdata", "conformance", "sharing_grants", "project", roles), filepath.Join(project, roles))
		writeFile(t, filepath.Join(project, "glade.yml"), "org:\n  hierarchyAccessObjects: [JsP__c]\n")
	}, `@IsTest private with sharing class SharingCheck {
 @TestSetup static void setup() { JsKit.setup(); }
 @IsTest static void checkRows() {
 User admin = [SELECT Id FROM User WHERE Id=:UserInfo.getUserId()];
 Id actorId = JsKit.u().Id;
 Id top = [SELECT Id FROM UserRole WHERE DeveloperName='JgTop'].Id;
 Id low = [SELECT Id FROM UserRole WHERE DeveloperName='JgLow'].Id;
 Id other = [SELECT Id FROM UserRole WHERE DeveloperName='JgOther'].Id;
 System.runAs(admin) {
 update as system new User(Id=admin.Id,UserRoleId=low);
 update as system new User(Id=actorId,UserRoleId=other);
 }
 Id below = JsKit.id('JsP__c','adm1');
 User actor = [SELECT Id,UserRoleId FROM User WHERE Id=:actorId];
 System.runAs(actor) {
 System.assertEquals(0,[SELECT COUNT() FROM JsP__c WHERE Id=:below]);
 System.runAs(admin) { update as system new User(Id=actorId,UserRoleId=top); }
 System.assertEquals(1,[SELECT COUNT() FROM JsP__c WHERE Id=:below]);
 System.assertEquals(top,UserInfo.getUserRoleId());
 insert new JsL__c(Name='promoted',P__c=below);
 }
 actor = [SELECT Id,UserRoleId FROM User WHERE Id=:actorId];
 System.runAs(actor) {
 System.assertEquals(1,[SELECT COUNT() FROM JsP__c WHERE Id=:below]);
 System.runAs(admin) { update as system new User(Id=actorId,UserRoleId=other); }
 System.assertEquals(0,[SELECT COUNT() FROM JsP__c WHERE Id=:below]);
 System.assertEquals(other,UserInfo.getUserRoleId());
 System.runAs(admin) { update as system new User(Id=actorId,UserRoleId=null); }
 System.assertEquals(null,UserInfo.getUserRoleId());
 System.assertEquals(0,[SELECT COUNT() FROM JsP__c WHERE Id=:below]);
 }
 }
 }`)
}
