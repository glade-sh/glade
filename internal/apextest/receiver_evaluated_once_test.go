package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// onceForm is one use of a receiver, or another operand, that throws or is null.
// Its body runs in the test method, in anonymous Apex, or as a method of class
// Once, where the names need no type in front.
type onceForm struct {
	name string
	body string
	want string // the exception and how often the operand was evaluated
	in   string // "" outside of Once, "static" or "instance" for a method of it
}

const (
	firstFault = "Once.OnceException:ask 1, asked 1"
	nullFault  = "System.NullPointerException:Attempt to de-reference a null object, asked 1"
)

// Every accessor and method of Once that throws counts, and its message has the
// count: a second evaluation shows in both. The captured rows are in
// TestGetterThatThrowsNativeConformance. These add forms and run every form in
// anonymous Apex too.
var onceForms = []onceForm{
	{name: "staticProperty", body: "Once.one.told();", want: firstFault},
	{name: "propertyThatThrowsOnlyOnce", body: "Once.lazy.told();", want: firstFault},
	{name: "constructorInGetter", body: "Once.built.told();", want: firstFault},
	{name: "behindStaticProperty", body: "Once.one.part.told();", want: firstFault},
	{name: "nullStaticProperty", body: "Once.none.told();", want: nullFault},
	{name: "behindNullStaticProperty", body: "Once.none.part.told();", want: nullFault},
	{name: "chainedCall", body: "Once.one.same().told();", want: firstFault},
	{name: "safeCall", body: "Once.one?.told();", want: firstFault},
	{name: "safeCallBehindProperty", body: "Once.one.part?.told();", want: firstFault},
	{name: "fieldRead", body: "Integer n = Once.one.n;", want: firstFault},
	{name: "fieldReadOfNull", body: "Integer n = Once.none.n;", want: nullFault},
	{name: "fieldWrite", body: "Once.one.n = 1;", want: firstFault},
	{name: "fieldWriteToNull", body: "Once.none.n = 1;", want: nullFault},
	{name: "compoundWrite", body: "Once.one.n += 1;", want: firstFault},
	{name: "compoundWriteToNull", body: "Once.none.n += 1;", want: nullFault},
	{name: "increment", body: "Once.one.n++;", want: firstFault},
	{name: "listElement", body: "Once.oneList[0].told();", want: firstFault},
	{name: "listAdd", body: "Once.oneList.add(new Once.Part());", want: firstFault},
	{name: "mapGet", body: "Once.oneMap.get('a');", want: firstFault},
	{name: "mapKeySet", body: "Once.oneMap.keySet();", want: firstFault},
	{name: "mapSizeOfNull", body: "Once.noneMap.size();", want: nullFault},
	{name: "stringLength", body: "Once.oneText.length();", want: firstFault},
	{name: "recordField", body: "Integer n = Once.oneRecord.Name.length();", want: firstFault},
	{name: "recordPut", body: "Once.oneRecord.put('Name', 'a');", want: firstFault},
	{name: "recordFieldAddError", body: "Once.oneRecord.Name.addError('a');", want: firstFault},
	{name: "argument", body: "Once.echo(Once.one);", want: firstFault},
	{name: "argumentWithCall", body: "Once.echo(Once.one.told());", want: firstFault},
	{name: "indexExpression", body: "Integer n = new List<Integer>{ 1 }[Once.one.n];", want: firstFault},
	{name: "forEach", body: "for (Once.Part part : Once.oneList) { part.told(); }", want: firstFault},
	{name: "messageAboutAName", body: "Once.strange.told();", want: "Once.OnceException:unknown variable \"a\" 1, asked 1"},
	{name: "queryBindProperty", body: "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Once.oneText];", want: firstFault},
	{name: "queryBindBehindProperty", body: "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Once.one.text];", want: firstFault},
	{name: "queryBindBehindNull", body: "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Once.none.text];", want: nullFault},
	{name: "queryBindMethod", body: "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Once.refused()];", want: firstFault},
	{name: "queryBindMethodBehindProperty", body: "List<Account> rows = [SELECT Id FROM Account WHERE Name = :Once.one.told()];", want: firstFault},
	{name: "queryBindLimit", body: "List<Account> rows = [SELECT Id FROM Account LIMIT :Once.one.n];", want: firstFault},
	{name: "searchBind", body: "List<List<SObject>> rows = [FIND :Once.oneText IN ALL FIELDS RETURNING Account(Id)];", want: firstFault},
	{name: "searchBindInWhere", body: "List<List<SObject>> rows = [FIND 'abc' IN ALL FIELDS RETURNING Account(Id WHERE Name = :Once.oneText)];", want: firstFault},

	{name: "ownStaticProperty", in: "static", body: "one.told();", want: firstFault},
	{name: "behindOwnStaticProperty", in: "static", body: "one.part.told();", want: firstFault},
	{name: "nullOwnStaticProperty", in: "static", body: "none.told();", want: nullFault},
	{name: "behindNullOwnStaticProperty", in: "static", body: "none.part.told();", want: nullFault},
	{name: "ownStaticList", in: "static", body: "oneList.add(new Part());", want: firstFault},
	{name: "ownStaticMap", in: "static", body: "oneMap.get('a');", want: firstFault},
	{name: "ownStaticRecordFieldAddError", in: "static", body: "oneRecord.Name.addError('a');", want: firstFault},
	{name: "nullOwnStaticRecordFieldAddError", in: "static", body: "noneRecord.Name.addError('a');", want: nullFault},
	{name: "ownStaticMessageAboutAName", in: "static", body: "strange.told();", want: "Once.OnceException:unknown variable \"a\" 1, asked 1"},

	{name: "ownProperty", in: "instance", body: "own.told();", want: firstFault},
	{name: "ownPropertyOfThis", in: "instance", body: "this.own.told();", want: firstFault},
	{name: "behindOwnProperty", in: "instance", body: "own.part.told();", want: firstFault},
	{name: "nullOwnProperty", in: "instance", body: "ownNone.told();", want: nullFault},
	{name: "behindNullOwnProperty", in: "instance", body: "ownNone.part.told();", want: nullFault},
	{name: "behindNullOwnPropertyOfThis", in: "instance", body: "this.ownNone.part.told();", want: nullFault},
	{name: "ownFieldRead", in: "instance", body: "Integer n = own.n;", want: firstFault},
	{name: "ownFieldWrite", in: "instance", body: "own.n = 1;", want: firstFault},
	{name: "ownList", in: "instance", body: "ownList.add(1);", want: firstFault},
	{name: "ownListElement", in: "instance", body: "Integer n = ownList[0];", want: firstFault},
	{name: "ownMap", in: "instance", body: "ownMap.get('a');", want: firstFault},
	{name: "ownMessageAboutAName", in: "instance", body: "ownStrange.told();", want: "Once.OnceException:unknown variable \"a\" 1, asked 1"},
	{name: "ownStaticPropertyFromInstance", in: "instance", body: "one.told();", want: firstFault},
	{name: "propertyNamedAsItsType", in: "instance", body: "Target.told();", want: firstFault},
	{name: "behindPropertyNamedAsItsType", in: "instance", body: "Target.part.told();", want: firstFault},
	{name: "propertyNamedAsItsObject", in: "instance", body: "Integer n = Account.Name.length();", want: firstFault},
	{name: "propertyOfBaseClass", in: "instance", body: "inherited1.told();", want: firstFault},
}

