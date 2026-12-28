package apextest

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The receiver of a call runs before its arguments, and the null check comes
// after them. The right side of an assignment runs before its target. The captured
// rows are in receiver_then_argument and null_on_the_way, and with getters in
// getter_that_throws; these add forms and routes. Every getter and method adds its name to the trail.
func TestReceiverRunsBeforeArguments(t *testing.T) { inBothTiers(t, receiverRunsBeforeArguments) }

func receiverRunsBeforeArguments(t *testing.T) {
	const class = `public class Turn {
	public static String trail = '';
	public String label = 'object';
	public static Turn plain = new Turn();
	private static List<String> stored = new List<String>{ 'seed' };
	public static void add(String text) { trail += text + ';'; }
	public static String arg(String text) { add(text); return text; }
	public static Integer index() { add('index'); return 0; }
	public static String grow() { add('grow'); stored.add('grown'); return 'last'; }
	public static Turn item { get { add('item'); return new Turn(); } }
	public static Turn none { get { add('none'); return null; } }
	public static Turn boom { get { add('boom'); throw new IllegalArgumentException('boom'); } }
	public static List<String> items { get { add('items'); return stored; } }
	public static Account record { get { add('record'); return new Account(); } }
	public Turn own { get { add('own'); return new Turn(); } }
	public Turn field = null;
	public static List<String> getItems() { add('getItems'); return stored; }
	public static Turn make(String text) { add('make'); return new Turn(); }
	public String take(String text) { add('take'); return label; }
	public String take(Turn other) { add('take'); return label; }
	public void callOwn() { own.take(arg('x')); this.own.take(arg('y')); }
	public static void callBare() { item.take(arg('x')); }
}`
	forms := []struct{ name, body, want string }{
		{"staticProperty", "Turn.item.take(Turn.arg('x'));", "item;x;take;"},
		{"nullProperty", "Turn.none.take(Turn.arg('x'));", "none;x;System.NullPointerException"},
		{"nullPropertyWithSafeCall", "Turn.none?.take(Turn.arg('x'));", "none;"},
		{"propertyThatThrows", "Turn.boom.take(Turn.arg('x'));", "boom;System.IllegalArgumentException"},
		{"propertyOfVariable", "Turn t = new Turn(); t.own.take(Turn.arg('x'));", "own;x;take;"},
		{"propertyBehindStaticProperty", "Turn.item.own.take(Turn.arg('x'));", "item;own;x;take;"},
		{"propertiesOfThis", "new Turn().callOwn();", "own;x;take;own;y;take;"},
		{"propertyOfOwnClass", "Turn.callBare();", "item;x;take;"},
		{"argumentWithItsOwnReceiver", "Turn.item.take(Turn.item.take(Turn.arg('x')));", "item;item;x;take;take;"},
		{"record", "Turn.record.put('Name', Turn.arg('x'));", "record;x;"},
		{"methodAsReceiver", "Turn.make('a').take(Turn.arg('x'));", "make;x;take;"},
		{"listThatTheArgumentChanges", "Turn.items.add(Turn.grow()); Turn.add(String.join(Turn.items, ','));", "items;grow;items;seed,grown,last;"},
		{"listOfMethodThatTheArgumentChanges", "Turn.getItems().add(Turn.grow()); Turn.add(String.join(Turn.items, ','));", "getItems;grow;items;seed,grown,last;"},
		{"indexAssignment", "Turn.items[Turn.index()] = Turn.arg('x');", "x;items;index;"},
		{"indexAssignmentOfVariable", "List<String> all = new List<String>{ 'a' }; all[Turn.index()] = Turn.arg('x'); Turn.add(all[0]);", "x;index;x;"},
		{"indexRead", "String s = Turn.items[Turn.index()];", "items;index;"},
		{"compoundIndexAssignment", "Turn.items[Turn.index()] += Turn.arg('x'); Turn.add(Turn.items[0]);", "items;index;x;items;seedx;"},
		{"compoundFieldAssignment", "Turn.make('a').label += Turn.arg('x');", "make;x;"},
		{"compoundFieldOfElement", "List<Turn> all = new List<Turn>{ new Turn() }; all[Turn.index()].label += Turn.arg('x'); Turn.add(all[0].label);", "index;x;objectx;"},
		{"compoundListThatTheValueChanges", "List<String> all = Turn.items; all[0] += Turn.grow(); Turn.add(String.join(all, ','));", "items;grow;seedlast,grown;"},
		{"fieldAssignmentOfCall", "Turn.make('a').label = Turn.arg('x');", "x;make;"},
		{"listInsideItsOwnArgument", "List<String> all = new List<String>{ 'a' }; all.add(all.remove(0)); Turn.add(String.join(all, ','));", "a;"},
		{"fieldAssignment", "Turn.item.label = Turn.arg('x');", "x;item;"},
		{"fieldThatWasNotQueried", "insert new Account(Name = 'a'); Account a = [SELECT Id FROM Account LIMIT 1]; a.Parent.put('Name', Turn.arg('x'));", "System.SObjectException"},
		{"nullOnTheWay", "Turn t = new Turn(); t.field.field.take(Turn.arg('x'));", "System.NullPointerException"},
		{"nullOnTheWayAndArgumentThatThrows", "Turn t = new Turn(); Integer zero = 0; t.field.field.take('' + 1 / zero);", "System.NullPointerException"},
		{"nullReceiverAndArgumentThatThrows", "Turn t = new Turn(); Integer zero = 0; t.field.take('' + 1 / zero);", "System.MathException"},
		{"compoundNullVariable", "Integer n; n += Turn.index();", "index;System.NullPointerException"},
		{"plainStaticField", "Turn.plain.take(Turn.arg('x'));", "x;take;"},
		{"plainVariable", "Turn t = new Turn(); t.take(Turn.arg('x'));", "x;take;"},
		{"nullVariable", "Turn t; t.take(Turn.arg('x'));", "x;System.NullPointerException"},
		{"nullField", "Turn t = new Turn(); t.field.take(Turn.arg('x'));", "x;System.NullPointerException"},
		{"staticMethod", "Turn.make(Turn.arg('x'));", "x;make;"},
	}
	program := func(body string) string {
		return "try { " + body + " } catch (Exception e) { Turn.trail += e.getTypeName(); } System.debug(Turn.trail);"
	}
	test := "@IsTest private class TurnTest {\n"
	for _, form := range forms {
		test += "\t@IsTest static void " + form.name + "() { " + program(form.body) + " }\n"
	}
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		for name, source := range map[string]string{"Turn": class, "TurnTest": test + "}\n"} {
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, source)
			writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
		index := loadTestIndex(t, root)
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
				compiled, err := vm.CompileAnonymousWithOptions(program(form.body), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatalf("%s: %v", form.name, err)
				}
				result, err := runner.execute(compiled)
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
