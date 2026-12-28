package apextest

import (
	"path/filepath"
	"testing"
)

// Every object of the global describe answers the describe of each of its
// fields, so a walk over all reference fields ends.
func TestEveryGlobalDescribeFieldAnswers(t *testing.T) {
	// A Developer scratch definition lists more objects than the schema holds.
	for name, definition := range map[string]string{"project": "", "developer": `{"edition":"Developer"}`} {
		t.Run(name, func(t *testing.T) { walkEveryGlobalDescribeField(t, definition) })
	}
}

func walkEveryGlobalDescribeField(t *testing.T, definition string) {
	root := t.TempDir()
	if definition != "" {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
	}
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "WalkTest.cls"), `@IsTest private class WalkTest {
 @IsTest static void walk() {
  Map<String,Schema.SObjectType> g = Schema.getGlobalDescribe();
  List<String> failed = new List<String>();
  for (String name : g.keySet()) {
   try {
    for (Schema.SObjectField f : g.get(name).getDescribe().fields.getMap().values()) { f.getDescribe().getReferenceTo(); }
   } catch (Exception e) { failed.add(name + ' ' + e.getMessage()); }
   if (failed.size() > 20) break;
  }
  System.assert(failed.isEmpty(), String.join(failed, ' | '));
 }
}`)
	writeFile(t, filepath.Join(classes, "WalkTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion></ApexClass>`)
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true}).Suites {
		for _, result := range suite.Cases {
			if result.Problem != nil {
				t.Errorf("%s: %s", result.Problem.Type, result.Problem.Message)
			}
		}
	}
}
