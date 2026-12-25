package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// A bind of a query runs once, and a failure in it ends the query as it is: an
// exception keeps its type, and a failed assertion can not be caught.
func TestFailureInQueryBind(t *testing.T) {
	const class = `public class Bound {
	public static Integer asked = 0;
	public static List<String> names { get { asked++; return new List<String>{ 'a' }; } }
	public static List<List<String>> lists { get { asked++; return new List<List<String>>{ new List<String>{ 'a' } }; } }
	public static List<String> refuses { get { asked++; throw new QueryException('refused ' + asked); } }
	public static List<String> asserts { get { asked++; System.assert(false, 'ask ' + asked); return null; } }
	public static Integer limited { get { asked++; System.assert(false, 'ask ' + asked); return 1; } }
}`
	forms := []struct{ name, query, said, problem string }{
		{"rows", "insert new Account(Name = 'a'); List<Account> rows = [SELECT Id FROM Account WHERE Name = :Bound.names[0]]; System.assertEquals(1, rows.size());", "asked 1", ""},
		{"count", "Integer n = [SELECT COUNT() FROM Account WHERE Name = :Bound.names[0]]; System.assertEquals(0, n);", "asked 1", ""},
		{"countAsObject", "Object n = [SELECT COUNT() FROM Account WHERE Name = :Bound.names[0]]; System.assertEquals(0, n);", "asked 1", ""},
		{"countInExpression", "System.assertEquals(1, 1 + [SELECT COUNT() FROM Account WHERE Name = :Bound.names[0]]);", "asked 1", ""},
		{"countIn", "Object n = [SELECT COUNT() FROM Account WHERE Name IN :Bound.lists[0]]; System.assertEquals(0, n);", "asked 1", ""},
		{"exception", "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Bound.refuses[0]];", "refused 1; asked 1", ""},
		{"assertion", "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Bound.asserts[0]];", "", "Assertion Failed: ask 1"},
		{"assertionInGetter", "List<Account> rows = [SELECT Id FROM Account LIMIT :Bound.limited];", "", "Assertion Failed: ask 1"},
	}
	test := "@IsTest private class BoundTest {\n"
	for _, form := range forms {
		test += "\t@IsTest static void " + form.name + "() { String out = ''; try { " + form.query + " } catch (QueryException e) { out = e.getMessage() + '; '; } System.debug(out + 'asked ' + Bound.asked); }\n"
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			for name, source := range map[string]string{"Bound": class, "BoundTest": test + "}\n"} {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			said := map[string]string{}
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			problems := map[string]string{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						problems[c.MethodName] = c.Problem.Message
					}
				}
			}
			for _, form := range forms {
				if said[form.name] != form.said || problems[form.name] != form.problem {
					t.Errorf("%s: got %q %q, want %q %q", form.name, said[form.name], problems[form.name], form.said, form.problem)
				}
			}
		})
	}
}
