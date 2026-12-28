package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/packageartifact"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
)

const packageItemObject = `<CustomObject><label>Item</label><pluralLabel>Items</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel></CustomObject>`

func TestPackageNestedFields(t *testing.T) {
	checkNestedFields(t, true)
}

func TestPackageNestedOptionalFields(t *testing.T) {
	checkNestedFields(t, false)
}

func checkNestedFields(t *testing.T, required bool) {
	t.Helper()
	root := emptyProjectAtAPI(t, "68.0")
	sub := filepath.Join(root, "force-app/sub")
	writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"sub","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
	writeFile(t, filepath.Join(sub, "src/objects/Note__c/Note__c.object-meta.xml"), packageItemObject)
	var grants []string
	requirement := "<required>true</required>"
	if !required {
		// NATIVE admin_optional_field_api_matrix/org.tsv:31-35.
		requirement = ""
		writeHarnessAccessPermissionSet(t, root, "NestedAccess", "sub__Note__c", []string{"sub__Code__c"}, false)
		grants = []string{"NestedAccess"}
	}
	writeFile(t, filepath.Join(sub, "src/objects/Note__c/fields/Code__c.field-meta.xml"), `<CustomField><fullName>Code__c</fullName><label>Code</label><type>Text</type><length>20</length>`+requirement+`</CustomField>`)
	index := loadTestIndex(t, root)
	inBothTiers(t, func(t *testing.T) {
		if !required {
			const query = "SELECT sub__Code__c FROM sub__Note__c"
			const want = "QueryException: No such column 'sub__Code__c' on entity 'sub__Note__c'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names. (context: generated SOQL \"" + query + "\")"
			if got := accessModeOutcome(t, index, "System.debug('OBS|'+Database.query('"+query+"').size());", "68.0"); got != want {
				t.Errorf("unassigned access = %s", got)
			}
		}
		for _, code := range []string{
			"System.debug('OBS|'+Database.query('SELECT sub__Code__c FROM sub__Note__c').size());",
			"System.debug('OBS|'+[SELECT sub__Code__c FROM sub__Note__c WHERE sub__Code__c='x'].size());",
			"System.debug('OBS|'+Database.query('SELECT Code__c FROM Note__c').size());",
			"System.debug('OBS|'+[SELECT Code__c FROM Note__c].size());",
		} {
			if got := accessModeOutcome(t, index, code, "68.0", grants...); got != "0" {
				t.Errorf("%s = %s", code, got)
			}
		}
	})
}

func runPackageSourceTest(t *testing.T, root string) {
	t.Helper()
	inBothTiers(t, func(t *testing.T) {
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
			t.Fatalf("%+v: %s", s, firstRunProblem(run))
		}
	})
}

func TestPackageDynamicStub(t *testing.T) {
	for name, body := range map[string]string{
		"read":  "System.assertEquals(null, item.get('lib__Code__c'));",
		"write": "item.put('lib__Code__c','x'); System.assertEquals('x',item.get('lib__Code__c'));",
	} {
		t.Run(name, func(t *testing.T) {
			root := absentPackageProject(t, "", map[string]string{"classes/UseStub.cls": `@IsTest private class UseStub {
 @IsTest static void readStub() {
 lib__Item__c item=new lib__Item__c();
 ` + body + `
 }
 }`})
			runPackageSourceTest(t, root)
		})
	}
}

func TestPackageManagedLabelStub(t *testing.T) {
	for _, prefix := range []string{"Label", "System.Label"} {
		t.Run(prefix, func(t *testing.T) {
			root := absentPackageProject(t, "", map[string]string{"classes/UseLabel.cls": `@IsTest private class UseLabel {
 @IsTest static void readStub() {
 System.assertEquals('Dependency_Message',` + prefix + `.ext.Dependency_Message);
 }
 }`})
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/ext__Widget__c/ext__Widget__c.object-meta.xml"), packageItemObject)
			runPackageSourceTest(t, root)
		})
	}
}

