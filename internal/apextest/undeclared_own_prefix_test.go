package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// ownPrefixProject has Child__c with a lookup to Parent__c. Only the parent has
// Size__c, only the child has Tag__c. Salesforce refuses pkg__ here. Glade
// reads the project's own names unless glade.yml declares pkg.
func ownPrefixProject(t *testing.T, declared bool, body string) string {
	t.Helper()
	root := emptyProjectAtAPI(t, "62.0")
	if declared {
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"pkg\"]\n")
	}
	meta := func(kind, body string) string {
		return `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	object := meta("CustomObject", "<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><enableSearch>true</enableSearch><sharingModel>ReadWrite</sharingModel>")
	text := func(name string) string {
		return meta("CustomField", "<fullName>"+name+"</fullName><label>L</label><type>Text</type><length>20</length>")
	}
	for path, data := range map[string]string{
		"Parent__c/Parent__c.object-meta.xml":       object,
		"Parent__c/fields/Size__c.field-meta.xml":   text("Size__c"),
		"Child__c/Child__c.object-meta.xml":         object,
		"Child__c/fields/Tag__c.field-meta.xml":     text("Tag__c"),
		"Child__c/fields/Parent__c.field-meta.xml":  meta("CustomField", "<fullName>Parent__c</fullName><label>L</label><type>Lookup</type><referenceTo>Parent__c</referenceTo><relationshipName>Children</relationshipName><deleteConstraint>SetNull</deleteConstraint>"),
		"Account/fields/Region__c.field-meta.xml":   text("Region__c"),
		"Contact/fields/Nickname__c.field-meta.xml": text("Nickname__c"),
	} {
		writeFile(t, filepath.Join(root, "force-app/main/default/objects", path), data)
	}
	class := filepath.Join(root, "force-app/main/default/classes/OwnPrefixTest.cls")
	writeFile(t, class, "@isTest private class OwnPrefixTest {\n static Account held;\n @isTest static void run() {\n"+
		"Parent__c p = new Parent__c(Name='abc', Size__c='large'); insert p;\n"+
		"insert new Child__c(Name='abc', Parent__c=p.Id, Tag__c='red');\n"+
		"Account a = new Account(Name='abc', Region__c='north'); insert a;\n"+
		"insert new Contact(LastName='abc', AccountId=a.Id, Nickname__c='nick');\n"+body+"\n }\n}")
	writeFile(t, class+"-meta.xml", meta("ApexClass", "<apiVersion>62.0</apiVersion><status>Active</status>"))
	return root
}

func TestUndeclaredOwnPrefixReadsLocalNames(t *testing.T) {
	for name, body := range map[string]string{
		"object": `System.assertEquals(1, [SELECT Id FROM pkg__Child__c].size());
			System.assertEquals(1, Database.query('SELECT Id FROM pkg__Child__c').size());`,
		"fields": `for (Child__c c : [SELECT pkg__Tag__c FROM pkg__Child__c WHERE pkg__Tag__c = 'red' ORDER BY pkg__Tag__c]) System.assertEquals('red', c.Tag__c);
			SObject c = Database.query('SELECT pkg__Tag__c FROM Child__c WHERE pkg__Tag__c = \'red\'');
			System.assertEquals('red', c.get('Tag__c'));
			System.assertEquals('red', c.get('pkg__Tag__c'));`,
		"standard object": `System.assertEquals('north', [SELECT pkg__Region__c FROM Account WHERE pkg__Region__c = 'north'].Region__c);
			AggregateResult r = [SELECT pkg__Region__c, COUNT(Id) n FROM Account GROUP BY pkg__Region__c];
			System.assertEquals('north', r.get('pkg__Region__c'));`,
		"own types": `insert new pkg__Child__c(Name='two', pkg__Tag__c='blue');
			List<pkg__Child__c> l = [SELECT pkg__Tag__c FROM pkg__Child__c ORDER BY pkg__Tag__c];
			System.assertEquals(2, l.size());
			System.assertEquals('blue', l[0].pkg__Tag__c);`,
		"relationships": `Child__c c = [SELECT pkg__Parent__r.pkg__Size__c FROM Child__c WHERE Parent__r.pkg__Size__c = 'large'];
			System.assertEquals('large', c.Parent__r.Size__c);
			Parent__c p2 = [SELECT (SELECT pkg__Tag__c FROM pkg__Children__r) FROM Parent__c];
			System.assertEquals('red', p2.Children__r[0].Tag__c);`,
		"record of a standard object": `Account made = new Account(Name='two', pkg__Region__c='east');
			System.assertEquals('east', made.pkg__Region__c);
			made.pkg__Region__c = 'west';
			System.assertEquals('west', made.Region__c);
			held = made;
			held.pkg__Region__c = 'south';
			System.assertEquals('south', held.pkg__Region__c);
			for (Account row : [SELECT pkg__Region__c FROM Account]) {
				System.assertEquals('north', row.pkg__Region__c);
				row.pkg__Region__c = 'up';
				update row;
			}
			System.assertEquals('up', [SELECT Region__c FROM Account].Region__c);
			System.assertEquals('up', [SELECT Account.pkg__Region__c FROM Contact].Account.pkg__Region__c);`,
		"loaded relationships": `SObject c = [SELECT Parent__r.Size__c FROM Child__c];
			System.assertEquals('large', c.getSObject('pkg__Parent__r').get('Size__c'));
			SObject p2 = [SELECT (SELECT Id FROM Children__r) FROM Parent__c];
			System.assertEquals(1, p2.getSObjects('pkg__Children__r').size());`,
		"parent of a standard object": `Contact c = [SELECT Account.pkg__Region__c FROM Contact WHERE Account.pkg__Region__c = 'north'];
			System.assertEquals('north', c.Account.Region__c);`,
		"semi-join": `System.assertEquals(1, [SELECT Id FROM Parent__c WHERE Id IN (SELECT pkg__Parent__c FROM pkg__Child__c)].size());
			System.assertEquals(1, Database.query('SELECT Id FROM pkg__Child__c WHERE pkg__Parent__c IN (SELECT Id FROM pkg__Parent__c)').size());`,
		"search": `Test.setFixedSearchResults(new List<Id>{[SELECT Id FROM Child__c].Id});
			System.assertEquals(1, [FIND 'abc' RETURNING pkg__Child__c(Id, pkg__Tag__c WHERE pkg__Tag__c = 'red')][0].size());
			System.assertEquals(1, Search.query('FIND \'abc\' RETURNING pkg__Child__c(Id, pkg__Tag__c)')[0].size());`,
	} {
		t.Run(name, func(t *testing.T) {
			index := loadTestIndex(t, ownPrefixProject(t, false, body))
			for _, item := range sema.Analyze(index).Diagnostics {
				if item.Severity == diagnostic.Error {
					t.Errorf("refused: %s", item.Message)
				}
			}
			run := Run(index, Options{SelectedClasses: []string{"OwnPrefixTest"}, Parallelism: 1})
			if got := run.Summary(); got.Passed != 1 {
				t.Errorf("%s", firstRunProblem(run))
			}
		})
	}
}

func TestPrefixWithoutLocalNameIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		declared    bool
	}{
		{"unknown object", "SELECT Id FROM pkg__Missing__c", false},
		{"unknown field", "SELECT pkg__Missing__c FROM Child__c", false},
		{"unknown relationship", "SELECT pkg__Missing__r.Name FROM Child__c", false},
		{"field of the queried object on the parent path", "SELECT Parent__r.pkg__Tag__c FROM Child__c", false},
		{"declared object", "SELECT Id FROM pkg__Child__c", true},
		{"declared field", "SELECT pkg__Tag__c FROM Child__c", true},
		{"declared parent relationship", "SELECT pkg__Parent__r.Name FROM Child__c", true},
		{"declared child relationship", "SELECT (SELECT Id FROM pkg__Children__r) FROM Parent__c", true},
		{"declared field of the parent", "SELECT Parent__r.pkg__Size__c FROM Child__c", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := loadTestIndex(t, ownPrefixProject(t, tc.declared, "List<SObject> l = ["+tc.query+"];"))
			refused := false
			for _, item := range sema.Analyze(index).Diagnostics {
				refused = refused || item.Severity == diagnostic.Error
			}
			if !refused {
				t.Error("static query accepted")
			}
			run := Run(loadTestIndex(t, ownPrefixProject(t, tc.declared, "Database.query('"+tc.query+"');")), Options{SelectedClasses: []string{"OwnPrefixTest"}, Parallelism: 1})
			if problem := firstRunProblem(run); run.Summary().Passed != 0 || !strings.Contains(problem, "pkg__") {
				t.Errorf("dynamic query: %q", problem)
			}
		})
	}
}

// One record under both spellings, from insert to query to dynamic access. With
// the prefix declared, no step reads the project's own object or field.
func TestOwnPrefixWholePath(t *testing.T) {
	run := func(t *testing.T, declared bool, body string) string {
		return firstRunProblem(Run(loadTestIndex(t, ownPrefixProject(t, declared, body)), Options{SelectedClasses: []string{"OwnPrefixTest"}, Parallelism: 1}))
	}
	t.Run("undeclared", func(t *testing.T) {
		if problem := run(t, false, `delete [SELECT Id FROM Child__c];
			pkg__Child__c made = new pkg__Child__c(Name='own', pkg__Tag__c='red');
			insert made;
			SObject prefixed = Database.query('SELECT Id, pkg__Tag__c FROM pkg__Child__c');
			SObject plain = Database.query('SELECT Id, Tag__c FROM Child__c');
			System.assertEquals(made.Id, prefixed.Id);
			System.assertEquals(made.Id, plain.Id);
			for (SObject row : new List<SObject>{prefixed, plain}) {
				System.assertEquals('red', row.get('pkg__Tag__c'));
				System.assertEquals('red', row.get('Tag__c'));
			}
			prefixed.put('pkg__Tag__c', 'blue');
			System.assertEquals('blue', prefixed.get('Tag__c'));
			update prefixed;
			System.assertEquals('blue', [SELECT Tag__c FROM Child__c WHERE Id = :made.Id].Tag__c);
			System.assertEquals(1, [SELECT Id FROM pkg__Child__c WHERE pkg__Tag__c = 'blue'].size());`); problem != "" {
			t.Error(problem)
		}
	})
	for name, body := range map[string]string{
		"query":    `Database.query('SELECT Id FROM pkg__Child__c');`,
		"get":      `SObject row = [SELECT Tag__c FROM Child__c]; row.get('pkg__Tag__c');`,
		"put":      `SObject row = new Child__c(); row.put('pkg__Tag__c', 'x');`,
		"parent":   `SObject row = [SELECT Parent__r.Name FROM Child__c]; row.getSObject('pkg__Parent__r');`,
		"children": `SObject row = [SELECT (SELECT Id FROM Children__r) FROM Parent__c]; row.getSObjects('pkg__Children__r');`,
		"isSet":    `SObject row = [SELECT Tag__c FROM Child__c]; row.isSet('pkg__Tag__c');`,
		"describe": `Schema.describeSObjects(new List<String>{'pkg__Child__c'});`,
	} {
		t.Run("declared "+name, func(t *testing.T) {
			if problem := run(t, true, body); !strings.Contains(problem, "pkg__") {
				t.Errorf("got %q", problem)
			}
		})
	}
	t.Run("declared insert", func(t *testing.T) {
		if problem := run(t, true, `insert new pkg__Child__c(Name='package');
			System.assertEquals(1, [SELECT Id FROM Child__c].size());
			System.assertEquals(null, Type.forName('pkg__Parent__c'));`); problem != "" {
			t.Error(problem)
		}
	})
}

// The saved runtime keeps the declared packages: a run restored from disk reads
// or refuses a prefix as the run that wrote it, and a new declaration in
// glade.yml leaves the saved runtime unused.
func TestOwnPrefixFromDiskCache(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)
	for name, tc := range map[string]struct {
		body  string
		local bool // answered while pkg is declared
	}{
		"object":       {`System.assertEquals(1, Database.query('SELECT Id FROM pkg__Child__c').size());`, false},
		"field":        {`System.assertEquals('red', Database.query('SELECT pkg__Tag__c FROM Child__c')[0].get('Tag__c'));`, false},
		"relationship": {`System.assertEquals(1, Database.query('SELECT pkg__Parent__r.Name FROM Child__c').size());`, false},
		"get":          {`SObject row = [SELECT Tag__c FROM Child__c]; System.assertEquals('red', row.get('pkg__Tag__c'));`, false},
		"plain name":   {`System.assertEquals(1, Database.query('SELECT Tag__c FROM Child__c').size());`, true},
	} {
		t.Run(name, func(t *testing.T) {
			root := ownPrefixProject(t, false, tc.body)
			run := func(route string, hits uint64) string {
				InvalidateRuntimeCaches()
				ResetPerfCounters()
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"OwnPrefixTest"}, Parallelism: 1, PerfCounters: true})
				if got := SnapshotPerfCounters().Phases.DiskCacheHits; got != hits {
					t.Fatalf("%s: disk cache hits = %d, want %d", route, got, hits)
				}
				if s := run.Summary(); s.Total != 1 {
					t.Fatalf("%s: summary=%+v", route, s)
				}
				return firstRunProblem(run)
			}
			for _, route := range []string{"undeclared, cold", "undeclared, from disk"} {
				if problem := run(route, uint64(strings.Count(route, "disk"))); problem != "" {
					t.Errorf("%s: %s", route, problem)
				}
			}
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"pkg\"]\n")
			cold := run("declared, cold", 0)
			if tc.local != (cold == "") || !tc.local && !strings.Contains(cold, "pkg__") {
				t.Errorf("declared, cold: %q", cold)
			}
			if restored := run("declared, from disk", 1); restored != cold {
				t.Errorf("declared, from disk: %q, cold %q", restored, cold)
			}
		})
	}
}
