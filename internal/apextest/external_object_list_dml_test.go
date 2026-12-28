package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

// A local run keeps external records in the local database, one and many alike.
func TestExternalObjectListOperationsRunLocally(t *testing.T) {
	root := writeApexProject(t, "67.0", map[string]string{"ExternalListTest": `@IsTest private class ExternalListTest {
  @IsTest static void listOperations() {
    List<Ext__x> rows = new List<Ext__x>{ new Ext__x(ExternalId='1'), new Ext__x(ExternalId='2') };
    for (Database.SaveResult r : Database.insertImmediate(rows)) System.assert(r.isSuccess());
    List<Ext__x> later = new List<Ext__x>{ new Ext__x(ExternalId='3'), new Ext__x(ExternalId='4') };
    for (Database.SaveResult r : Database.insertAsync(later)) System.assert(r.isSuccess());
    List<Ext__x> stored = [SELECT Id, ExternalId FROM Ext__x];
    System.assertEquals(4, stored.size());
    for (Database.SaveResult r : Database.updateImmediate(stored)) System.assert(r.isSuccess());
    for (Database.SaveResult r : Database.updateAsync(stored)) System.assert(r.isSuccess());
    for (Database.DeleteResult r : Database.deleteImmediate(new List<Ext__x>{ stored[0], stored[1] })) System.assert(r.isSuccess());
    for (Database.DeleteResult r : Database.deleteAsync(new List<Ext__x>{ stored[2], stored[3] })) System.assert(r.isSuccess());
    System.assertEquals(0, [SELECT COUNT() FROM Ext__x]);
  }
}`})
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Ext__x/Ext__x.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><externalDataSource>Src</externalDataSource><externalName>ext</externalName><label>Ext</label><pluralLabel>Exts</pluralLabel></CustomObject>`)
	loaded, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(loaded)
	if err != nil {
		t.Fatal(err)
	}
	ran := 0
	for _, suite := range Run(typesys.Build(loaded, schema), Options{}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Status != testreport.StatusPass {
				t.Errorf("%s: %s %+v", c.MethodName, c.Status, c.Problem)
			}
		}
	}
	if ran != 1 {
		t.Fatalf("ran %d tests", ran)
	}
}
