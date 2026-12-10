package gladecli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecRecordTypeBeforeAndAfterPermissionSetAssignment(t *testing.T) {
	metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
	writeExecRecordType(t, filepath.Join(metadata, "objects/X__c/recordTypes"), "pkg__RT")
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [RTP]\n")
	writeTestFile(t, filepath.Join(metadata, "profiles/Standard.profile-meta.xml"), `<Profile>
		<recordTypeVisibilities><recordType>X__c.RT</recordType><visible>true</visible><default>true</default></recordTypeVisibilities>
	</Profile>`)

	// Exec runs as the administrator. The Standard User profile and the test
	// configuration alone grant nothing to this user. Replay the assignment
	// for the positive case, as in developer_saved_query/org.tsv.
	for _, assigned := range []bool{false, true} {
		t.Run(fmt.Sprintf("assigned=%t", assigned), func(t *testing.T) {
			db := ""
			if assigned {
				db = assignExecRecordTypePermissionSet(t, root)
			}
			source := fmt.Sprintf(`
				Map<String,Schema.RecordTypeInfo> infos = X__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
				System.assertEquals(%[1]t, infos.get('RT').isAvailable());
				System.assertEquals(%[1]t, infos.get('RT').isDefaultRecordTypeMapping());
				System.assertEquals(false, infos.get('pkg__RT').isAvailable());
				System.assertEquals(false, infos.get('pkg__RT').isDefaultRecordTypeMapping());`, assigned)
			runExecRecordTypeProbe(t, root, db, source)
		})
	}
}

func TestExecInstalledPermissionSetRecordTypeAssignment(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	base := t.TempDir()
	root := filepath.Join(base, "consumer")
	fixture := "../apextest/testdata/conformance/managed_installed_rt_contact"
	if err := os.CopyFS(filepath.Join(base, "dep"), os.DirFS(filepath.Join(fixture, "dep"))); err != nil {
		t.Fatal(err)
	}
	shape, err := os.ReadFile(filepath.Join(fixture, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(shape))
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  managedPackageDependencies: [\"gladens004:../dep\"]\n")

	db := filepath.Join(base, "org.sqlite")
	runExecRecordTypeProbe(t, root, db, `
		PermissionSet ps = [SELECT Id FROM PermissionSet WHERE Name = 'GladeRtGrant' AND NamespacePrefix = 'gladens004'];
		insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = ps.Id);`)
	runExecRecordTypeProbe(t, root, db, `
		Map<String, Schema.RecordTypeInfo> infos = gladens004__GladeRtObj__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
		System.assertEquals(true, infos.get('RtA').isAvailable());
		System.assertEquals(false, infos.get('RtB').isAvailable());
		System.assertEquals(true, infos.get('Master').isDefaultRecordTypeMapping());
		gladens004__GladeRtObj__c row = new gladens004__GladeRtObj__c(Name = 'Probe');
		insert row;
		System.assertEquals('RtA', [SELECT RecordType.DeveloperName FROM gladens004__GladeRtObj__c WHERE Id = :row.Id].RecordType.DeveloperName);`)
}

func TestExecSavedQueryIgnoresLegacyUnassignedDefault(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	metadata, root := setupExecDeployedPermissionSetRecordTypeProject(t)
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [RTP]\n")
	writeTestFile(t, filepath.Join(metadata, "classes/PicklistReader.cls-meta.xml"), "<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
	writeTestFile(t, filepath.Join(metadata, "classes/PicklistReader.cls"), `public class PicklistReader {
		public static String read() {
			X__c row = new X__c(Name = 'a');
			insert row;
			return [SELECT P__c FROM X__c WHERE Id = :row.Id].P__c;
		}
	}`)

	for _, unavailable := range []bool{false, true} {
		t.Run(fmt.Sprintf("savedUnavailable=%t", unavailable), func(t *testing.T) {
			db := filepath.Join(t.TempDir(), "org.sqlite")
			runExecRecordTypeProbe(t, root, db, "System.assertEquals(0, [SELECT count() FROM PermissionSetAssignment WHERE PermissionSet.Name = 'RTP']);")
			seedLegacyRecordTypeDefault(t, db, unavailable)
			runExecRecordTypeProbe(t, root, db, `
				System.assertEquals(null, PicklistReader.read());
				Schema.RecordTypeInfo info = X__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('RT');
				System.assertEquals(false, info.isAvailable());
				System.assertEquals(false, info.isDefaultRecordTypeMapping());`)
		})
	}
}

// Older writers persisted the configured test grant as a default without
// persisting an assignment for the administrator.
func seedLegacyRecordTypeDefault(t *testing.T, db string, unavailable bool) {
	t.Helper()
	store, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	state := org.Objects["X__c"]
	for i := range state.Definition.RecordTypes {
		recordType := &state.Definition.RecordTypes[i]
		if recordType.DeveloperName == "RT" {
			recordType.Default = true
			recordType.Unavailable = unavailable
		}
	}
	org.Objects["X__c"] = state
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
}
