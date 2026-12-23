package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// No capture covers the access to a platform event in a project with a
// namespace, so describe, stripInaccessible and EventBus.publish answer there as
// Glade 0.4.3 did, whether the grant writes the plain name, the prefixed name or
// is missing. Two captured rules came later and hold in every project: an event
// is never updateable or deletable, and the refusal of an object the user cannot
// read omits its name (custom_profile_access L2Desc, L2Enf k6).
func TestNamespacedPlatformEventAccessIsUnchanged(t *testing.T) {
	t.Parallel()
	const (
		open    = "object 1100 field 110 strip x publish 1"
		refused = "object 0000 field 000 strip No access to entity publish "
	)
	for _, api := range []string{"62.0", "67.0"} {
		for _, grant := range []string{"none", "Evt__e", "myns__Evt__e"} {
			t.Run(api+" "+grant, func(t *testing.T) {
				t.Parallel()
				got := map[string]string{}
				for _, suite := range Run(loadTestIndex(t, namespacedEventProject(t, api, grant)), Options{NoDiskCache: true, Parallelism: 2}).Suites {
					for _, result := range suite.Cases {
						if result.Problem == nil {
							t.Fatalf("%s reported nothing", result.MethodName)
						}
						got[result.MethodName] = strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
					}
				}
				for _, method := range []string{"custom", "customFile", "contract", "marketing", "standard"} {
					want := open
					if method == "standard" && grant != "myns__Evt__e" {
						want = refused + map[string]string{"62.0": "1", "67.0": "0"}[api]
					}
					if got[method] != want {
						t.Errorf("%s: got %q, want %q", method, got[method], want)
					}
				}
			})
		}
	}
}

// namespacedEventProject writes a project in the namespace myns whose permission
// set and custom profile EvFile grant read and create on the event by the name
// grant, or nothing for "none".
func namespacedEventProject(t *testing.T, api, grant string) string {
	t.Helper()
	const xmlns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
	root := t.TempDir()
	main := filepath.Join(root, "force-app", "main", "default")
	permissions := ""
	if grant != "none" {
		permissions = "<objectPermissions><allowCreate>true</allowCreate><allowDelete>false</allowDelete><allowEdit>false</allowEdit><allowRead>true</allowRead><modifyAllRecords>false</modifyAllRecords><object>" + grant + "</object><viewAllRecords>false</viewAllRecords></objectPermissions>"
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"namespace":"myns","sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	writeFile(t, filepath.Join(main, "objects/Evt__e/Evt__e.object-meta.xml"),
		`<CustomObject `+xmlns+`><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Evt</label><pluralLabel>Evts</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`)
	writeFile(t, filepath.Join(main, "objects/Evt__e/fields/Txt__c.field-meta.xml"),
		`<CustomField `+xmlns+`><fullName>Txt__c</fullName><label>Txt</label><length>20</length><type>Text</type></CustomField>`)
	writeFile(t, filepath.Join(main, "permissionsets/EvSet.permissionset-meta.xml"),
		`<PermissionSet `+xmlns+`><label>EvSet</label>`+permissions+`</PermissionSet>`)
	writeFile(t, filepath.Join(main, "profiles/EvBare.profile-meta.xml"),
		`<Profile `+xmlns+`><custom>true</custom><userLicense>Salesforce</userLicense></Profile>`)
	writeFile(t, filepath.Join(main, "profiles/EvFile.profile-meta.xml"),
		`<Profile `+xmlns+`><custom>true</custom>`+permissions+`<userLicense>Salesforce</userLicense></Profile>`)
	writeFile(t, filepath.Join(main, "classes/EvAcc.cls-meta.xml"), fmt.Sprintf(`<ApexClass `+xmlns+`><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	writeFile(t, filepath.Join(main, "classes/EvAcc.cls"), `@IsTest private class EvAcc {
 static String b(Boolean v){ return v==true?'1':'0'; }
 static void go(String p, Boolean assign){
  User u=new User(Alias='ev',Email='ev@example.invalid',EmailEncodingKey='UTF-8',LastName='E',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='ev-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id);
  insert u;
  if(assign) insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='EvSet'].Id);
  String s;
  System.runAs(u){
   Schema.DescribeSObjectResult d=Schema.SObjectType.Evt__e;
   s='object '+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable());
   Schema.DescribeFieldResult f=Schema.SObjectType.Evt__e.fields.Txt__c;
   s+=' field '+b(f.isAccessible())+b(f.isCreateable())+b(f.isUpdateable());
   try{ SObjectAccessDecision a=Security.stripInaccessible(AccessType.CREATABLE,new List<Evt__e>{new Evt__e(Txt__c='x')}); s+=' strip '+((Evt__e)a.getRecords()[0]).Txt__c; }catch(Exception e){ s+=' strip '+e.getMessage(); }
   try{ s+=' publish '+b(EventBus.publish(new Evt__e(Txt__c='x')).isSuccess()); }catch(Exception e){ s+=' publish '+e.getMessage(); }
  }
  System.assert(false,s);
 }
 @IsTest static void custom(){ go('EvBare',true); }
 @IsTest static void customFile(){ go('EvFile',false); }
 @IsTest static void contract(){ go('Contract Manager',true); }
 @IsTest static void marketing(){ go('Marketing User',true); }
 @IsTest static void standard(){ go('Standard User',true); }
}`)
	return root
}