func TestPackageLabelLanguage(t *testing.T) {
	root := t.TempDir()
	labels := func(dir, ns, lang, value string) {
		writeFile(t, filepath.Join(dir, "sfdx-project.json"), `{"sourceApiVersion":"68.0","namespace":"`+ns+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		writeFile(t, filepath.Join(dir, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>Greeting</fullName><language>`+lang+`</language><protected>false</protected><value>`+value+`</value></labels></CustomLabels>`)
	}
	provider := filepath.Join(root, "provider")
	labels(provider, "lib", "fr", "bonjour")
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
	consumer := filepath.Join(root, "consumer")
	labels(consumer, "", "en_US", "local")
	writeFile(t, filepath.Join(consumer, "glade.yml"), "project:\n  managedPackageDependencies: [\"lib:artifact:../provider.json\"]\n")
	path := filepath.Join(consumer, "force-app/main/default/classes/LabelLanguage.cls")
	writeFile(t, path, `@IsTest private class LabelLanguage {
 @IsTest static void localMaster() {
 System.assertEquals('local',System.Label.get('', 'Greeting', 'fr'));
 System.assertEquals(false,System.Label.translationExists('', 'Greeting', 'fr'));
 }
 }`)
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	runPackageSourceTest(t, consumer)
}

func TestPackageNestedFieldOwners(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	for _, ns := range []string{"left", "right"} {
		sub := filepath.Join(root, "force-app", ns)
		writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"`+ns+`","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
		writeFile(t, filepath.Join(sub, "src/objects/Account/fields/Code__c.field-meta.xml"), `<CustomField><fullName>Code__c</fullName><label>Code</label><type>Text</type><length>20</length></CustomField>`)
	}
	writeHarnessAccessPermissionSet(t, root, "AccountAccess", "Account", []string{"left__Code__c", "right__Code__c"}, false)
	index := loadTestIndex(t, root)
	inBothTiers(t, func(t *testing.T) {
		code := `Account a = new Account();
 a.put('left__Code__c','a');
 System.assertEquals(null,a.get('right__Code__c'));
 a.put('right__Code__c','b');
 System.debug('OBS|'+a.get('left__Code__c')+a.get('right__Code__c'));`
		if got := accessModeOutcome(t, index, code, "68.0", "AccountAccess"); got != "ab" {
			t.Errorf("fields from two projects = %s", got)
		}
		code = `Account a = new Account();
 a.right__Code__c = 'b';
 a.left__Code__c = 'a';
 System.debug('OBS|'+a.left__Code__c+a.right__Code__c);`
		if got := accessModeOutcome(t, index, code, "68.0", "AccountAccess"); got != "ab" {
			t.Errorf("typed fields from two projects = %s", got)
		}
	})
}

// The producing project owns the record, even on another project's type.
// NATIVE custom_metadata_owner_namespace/native/api68/org.tsv:2-5.
func TestPackageNestedMetadataRecords(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	sub := filepath.Join(root, "force-app/sub")
	writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"sub","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
	for _, dir := range []string{filepath.Join(root, "force-app/main/default"), filepath.Join(sub, "src")} {
		writeFile(t, filepath.Join(dir, "objects/Flag__mdt/Flag__mdt.object-meta.xml"), `<CustomObject><label>Flag</label><pluralLabel>Flags</pluralLabel><visibility>Public</visibility><fields><fullName>Code__c</fullName><label>Code</label><type>Text</type><length>20</length></fields></CustomObject>`)
	}
	writeFile(t, filepath.Join(sub, "src/customMetadata/Flag.Enabled.md-meta.xml"), `<CustomMetadata><label>Enabled</label><values><field>Code__c</field><value>blue</value></values></CustomMetadata>`)
	writeFile(t, filepath.Join(sub, "src/objects/Flag__mdt/records/Second.md-meta.xml"), `<CustomMetadata><label>Second</label></CustomMetadata>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/customMetadata/sub__Flag.Subscriber.md-meta.xml"), `<CustomMetadata><label>Subscriber</label></CustomMetadata>`)
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	if got := len(org.Objects["Flag__mdt"].Records); got != 0 {
		t.Errorf("local records = %d", got)
	}
	if got := len(org.Objects["sub__Flag__mdt"].Records); got != 3 {
		t.Errorf("nested records = %d", got)
	}
	inBothTiers(t, func(t *testing.T) {
		const code = `sub__Flag__mdt f = [SELECT DeveloperName,NamespacePrefix,QualifiedApiName,sub__Code__c FROM sub__Flag__mdt WHERE DeveloperName='Enabled'];
 System.debug('OBS|'+f.DeveloperName+'|'+f.NamespacePrefix+'|'+f.QualifiedApiName+'|'+f.sub__Code__c+'|'+[SELECT Id FROM Flag__mdt].size());`
		if got := accessModeOutcome(t, index, code, "68.0"); got != "Enabled|sub|sub__Enabled|blue|0" {
			t.Errorf("metadata = %s", got)
		}
		const other = `System.debug('OBS|'+[SELECT QualifiedApiName FROM sub__Flag__mdt WHERE DeveloperName='Subscriber'].QualifiedApiName);`
		if got := accessModeOutcome(t, index, other, "68.0"); got != "Subscriber" {
			t.Errorf("subscriber record = %s", got)
		}
	})
}

func TestPackageNestedLabelFiles(t *testing.T) {
	root := emptyProjectAtAPI(t, "68.0")
	sub := filepath.Join(root, "force-app/sub")
	writeFile(t, filepath.Join(sub, "sfdx-project.json"), `{"namespace":"sub","sourceApiVersion":"68.0","packageDirectories":[{"path":"src","default":true}]}`)
	writeFile(t, filepath.Join(sub, "src/labels/CustomLabels.labels-meta.xml"), `<CustomLabels><labels><fullName>Greeting</fullName><language>en_US</language><value>Hello</value></labels></CustomLabels>`)
	writeFile(t, filepath.Join(sub, "src/translations/fr.translation-meta.xml"), `<Translations><customLabels><name>Greeting</name><label>Bonjour</label></customLabels></Translations>`)
	index := loadTestIndex(t, root)
	inBothTiers(t, func(t *testing.T) {
		const code = `System.debug('OBS|'+System.Label.sub.Greeting+'|'+System.Label.get('sub','Greeting','fr')+'|'+System.Label.translationExists('sub','Greeting','fr'));`
		if got := accessModeOutcome(t, index, code, "68.0"); got != "Hello|Bonjour|true" {
			t.Errorf("nested label = %s", got)
		}
	})
}
