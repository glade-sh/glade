package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
)

// Both tables are explicitly declared, even for loaders that do not
// qualify names from nested projects.
func TestPackageQueryCase(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	sub := filepath.Join(root, "force-app/sub")
	writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"sub","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
	const object = `<CustomObject><label>Item</label><pluralLabel>Items</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Item__c/Item__c.object-meta.xml"), object)
	writeFile(t, filepath.Join(sub, "src/objects/sub__Item__c/sub__Item__c.object-meta.xml"), object)
	index := loadTestIndex(t, root)
	for _, first := range []string{"SUB__Item__c", "SuB__ITEM__C", "sub__Item__c"} {
		org := orgFromIndex(index)
		for _, input := range []string{first, "sub__Item__c", "SUB__Item__c"} {
			if got, ok := storage.ResolveObjectName(org, input); !ok || got != "sub__Item__c" {
				t.Errorf("first %s, lookup %s = %q", first, input, got)
			}
		}
	}
	inBothTiers(t, func(t *testing.T) {
		const code = `insert new Item__c(Name='local');
 System.debug('OBS|'+Database.query('SELECT Id FROM SUB__Item__c').size()+'|'+Database.query('SELECT Id FROM sub__Item__c').size()+'|'+[SELECT Id FROM Item__c].size());`
		if got := accessModeOutcome(t, index, code, "68.0"); got != "0|0|1" {
			t.Errorf("package, cached package, local = %s", got)
		}
	})
}

func TestPackageInferredColumn(t *testing.T) {
	for name, body := range map[string]string{
		"read":  `item.Code__c='x'; System.assertEquals('x',item.get('lib__Code__c'));`,
		"write": `item.Code__c='x'; System.assertEquals('x',item.put('lib__Code__c','y')); System.assertEquals('y',item.Code__c);`,
		"clear": `item.Code__c='x'; item.put('lib__Code__c',null); System.assertEquals(null,item.Code__c);`,
	} {
		t.Run(name, func(t *testing.T) {
			root := absentPackageProject(t, "", map[string]string{"classes/ReadStub.cls": `@IsTest private class ReadStub {
 @IsTest static void check() {
 lib__Item__c item=new lib__Item__c();
 ` + body + `
 }
 }`})
			inBothTiers(t, func(t *testing.T) {
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v: %s", s, firstRunProblem(run))
				}
			})
		})
	}
}

func TestPackageArtifactLabelLookup(t *testing.T) {
	root := t.TempDir()
	provider := filepath.Join(root, "provider")
	writeFile(t, filepath.Join(provider, "sfdx-project.json"), `{"sourceApiVersion":"68.0","namespace":"lib","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(provider, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>Greeting</fullName><language>en_US</language><protected>false</protected><value>Hello</value></labels></CustomLabels>`)
	p, err := project.Load(provider)
	if err != nil {
		t.Fatal(err)
	}
	a, err := packageartifact.Build("lib", "1.0", p, schema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := packageartifact.WriteJSON(filepath.Join(root, "provider.json"), a); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"missingLocal":            `try { System.Label.get('', 'Greeting', 'en_US'); System.assert(false); } catch (System.InvalidParameterValueException e) { System.assertEquals('Invalid or non-existent label: Greeting',e.getMessage()); }`,
		"missingTranslationOwner": `try { System.Label.translationExists('c', 'Greeting', 'en_US'); System.assert(false); } catch (System.InvalidParameterValueException e) { System.assertEquals('Invalid or non-existent label: Greeting',e.getMessage()); }`,
		"master":                  `System.assertEquals('Hello',System.Label.get('lib','Greeting','fr')); System.assertEquals(false,System.Label.translationExists('lib','Greeting','fr')); System.assertEquals(true,System.Label.translationExists('lib','Greeting','en_US'));`,
	} {
		t.Run(name, func(t *testing.T) {
			consumer := filepath.Join(root, name)
			writeFile(t, filepath.Join(consumer, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(consumer, "glade.yml"), "project:\n  managedPackageDependencies: [\"lib:artifact:../provider.json\"]\n")
			if name == "master" {
				writeFile(t, filepath.Join(consumer, "force-app/main/default/objects/lib__Widget__c/lib__Widget__c.object-meta.xml"), `<CustomObject><label>Widget</label><pluralLabel>Widgets</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			}
			path := filepath.Join(consumer, "force-app/main/default/classes/ReadLabels.cls")
			writeFile(t, path, `@IsTest private class ReadLabels { @IsTest static void check() { `+body+` } }`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
			inBothTiers(t, func(t *testing.T) {
				run := Run(loadTestIndex(t, consumer), Options{NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v: %s", s, firstRunProblem(run))
				}
			})
		})
	}
}
