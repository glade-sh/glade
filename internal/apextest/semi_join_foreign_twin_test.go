package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// NATIVE semi_join_package_twin/org.tsv anonymous 50.0, 62.0, 67.0, 68.0.
// Keep the local and own-namespace controls with populated tables.
func TestSemiJoinForeignTwinWithRows(t *testing.T) {
	const missing = `SOQL query references unknown SObject "SBQQ__Quote__c"`
	const unsupported = "sObject type 'SBQQ__Quote__c' is not supported."
	meta := func(kind, body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata">` + body + `</` + kind + `>`
	}
	object := meta("CustomObject", "<label>O</label><pluralLabel>Os</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel>")
	lookup := func(name, target, rel string) string {
		return meta("CustomField", "<fullName>"+name+"</fullName><label>L</label><type>Lookup</type><referenceTo>"+target+"</referenceTo><relationshipName>"+rel+"</relationshipName><deleteConstraint>SetNull</deleteConstraint>")
	}
	rows := []struct{ ns, query, static, run string }{
		{"", "SELECT Id FROM OrderNote__c WHERE LocalQuote__c IN (SELECT Id FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Code__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Local__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Acc__c FROM SBQQ__Quote__c WHERE Local__c = 'x')", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Acc__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM OrderNote__c WHERE LocalQuote__c NOT IN (SELECT Id FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id NOT IN (SELECT Code__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id NOT IN (SELECT Local__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id NOT IN (SELECT Acc__c FROM SBQQ__Quote__c WHERE Local__c = 'x')", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id NOT IN (SELECT Acc__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Quote__c WHERE Id IN (SELECT Parent__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Quote__c WHERE Parent__c IN (SELECT Id FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM Quote__c WHERE Id IN (SELECT Local__c FROM SBQQ__Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM SBQQ__Quote__c WHERE Id IN (SELECT Parent__c FROM Quote__c)", missing, unsupported},
		{"", "SELECT Id FROM SBQQ__Quote__c WHERE Acc__c IN (SELECT Id FROM Account)", missing, unsupported},
		{"", "SELECT Id FROM SBQQ__Quote__c WHERE Acc__c NOT IN (SELECT Id FROM Account)", missing, unsupported},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Local__c FROM Quote__c)", "SOQL query references unknown field Quote__c.Local__c", `No such column 'Local__c' on entity 'Quote__c'`},
		{"", "SELECT Id FROM Account WHERE Id IN (SELECT Code__c FROM Quote__c)", `semi join sub selects can only query id fields, cannot use: 'Code__c'`, `semi join sub selects can only query id fields, cannot use: 'Code__c'`},
		{"", "SELECT Id FROM Quote__c WHERE Parent__c IN (SELECT Id FROM Quote__c)", "The inner and outer selects should not be on the same object type", "The inner and outer selects should not be on the same object type"},
		{"own", "SELECT Id FROM Account WHERE Id IN (SELECT Code__c FROM own__Quote__c)", "", `semi join sub selects can only query id fields, cannot use: 'Code__c'`},
		{"own", "SELECT Id FROM Account WHERE Id IN (SELECT Local__c FROM own__Quote__c)", "SOQL query references unknown field own__Quote__c.Local__c", `No such column 'Local__c' on entity 'own__Quote__c'`},
		{"own", "SELECT Id FROM Quote__c WHERE Parent__c IN (SELECT Id FROM own__Quote__c)", "The inner and outer selects should not be on the same object type", "The inner and outer selects should not be on the same object type"},
	}
	const setup = "Account a=new Account(Name='a'); insert a; insert new Account(Name='b'); Quote__c q=new Quote__c(Acc__c=a.Id, Code__c='x'); insert q; Quote__c r=new Quote__c(Parent__c=q.Id); insert r; insert new OrderNote__c(LocalQuote__c=q.Id); insert new OrderNote__c(); "
	for _, ns := range []string{"", "own"} {
		root := emptyProjectAtAPI(t, "62.0")
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0","namespace":"`+ns+`"}`)
		// Declared nowhere, the prefix would stand for the local twin.
		writeFile(t, filepath.Join(root, "glade.yml"), "project:\n  externalNamespaces: [\"SBQQ\"]\n")
		write := func(path, data string) {
			writeFile(t, filepath.Join(root, "force-app/main/default/objects", path), data)
		}
		for _, name := range []string{"Quote__c", "OrderNote__c"} {
			write(name+"/"+name+".object-meta.xml", object)
		}
		write("Quote__c/fields/Acc__c.field-meta.xml", lookup("Acc__c", "Account", "Quotes"))
		write("Quote__c/fields/Parent__c.field-meta.xml", lookup("Parent__c", "Quote__c", "Parents"))
		write("Quote__c/fields/Code__c.field-meta.xml", meta("CustomField", "<fullName>Code__c</fullName><label>Code</label><type>Text</type><length>20</length>"))
		write("OrderNote__c/fields/LocalQuote__c.field-meta.xml", lookup("LocalQuote__c", "Quote__c", "Notes"))
		access := ""
		for _, field := range []string{"Quote__c.Acc__c", "Quote__c.Parent__c", "Quote__c.Code__c", "OrderNote__c.LocalQuote__c"} {
			access += "<fieldPermissions><editable>true</editable><field>" + field + "</field><readable>true</readable></fieldPermissions>"
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/profiles/Admin.profile-meta.xml"), meta("Profile", access))
		index := loadTestIndex(t, root)
		for _, tc := range rows {
			if tc.ns != ns {
				continue
			}
			inline := setup + "System.debug('OBS|'+[" + tc.query + "].size());"
			dynamic := setup + "try { System.debug('OBS|'+Database.query('" + strings.ReplaceAll(tc.query, "'", `\'`) + "').size()); } catch(Exception e){ System.debug('OBS|'+e.getTypeName()+'|'+e.getMessage()); }"
			static := ""
			for _, item := range sema.AnalyzeAnonymous(index, inline, "62.0").Diagnostics {
				if item.Severity == diagnostic.Error {
					static = item.Message
					break
				}
			}
			if (tc.static == "") != (static == "") || !strings.Contains(static, tc.static) {
				t.Errorf("%s\n static = %q\n want %q", tc.query, static, tc.static)
			}
			check := func(route, got string) {
				if got != tc.run && (tc.run == "1" || !strings.Contains(got, tc.run)) {
					t.Errorf("%s\n %s = %q\n want %q", tc.query, route, got, tc.run)
				}
			}
			if static == "" {
				check("inline", accessModeOutcome(t, index, inline, "62.0"))
			}
			check("dynamic", accessModeOutcome(t, index, dynamic, "62.0"))
		}
	}
}