const onceHead = `public class Once extends OnceBase {
	public class OnceException extends Exception {}
	public class Part {
		public Integer n = 0;
		public String text = 'text';
		public Part part;
		public String told() { return 'told'; }
		public Part same() { return this; }
	}
	public class Target {
		public Part part;
		public String told() { return 'told'; }
	}
	public class Broken {
		public Broken() { Once.refuse(); }
		public String told() { return 'told'; }
	}
	public static Integer asked = 0;
	public static void refuse() {
		asked++;
		throw new OnceException('ask ' + asked);
	}
	public static String refused() {
		refuse();
		return 'refused';
	}
	public static Object echo(Object value) { return value; }
	public static Part one { get { refuse(); return null; } }
	public static Part none { get { asked++; return null; } }
	public static Part lazy { get { if (asked == 0) { refuse(); } asked++; return new Part(); } }
	public static Broken built { get { return new Broken(); } }
	public static Part strange { get { asked++; throw new OnceException('unknown variable "a" ' + asked); } }
	public static String oneText { get { refuse(); return null; } }
	public static Account oneRecord { get { refuse(); return null; } }
	public static Account noneRecord { get { asked++; return null; } }
	public static List<Part> oneList { get { refuse(); return null; } }
	public static Map<String, Part> oneMap { get { refuse(); return null; } }
	public static Map<String, Part> noneMap { get { asked++; return null; } }
	public Part own { get { refuse(); return null; } }
	public Part ownNone { get { asked++; return null; } }
	public Part ownStrange { get { asked++; throw new OnceException('unknown variable "a" ' + asked); } }
	public List<Integer> ownList { get { refuse(); return null; } }
	public Map<String, Integer> ownMap { get { refuse(); return null; } }
	public Target Target { get { refuse(); return null; } }
	public Account Account { get { refuse(); return null; } }
`

