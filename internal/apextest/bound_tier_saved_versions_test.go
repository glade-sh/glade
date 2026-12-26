package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The rules that follow the version a class was saved with, asked in classes of
// one text and several versions that call each other: a field that was not
// queried on a record that changed, a list setting without a name, a private
// inner class by name, a list as an SObject. The class whose code runs decides,
// whoever calls it, in both tiers.
func TestBoundBodiesFollowTheSavedVersionOfTheirClass(t *testing.T) {
	const text = `public class SELF {
	class Hidden { }
	public static String unqueried(Account row) {
		row.Site = 'changed';
		try { return 'null ' + row.Name; } catch (SObjectException e) { return 'refused'; }
	}
	public static String without(String name) { return 'first ' + (Pick__c.getInstance(name) != null) + (Pick__c.getValues(name) != null); }
	public static String inner() { return 'inner ' + (Type.forName('Saved62.Hidden') != null) + (Type.forName('Saved24.Hidden') != null); }
	public static String record(Object value) { return 'record ' + (value instanceof SObject); }
	public static String all(Account row) {
		Object rows = new List<Account>{ row };
		return 'SELF ' + unqueried(row) + ', ' + without(null) + ', ' + inner() + ', ' + record(rows);
	}
	public static String through(Integer depth, List<String> said) {
		said.add(all([SELECT Id FROM Account LIMIT 1]));
		if (depth > 0) { NEXT.through(depth - 1, said); said.add(all([SELECT Id FROM Account LIMIT 1])); }
		return String.join(said, '; ');
	}
	public String own(Integer depth) { return depth == 0 ? all([SELECT Id FROM Account LIMIT 1]) : new NEXT().own(depth - 1) + '; ' + all([SELECT Id FROM Account LIMIT 1]); }
}`
	versions := []string{"24", "62", "36", "43", "37", "50"}
	root := t.TempDir()
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	writeFile(t, filepath.Join(base, "objects/Pick__c/Pick__c.object-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><customSettingsType>List</customSettingsType><label>Pick</label><visibility>Public</visibility></CustomObject>`)
	class := func(name, version, source string) {
		writeFile(t, filepath.Join(base, "classes", name+".cls"), source)
		writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+version+`.0</apiVersion><status>Active</status></ApexClass>`)
	}
	for i, version := range versions {
		next := versions[(i+1)%len(versions)]
		class("Saved"+version, version, strings.NewReplacer("SELF", "Saved"+version, "NEXT", "Saved"+next).Replace(text))
		var calls strings.Builder
		for j := range versions {
			fmt.Fprintf(&calls, "\t\tSystem.debug(Saved%s.all([SELECT Id FROM Account LIMIT 1]));\n", versions[(i+j)%len(versions)])
		}
		class("From"+version+"Test", version, `@IsTest private class From`+version+`Test {
	@TestSetup static void rows() { insert new Account(Name = 'one'); insert new Pick__c(Name = 'first'); }
	static void ask() {
`+calls.String()+`		System.debug(Saved`+version+`.through(7, new List<String>()));
		System.debug(new Saved`+version+`().own(7));
	}
	@IsTest static void once() { ask(); }
	@IsTest static void again() { for (Integer i = 0; i < 2; i++) { ask(); } }
}`)
	}
	interpreter := runProgram(t, root, false, false)
	if len(interpreter) != 2*len(versions) {
		t.Fatalf("%d tests ran, want %d", len(interpreter), 2*len(versions))
	}
	answers := map[string]map[string]bool{}
	for test, lines := range interpreter {
		if !slices.Contains(lines, "ends pass") {
			t.Fatalf("%s: %q", test, lines)
		}
		for _, line := range lines {
			for _, said := range strings.Split(line, "; ") {
				if name, answer, ok := strings.Cut(said, " "); ok && strings.HasPrefix(name, "Saved") {
					if answers[name] == nil {
						answers[name] = map[string]bool{}
					}
					answers[name][answer] = true
				}
			}
		}
	}
	distinct := map[string]bool{}
	for name, said := range answers {
		if len(said) != 1 {
			t.Errorf("%s gives %d answers: %v", name, len(said), said)
		}
		for answer := range said {
			distinct[answer] = true
		}
	}
	if len(answers) != len(versions) || len(distinct) < 4 {
		t.Errorf("the versions do not differ enough to tell them apart: %v", answers)
	}
	for _, tier := range []struct {
		name     string
		verify   bool
		machines int
	}{{"bound", false, 1}, {"checked", true, 1}, {"several machines", false, 8}} {
		t.Run(tier.name, func(t *testing.T) {
			for test, lines := range runProgramOn(t, root, true, tier.verify, tier.machines) {
				if !slices.Equal(lines, interpreter[test]) {
					t.Errorf("%s\ninterpreter %q\nbound       %q", test, interpreter[test], lines)
				}
			}
		})
	}
}
