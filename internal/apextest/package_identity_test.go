package apextest

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

// Local contract: building a source artifact preserves public label values.
// A package and the subscriber may both supply the same label.
func TestPackageLabelAndLocalLabel(t *testing.T) {
	root := t.TempDir()
	writeLabels := func(dir, ns, value string) {
		writeFile(t, filepath.Join(dir, "sfdx-project.json"), `{"sourceApiVersion":"68.0","namespace":"`+ns+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		writeFile(t, filepath.Join(dir, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>Greeting</fullName><language>en_US</language><protected>false</protected><value>`+value+`</value></labels><labels><fullName>Hidden</fullName><protected>true</protected><value>hidden</value></labels></CustomLabels>`)
	}
	provider := filepath.Join(root, "provider")
	writeLabels(provider, "lib", "from package")
	p, err := project.Load(provider)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := packageartifact.Build("lib", "1.0", p, schema.Schema{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := artifact.LabelValues["lib__Hidden"]; ok {
		t.Fatal("protected label exported")
	}
	if err := packageartifact.WriteJSON(filepath.Join(root, "provider.json"), artifact); err != nil {
		t.Fatal(err)
	}
	for kind, entry := range map[string]string{"source": "lib:../provider:1.0", "artifact": "lib:artifact:../provider.json"} {
		t.Run(kind, func(t *testing.T) {
			consumer := filepath.Join(root, "consumer")
			writeLabels(consumer, "", "local")
			writeFile(t, filepath.Join(consumer, "glade.yml"), "project:\n  managedPackageDependencies: [\""+entry+"\"]\n")
			path := filepath.Join(consumer, "force-app/main/default/classes/ReadLabels.cls")
			writeFile(t, path, `@IsTest private class ReadLabels {
 @IsTest static void readBoth() {
 System.assertEquals('from package', System.Label.lib.Greeting);
 System.assertEquals('local', System.Label.Greeting);
 }
 }`)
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

// A qualified source stub has its own table, even when the local name exists.
func TestPackageObjectSourceStub(t *testing.T) {
	root := absentPackageProject(t, "", map[string]string{
		"classes/UseStub.cls": `@IsTest private class UseStub {
 @IsTest static void separate() {
 lib__Item__c item=new lib__Item__c(lib__Code__c='stub');
 insert item;
 System.assertEquals(1,[SELECT Id FROM lib__Item__c WHERE lib__Code__c='stub'].size());
 System.assertEquals(0,[SELECT Id FROM Item__c].size());
 }
 }`,
	})
	writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"lib\"]\n")
	writeFile(t, filepath.Join(root, "force-app/main/default/objects/Item__c/Item__c.object-meta.xml"), `<CustomObject><label>Item</label><pluralLabel>Items</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	inBothTiers(t, func(t *testing.T) {
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
			t.Fatalf("%+v: %s", s, firstRunProblem(run))
		}
	})
}

// NATIVE package_schema_identity, package_search_identity package_standard_field_identity and package_token_identity
// at 50.0, 62.0, 67.0 and 68.0, each repeated in a second org.
func TestPackageSchemaIdentityNativeConformance(t *testing.T) {
	declared := map[string]string{}
	for _, row := range strings.Fields("field fieldWhere fieldDynamic fieldGet fieldSet objectFind fieldFind objectSearch fieldSearch describeList forName") {
		declared[row] = "ghost"
	}
	// A declared package without source may own any field of a standard object
	// and any token, so these rows need its source.
	declared["qualified"], declared["qualifiedField"] = "source:ghost", "source:ghost"
	standard := maps.Clone(declared)
	for _, row := range []string{"field", "fieldDynamic", "fieldNew", "fieldRead"} {
		standard[row] = "source:ghost"
	}
	// Glade takes any type of a declared package, so no project gives the refusal.
	const accepted = "Matt 2026-12-27: undeclared own prefix accepted"
	gaps := map[string]string{"objectNew": accepted, "objectType": accepted}
	for _, fixture := range []string{"package_schema_identity", "package_search_identity", "package_standard_field_identity", "package_token_identity"} {
		t.Run(fixture, func(t *testing.T) {
			inBothTiers(t, func(t *testing.T) {
				packages := declared
				if fixture == "package_standard_field_identity" {
					packages = standard
				}
				runAnonymousSchemaFixture(t, filepath.Join("testdata/conformance", fixture), gaps, "metadata", packages)
			})
		})
	}
}

func TestPackageMetadataSourceIdentity(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	sub := filepath.Join(root, "force-app/sub")
	writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"sub","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
	writeFile(t, filepath.Join(sub, "src/objects/Note__c/Note__c.object-meta.xml"), `<CustomObject><label>Note</label><pluralLabel>Notes</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	index := loadTestIndex(t, root)
	for _, code := range []string{
		"System.debug('OBS|'+[SELECT Id FROM sub__Note__c].size());",
		"System.debug('OBS|'+Database.query('SELECT Id FROM sub__Note__c').size());",
	} {
		if got := accessModeOutcome(t, index, code, "68.0"); got != "0" {
			t.Errorf("%s = %s", code, got)
		}
	}
	key := runtimeKey(index)
	index.SourceNamespaces = nil
	if key == runtimeKey(index) {
		t.Error("runtime key ignored source namespaces")
	}
}

func TestPackageDeclarationIdentity(t *testing.T) {
	for name, tc := range map[string]struct {
		body    string
		present bool
	}{
		"query":       {"List<SObject> run(){return [SELECT Id FROM lib__Note__c WHERE Id!=null];}", false},
		"generic":     {"List<lib__Note__c> notes;", true},
		"arrayReturn": {"lib__Note__c[] run(){return [SELECT Id FROM lib__Note__c];}", false},
		"queryReturn": {"List<lib__Note__c> run(){return [SELECT Id FROM lib__Note__c];}", false},
		"array":       {"lib__Note__c[] notes;", true},
		"typed":       {"lib__Note__c note;", true},
		"new":         {"SObject note=new lib__Note__c();", true},
	} {
		t.Run(name, func(t *testing.T) {
			root := absentPackageProject(t, "", map[string]string{"classes/Notes.cls": "public class Notes {" + tc.body + "}"})
			writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"lib\"]\n")
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Note__c/Note__c.object-meta.xml"), `<CustomObject><label>Note</label><pluralLabel>Notes</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			index := loadTestIndex(t, root)
			for i := 0; i < 2; i++ {
				org := orgFromIndex(index)
				if _, found := org.Objects["lib__Note__c"]; found != tc.present {
					t.Errorf("load %d: package object present = %t, want %t", i, found, tc.present)
				}
			}
		})
	}
}

// NATIVE package_query_returns/org.tsv. The saved type precedes the query
// in a typed return. A generic SObject result leaves the query as the error.
func TestPackageQueryReturnsNativeConformance(t *testing.T) {
	apis := []string{"50.0", "62.0", "67.0", "68.0"}
	query := func(id string) bool { return id == "ForeignQuery" }
	// Known difference for ForeignArray and ForeignList, whose return type
	// lib__Note__c stands for the local Note__c. Matt 2026-12-27: undeclared own
	// prefix accepted.
	compareSomeRouteRows(t, "package_query_returns", apis, func(id string) bool { return id == "LocalArray" || id == "LocalList" })
	// Declared nowhere, the prefix would stand for the local Note__c.
	compareSomeRouteRows(t, "package_query_returns", apis, query, func(root string) {
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"lib\"]\n")
	})
}