const onceBase = `public virtual class OnceBase {
	public Once.Part inherited1 { get { Once.refuse(); return null; } }
}`

func onceProject(t *testing.T, api string, forms []onceForm) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	var class, tests strings.Builder
	class.WriteString(onceHead)
	tests.WriteString("@IsTest private class OnceTest {\n")
	for _, form := range forms {
		switch form.in {
		case "static":
			fmt.Fprintf(&class, "\tpublic static void %s() { %s }\n", form.name, form.body)
		case "instance":
			fmt.Fprintf(&class, "\tpublic void %s() { %s }\n", form.name, form.body)
		}
		fmt.Fprintf(&tests, "\t@IsTest static void %s() { %s }\n", form.name, form.program())
	}
	class.WriteString("}\n")
	tests.WriteString("}\n")
	for name, source := range map[string]string{"Once": class.String(), "OnceBase": onceBase, "OnceTest": tests.String()} {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	return root
}

// program is the form in a try statement, with what came out of it as debug text.
func (form onceForm) program() string {
	body := form.body
	switch form.in {
	case "static":
		body = "Once." + form.name + "();"
	case "instance":
		body = "new Once()." + form.name + "();"
	}
	return "String out = 'no exception'; try { " + body + " } catch (Exception e) { out = e.getTypeName() + ':' + e.getMessage(); } System.debug(out + ', asked ' + Once.asked);"
}

func runOnceForms(t *testing.T, forms []onceForm) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		index := loadTestIndex(t, onceProject(t, api, forms))
		t.Run(api+"/istest", func(t *testing.T) {
			said := map[string]string{}
			run := Run(index, Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
				said[method] = strings.Join(lines, "\n")
			}})
			if got := run.Summary(); got.Passed != len(forms) {
				t.Errorf("summary %+v, first problem %q", got, firstRunProblem(run))
			}
			for _, form := range forms {
				if said[form.name] != form.want {
					t.Errorf("%s:\n got %s\nwant %s", form.name, said[form.name], form.want)
				}
			}
		})
		t.Run(api+"/anonymous", func(t *testing.T) {
			runner := requestRunner(t, index, api)
			for _, form := range forms {
				program, err := vm.CompileAnonymousWithOptions(form.program(), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", form.name, err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Errorf("%s: %v", form.name, err)
				}
				if got := strings.Join(result.Debug, "\n"); got != form.want {
					t.Errorf("%s:\n got %s\nwant %s", form.name, got, form.want)
				}
			}
		})
	}
}

func TestReceiverThatThrowsIsEvaluatedOnce(t *testing.T) {
	runOnceForms(t, onceForms)
}

// A failure that Apex can not catch in a getter ends the run, and the getter is
// not evaluated again on the way out.
func TestUncatchableFailureOfReceiverIsRaisedOnce(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(classes, "Ended.cls"), `public class Ended {
	public static Integer asked = 0;
	public Integer n;
	public String told() { return 'told'; }
	public static Ended one { get { asked++; System.assert(false, 'ask ' + asked); return null; } }
	public Ended own { get { asked++; System.assert(false, 'ask ' + asked); return null; } }
	public void callOwn() { own.told(); }
}`)
	writeFile(t, filepath.Join(classes, "EndedTest.cls"), `@IsTest private class EndedTest {
	@IsTest static void staticProperty() { try { Ended.one.told(); } catch (Exception e) { System.debug('caught'); } }
	@IsTest static void ownProperty() { try { new Ended().callOwn(); } catch (Exception e) { System.debug('caught'); } }
}`)
	said := map[string]string{}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
		said[method] = strings.Join(lines, "\n")
	}})
	seen := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			seen++
			if said[c.MethodName] != "" {
				t.Errorf("%s: %s", c.MethodName, said[c.MethodName])
			}
			if c.Problem == nil {
				t.Errorf("%s: no problem", c.MethodName)
			} else if c.Problem.Message != "Assertion Failed: ask 1" {
				t.Errorf("%s: %s: %s", c.MethodName, c.Problem.Type, c.Problem.Message)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("cases %d", seen)
	}
}
