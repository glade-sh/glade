package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// bothTiers runs a project with the interpreter and with bound bodies and
// returns what the tests said, by method.
func bothTiers(t *testing.T, classes map[string]string) (interpreted, bound map[string][]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	for name, source := range classes {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
	}
	said := map[bool]map[string][]string{false: {}, true: {}}
	for _, on := range []bool{false, true} {
		restore := vm.SetBoundTier(on)
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, method string, lines []string) {
			said[on][method] = slices.Clone(lines)
		}})
		restore()
		for _, excluded := range run.ExcludedClasses {
			t.Fatalf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
		}
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					said[on][c.MethodName] = append(said[on][c.MethodName], c.Problem.Message)
				}
			}
		}
	}
	return said[false], said[true]
}

// A place in a bound body learns from the first object it sees. The next one
// can come from JSON, from Type.newInstance or from the Stub API.
func TestBoundPlacesReadEveryKindOfObject(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"Thing": `public virtual class Thing {
	public Integer size = 3;
	public String name;
	public Thing part;
	public List<Integer> rows = new List<Integer>{ 1 };
	public Integer doubled { get { return size == null ? -1 : size * 2; } }
	public String label { get; set; }
	public virtual String told() {
		return 'thing ' + name;
	}
}`,
		"SubThing": `public class SubThing extends Thing {
	public Integer extra = 1;
	public override String told() {
		return 'sub ' + name + extra;
	}
}`,
		"ThingStub": `public class ThingStub implements System.StubProvider {
	public Object handleMethodCall(Object stubbed, String method, System.Type returned, List<System.Type> types, List<String> names, List<Object> args) {
		return 'stub ' + method;
	}
}`,
		"Things": `public class Things {
	public static String look(Thing each) {
		return each.size + ' ' + each.name + ' ' + each.doubled + ' ' + each.label + ' ' + each.told() + (each.rows == null ? ' none' : ' ' + each.rows.size()) +
			(each.part == null ? '' : ' (' + each.part.name + each.part.size + ')');
	}
	public static String change(Thing each) {
		each.size = each.size + 1;
		each.name = each.name + '!';
		each.label = 'label ' + each.size;
		if (each.rows != null) {
			each.rows.add(each.size);
		}
		return look(each);
	}
}`,
		"ThingsTest": `@IsTest
private class ThingsTest {
	private static List<Thing> kinds() {
		return new List<Thing>{
			new Thing(),
			new SubThing(),
			(Thing) JSON.deserialize('{"size":5,"name":"json","part":{"name":"in"}}', Thing.class),
			(Thing) JSON.deserialize('{"size":6,"name":"sub json","extra":9}', SubThing.class),
			(Thing) Type.forName('Thing').newInstance(),
			(Thing) SubThing.class.newInstance()
		};
	}
	@IsTest static void plainFirst() {
		List<Thing> kinds = kinds();
		for (Integer i = 0; i < 3; i++) {
			for (Thing each : kinds) {
				System.debug(Things.look(each));
				System.debug(Things.change(each));
			}
		}
	}
	@IsTest static void otherFirst() {
		List<Thing> kinds = kinds();
		for (Integer i = 0; i < 3; i++) {
			for (Integer k = kinds.size() - 1; k >= 0; k--) {
				System.debug(Things.look(kinds[k]));
				System.debug(Things.change(kinds[k]));
			}
		}
	}
	@IsTest static void stubAmongOthers() {
		Thing stub = (Thing) Test.createStub(Thing.class, new ThingStub());
		for (Integer i = 0; i < 3; i++) {
			for (Thing each : new List<Thing>{ new Thing(), stub, new SubThing(), stub }) {
				System.debug(each.size + ' ' + each.name + ' ' + each.told() + (each.rows == null));
			}
		}
	}
}`,
	})
	for _, method := range []string{"plainFirst", "otherFirst", "stubAmongOthers"} {
		if len(interpreted[method]) < 9 || !slices.Equal(bound[method], interpreted[method]) {
			t.Errorf("%s\nbound       %s\ninterpreted %s", method, strings.Join(bound[method], "\n            "), strings.Join(interpreted[method], "\n            "))
		}
	}
}

// A static of type Sub gives over(Sub), also after a call or a write through a
// variable of type Base. The interpreter gives over(Sub) before it and over(Base)
// after it, because both leave the view of the variable in the static. A
// native row for this is asked for; the language chooses by the declared type.
func TestBoundStaticKeepsItsDeclaredView(t *testing.T) {
	_, bound := bothTiers(t, map[string]string{
		"ViewBase":   `public virtual class ViewBase { public Integer n = 0; public void touch() { n++; } }`,
		"ViewSub":    `public class ViewSub extends ViewBase { }`,
		"ViewHolder": `public class ViewHolder { public static ViewSub kept = new ViewSub(); }`,
		"ViewOver": `public class ViewOver {
	public static String which(ViewBase given) { return 'base'; }
	public static String which(ViewSub given) { return 'sub'; }
}`,
		"ViewOverTest": `@IsTest
private class ViewOverTest {
	@IsTest static void beforeAndAfter() {
		for (Integer i = 0; i < 3; i++) {
			String before = ViewOver.which(ViewHolder.kept);
			ViewBase alias = ViewHolder.kept;
			alias.touch();
			System.debug(before + ' ' + ViewOver.which(ViewHolder.kept) + ' ' + ViewOver.which(alias));
		}
	}
	@IsTest static void aroundWrites() {
		for (Integer i = 0; i < 3; i++) {
			String before = ViewOver.which(ViewHolder.kept);
			ViewBase alias = ViewHolder.kept;
			alias.n = i;
			System.debug(before + ' ' + ViewOver.which(ViewHolder.kept) + ' ' + ViewOver.which(alias));
		}
	}
}`,
	})
	for _, method := range []string{"beforeAndAfter", "aroundWrites"} {
		if want := []string{"sub sub base", "sub sub base", "sub sub base"}; !slices.Equal(bound[method], want) {
			t.Errorf("%s: %q, want %q", method, bound[method], want)
		}
	}
}
