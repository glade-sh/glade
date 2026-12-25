package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// A class with @TestSetup and one test method runs without the isolation
// journal, so a rollback puts a copy of the org back. The copy lacks an object
// that came in on first use. The next one comes in by the key prefix of an Id,
// without a question about a name, and the org holds as many objects as before
// the rollback. What was kept about the first object then answered for it.
//
// Each class must keep a single test method. The first one needs its query: it
// is what put a short list of fields aside. An Id variable must stay an Id
// variable, because Id.valueOf asks what a name means.
func TestQuestionsAboutALateObjectAfterARollback(t *testing.T) {
	// The verify mode answers afresh. A release gives what it kept.
	defer vm.SetTypeContextVerification(false)()
	for name, source := range map[string]string{
		"FieldsAfterQueryTest": `@IsTest
private class FieldsAfterQueryTest {
    @TestSetup
    static void setup() {
        insert new Account(Name = 'seed');
    }
    @IsTest
    static void fieldsStayAfterRollback() {
        Id first = '02Z000000000001AAA', second = '03j000000000001AAA'; // AccountContactRole, CaseContactRole
        Savepoint start = Database.setSavepoint();
        Schema.SObjectType late = first.getSObjectType();
        Database.query('SELECT Id FROM AccountContactRole');
        Database.rollback(start);
        second.getSObjectType();
        System.assertNotEquals(null, late.getDescribe().fields.getMap().get('role'));
    }
}`,
		"ChildrenAfterSaveTest": `@IsTest
private class ChildrenAfterSaveTest {
    @TestSetup
    static void setup() {
        insert new Account(Name = 'seed');
    }
    @IsTest
    static void childrenStayAfterRollback() {
        Id first = '02Z000000000001AAA', second = '03j000000000001AAA'; // AccountContactRole, CaseContactRole
        Savepoint start = Database.setSavepoint();
        Schema.SObjectType late = first.getSObjectType();
        insert new Account(Name = 'rolled back');
        Database.rollback(start);
        second.getSObjectType();
        Set<Schema.SObjectType> children = new Set<Schema.SObjectType>();
        for (Schema.ChildRelationship child : Account.SObjectType.getDescribe().getChildRelationships()) {
            children.add(child.getChildSObject());
        }
        System.assertEquals(true, children.contains(late));
        System.assertEquals('seed', [SELECT Name FROM Account].Name);
    }
}`,
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			org := orgFromIndexLazy(index)
			for _, object := range []string{"AccountContactRole", "CaseContactRole"} {
				if _, owed := storage.LazyStandardObjectName(&org, object); !owed {
					t.Fatalf("the org holds %s from the start, so the test proves nothing", object)
				}
			}
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				t.Fatalf("summary=%#v problem=%q", got, firstRunProblem(run))
			}
		})
	}
}
