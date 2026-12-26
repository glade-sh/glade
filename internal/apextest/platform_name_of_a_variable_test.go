package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// writeApexProject writes classes of one version and returns their project.
func writeApexProject(t *testing.T, api string, classes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	for name, source := range classes {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
	}
	return root
}

// A parameter, a local, the variable of a loop or a static field can have the
// name of a platform class, in any spelling. A call on it is a call of the
// variable's own method, in both tiers.
func TestCallOnAVariableNamedLikeAPlatformClass(t *testing.T) {
	members := []struct{ platform, name, params, args, returns, value string }{
		{"Math", "max", "Integer a, Integer b", "1, 2", "Integer", "99"},
		{"Math", "min", "Integer a, Integer b", "1, 2", "Integer", "98"},
		{"Math", "mod", "Integer a, Integer b", "7, 4", "Integer", "97"},
		{"Math", "abs", "Integer a", "-5", "Integer", "96"},
		{"Math", "round", "Decimal a", "1.4", "Integer", "95"},
		{"JSON", "serialize", "Object a", "'s'", "String", "'own serialize'"},
		{"Limits", "getCpuTime", "", "", "Integer", "-1"},
		{"UserInfo", "getUserId", "", "", "String", "'own user'"},
		{"Assert", "areEqual", "Integer a, Integer b", "1, 2", "String", "'own areEqual'"},
		{"EncodingUtil", "urlEncode", "String a, String b", "'a b', 'UTF-8'", "String", "'own url'"},
		{"Pattern", "compile", "String a", "'x'", "String", "'own compile'"},
		{"Type", "forName", "String a", "'x'", "String", "'own forName'"},
		{"Id", "valueOf", "Object a", "'x'", "String", "'own valueOf'"},
		{"Crypto", "generate", "String a", "'x'", "String", "'own generate'"},
		{"Url", "format", "Decimal a", "2.5", "String", "'own format'"},
	}
	var alt, ask, test strings.Builder
	alt.WriteString("public class Alt {\n")
	ask.WriteString("public class Ask {\n")
	test.WriteString("@IsTest private class AskTest {\n")
	want := map[string]string{}
	for i, m := range members {
		fmt.Fprintf(&alt, "\tpublic %s %s(%s) { return %s; }\n", m.returns, m.name, m.params, m.value)
		value := strings.Trim(m.value, "'")
		fmt.Fprintf(&ask, "\tclass Holder%d { }\n\tpublic static String each%d() { String out = ''; for (Alt %s : new List<Alt>{ new Alt(), new Alt() }) { out += %s.%s(%s); } return out; }\n", i, i, m.platform, m.platform, m.name, m.args)
		fmt.Fprintf(&ask, "\tpublic static String typed%d(Alt %s) { %s one = %s.%s(%s); return '' + one; }\n", i, m.platform, m.returns, m.platform, m.name, m.args)
		says := []string{fmt.Sprintf("Ask.each%d()", i), fmt.Sprintf("Ask.typed%d(new Alt())", i)}
		wants := []string{value + value, value}
		for k, spelled := range []string{m.platform, strings.ToLower(m.platform), strings.ToUpper(m.platform)} {
			fmt.Fprintf(&ask, "\tpublic static String param%d_%d(Alt %s) { return '' + %s.%s(%s); }\n\tpublic static String local%d_%d() { Alt %s = new Alt(); return '' + %s.%s(%s); }\n",
				i, k, spelled, m.platform, m.name, m.args, i, k, m.platform, spelled, m.name, m.args)
			says = append(says, fmt.Sprintf("Ask.param%d_%d(new Alt())", i, k), fmt.Sprintf("Ask.local%d_%d()", i, k))
			wants = append(wants, value, value)
		}
		fmt.Fprintf(&test, "\t@IsTest static void member%d() { for (Integer i = 0; i < 3; i++) { System.debug(%s); } }\n", i, strings.Join(says, " + ',' + "))
		want[fmt.Sprintf("AskTest.member%d", i)] = strings.Join(wants, ",")
	}
	for _, b := range []*strings.Builder{&alt, &ask, &test} {
		b.WriteString("}\n")
	}
	statics := "@IsTest private class StaticTest {\n\tstatic Alt Math = new Alt();\n\t@IsTest static void fields() { for (Integer i = 0; i < 3; i++) { System.debug('' + Math.max(1, 2) + ',' + math.min(1, 2) + ',' + MATH.mod(7, 4) + ',' + Math.abs(-5)); } }\n}\n"
	want["StaticTest.fields"] = "99,98,97,96"
	root := writeApexProject(t, "62.0", map[string]string{"Alt": alt.String(), "Ask": ask.String(), "AskTest": test.String(), "StaticTest": statics})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			for name, lines := range runProgram(t, root, bound, false) {
				if got := strings.Join(lines, "|"); got != strings.Repeat(want[name]+"|", 3)+"ends pass" {
					t.Errorf("%s\ngot  %s\nwant %s three times", name, got, want[name])
				}
			}
		})
	}
}

