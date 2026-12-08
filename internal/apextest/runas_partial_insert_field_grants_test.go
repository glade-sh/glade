package apextest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunAsPartialInsertRequiresExplicitFieldGrants(t *testing.T) {
	const body = `
	static List<SynthPartial__c> records() {
		SynthPartial__c many = new SynthPartial__c(Name='Multiple fields');
		many.Zeta__c = 'z';
		many.Alpha__c = 'a';
		many.Mid__c = 'm';
		return new List<SynthPartial__c>{
			many, new SynthPartial__c(Name='One field', Zeta__c='z'), new SynthPartial__c(Name='Name only')
		};
	}

	@IsTest static void partialInsert() {
		User actor = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId() WITH SYSTEM_MODE];
		System.runAs(actor) {
			List<Database.SaveResult> defaults = Database.insert(records(), false);
			System.assertEquals(3, defaults.size());
			for (Database.SaveResult row : defaults) {
				System.assert(row.isSuccess(), 'default mode insert');
			}

			List<Database.SaveResult> saved = Database.insert(records(), false, AccessLevel.USER_MODE);
			System.assertEquals(3, saved.size());
			for (Integer i = 0; i < 2; i++) {
				System.assert(!saved[i].isSuccess(), 'ungranted custom fields');
				System.assertEquals(null, saved[i].getId());
				System.assertEquals(1, saved[i].getErrors().size());
				Database.Error issue = saved[i].getErrors()[0];
				System.assertEquals(StatusCode.CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY, issue.getStatusCode());
				List<String> fields = new List<String>{'Zeta__c'};
				if (i == 0) fields.addAll(new List<String>{'Alpha__c', 'Mid__c'});
				System.assertEquals(fields, issue.getFields());
			}
			System.assert(saved[2].isSuccess(), 'row with no ungranted fields');
			System.assert(saved[2].getId() != null);
			System.assertEquals(0, saved[2].getErrors().size());

			List<SynthPartial__c> granted = new List<SynthPartial__c>{
				new SynthPartial__c(Name='Granted field', ExternalKey__c='granted')
			};
			System.assert(Database.insert(granted, false, AccessLevel.USER_MODE)[0].isSuccess(), 'explicit field grant');

			Id scopeId = [SELECT Id FROM PermissionSet WHERE Name = 'ScopedWrite'].Id;
			AccessLevel scoped = AccessLevel.USER_MODE.withPermissionSetId(scopeId);
			List<SynthPartial__c> scopedRows = new List<SynthPartial__c>{new SynthPartial__c(Name='Scoped field', Alpha__c='a')};
			System.assert(Database.insert(scopedRows, false, scoped)[0].isSuccess(), 'scope-only grant');
		}
		System.assert(false, 'OBS|done');
	}`
	for _, api := range []string{"57.0", "58.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			const fixture = "testdata/conformance/partial_dml_multifield/project"
			for _, kind := range []string{"objects", "permissionsets"} {
				dir := filepath.Join("force-app", "main", "default", kind)
				if err := os.CopyFS(filepath.Join(root, dir), os.DirFS(filepath.Join(fixture, dir))); err != nil {
					t.Fatal(err)
				}
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","features":["ApexUserModeWithPermset"]}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/permissionsets/ScopedWrite.permissionset-meta.xml"), `
<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">
  <label>Scoped Write</label>
  <fieldPermissions><field>SynthPartial__c.Alpha__c</field><readable>true</readable><editable>true</editable></fieldPermissions>
  <objectPermissions><object>SynthPartial__c</object><allowRead>true</allowRead><allowCreate>true</allowCreate></objectPermissions>
</PermissionSet>`)
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [CapPartial]\n")
			if got := runPartialInsertProbeInProject(t, root, api, body, "partialInsert"); got != "done" {
				t.Fatalf("partial insert observation = %q", got)
			}
		})
	}
}
