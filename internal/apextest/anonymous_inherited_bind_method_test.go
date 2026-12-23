package apextest

import (
	"path/filepath"
	"testing"
)

// A class of anonymous Apex may bind a method that it inherits from a project
// class. The checks of the block itself do not read its classes, so they do not
// miss the method.
func TestAnonymousBindCallsInheritedMethod(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := emptyProjectAtAPI(t, api)
			class := filepath.Join(root, "force-app/main/default/classes/ProjBase.cls")
			writeFile(t, class, "public virtual class ProjBase { public Set<Id> open() { return new Set<Id>(); } public Set<Id> pick(String name) { return new Set<Id>(); } }")
			writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			for name, code := range map[string]string{
				"direct":   "class Kid extends ProjBase { public List<Account> go() { return [SELECT Id FROM Account WHERE Id IN :open()]; } }\nSystem.debug('OBS|' + new Kid().go().size());",
				"argument": "class Kid extends ProjBase { public List<Account> go(String n) { return [SELECT Id FROM Account WHERE Id IN :pick(n)]; } }\nSystem.debug('OBS|' + new Kid().go('x').size());",
				"twoSteps": "class Mid extends ProjBase { }\nclass Kid extends Mid { public List<Account> go() { return [SELECT Id FROM Account WHERE Id IN :open()]; } }\nSystem.debug('OBS|' + new Kid().go().size());",
			} {
				if got := userAccessAnonymousOutcome(t, index, code, api); got != "0" {
					t.Errorf("%s: %s", name, got)
				}
			}
			const missing = "Method does not exist or incorrect signature: void missing() from the type anon"
			if got := userAccessAnonymousOutcome(t, index, "List<Account> r = [SELECT Id FROM Account WHERE Name = :missing()];", api); got != missing {
				t.Errorf("missing method: %s", got)
			}
		})
	}
}