// An equals, a hashCode, a compareTo or a Comparator of the program can change
// the collection that is being compared, searched or sorted. The member goes on
// with the elements it began with. A test never sees an error of Go.
// == of two maps is left out: it asks the entries in no fixed order.
func TestCollectionChangedByItsOwnComparison(t *testing.T) {
	const element = `public class Odd implements Comparable {
	public static List<Odd> rows = new List<Odd>(); public static Set<Odd> members = new Set<Odd>(); public static Map<Odd, Integer> keys = new Map<Odd, Integer>();
	public static Boolean armed = false; public static String how; public Integer n;
	public Odd(Integer n) { this.n = n; }
	public static void change() {
		if (!armed) { return; }
		armed = false;
		if (how == 'clear') { rows.clear(); members.clear(); keys.clear(); }
		if (how == 'remove') { if (!rows.isEmpty()) { rows.remove(0); } members.remove(new Odd(1)); keys.remove(new Odd(1)); }
		if (how == 'add') { rows.add(new Odd(9)); members.add(new Odd(9)); keys.put(new Odd(9), 9); }
		armed = true;
	}
	public Boolean equals(Object o) { change(); return o instanceof Odd && ((Odd) o).n == n; }
	public Integer hashCode() { change(); return n / 10; }
	public Integer compareTo(Object o) { change(); return n - ((Odd) o).n; }
	public class ByNumber implements Comparator<Odd> { public Integer compare(Odd a, Odd b) { change(); return a.n - b.n; } }
	static List<Odd> three() { return new List<Odd>{ new Odd(1), new Odd(2), new Odd(3) }; }
	public static void begin(String kind) { armed = false; how = kind; rows = three(); members = new Set<Odd>(three()); keys = new Map<Odd, Integer>(); for (Odd one : three()) { keys.put(one, one.n); } armed = true; }
}`
	members := []string{
		"Odd.rows == LATER", "LATER == Odd.rows", "Odd.rows.equals(LATER)", "Odd.rows.contains(new Odd(3))", "Odd.rows.indexOf(new Odd(3))", "Odd.rows.hashCode()",
		"Odd.members == new Set<Odd>(LATER)", "Odd.members.contains(new Odd(3))", "Odd.members.add(new Odd(4))", "Odd.members.remove(new Odd(3))", "Odd.members.containsAll(LATER)",
		"Odd.members.removeAll(LATER)", "Odd.members.retainAll(LATER)", "Odd.members.addAll(LATER)",
		"Odd.keys.get(new Odd(3))", "Odd.keys.containsKey(new Odd(3))", "Odd.keys.put(new Odd(3), 7)", "Odd.keys.remove(new Odd(3))", "Odd.keys.keySet().contains(new Odd(3))",
	}
	statements := []string{"Odd.rows.sort();", "Odd.rows.sort(new Odd.ByNumber());", "System.assertEquals(LATER, Odd.rows);", "Assert.areEqual(Odd.rows, LATER);", "for (Odd one : Odd.rows) { if (one.equals(new Odd(2))) { said += one.n; } }", "Odd.keys.putAll(OTHER);", "new Set<Odd>(Odd.rows);"}
	var test strings.Builder
	test.WriteString("@IsTest private class OddTest {\n")
	for i, body := range append(members, statements...) {
		if i < len(members) {
			body = "said += " + body + ";"
		}
		body = strings.ReplaceAll(strings.ReplaceAll(body, "LATER", "later"), "OTHER", "other")
		fmt.Fprintf(&test, `	static String ask%d(String how) {
		String said = how + ' '; List<Odd> later = new List<Odd>{ new Odd(1), new Odd(2), new Odd(3) }; Map<Odd, Integer> other = new Map<Odd, Integer>(); for (Odd one : later) { other.put(one, one.n); }
		Odd.begin(how);
		try { %s } catch (Exception e) { said += e.getTypeName() + ' ' + e.getMessage(); }
		Odd.armed = false; return said + ' ' + Odd.rows.size() + Odd.members.size() + Odd.keys.size();
	}
	@IsTest static void member%d() { for (String how : new List<String>{ 'clear', 'remove', 'add', 'clear', 'none' }) { System.debug(ask%d(how)); } }
`, i, body, i, i)
	}
	test.WriteString("}\n")
	root := writeApexProject(t, "62.0", map[string]string{"Odd": element, "OddTest": test.String()})
	interpreter, bound := runProgram(t, root, false, false), runProgram(t, root, true, false)
	if len(interpreter) != len(members)+len(statements) {
		t.Fatalf("%d tests ran, want %d", len(interpreter), len(members)+len(statements))
	}
	for name, lines := range interpreter {
		said := strings.Join(lines, "\n")
		for _, fault := range []string{"panic", "out of range", "runtime error:"} {
			if strings.Contains(said, fault) || strings.Contains(strings.Join(bound[name], "\n"), fault) {
				t.Errorf("%s shows an error of Go:\n%s", name, said)
			}
		}
		if got := strings.Join(bound[name], "\n"); got != said {
			t.Errorf("%s\ninterpreter %s\nbound       %s", name, said, got)
		}
	}
}
