package apextest

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// boundPrograms are small projects that both tiers have to run alike. Every test
// method stands in its class three times, so that the places of a body are used
// again by other tests; see TestBoundProgramsRunAlike.
var boundPrograms = []boundProgram{
	sharedLists(),
	objectViews(),
	firstUses(),
	pathsOfOneText(),
	staticsUnderFields(),
	lateObjects(),
	{name: "ternaryReceiver", classes: map[string]string{
		"RBase": `public virtual class RBase {
	public virtual String f(Object o) { return 'base object'; }
}`,
		"RSub": `public class RSub extends RBase {
	public String f(String s) { return 'sub string'; }
	public override String f(Object o) { return 'sub object'; }
}`,
		"RHolder": `public class RHolder {
	public RBase held;
	public RBase prop { get; set; }
	public Object anyv;
	public List<RBase> rows = new List<RBase>();
	public RBase give() { return held; }
}`,
		"RCalls": `public class RCalls {
	public static String over(Object o) { return 'object'; }
	public static String over(RBase o) { return 'base'; }
	public static String over(RSub o) { return 'sub'; }
	public static String receivers(Boolean subFirst) {
		RSub s = new RSub();
		RBase b = s;
		String out = '';
		for (Integer i = 0; i < 4; i++) {
			Boolean pick = (Math.mod(i, 2) == 0) == subFirst;
			out += (pick ? s : b).f('x') + ';';
		}
		return out;
	}
	public static String arguments(Boolean subFirst) {
		RSub s = new RSub();
		RBase b = s;
		Object o = s;
		String out = '';
		for (Integer i = 0; i < 4; i++) {
			Boolean pick = (Math.mod(i, 2) == 0) == subFirst;
			out += over(pick ? s : b) + ';' + over(pick ? b : o) + ';';
		}
		return out;
	}
	public static String paths(Boolean subFirst) {
		RSub s = new RSub();
		RBase b = s;
		String out = '';
		List<RHolder> all = new List<RHolder>();
		for (Integer i = 0; i < 4; i++) {
			RHolder h = new RHolder();
			if ((Math.mod(i, 2) == 0) == subFirst) { h.held = s; h.prop = s; } else { h.held = b; h.prop = b; }
			all.add(h);
		}
		for (RHolder h : all) {
			out += h.held.f('x') + ';' + h.prop.f('x') + ';' + h.give().f('x') + ';' + over(h.held) + ';' + over(h.prop) + ';' + over(h.give()) + ';';
		}
		return out;
	}
	public static String elements(Boolean subFirst) {
		RSub s = new RSub();
		RBase b = s;
		String out = '';
		RHolder h = new RHolder();
		Map<Integer, RBase> byKey = new Map<Integer, RBase>();
		for (Integer i = 0; i < 4; i++) {
			if ((Math.mod(i, 2) == 0) == subFirst) { h.rows.add(s); byKey.put(i, s); } else { h.rows.add(b); byKey.put(i, b); }
		}
		h.rows.add(new RSub());
		byKey.put(4, new RSub());
		for (Integer i = 0; i < 5; i++) {
			out += h.rows[i].f('x') + ';' + h.rows.get(i).f('x') + ';' + byKey.get(i).f('x') + ';' + over(h.rows[i]) + ';' + over(h.rows.get(i)) + ';' + over(byKey.get(i)) + ';';
		}
		return out;
	}
	public static String nulls(Boolean subFirst) {
		RSub s = new RSub();
		RBase b = s;
		RSub ns; RBase nb;
		String out = '';
		for (Integer i = 0; i < 4; i++) {
			Boolean pick = (Math.mod(i, 2) == 0) == subFirst;
			out += ((pick ? ns : s) ?? b).f('x') + ';';
			out += over(pick ? ns : nb) + ';';
		}
		return out;
	}
}`,
		"RCallsTest": `@IsTest private class RCallsTest {
	@IsTest static void receivers() { System.debug(RCalls.receivers(true)); }
	@IsTest static void receivers2() { System.debug(RCalls.receivers(false)); }
	@IsTest static void args() { System.debug(RCalls.arguments(true)); }
	@IsTest static void args2() { System.debug(RCalls.arguments(false)); }
	@IsTest static void paths() { System.debug(RCalls.paths(true)); }
	@IsTest static void paths2() { System.debug(RCalls.paths(false)); }
	@IsTest static void elements() { System.debug(RCalls.elements(true)); }
	@IsTest static void elements2() { System.debug(RCalls.elements(false)); }
	@IsTest static void nulls() { System.debug(RCalls.nulls(true)); }
	@IsTest static void nulls2() { System.debug(RCalls.nulls(false)); }
}`}},
	{name: "narrowEquals", classes: map[string]string{
		"QP": `public class QP {
	public Integer x;
	public QP(Integer x) { this.x = x; }
	public Boolean equals(QP other) { return other != null && other.x == x; }
	public Integer hashCode() { return x; }
}`,
		"QQ": `public class QQ { public Integer y = 1; }`,
		"QCalls": `public class QCalls {
	public static String run() {
		QP p = new QP(1);
		String out = '';
		List<Object> all = new List<Object>{ new QP(1), new QP(2), new QQ(), new QP(1), new QQ() };
		for (Object o : all) {
			out += p.equals(o) + ';';
		}
		for (Integer i = 0; i < all.size(); i++) {
			out += p.equals(all[i]) + ';';
		}
		return out;
	}
}`,
		"QCallsTest": `@IsTest private class QCallsTest {
	@IsTest static void run() { System.debug(QCalls.run()); }
}`}},
	{name: "staticShadow", classes: map[string]string{
		"SOuter": `public class SOuter {
	public static String name = 'outer';
	public static String tell() { return 'outer tell'; }
	public virtual class Inside {
		public virtual String told() { return name; }
		public String asked() { return tell(); }
	}
	public class SubInside extends Inside {
		public String name = 'sub';
		public String tell() { return 'sub tell'; }
	}
	public static String run(Boolean subFirst) {
		Inside a = new Inside();
		Inside b = new SubInside();
		String out = '';
		for (Integer i = 0; i < 4; i++) {
			Inside x = (Math.mod(i, 2) == 0) == subFirst ? b : a;
			out += x.told() + ';' + x.asked() + ';';
		}
		return out;
	}
}`,
		"SOuterTest": `@IsTest private class SOuterTest {
	@IsTest static void plainFirst() { System.debug(SOuter.run(false)); }
	@IsTest static void subFirst() { System.debug(SOuter.run(true)); }
}`}},
	{name: "getterNamedLikeClass", classes: map[string]string{
		"Vault": `public class Vault {
	private static Vault one;
	public static Vault vault { get { if (one == null) { one = new Vault(); } return one; } }
	public Integer count = 0;
	public String get() { count++; return 'got ' + count; }
	public static String run() {
		String out = '';
		for (Integer i = 0; i < 4; i++) {
			out += vault.get() + ';';
		}
		return out;
	}
}`,
		"VaultTest": `@IsTest private class VaultTest {
	@IsTest static void run() { System.debug(Vault.run()); }
}`}},
	{name: "oldCallerEscaped", api: map[string]string{"OldCaller": "45.0", "NewHelper": "60.0", "OldHelper": "45.0", "NewCaller": "60.0"}, classes: map[string]string{
		"Shelf": `public class Shelf {
	public static Shelf kept;
	public Object rows;
}`,
		"NewHelper": `public class NewHelper {
	public static void grow() { List<Integer> rows = (List<Integer>) Shelf.kept.rows; rows.add(9); }
}`,
		"OldHelper": `public class OldHelper {
	public static void grow() { List<Integer> rows = (List<Integer>) Shelf.kept.rows; rows.add(9); }
}`,
		"OldCaller": `public class OldCaller {
	public static String run(Boolean newer) {
		List<Integer> numbers = new List<Integer>{ 1, 2 };
		Shelf mine = new Shelf();
		mine.rows = numbers;
		Shelf.kept = new Shelf();
		Shelf.kept.rows = numbers;
		String out = '';
		for (Integer i = 0; i < 3; i++) {
			if (newer) { NewHelper.grow(); } else { OldHelper.grow(); }
			out += ((List<Integer>) mine.rows).size() + ',' + numbers.size() + ',' + mine.rows + ';';
		}
		return out;
	}
}`,
		"NewCaller": `public class NewCaller {
	public static String run(Boolean newer) {
		List<Integer> numbers = new List<Integer>{ 1, 2 };
		Shelf mine = new Shelf();
		mine.rows = numbers;
		Shelf.kept = new Shelf();
		Shelf.kept.rows = numbers;
		String out = '';
		for (Integer i = 0; i < 3; i++) {
			if (newer) { NewHelper.grow(); } else { OldHelper.grow(); }
			out += ((List<Integer>) mine.rows).size() + ',' + numbers.size() + ',' + mine.rows + ';';
		}
		return out;
	}
}`,
		"OldCallerTest": `@IsTest private class OldCallerTest {
	@IsTest static void oldNew() { System.debug(OldCaller.run(true)); }
	@IsTest static void oldOld() { System.debug(OldCaller.run(false)); }
	@IsTest static void newOld() { System.debug(NewCaller.run(false)); }
	@IsTest static void newNew() { System.debug(NewCaller.run(true)); }
}`}},
	{name: "aliases", classes: map[string]string{
		"Node": `public class Node {
	public Node parent;
	public String name;
	public List<Node> kids = new List<Node>();
	public Map<String, List<String>> tags = new Map<String, List<String>>();
	public Account row;
	public static List<List<String>> all = new List<List<String>>();
	public static Node last;
	public Node(String name) { this.name = name; last = this; }
	public void adopt(Node kid) { kid.parent = this; kids.add(kid); }
	public Integer count() { return kids.size(); }
	public void tag(String key, String text) {
		if (!tags.containsKey(key)) { tags.put(key, new List<String>()); }
		tags.get(key).add(text);
	}
	public void wipe() { row = new Account(Name = 'wiped'); }
	public void fill() { row.Name = 'filled'; row.put('Description', 'd'); }
	public void clearRow() { row.clear(); }
}`,
		"Alias": `public class Alias {
	static void swap(List<String> a, List<String> b) { List<String> t = a; a = b; b = t; a.add('to b'); b.add('to a'); }
	static void rebind(List<String> a, List<String> b) { a = b; }
	static void noop(Object o) {}
	static void noop2(List<SObject> rows) {}
	static void narrow(List<Account> rows) { rows.add(new Account(Name = 'n')); }
	static void narrowRead(List<Account> rows) { Integer n = rows.size(); }
	static void sorted(List<String> a) { a.sort(); }
	static void cleared(List<String> a, Map<String, Integer> m, Set<String> s) { a.clear(); m.clear(); s.clear(); }
	static void bulk(List<String> a, Map<String, Integer> m, Set<String> s) {
		a.addAll(new List<String>{ 'z', 'y' });
		m.putAll(new Map<String, Integer>{ 'z' => 1 });
		s.addAll(a);
		s.retainAll(new Set<String>{ 'z' });
		a.remove(0);
	}
	static void insertAll(List<Account> rows) { insert rows; }
	static void insertOne(Account row) { insert row; }
	static void insertInside(Node n) { insert n.row; }
	static void insertInMap(Map<String, Account> m) { insert m.values(); }
	static void clearRow(Account a) { a.clear(); }
	static void viaIterator(List<String> a) { Iterator<String> it = a.iterator(); while (it.hasNext()) { it.next(); } }
	static List<String> back(List<String> a) { return a; }
	static void throwAfter(List<String> a, Node n) { a.add('kept'); n.kids.add(new Node('late')); throw new IllegalArgumentException('x'); }
	static void indexed(List<String> a) { a[0] = 'indexed'; a.set(1, 'set'); }
	static void put(SObject o) { o.put('Name', 'put'); }
	static void nested(Map<String, List<String>> m, List<String> direct) { m.get('a').add('n'); }
	static void nestedAll() { for (List<String> l : Node.all) { l.add('all'); } }
	static void json(Node n) { n.kids = (List<Node>) JSON.deserialize('[]', List<Node>.class); }
	static void removeAll(Set<String> s) { s.removeAll(new List<String>(s)); }
	static void keys(Map<String, Integer> m) { m.keySet().remove('a'); }
	public static void run() {
		List<String> a = new List<String>{ 'b', 'a' };
		List<String> b = new List<String>{ 'c' };
		List<String> a2 = a;
		swap(a, b); System.debug(a + ' ' + b + ' ' + a2);
		rebind(a, b); System.debug(a + ' ' + b + ' ' + a2);
		sorted(a); System.debug(a + ' ' + a2);
		indexed(a); System.debug(a + ' ' + a2);
		Map<String, Integer> m = new Map<String, Integer>{ 'a' => 1 };
		Map<String, Integer> m2 = m;
		Set<String> s = new Set<String>{ 'a', 'z' };
		Set<String> s2 = s;
		bulk(a, m, s); System.debug(a + ' ' + a2 + ' ' + m + m2 + s + s2);
		keys(m); System.debug(m + '' + m2);
		removeAll(s); System.debug(s + '' + s2);
		cleared(a, m, s); System.debug(a + ' ' + a2 + ' ' + m + m2 + s + s2);
		Object o = a;
		noop(o); noop(m); System.debug(o + '' + (o instanceof List<String>));
		back(a).add('q'); System.debug(a + ' ' + a2 + o);
		viaIterator(a);
		List<List<String>> grid = new List<List<String>>{ a, b, a };
		Node.all = grid;
		nestedAll(); System.debug(a + ' ' + b + a2 + grid + Node.all);
		Map<String, List<String>> byKey = new Map<String, List<String>>{ 'a' => a, 'b' => b };
		nested(byKey, a); System.debug(a + ' ' + a2 + byKey + grid);
	}
	public static void graph() {
		Node root = new Node('root');
		Node kid = new Node('kid');
		Node same = kid;
		List<Node> kids = root.kids;
		root.adopt(kid); System.debug(kids.size() + ' ' + root.count() + ' ' + kid.parent.name + same.parent.name);
		root.adopt(new Node('two')); System.debug(kids.size() + ' ' + root.count());
		noop(root); noop(kid); System.debug(kids.size() + kids[0].name + same.parent.kids.size());
		root.tag('t', 'one');
		List<String> t = root.tags.get('t');
		root.tag('t', 'two'); root.tag('u', 'three'); System.debug(t + '' + root.tags);
		try { throwAfter(t, root); } catch (IllegalArgumentException e) { System.debug(e.getLineNumber() + e.getStackTraceString()); }
		System.debug(t + '' + root.kids.size() + kids.size());
		json(root); System.debug(kids.size() + ' ' + root.kids.size());
		root.row = new Account(Name = 'first');
		Account row = root.row;
		Account row2 = row;
		root.fill(); System.debug(row.Name + row.Description + row2.Name);
		insertInside(root); System.debug((row.Id != null) + ' ' + (row2.Id != null) + (root.row.Id != null));
		root.wipe(); System.debug(row.Name + root.row.Name);
		row = root.row;
		insertOne(row); System.debug((row.Id != null) + ' ' + (root.row.Id != null));
		put(row); System.debug(row.Name + root.row.Name);
		root.clearRow(); System.debug(row.Name + root.row.Name);
		Account wiped = new Account(Name = 'w'); Account wiped2 = wiped;
		clearRow(wiped); System.debug(wiped + '' + wiped2);
		List<Account> rows = new List<Account>{ new Account(Name = '1'), new Account(Name = '2') };
		Account one = rows[0];
		insertAll(rows); System.debug((one.Id != null) + ' ' + (rows[0].Id != null));
		Map<String, Account> byName = new Map<String, Account>{ 'x' => new Account(Name = '3') };
		Account three = byName.get('x');
		insertInMap(byName); System.debug((three.Id != null) + ' ' + (byName.get('x').Id != null));
		List<SObject> loose = new List<SObject>();
		noop2(rows); noop2(loose);
		List<SObject> mixed = rows;
		System.debug(mixed instanceof List<Account>);
		narrowRead(rows);
		System.debug(rows.size() + ' ' + mixed.size());
		narrow(rows); System.debug(rows.size() + ' ' + mixed.size());
		System.debug(Node.last.name);
	}
}`,
		"AliasTest": `@IsTest private class AliasTest {
	@IsTest static void run() { for (Integer i = 0; i < 3; i++) { Alias.run(); } }
	@IsTest static void graph() { for (Integer i = 0; i < 3; i++) { Alias.graph(); } }
}`}},
	{name: "construct", classes: map[string]string{
		"Counter": `public class Counter {
	public static Integer n = 0;
	public static List<String> log = new List<String>();
	public static Integer next(String who) { n++; log.add(who + n); return n; }
}`,
		"BaseThing": `public abstract class BaseThing {
	public Integer a = Counter.next('base a');
	public String text = 'base';
	protected Integer z;
	public BaseThing() { Counter.log.add('base ctor ' + a + describe()); z = 5; }
	public BaseThing(Integer z) { this.z = z; Counter.log.add('base ctor int ' + z); }
	public virtual String describe() { return 'base'; }
}`,
		"MidThing": `public virtual class MidThing extends BaseThing {
	public String mid = 'mid';
	{ Counter.log.add('mid block ' + mid); }
}`,
		"LeafThing": `public class LeafThing extends MidThing {
	public Integer b = Counter.next('leaf b');
	public Boolean flag = true;
	public Integer c { get; private set; }
	public transient Integer t = 7;
	public final String fixed = 'fixed';
	public final Integer given;
	public LeafThing() { this(3); Counter.log.add('leaf ctor'); }
	public LeafThing(Integer c) { this.c = c; given = c; Counter.log.add('leaf ctor int ' + c + ' ' + z); }
	public LeafThing(String s) { given = 0; Counter.log.add('leaf ctor string ' + s); if (s == 'bad') { throw new IllegalArgumentException('bad ' + s); } }
	public override String describe() { return 'leaf ' + b + flag + t + mid + fixed; }
}`,
		"PlainThing": `public class PlainThing {
	public Integer a = 1;
	public String s = 'text';
	public Decimal d = 1.5;
	public Long l = 5L;
	public Boolean flag;
	public List<String> rows;
	public Object anyv;
	public Date day;
	public static PlainThing escaped;
	public PlainThing() {}
	public PlainThing(Integer a) { escaped = this; this.a = 10 / a; }
	public PlainThing(PlainThing other) { a = other.a + 1; }
	public PlainThing(Object other) { a = -1; }
	public class Part { public Integer p = 4; public Part next; }
	public virtual class Up { public Integer u = 1; public Up() { u = u + down(); } public virtual Integer down() { return 0; } }
	public class Down extends Up { public Integer w = 9; public override Integer down() { return w; } }
	public class Super1 extends Up { public Super1(Integer n) { super(); u += n; } }
}`,
		"Construct": `public class Construct {
	static PlainThing make(Integer n) { return new PlainThing(n); }
	public static void run() {
		for (Integer i = 0; i < 4; i++) {
			LeafThing l = new LeafThing();
			LeafThing m = new LeafThing(i);
			try { LeafThing k = new LeafThing(i == 2 ? 'bad' : 'good'); } catch (IllegalArgumentException e) { System.debug(e.getMessage() + e.getStackTraceString()); }
			System.debug(l.describe() + l.c + l.given + m.c + m.given + m.a);
			PlainThing p = new PlainThing();
			PlainThing q = new PlainThing(p);
			PlainThing r = new PlainThing((Object) p);
			System.debug(p.a + p.s + p.d + p.l + p.flag + p.rows + p.anyv + p.day + q.a + r.a);
			p.a = 100; p.s = 'changed'; p.rows = new List<String>{ 'x' };
			try { System.debug(make(i - 1).a); } catch (MathException e) { System.debug(e.getLineNumber() + e.getStackTraceString() + (PlainThing.escaped.a)); }
			System.debug(new PlainThing.Part().p + '' + new PlainThing.Down().u + new PlainThing.Super1(i).u);
			PlainThing viaType = (PlainThing) Type.forName('PlainThing').newInstance();
			PlainThing viaJson = (PlainThing) JSON.deserialize('{"a":42,"s":"json"}', PlainThing.class);
			for (PlainThing each : new List<PlainThing>{ viaType, viaJson, p }) { System.debug(each.a + each.s + each.d + each.rows + JSON.serialize(each)); }
			System.debug(p.toString().substring(0, 10) + String.valueOf(viaType));
		}
		System.debug(Counter.log);
	}
}`,
		"ConstructTest": `@IsTest private class ConstructTest {
	@IsTest static void run() { Construct.run(); }
	@IsTest static void again() { Counter.n = 50; Construct.run(); }
}`}},

	{name: "heapTexts", classes: map[string]string{
		"Lits": `public class Lits {
	public String plain = 'a plain field initial text of some length';
	public String escaped = 'it\'s an escaped field initial text of some length';
	public static List<String> escapedRows(Integer n) {
		List<String> out = new List<String>();
		for (Integer i = 0; i < n; i++) {
			out.add('it\'s an escaped literal text that is long enough to be shared by the heap model, line\n');
		}
		return out;
	}
	public static List<String> plainRows(Integer n) {
		List<String> out = new List<String>();
		for (Integer i = 0; i < n; i++) {
			out.add('it is a plain literal text that is long enough to be shared by the heap model, line');
		}
		return out;
	}
	public static List<Account> records(Integer n) {
		List<Account> out = new List<Account>();
		for (Integer i = 0; i < n; i++) {
			out.add(new Account(Name = 'it\'s an escaped record field text of some length'));
		}
		return out;
	}
	public static Map<String, Integer> keys(Integer n) {
		Map<String, Integer> out = new Map<String, Integer>();
		for (Integer i = 0; i < n; i++) {
			out.put('it\'s a key', i);
		}
		return out;
	}
	public enum Shade { A_RATHER_DEEP_AND_DARK_RED, A_LIGHTER_KIND_OF_GREEN }
	public static List<Shade> shades(Integer n) {
		List<Shade> out = new List<Shade>();
		for (Integer i = 0; i < n; i++) {
			out.add(Shade.A_RATHER_DEEP_AND_DARK_RED);
		}
		return out;
	}
	public static List<String> shadeNames(Integer n) {
		List<String> out = new List<String>();
		for (Integer i = 0; i < n; i++) {
			out.add(Shade.A_RATHER_DEEP_AND_DARK_RED.name());
			out.add(String.valueOf(Lits.Shade.A_LIGHTER_KIND_OF_GREEN));
		}
		return out;
	}
	public static Map<Object, Integer> shadeKeys(Integer n) {
		Map<Object, Integer> out = new Map<Object, Integer>();
		for (Integer i = 0; i < n; i++) {
			out.put(Shade.A_RATHER_DEEP_AND_DARK_RED, i);
			out.put(Shade.A_LIGHTER_KIND_OF_GREEN.name(), i);
		}
		return out;
	}
	public static List<Lits> made(Integer n) {
		List<Lits> out = new List<Lits>();
		for (Integer i = 0; i < n; i++) {
			out.add(new Lits());
		}
		return out;
	}
}`,
		"LitsTest": `@IsTest private class LitsTest {
	@IsTest static void escaped() {
		Integer before = Limits.getHeapSize();
		List<String> rows = Lits.escapedRows(20);
		Integer after = Limits.getHeapSize();
		System.debug('escaped ' + (after - before));
	}
	@IsTest static void plain() {
		Integer before = Limits.getHeapSize();
		List<String> rows = Lits.plainRows(20);
		Integer after = Limits.getHeapSize();
		System.debug('plain ' + (after - before));
	}
	@IsTest static void records() {
		Integer before = Limits.getHeapSize();
		List<Account> rows = Lits.records(20);
		Integer after = Limits.getHeapSize();
		System.debug('records ' + (after - before));
	}
	@IsTest static void keys() {
		Integer before = Limits.getHeapSize();
		Map<String, Integer> rows = Lits.keys(20);
		Integer after = Limits.getHeapSize();
		System.debug('keys ' + (after - before));
	}
	@IsTest static void shades() {
		Integer before = Limits.getHeapSize();
		List<Lits.Shade> rows = Lits.shades(20);
		Integer after = Limits.getHeapSize();
		System.debug('shades ' + (after - before));
	}
	@IsTest static void shadeNames() {
		Integer before = Limits.getHeapSize();
		List<String> rows = Lits.shadeNames(20);
		Integer after = Limits.getHeapSize();
		System.debug('shadeNames ' + (after - before));
	}
	@IsTest static void shadeKeys() {
		Integer before = Limits.getHeapSize();
		Map<Object, Integer> rows = Lits.shadeKeys(20);
		Integer after = Limits.getHeapSize();
		System.debug('shadeKeys ' + (after - before));
	}
	@IsTest static void made() {
		Integer before = Limits.getHeapSize();
		List<Lits> rows = Lits.made(20);
		Integer after = Limits.getHeapSize();
		System.debug('made ' + (after - before));
	}
}`}},
	{name: "mocks", classes: map[string]string{
		"MGate": `public virtual class MGate {
	public Integer base = 1;
	public virtual String ask(String q) { return 'real ' + q + inside(q); }
	public virtual String inside(String q) { return ' inside ' + q + base; }
	public String outer(String q) { return 'outer ' + inside(q); }
	public static String fixed(String q) { return 'fixed ' + q; }
	public virtual String[] list(List<String> rows) { rows.add('real'); return rows; }
}`,
		"MUser": `public class MUser {
	public static String use(MGate g, String q) { return g.ask(q) + '|' + g.inside(q) + '|' + g.outer(q); }
}`,
		"MProvider": `@IsTest public class MProvider implements System.StubProvider {
	public Integer calls = 0;
	public Object handleMethodCall(Object stubbed, String name, Type returned, List<Type> types, List<String> names, List<Object> args) {
		calls++;
		return 'stub ' + name + args + calls;
	}
}`,
		"MTest": `@IsTest private class MTest {
	@IsTest static void mixed() {
		MGate real = new MGate();
		MGate fake = (MGate) Test.createStub(MGate.class, new MProvider());
		for (Integer i = 0; i < 4; i++) {
			System.debug(MUser.use(real, 'a' + i));
			System.debug(MUser.use(fake, 'b' + i));
		}
	}
	@IsTest static void fakeFirst() {
		MGate real = new MGate();
		MGate fake = (MGate) Test.createStub(MGate.class, new MProvider());
		for (Integer i = 0; i < 4; i++) {
			System.debug(MUser.use(fake, 'b' + i));
			System.debug(MUser.use(real, 'a' + i));
		}
	}
	@IsTest static void realOnly() { System.debug(MUser.use(new MGate(), 'z')); }
}`}},
	{name: "depth", classes: map[string]string{
		"Deep": `public virtual class Deep {
	public Integer n;
	public Deep next;
	public static Integer reached = 0;
	public Deep() {}
	public Deep(Integer left) { reached = left; if (left > 0) { next = new Deep(left - 1); } }
	public static Integer down(Integer left) { reached = left; return left == 0 ? 0 : 1 + down(left - 1); }
	public static Integer down2(Integer left, String s) { reached = left; if (left == 0) { return 0; } return 1 + down2(left - 1, s); }
	public Integer inst(Integer left) { reached = left; if (left == 0) { return 0; } return 1 + inst(left - 1); }
	public virtual Integer virt(Integer left) { reached = left; if (left == 0) { return 0; } return 1 + this.virt(left - 1); }
	public Integer prop { get { reached++; if (reached > 5000) { return 1; } return prop2; } }
	public Integer prop2 { get { return this.next == null ? viaProp() : 0; } }
	public Integer viaProp() { return prop; }
}`,
		"DeepTest": `@IsTest private class DeepTest {
	@IsTest static void staticOk() { for (Integer d : new List<Integer>{ 10, 900, 990, 994, 995, 996, 997 }) { System.debug(d + ' ' + Deep.down(d)); } }
	@IsTest static void static998() { System.debug(Deep.down(998)); }
	@IsTest static void static999() { System.debug(Deep.down(999)); }
	@IsTest static void static1000() { System.debug(Deep.down(1000)); }
	@IsTest static void staticCaught() { try { System.debug(Deep.down(3000)); } catch (Exception e) { System.debug('caught ' + e.getMessage()); } finally { System.debug('finally ' + Deep.reached); } }
	@IsTest static void two997() { System.debug(Deep.down2(997, 'x')); }
	@IsTest static void two998() { System.debug(Deep.down2(998, 'x')); }
	@IsTest static void two2000() { System.debug(Deep.down2(2000, 'x')); }
	@IsTest static void inst998() { System.debug(new Deep().inst(998)); }
	@IsTest static void inst2000() { System.debug(new Deep().inst(2000)); }
	@IsTest static void virt2000() { System.debug(new Deep().virt(2000)); }
	@IsTest static void ctor995() { Deep d = new Deep(995); System.debug(Deep.reached); }
	@IsTest static void ctor998() { Deep d = new Deep(998); System.debug(Deep.reached); }
	@IsTest static void ctor2000() { Deep d = new Deep(2000); System.debug(Deep.reached); }
	@IsTest static void props() { System.debug(new Deep().prop); }
}`}},
	{name: "sharing", files: map[string]string{"objects/Secret__c/Secret__c.object-meta.xml": `<?xml version="1.0" encoding="UTF-8"?><CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><label>Secret</label><nameField><label>Name</label><type>Text</type></nameField><pluralLabel>Secrets</pluralLabel><sharingModel>Private</sharingModel></CustomObject>`}, classes: map[string]string{
		"SInherit": `public inherited sharing class SInherit {
	public static Integer count() { return [SELECT COUNT() FROM Secret__c]; }
	public Integer own() { return count(); }
}`,
		"SWith": `public with sharing class SWith {
	public static String ask() { return 'w' + SInherit.count() + new SInherit().own() + SNone.count(); }
}`,
		"SWithout": `public without sharing class SWithout {
	public static String ask() { return 'o' + SInherit.count() + new SInherit().own() + SNone.count(); }
}`,
		"SNone": `public class SNone {
	public static Integer count() { return [SELECT COUNT() FROM Secret__c]; }
	public static String ask() { return 'n' + SInherit.count() + new SInherit().own(); }
}`,
		"SBase": `public virtual without sharing class SBase {
	public Integer count() { return SInherit.count(); }
}`,
		"SSub": `public with sharing class SSub extends SBase {
	public Integer mine() { return count() * 10 + SInherit.count(); }
}`,
		"SharingTest": `@IsTest private class SharingTest {
	static String all() { return SWith.ask() + SWithout.ask() + SNone.ask() + new SSub().mine(); }
	@IsTest static void asks() {
		insert new Secret__c(Name = 'o');
		Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
		User u = new User(Alias = 'rev', Email = 'rev@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Rev', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', Username = 'rev052bound@example.invalid');
		insert u;
		for (Integer i = 0; i < 3; i++) {
			System.debug('me ' + all());
			System.runAs(u) {
				System.debug('u ' + all() + SInherit.count() + SNone.count());
				System.debug(UserInfo.getUserId() == u.Id);
			}
			System.debug('me ' + all() + SInherit.count());
		}
	}
}`}},
	{name: "overloads", classes: map[string]string{
		"OFace": `public interface OFace { String say(Object o); }`,
		"OVar": `public class OVar {
	public static String f(List<String> a) { return 'List<String>'; }
	public static String f(List<Id> a) { return 'List<Id>'; }
	public static String f(List<SObject> a) { return 'List<SObject>'; }
	public static String f(List<Account> a) { return 'List<Account>'; }
	public static String f(Set<String> a) { return 'Set<String>'; }
	public static String f(Set<Id> a) { return 'Set<Id>'; }
	public static String f(Map<Id, SObject> a) { return 'Map<Id,SObject>'; }
	public static String f(Map<String, String> a) { return 'Map<String,String>'; }
	public static String f(SObject a) { return 'SObject'; }
	public static String f(Account a) { return 'Account'; }
	public static String f(Object a) { return 'Object'; }
	public static String g(Integer a) { return 'Integer'; }
	public static String g(Long a) { return 'Long'; }
	public static String g(Decimal a) { return 'Decimal'; }
	public static String g(Double a) { return 'Double'; }
	public static String g(String a) { return 'String'; }
	public static String g(Id a) { return 'Id'; }
	public static String g(Date a) { return 'Date'; }
	public static String g(Datetime a) { return 'Datetime'; }
	public static String h(OFace a, Integer b) { return 'face'; }
	public static String h(OVar a, Integer b) { return 'ovar'; }
	public static String h(OVar a, Long b) { return 'ovar long'; }
	public static String one(Object a) { return a == null ? 'null' : 'one'; }
	public static String objects(List<Object> all) {
		String out = '';
		for (Object o : all) { out += f(o) + ',' + one(o) + ';'; }
		return out;
	}
	public static String records(List<SObject> all) {
		String out = '';
		for (SObject o : all) { out += f(o) + ',' + f((Object) o) + ';'; }
		for (Integer i = 0; i < all.size(); i++) { out += f(all[i]) + ','; }
		return out;
	}
}`,
		"OTest": `@IsTest private class OTest {
	@IsTest static void typed() {
		for (Integer i = 0; i < 3; i++) {
			List<Id> ids = new List<Id>(); List<String> texts = new List<String>{ 'a' }; List<SObject> loose = new List<SObject>(); List<Account> tight = new List<Account>{ new Account() };
			Set<Id> sids = new Set<Id>(); Set<String> sts = new Set<String>(); Map<Id, Account> m = new Map<Id, Account>(); Map<String, String> ms = new Map<String, String>();
			System.debug(OVar.f(ids) + OVar.f(texts) + OVar.f(loose) + OVar.f(tight) + OVar.f(sids) + OVar.f(sts) + OVar.f(m) + OVar.f(ms) + OVar.f(new Account()) + OVar.f(new Contact()));
			Account none; SObject noneToo; List<String> noList; String noText; Id noId; Integer noInt; Object noObject;
			System.debug(OVar.f(none) + OVar.f(noneToo) + OVar.f(noList) + OVar.g(noText) + OVar.g(noId) + OVar.g(noInt) + OVar.f(noObject));
			Decimal d = 1; Double e = 1; Long l = 1; Date day = Date.today(); Datetime t = Datetime.now(); Id someId = '001000000000001AAA'; String text = someId;
			System.debug(OVar.g(1) + OVar.g(d) + OVar.g(e) + OVar.g(l) + OVar.g(1.5) + OVar.g(2.5d) + OVar.g(3L) + OVar.g(day) + OVar.g(t) + OVar.g(someId) + OVar.g(text) + OVar.g('x'));
			System.debug(OVar.g(i == 1 ? d : e) + OVar.g(i == 1 ? e : d) + OVar.g(i == 0 ? noText : text));
			SObject viewed = i == 1 ? (SObject) new Account() : (SObject) new Contact();
			System.debug(OVar.f(viewed) + OVar.h(new OVar(), i) + OVar.h(new OVar(), l));
			System.debug(OVar.objects(new List<Object>{ 1, 'a', new Account(), tight, loose, null, texts, m, ms, new OVar(), 1.5, l }));
			System.debug(OVar.records(new List<SObject>{ new Account(), new Contact(), null, new Account() }));
		}
	}
}`}},
	{name: "hierarchy", classes: map[string]string{
		"HA": `public abstract class HA {
	protected String tag = 'a';
	public abstract String name();
	protected virtual String prot() { return 'prot a ' + name(); }
	private String priv() { return 'priv a'; }
	public String run() { return priv() + prot() + name() + tag + this.prot() + label('x'); }
	public virtual String label(String s) { return 'label a ' + s; }
	public static String stat() { return 'stat a'; }
	public class Nested { public String go() { return stat() + helper(1); } }
	private static String helper(Integer i) { return 'helper ' + i; }
}`,
		"HB": `public virtual class HB extends HA {
	public override String name() { return 'b'; }
	protected override String prot() { return 'prot b ' + super.prot(); }
	private String priv() { return 'priv b'; }
	public String runB() { return priv() + run() + super.label('y') + label('z'); }
	public virtual override String label(String s) { return 'label b ' + super.label(s); }
}`,
		"HC": `public class HC extends HB {
	public override String name() { return 'c' + super.name(); }
	public override String label(String s) { return 'label c ' + super.label(s); }
	public String label(Object s) { return 'label c object'; }
	private String priv() { return 'priv c'; }
}`,
		"HTest": `@IsTest private class HTest {
	public interface Speaker { String speak(); }
	class S1 implements Speaker { public String speak() { return '1'; } }
	class S2 implements Speaker { public String speak() { return '2'; } }
	class S3 implements Speaker { public String speak() { return '3'; } }
	class S4 implements Speaker { public String speak() { return '4'; } }
	class S5 implements Speaker { public String speak() { return '5'; } }
	class S6 extends S6Base { public override String speak() { return '6' + super.speak(); } }
	abstract class S6Base implements Speaker { public virtual String speak() { return 'base' + this.more(); } String more() { return 'more'; } }
	@IsTest static void run() {
		for (Integer i = 0; i < 3; i++) {
			for (HA a : new List<HA>{ new HB(), new HC(), new HB() }) { System.debug(a.run() + a.label('q') + a.name()); }
			for (HB b : new List<HB>{ new HB(), new HC() }) { System.debug(b.runB() + b.label('r')); }
			System.debug(new HC().label('direct') + new HC().label((Object) 'direct') + new HA.Nested().go());
			String out = '';
			for (Speaker s : new List<Speaker>{ new S1(), new S2(), new S3(), new S4(), new S5(), new S6(), new S1() }) { out += s.speak(); }
			System.debug(out);
		}
	}
}`}},
	{name: "traces", classes: map[string]string{
		"TBad": `public class TBad {
	public static Integer zero = 0;
	public Integer v = 1;
	public Integer half { get { return 10 / zero; } }
	public TBad() {}
	public TBad(Integer n) {
		this.v = 10 /
			n;
	}
	public static Integer div(Integer a, Integer b) {
		return a
			/ b;
	}
	public static Integer pass(Integer a,
		Integer b) { return a + b; }
	public Integer chain(Integer n) { return div(n, zero); }
	public class OwnException extends Exception { public String extra() { return 'extra ' + getMessage(); } public override String getMessage() { return 'own'; } }
}`,
		"TRun": `public class TRun {
	public static String kind(Integer i) {
		try {
			if (i == 0) {
				return '' + TBad.pass(
					TBad.pass(1, 2),
					TBad.div(1,
						0));
			}
			if (i == 1) { TBad b = new TBad(
				0); }
			if (i == 2) { return '' + new TBad().half; }
			if (i == 3) { return '' + new TBad().chain(
				4); }
			if (i == 4) { throw new TBad.OwnException(); }
			if (i == 5) { TBad none; return '' + none.chain(1); }
			if (i == 6) { return '' + TLate.value; }
			if (i == 7) { return TLate.told(); }
		} catch (TBad.OwnException e) {
			return e.extra() + e.getMessage() + e.getLineNumber() + e.getStackTraceString() + e.getTypeName();
		} catch (Exception e) {
			String first = e.getTypeName() + e.getMessage() + e.getLineNumber() + e.getStackTraceString();
			TBad.pass(1, 1);
			return first + '##' + e.getStackTraceString() + e.getCause();
		} finally {
			TBad.pass(3, 4);
		}
		return 'none';
	}
}`,
		"TLate": `public class TLate {
	public static Integer value = compute();
	static Integer compute() { return TBad.div(6, 0); }
	public static String told() { return 'told'; }
}`,
		"TTest": `@IsTest private class TTest {
	@IsTest static void run() { for (Integer r = 0; r < 3; r++) { for (Integer i = 0; i < 9; i++) { System.debug(i + ' ' + TRun.kind(i)); } } }
	@IsTest static void uncaught0() { TBad.div(3, 0); }
	@IsTest static void uncaught1() { new TBad().chain(4); }
	@IsTest static void uncaught2() { new TBad(0); }
	@IsTest static void uncaught3() { throw new TBad.OwnException(); }
}`}},
	{name: "callbacks", classes: map[string]string{
		"CItem": `public class CItem implements Comparable {
	public Integer rank; public static Integer compares = 0; public static List<String> seen = new List<String>();
	public CItem(Integer rank) { this.rank = rank; }
	public Integer compareTo(Object other) { compares++; seen.add('' + rank); return rank - ((CItem) other).rank; }
	public Boolean equals(Object o) { compares++; return o instanceof CItem && ((CItem) o).rank == rank; }
	public Integer hashCode() { return rank; }
	public override String toString() { seen.add('s'); return 'item ' + rank; }
}`,
		"CLoop": `public class CLoop implements Iterable<CItem>, Iterator<CItem> {
	Integer at = 0; public static List<String> trail = new List<String>();
	public Iterator<CItem> iterator() { at = 0; trail.add('iterator'); return this; }
	public Boolean hasNext() { trail.add('has'); return at < 3; }
	public CItem next() { at++; trail.add('next ' + at); return new CItem(at); }
}`,
		"CRun": `public class CRun {
	public static void run() {
		List<String> seen = CItem.seen;
		List<CItem> items = new List<CItem>{ new CItem(3), new CItem(1), new CItem(2) };
		List<CItem> same = items;
		sortAll(items);
		System.debug(seen.size() + ' ' + CItem.compares + same + items);
		Set<CItem> set1 = new Set<CItem>(items); set1.add(new CItem(1)); System.debug(set1.size() + ' ' + set1.contains(new CItem(2)) + CItem.compares);
		Map<CItem, String> m = new Map<CItem, String>{ new CItem(5) => 'five' }; System.debug(m.get(new CItem(5)) + seen.size());
		List<String> trail = CLoop.trail;
		CLoop loop1 = new CLoop();
		for (CItem i : loop1) { trail.add('body ' + i.rank); }
		System.debug(trail.size() + '' + trail + CLoop.trail.size());
		Iterator<CItem> it = loop1.iterator();
		while (it.hasNext()) { CItem c = it.next(); System.debug(c.rank); }
		System.debug(trail.size() == CLoop.trail.size());
	}
	static void sortAll(List<CItem> items) { items.sort(); }
}`,
		"CTest": `@IsTest private class CTest { @IsTest static void run() { for (Integer i = 0; i < 3; i++) { CRun.run(); } } }`}},
	{name: "triggers", trigger: map[string]string{"AccT": `trigger AccT on Account (before insert, after insert, before update, after update) { AccH.handle(Trigger.new, Trigger.old, Trigger.isBefore, Trigger.isInsert); }`},
		classes: map[string]string{
			"AccH": `public class AccH {
	public static Integer runs = 0; public static List<Account> kept = new List<Account>(); public static Map<Id, String> names = new Map<Id, String>(); public static Boolean skip = false;
	public static void handle(List<Account> rows, List<Account> old, Boolean before, Boolean ins) {
		if (skip) { return; }
		runs++;
		for (Account a : rows) { if (before) { stamp(a, ins); } else { note(a); } }
		if (!before && ins) { again(rows); }
	}
	static void stamp(Account a, Boolean ins) { a.Description = (a.Description == null ? '' : a.Description) + (ins ? 'I' : 'U'); kept.add(a); }
	static void note(Account a) { names.put(a.Id, a.Name + a.Description); }
	static void again(List<Account> rows) { List<Account> up = new List<Account>(); for (Account a : rows) { up.add(new Account(Id = a.Id, Name = a.Name + '2')); } update up; }
}`,
			"AccHTest": `@IsTest private class AccHTest {
	static void save(List<Account> rows) { insert rows; }
	static void saveOne(Account row) { row.Name += '!'; upsert row; }
	@IsTest static void run() {
		for (Integer i = 0; i < 3; i++) {
			List<Account> rows = new List<Account>{ new Account(Name = 'x' + i), new Account(Name = 'y' + i) };
			Account first = rows[0]; List<Account> kept = AccH.kept; Map<Id, String> names = AccH.names;
			save(rows);
			System.debug(AccH.runs + ' ' + kept.size() + names.size() + first.Description + (first.Id == rows[0].Id) + names.get(first.Id));
			saveOne(first);
			System.debug(rows[0].Name + first.Name + rows[0].Description + AccH.names.get(first.Id) + kept.size());
		}
		System.debug([SELECT Name, Description FROM Account ORDER BY Name]);
	}
}`}},
	{name: "hiddenOverload", classes: map[string]string{
		"WA": `public class WA { }`,
		"WQ": `public class WQ { }`,
		"WBase": `public virtual class WBase {
	public static String go(Object o) { return 'base object'; }
}`,
		"WSub": `public class WSub extends WBase {
	public static String go(WA a) { return 'sub a'; }
	public static String local(Object o) { return go(o); }
}`,
		"WOuter": `public class WOuter {
	public static String go(Object o) { return 'outer object'; }
	public class Inside {
		public String go(WA a) { return 'inside a'; }
		public String run(Object o) { return go(o); }
	}
}`,
		"WCalls": `public class WCalls {
	public static String qualified(Object o) { return WSub.go(o); }
	public static String all(List<Object> os) {
		String out = '';
		WOuter.Inside inside = new WOuter.Inside();
		for (Object o : os) { out += qualified(o) + ',' + WSub.local(o) + ',' + inside.run(o) + ';'; }
		return out;
	}
}`,
		"WTest": `@IsTest private class WTest {
	@IsTest static void otherFirst() { System.debug(WCalls.all(new List<Object>{ new WQ(), new WA(), new WQ(), new WA() })); }
	@IsTest static void ownFirst() { System.debug(WCalls.all(new List<Object>{ new WA(), new WQ(), new WA(), new WQ() })); }
}`}},
	{name: "choices", answers: map[string]string{
		// The interpreter gives a local list the type it has in a field, by chance.
		"ToyTest.listsAfterCalls": "BSbsb BSbsb BSbsb",
	}, api: map[string]string{"ToyOldCaller": "45.0", "ToyOldHelper": "45.0", "ToyNewCaller": "60.0", "ToyNewHelper": "60.0"}, classes: map[string]string{
		"ToyViewBase": `public virtual class ToyViewBase {
	public virtual String f(Object o) { return 'base object'; }
}`,
		"ToyViewSub": `public class ToyViewSub extends ToyViewBase {
	public String f(String s) { return 'sub text'; }
	public override String f(Object o) { return 'sub object'; }
}`,
		"ToyView": `public class ToyView {
	public static String ternary(Boolean pick) {
		ToyViewSub s = new ToyViewSub();
		ToyViewBase b = s;
		return (pick ? s : b).f('x');
	}
	public static String coalesce(Boolean pick) {
		ToyViewSub s = new ToyViewSub();
		ToyViewSub none;
		ToyViewBase b = s;
		return ((pick ? s : none) ?? b).f('x');
	}
}`,
		"ToyArg":   `public class ToyArg { }`,
		"ToyOther": `public class ToyOther { }`,
		"ToyStaticBase": `public virtual class ToyStaticBase {
	public static String go(Object o) { return 'base object'; }
}`,
		"ToyStaticSub": `public class ToyStaticSub extends ToyStaticBase {
	public static String go(ToyArg a) { return 'sub arg'; }
	public static String unqualified(Object o) { return go(o); }
}`,
		"ToyOuter": `public class ToyOuter {
	public static String go(Object o) { return 'outer object'; }
	public class Part {
		public String go(ToyArg a) { return 'part arg'; }
		public String run(Object o) { return go(o); }
	}
}`,
		"ToyEquals": `public class ToyEquals {
	public Integer x;
	public ToyEquals(Integer x) { this.x = x; }
	public Boolean equals(ToyEquals other) { return other.x == x; }
	public Integer hashCode() { return x; }
}`,
		"ToyVault": `public class ToyVault {
	private static ToyVault one;
	public static ToyVault toyVault { get { if (one == null) { one = new ToyVault(); } return one; } }
	public Integer count = 0;
	public String get() { count++; return 'got ' + count; }
	public static String run() { return toyVault.get() + ' ' + toyVault.get() + ' ' + toyVault.get(); }
}`,
		"ToyLexical": `public class ToyLexical {
	public static String name = 'outer';
	public virtual class Part { public String told() { return name; } }
	public class SubPart extends Part { public String name = 'sub'; }
}`,
		"ToyShelf":     `public class ToyShelf { public static ToyShelf kept; public Object rows; }`,
		"ToyOldHelper": `public class ToyOldHelper { public static void grow() { List<Integer> rows = (List<Integer>) ToyShelf.kept.rows; rows.add(9); } }`,
		"ToyNewHelper": `public class ToyNewHelper { public static void grow() { List<Integer> rows = (List<Integer>) ToyShelf.kept.rows; rows.add(9); } }`,
		"ToyOldCaller": `public class ToyOldCaller {
	public static String run(Boolean newer) {
		List<Integer> numbers = new List<Integer>{ 1, 2 };
		ToyShelf mine = new ToyShelf(); mine.rows = numbers;
		ToyShelf.kept = new ToyShelf(); ToyShelf.kept.rows = numbers;
		if (newer) { ToyNewHelper.grow(); } else { ToyOldHelper.grow(); }
		return mine.rows + ' ' + numbers;
	}
}`,
		"ToyNewCaller": `public class ToyNewCaller {
	public static String run(Boolean newer) {
		List<Integer> numbers = new List<Integer>{ 1, 2 };
		ToyShelf mine = new ToyShelf(); mine.rows = numbers;
		ToyShelf.kept = new ToyShelf(); ToyShelf.kept.rows = numbers;
		if (newer) { ToyNewHelper.grow(); } else { ToyOldHelper.grow(); }
		return mine.rows + ' ' + numbers;
	}
}`,
		"ToyListBase": `public virtual class ToyListBase { }`,
		"ToyListSub":  `public class ToyListSub extends ToyListBase { }`,
		"ToyBox":      `public virtual class ToyBox { public List<ToyListBase> bases; public List<ToyListSub> subs; }`,
		"ToyBoxSub":   `public class ToyBoxSub extends ToyBox { }`,
		"ToyLists": `public class ToyLists {
	static String over(ToyListBase g) { return 'b'; }
	static String over(ToyListSub g) { return 's'; }
	static String over(List<ToyListBase> g) { return 'B'; }
	static String over(List<ToyListSub> g) { return 'S'; }
	static void empty(ToyBox box) { }
	static Integer reads(ToyBox box) { return box.subs.size(); }
	public static String run(String call) {
		List<ToyListSub> subs = new List<ToyListSub>{ new ToyListSub() };
		List<ToyListBase> bases = subs;
		ToyBoxSub box = new ToyBoxSub();
		box.subs = subs;
		box.bases = bases;
		if (call == 'empty') { empty(box); }
		if (call == 'reads') { reads(box); }
		return over(bases) + over(subs) + over(bases[0]) + over(subs[0]) + over(bases.get(0));
	}
}`,
		"ToyText": `public class ToyText {
	public static List<String> escaped() { List<String> out = new List<String>(); for (Integer i = 0; i < 20; i++) { out.add('it\'s one literal of about forty characters'); } return out; }
	public static List<String> plain() { List<String> out = new List<String>(); for (Integer i = 0; i < 20; i++) { out.add('it is one literal of about forty characters'); } return out; }
}`,
		"ToyTest": `@IsTest private class ToyTest {
	static String view(Boolean first) { return ToyView.ternary(first) + ', ' + ToyView.ternary(!first) + '; ' + ToyView.coalesce(first) + ', ' + ToyView.coalesce(!first); }
	@IsTest static void twoViewsOfTheReceiver() { System.debug(view(true)); }
	@IsTest static void twoViewsTheOtherWay() { System.debug(view(false)); }
	static String statics(Object a, Object b) { return ToyStaticSub.go(a) + ', ' + ToyStaticSub.go(b) + '; ' + ToyStaticSub.unqualified(a) + ', ' + ToyStaticSub.unqualified(b) + '; ' + new ToyOuter.Part().run(a) + ', ' + new ToyOuter.Part().run(b); }
	@IsTest static void overloadsBelowOtherFirst() { System.debug(statics(new ToyOther(), new ToyArg())); }
	@IsTest static void overloadsBelowOwnFirst() { System.debug(statics(new ToyArg(), new ToyOther())); }
	@IsTest static void equalsOfItsOwnType() { String out = ''; for (Object o : new List<Object>{ new ToyEquals(1), new ToyEquals(2), new ToyOther(), 'text' }) { out += new ToyEquals(1).equals(o) + ' '; } System.debug(out); }
	@IsTest static void methodNamedGet() { System.debug(ToyVault.run()); }
	static String lexical(ToyLexical.Part a, ToyLexical.Part b) { return a.told() + ' ' + b.told(); }
	@IsTest static void outerNamePlainFirst() { System.debug(lexical(new ToyLexical.Part(), new ToyLexical.SubPart())); }
	@IsTest static void outerNameSubFirst() { System.debug(lexical(new ToyLexical.SubPart(), new ToyLexical.Part())); }
	@IsTest static void acrossVersions() { System.debug(ToyOldCaller.run(true) + '; ' + ToyOldCaller.run(false) + '; ' + ToyNewCaller.run(false) + '; ' + ToyNewCaller.run(true)); }
	@IsTest static void listsAfterCalls() { System.debug(ToyLists.run('none') + ' ' + ToyLists.run('empty') + ' ' + ToyLists.run('reads')); }
	@IsTest static void escapedTexts() { Integer before = Limits.getHeapSize(); List<String> rows = ToyText.escaped(); System.debug(Limits.getHeapSize() - before); }
	@IsTest static void plainTexts() { Integer before = Limits.getHeapSize(); List<String> rows = ToyText.plain(); System.debug(Limits.getHeapSize() - before); }
}`,
	}},
	{name: "viewOrder", answers: map[string]string{
		// The second word asks about a static declared Object.
		"VOrderTest.a1": "child object then child object",
		"VOrderTest.a2": "child object then child object",
		"VOrderTest.a3": "child object then child object",
		"VOrderTest.b1": "only child",
		"VOrderTest.b2": "only child",
	}, classes: map[string]string{
		"VParent": `public virtual class VParent { public String text = 'x'; public String kind() { return 'p'; } }`,
		"VChild":  `public class VChild extends VParent { }`,
		"VKept":   `public class VKept { public static VChild one; public static Object anyv; }`,
		"VWriter": `public class VWriter { public static void touch(VParent p) { p.text = 'w'; } }`,
		"VAsk": `public class VAsk {
	static String over(VChild c) { return 'child'; }
	static String over(VParent p) { return 'parent'; }
	static String only(VChild c) { return 'only child'; }
	static String wide(Object o) { return 'object'; }
	static String wide(VParent o) { return 'parent'; }
	static String wide(VChild o) { return 'child'; }
	public static String ask() { return over(VKept.one) + ' ' + wide(VKept.anyv); }
	public static String askOnly() { return only(VKept.one); }
}`,
		"VOrderTest": `@IsTest private class VOrderTest {
	static String run() { VKept.one = new VChild(); VKept.anyv = VKept.one; String out = VAsk.ask(); VWriter.touch(VKept.one); return out + ' then ' + VAsk.ask(); }
	@IsTest static void a1() { System.debug(run()); }
	@IsTest static void a2() { System.debug(run()); }
	@IsTest static void a3() { System.debug(run()); }
	@IsTest static void b1() { run(); System.debug(VAsk.askOnly()); }
	@IsTest static void b2() { run(); System.debug(VAsk.askOnly()); }
}`}},
	{name: "retypedLocal", classes: map[string]string{
		"RowBase": `public virtual class RowBase { }`,
		"RowSub":  `public class RowSub extends RowBase { }`,
		"Rows": `public class Rows {
	static String over(Object given) { return 'O'; }
	static String over(List<RowBase> given) { return 'B'; }
	static String over(List<RowSub> given) { return 'S'; }
	static String kinds(Object given) {
		String out = over(given) + (given instanceof List<RowSub>) + (given instanceof List<RowBase>);
		try { List<RowSub> rows = (List<RowSub>) given; out += rows.size(); } catch (TypeException e) { out += e.getMessage(); }
		try { List<RowBase> rows = (List<RowBase>) given; out += rows.size(); } catch (TypeException e) { out += e.getMessage(); }
		return out;
	}
	static Integer accounts(List<Account> rows) { rows.add(new Account(Name = 'more')); return rows.size(); }
	public static String assigned(User me) {
		List<RowSub> subs = new List<RowSub>{ new RowSub() };
		List<RowBase> bases = subs;
		Object held = subs;
		String out = kinds(held) + over(held) + (held instanceof List<RowSub>);
		System.runAs(me) { held = bases; }
		out += ' ' + kinds(held) + over(held) + (held instanceof List<RowSub>);
		System.runAs(me) { held = subs; bases = subs; }
		return out + ' ' + kinds(held) + over(held) + over(bases) + over(subs);
	}
	public static String narrowed() {
		List<SObject> loose = new List<SObject>{ new Account(Name = 'one') };
		List<SObject> tight = new List<Account>{ new Account(Name = 'one') };
		String out = '' + (loose instanceof List<Account>) + (tight instanceof List<Account>);
		out += accounts(loose) + accounts(tight);
		return out + (loose instanceof List<Account>) + (tight instanceof List<Account>) + loose.size() + tight.size();
	}
}`,
		"RowsTest": `@IsTest private class RowsTest {
	@IsTest static void assigned() { System.debug(Rows.assigned(new User(Id = UserInfo.getUserId()))); }
	@IsTest static void narrowed() { System.debug(Rows.narrowed()); }
}`}},
	{name: "receiverThatThrows", answers: map[string]string{
		// An exception ends the statement, so an accessor that throws has run once.
		"SingleTest.read": "System.IllegalArgumentException first 1 1; System.MathException Divide by 0 2 2; told 3 3 3; " +
			"System.NullPointerException Attempt to de-reference a null object 3 4; System.NullPointerException Attempt to de-reference a null object 3 5; " +
			"System.NullPointerException Attempt to de-reference a null object 3 6; ",
	}, classes: map[string]string{
		"Single": `public class Single {
	public static Integer made = 0;
	public static Integer asked = 0;
	public static Single one { get { asked++; if (one == null) { one = new Single(); } return one; } private set; }
	public static Single none { get { asked++; return null; } }
	public Part part;
	public Single() {
		made++;
		if (made == 1) { throw new IllegalArgumentException('first'); }
		if (made == 2) { Integer zero = 0; made = made / zero; }
	}
	public String told() { return 'told ' + made; }
	public class Part { public String told() { return 'part'; } }
	public static String inside() { return none.part.told(); }
}`,
		"SingleUser": `public class SingleUser {
	public static String read(Integer i) {
		try {
			if (i == 3) { return Single.none.told(); }
			if (i == 4) { return Single.none.part.told(); }
			if (i == 5) { return Single.inside(); }
			return Single.one.told();
		} catch (Exception e) {
			return e.getTypeName() + ' ' + e.getMessage();
		}
	}
}`,
		"SingleTest": `@IsTest private class SingleTest {
	@IsTest static void read() {
		String out = '';
		for (Integer i = 0; i < 6; i++) { out += SingleUser.read(i) + ' ' + Single.made + ' ' + Single.asked + '; '; }
		System.debug(out);
	}
}`}},
	{name: "propertyFromResult", classes: map[string]string{
		"Kept": `public virtual class Kept {
	public Object value { get; private set; }
	public Integer writes = 0;
	public Kept() { this.value = 'new'; writes++; }
	public Kept set(Object given) { this.value = given; writes++; return this; }
	public class Wide extends Kept { public Integer more = 1; }
}`,
		"Recorder": `public class Recorder {
	public Kept last { get; private set; }
	public Kept.Wide wide { get; private set; }
	public static Recorder shared = new Recorder();
	private static String over(Object given) { return 'O'; }
	private static String over(Kept given) { return 'K'; }
	private static String over(Kept.Wide given) { return 'W'; }
	private Kept make(Boolean isWide) { return isWide ? new Kept.Wide() : new Kept(); }
	public Recorder record(Boolean isWide) {
		last = make(isWide);
		last.set('one').set(this);
		wide = (Kept.Wide) make(true);
		wide.set(last);
		return this;
	}
	public String told() {
		return over(last) + over(this.last) + over(wide) + over(wide.value) + over(shared.last) + over(shared.wide) + last.writes + wide.writes + (last.value == this) + (wide.value == last);
	}
}`,
		"RecorderTest": `@IsTest private class RecorderTest {
	@IsTest static void record() {
		for (Integer i = 0; i < 4; i++) {
			Recorder own = new Recorder().record(Math.mod(i, 2) == 0);
			Recorder.shared.record(Math.mod(i, 2) == 1);
			System.debug(own.told() + ' ' + Recorder.shared.told());
		}
	}
}`}},
	{name: "holdersOfOneObject", answers: map[string]string{
		// Every letter is the declared type of the place the object was read from.
		"HolderTest.ownThenBound":      "OOSSOSO O OOSSOSO O OOSSOSO O; OOSSOSO O OOSSOSO O OOSSOSO O",
		"HolderTest.ownThenHandedOver": "OOSSOSO O OOSSOSO O OOSSOSO O; OOSSOSO O OOSSOSO O OOSSOSO O",
		"HolderTest.bound":             "OOSSOSO O OOSSOSO O OOSSOSO O; OOSSOSO O OOSSOSO O OOSSOSO O",
		"HolderTest.handedOver":        "OOSSOSO O OOSSOSO O OOSSOSO O; OOSSOSO O OOSSOSO O OOSSOSO O",
	}, classes: map[string]string{
		"HeldBase": `public virtual class HeldBase { public Integer n = 0; public String s; }`,
		"HeldSub": `public class HeldSub extends HeldBase {
	public Integer own = 0;
	public void touch() { own = own + 1; }
	public void touchThis() { this.own = this.own + 1; }
}`,
		"Holder": `public class Holder {
	public static Object keptAny;
	public Object anyField;
	public Object anyProperty { get; set; }
	public HeldSub typed;
	public HeldSub typedProperty { get; private set; }
	public List<Object> anys = new List<Object>();
	public List<HeldSub> subs = new List<HeldSub>();
	public Map<String, Object> named = new Map<String, Object>();
	public Holder(HeldSub given) {
		keptAny = given; anyField = given; anyProperty = given; typed = given; typedProperty = given;
		anys.add(given); subs.add(given); named.put('a', given);
	}
	public Holder() {
		keptAny = new HeldSub(); anyField = keptAny; anyProperty = keptAny; typed = (HeldSub) keptAny; typedProperty = typed;
		anys.add(keptAny); subs.add(typed); named.put('a', keptAny);
	}
	static String over(Object given) { return 'O'; }
	static String over(HeldBase given) { return 'B'; }
	static String over(HeldSub given) { return 'S'; }
	public String told() {
		return over(anyField) + over(anyProperty) + over(typed) + over(typedProperty) + over(anys[0]) + over(subs[0]) + over(named.get('a')) + ' ' + over(keptAny);
	}
}`,
		"HolderTest": `@IsTest private class HolderTest {
	private static String run(Boolean fresh, Boolean own, Boolean handedOver) {
		Holder h = fresh ? new Holder() : new Holder(new HeldSub());
		HeldSub s = h.typed;
		String out = h.told();
		if (own) { s.touch(); s.touchThis(); }
		HeldBase b = h.subs[0];
		if (handedOver) { System.runAs(new User(Id = UserInfo.getUserId())) { b.n = 2; b.s = 'x'; } } else { b.n = 2; b.s = 'x'; }
		out += ' ' + h.told();
		s.touch();
		return out + ' ' + h.told();
	}
	@IsTest static void ownThenBound() { System.debug(run(false, true, false) + '; ' + run(true, true, false)); }
	@IsTest static void ownThenHandedOver() { System.debug(run(false, true, true) + '; ' + run(true, true, true)); }
	@IsTest static void bound() { System.debug(run(false, false, false) + '; ' + run(true, false, false)); }
	@IsTest static void handedOver() { System.debug(run(false, false, true) + '; ' + run(true, false, true)); }
}`}},
	{name: "wideVariables", answers: map[string]string{
		// Salesforce's answers for W49, API 67: r SObject, a Account, O Object.
		"WideTest.elements":   "rrOOaa|rrr|rrr|OOO|OOO|r|raO|rrOa|rr",
		"WideTest.otherOrder": "aarrOO",
	}, classes: map[string]string{
		"Wide": `public class Wide {
	public static String k(Object given) { return 'O'; }
	public static String k(SObject given) { return 'r'; }
	public static String k(Account given) { return 'a'; }
	public static List<SObject> widened(List<Account> rows) { return rows; }
	public static String records(List<SObject> rows) { String out = k(rows[0]) + k(rows.get(0)); for (SObject row : rows) { out += k(row); } return out; }
	public static String objects(List<Object> rows) { String out = k(rows[0]) + k(rows.get(0)); for (Object row : rows) { out += k(row); } return out; }
	public static String all() {
		List<Account> accs = new List<Account>{ new Account(Name = 'n') }; List<SObject> recs = accs; List<Object> objs = accs;
		String out = k(recs[0]) + k(recs.get(0)) + k(objs[0]) + k(objs.get(0)) + k(accs[0]) + k(accs.get(0));
		out += '|' + records(accs) + '|' + records(recs) + '|' + objects(accs) + '|' + objects(objs) + '|' + k(widened(accs)[0]);
		out += '|' + k(((List<SObject>) accs)[0]) + k(((List<Account>) recs)[0]) + k(((List<Object>) accs)[0]) + '|';
		for (SObject row : accs) { out += k(row); }
		for (SObject row : recs) { out += k(row); }
		for (Object row : objs) { out += k(row); }
		for (Account row : accs) { out += k(row); }
		List<List<SObject>> groups = new List<List<SObject>>(); groups.add(accs);
		Map<String, List<SObject>> named = new Map<String, List<SObject>>(); named.put('k', accs);
		return out + '|' + k(groups[0][0]) + k(named.get('k')[0]);
	}
	public static String narrowFirst() {
		List<Account> accs = new List<Account>{ new Account(Name = 'n') }; List<SObject> recs = accs; List<Object> objs = accs;
		return k(accs[0]) + k(accs.get(0)) + k(recs[0]) + k(recs.get(0)) + k(objs[0]) + k(objs.get(0));
	}
	public static String choice(Boolean yes) {
		List<Account> accs = new List<Account>{ new Account(Name = 'n') }; List<SObject> recs = accs;
		return k((yes ? recs : accs)[0]) + k((yes ? accs : recs)[0]);
	}
}`,
		"WideTest": `@IsTest private class WideTest {
	@IsTest static void elements() { System.debug(Wide.all()); }
	@IsTest static void otherOrder() { System.debug(Wide.narrowFirst()); }
	@IsTest static void ternary() { System.debug(Wide.choice(true) + Wide.choice(false)); }
}`}},
	{name: "paramsField", classes: map[string]string{
		"Selector": `public virtual class Selector {
	public static String shared = 'static';
	public String name = 'field';
	public Map<String, Object> params = new Map<String, Object>();
	public String read() { return name + ',' + this.name + ',' + shared; }
	public class Part {
		public String name = 'part';
		public Map<String, String> params = new Map<String, String>();
		public String read() { return name + ',' + shared; }
	}
}`,
		"SelectorTest": `@IsTest private class SelectorTest {
	@IsTest static void read() {
		for (Integer i = 0; i < 4; i++) {
			Selector s = new Selector();
			Selector.Part p = new Selector.Part();
			String before = s.read() + ' ' + p.read();
			s.params.put('name', 'param ' + i); s.params.put('shared', 'param'); p.params.put('name', 'param'); p.params.put('shared', 'param');
			System.debug(before + ' ' + s.read() + ' ' + p.read());
		}
	}
}`}},
	{name: "constantBehindField", classes: map[string]string{
		"Phase": `public enum Phase { OPEN, SHUT }`,
		"Names": `public class Names { public static String first = 'first'; public static String second { get { return 'second'; } } }`,
		"Work": `public virtual class Work {
	public String read() { return Phase.OPEN + ',' + Names.first + ',' + Names.second; }
}`,
		"NamedWork": `public class NamedWork extends Work {
	public String phase = 'x';
	public WorkNames names = new WorkNames();
}`,
		"WorkNames": `public class WorkNames { public String first = 'own first'; public String second = 'own second'; }`,
		"WorkTest": `@IsTest private class WorkTest {
	@IsTest static void plainFirst() { for (Integer i = 0; i < 4; i++) { System.debug(new Work().read() + ' ' + new NamedWork().read()); } }
	@IsTest static void namedFirst() { for (Integer i = 0; i < 4; i++) { System.debug(new NamedWork().read() + ' ' + new Work().read()); } }
}`}},
}

// sharedLists hands collections, and objects that hold them, to calls and
// writes. What the interpreter says about their types after that is chance: it
// writes the copy one field has over the local, whichever field comes first.
func sharedLists() boundProgram {
	calls := map[string]string{
		"none":       "",
		"object":     "XOps.object(ids);",
		"objectSlot": "XOps.object(b.anyv);",
		"typed":      "XOps.typed(ids);",
		"typedSlot":  "XOps.typed((Set<Id>) b.anyv);",
		"lists":      "XOps.bases(subs); XOps.objects(subs); XOps.bases(bases);",
		"box":        "XOps.box(b);",
		"boxSub":     "XOps.box(bs);",
		"boxObject":  "XOps.object(b); XOps.object(bs);",
		"boxMe":      "b.me(); bs.me();",
		"boxText":    "b.text = 'n'; bs.text = 'n';",
		"boxTouch":   "XOps.touch(b); XOps.touch(bs);",
		"addTyped":   "ids.add(null);",
		"addCallee":  "XOps.addTo(ids);",
		"addObject":  "XOps.addObject(ids);",
		"addSlot":    "XOps.addObject(b.anyv);",
		"addStatic":  "XOps.addStatic();",
		"addList":    "XOps.addSub(subs);",
		"other":      "XOps.other(ids, new List<String>());",
		"keep":       "XOps.keep(ids);",
		"keepAny":    "XOps.keepAny(ids); XOps.typed(ids);",
		"putBack":    "b.ids = ids; b.anyv = ids;",
		"putCast":    "b.ids = (Set<Id>) b.anyv; XBox.keptIds = (Set<Id>) XBox.kept;",
	}
	classes := map[string]string{
		"XBase": `public virtual class XBase { public String n = 'b'; }`,
		"XSub":  `public class XSub extends XBase { }`,
		"XBox": `public virtual class XBox {
	public Set<Id> ids; public Object anyv; public Map<String, Object> bag = new Map<String, Object>(); public List<Object> anys = new List<Object>();
	public List<XBase> bases; public List<XSub> subs; public Object anySubs; public String text = 't';
	public static Object kept; public static Set<Id> keptIds; public static Map<String, Object> keptBag; public static XBox last;
	public Integer me() { return 1; }
	public void fill(Set<Id> i, List<XBase> b, List<XSub> s) {
		ids = i; anyv = i; bag.put('i', i); bag.put('s', s); anys.add(i); anys.add(s); bases = b; subs = s; anySubs = s; kept = i; keptIds = i; keptBag = bag; last = this;
	}
}`,
		"XBoxSub": `public class XBoxSub extends XBox { }`,
		"XOps": `public class XOps {
	public static void object(Object o) {}
	public static void typed(Set<Id> i) {}
	public static void bases(List<XBase> l) {}
	public static void objects(List<Object> l) {}
	public static void box(XBox b) {}
	public static void touch(XBox b) { b.text = 'x'; }
	public static void addTo(Set<Id> i) { i.add('001000000000001AAA'); }
	public static void addObject(Object o) { ((Set<Id>) o).add('001000000000002AAA'); }
	public static void addStatic() { XBox.keptIds.add('001000000000003AAA'); }
	public static void addSub(List<XSub> l) { l.add(new XSub()); }
	public static void other(Set<Id> i, List<String> l) { l.add('x'); }
	public static void keep(Set<Id> i) { XBox.keptIds = i; }
	public static void keepAny(Object i) { XBox.kept = i; }
	public static String over(Set<Id> i) { return 'I'; }
	public static String over(Set<String> i) { return 'S'; }
	public static String over(Object i) { return 'O'; }
	public static String over(XBase i) { return 'b'; }
	public static String over(XSub i) { return 's'; }
	public static String over(List<XBase> i) { return 'B'; }
	public static String over(List<XSub> i) { return 'U'; }
	public static String slots(XBox b) {
		return over(b.ids) + over(b.anyv) + over(b.bag.get('i')) + over(b.bag.get('s')) + over(b.anys[0]) + over(b.anys[1]) + over(b.bases) + over(b.subs) + over(b.anySubs) + over(b.bases[0]) + over(b.subs[0])
			+ over(XBox.kept) + over(XBox.keptIds) + over(XBox.keptBag.get('i')) + over(XBox.last.anyv) + over(XBox.last.ids) + over(XBox.last.bases[0]) + b.ids.size() + ((Set<Id>) b.anyv).size() + XBox.keptIds.size() + ((Set<Id>) XBox.kept).size() + b.subs.size() + b.bases.size();
	}
	public static String casts(XBox b) {
		String out = '';
		for (Object o : new List<Object>{ b.ids, b.anyv, b.bag.get('i'), b.anys[0], XBox.kept, XBox.keptIds, b.anySubs, b.bases, b.subs }) {
			try { Set<Id> i = (Set<Id>) o; out += 'i'; } catch (TypeException e) { out += e.getMessage(); }
			try { Set<String> i = (Set<String>) o; out += 's'; } catch (TypeException e) { out += e.getMessage(); }
			try { List<XSub> i = (List<XSub>) o; out += 'u'; } catch (TypeException e) { out += e.getMessage(); }
			out += (o instanceof Set<Id>) + '' + (o instanceof Set<String>) + (o instanceof List<XBase>) + (o instanceof Iterable<XSub>) + ';';
		}
		return out;
	}
}`,
	}
	test := "@IsTest private class XTest {\n"
	for _, name := range slices.Sorted(maps.Keys(calls)) {
		for _, way := range []struct{ name, start string }{
			{"Same", "List<XSub> subs = new List<XSub>{ new XSub() }; List<XBase> bases = subs; Set<Id> ids = new Set<Id>{ '001000000000009AAA' };"},
			{"Object", "Object o = new Set<Id>{ '001000000000009AAA' }; Set<Id> ids = (Set<Id>) o; Object l = new List<XSub>{ new XSub() }; List<XSub> subs = (List<XSub>) l; List<XBase> bases = subs;"},
		} {
			test += fmt.Sprintf(`	@IsTest static void %s%s() {
		%s
		XBox b = new XBox(); XBoxSub bs = new XBoxSub();
		b.fill(ids, bases, subs); bs.fill(ids, bases, subs);
		for (Integer i = 0; i < 3; i++) {
			%s
			System.debug('locals ' + XOps.over(ids) + XOps.over(bases) + XOps.over(subs) + XOps.over(bases[0]) + XOps.over(subs[0]) + XOps.over(bases.get(0)));
			System.debug(XOps.slots(b) + XOps.slots(bs) + XOps.casts(b) + XOps.casts(bs) + ids.size() + bases.size() + subs.size());
		}
	}
`, name, way.name, way.start, calls[name])
		}
	}
	classes["XTest"] = test + "}\n"
	return boundProgram{name: "sharedLists", locals: "locals IBUbsb", classes: classes}
}

// The object is one new VSub. It stands in slots of its own class, of its base,
// of its interface and of Object. Each test takes one kind of call and one
// view of the argument, then asks overloads, dispatch and names through every slot.
func objectViews() boundProgram {
	calls := map[string]string{
		"none":       "",
		"base":       "VOps.base(b);",
		"baseSub":    "VOps.base(s);",
		"object":     "VOps.object(b);",
		"objectSub":  "VOps.object(s);",
		"face":       "VOps.face(s);",
		"sub":        "VOps.sub(s);",
		"slot":       "VOps.base(h.sub);",
		"slotAny":    "VOps.object(h.anyv);",
		"write":      "VOps.write(b);",
		"writeList":  "VOps.writeList(b);",
		"writeOwn":   "VOps.writeList(h.sub);",
		"otherList":  "VOps.otherList(b, log);",
		"this":       "b.me();",
		"thisSub":    "s.me();",
		"thisList":   "b.grow();",
		"holder":     "h.look(b);",
		"holderAdd":  "h.addTo(b);",
		"rebind":     "VOps.rebind(b, h.sub);",
		"rebind2":    "VOps.rebindTwo(b, s);",
		"back":       "VBase again = VOps.back(b); VOps.object(again);",
		"cycle":      "b.friend = b; VOps.base(b);",
		"cycleSub":   "b.friend = s; VOps.base(s); VOps.object(b);",
		"cycleHold":  "b.owner = h; VOps.holder(h); VOps.base(b);",
		"throwing":   "try { VOps.throwing(b); } catch (IllegalArgumentException e) { log.add('caught'); }",
		"static":     "VOps.viaStatic(); VOps.base(VHold.kept);",
		"staticAdd":  "VOps.viaStaticAdd(); VOps.base(b);",
		"sorted":     "VOps.sortThem(h.subs); VOps.base(b);",
		"direct":     "b.text = 'd';",
		"directSub":  "s.text = 'd';",
		"directSlot": "h.base.text = 'd';",
		"directAny":  "((VBase) h.anyv).text = 'd';",
		"directList": "b.rows = new List<String>{ 'n' };",
		"directElem": "h.bases[0].text = 'd';",
		"directEach": "for (VBase each : h.bases) { each.text = 'd'; }",
		"plus":       "b.text += 'd';",
		"count":      "b.count++;",
		"prop":       "b.auto = 'd';",
		"markThis":   "b.markThis();",
		"markPlain":  "b.markPlain();",
		"markSub":    "s.markPlain();",
		"viaHold":    "h.touchBase();",
		"dml":        "VOps.save(new Account(Name = 'v')); VOps.base(b);",
	}
	classes := map[string]string{
		"VFace": `public interface VFace { String me(); }`,
		"VBase": `public virtual class VBase implements VFace {
	public List<String> rows = new List<String>();
	public String text = 'x';
	public Integer count = 0;
	public String auto { get; set; }
	public void markThis() { this.text = 'm'; }
	public void markPlain() { text = 'm'; }
	public VBase friend;
	public VHold owner;
	private String secret = 'base secret';
	public virtual String me() { return 'base me'; }
	public virtual String f(Object o) { return 'base f'; }
	public String open(VBase other) { return other.secret; }
	public void grow() { rows.add('g'); }
}`,
		"VSub": `public class VSub extends VBase implements Comparable {
	private String secret = 'sub secret';
	public override String me() { return 'sub me'; }
	public override String f(Object o) { return 'sub f object'; }
	public String f(String o) { return 'sub f string'; }
	public String openSub(VSub other) { return other.secret; }
	public Integer compareTo(Object other) { return 0; }
}`,
		"VHold": `public class VHold {
	public VSub sub; public VBase base; public Object anyv; public VFace face;
	public VSub prop { get; set; }
	public List<VSub> subs = new List<VSub>(); public List<VBase> bases = new List<VBase>(); public List<Object> anys = new List<Object>();
	public Map<String, VSub> subMap = new Map<String, VSub>(); public Map<String, Object> anyMap = new Map<String, Object>();
	public static VSub kept; public static Object keptAny; public static VBase keptBase; public static List<VSub> keptList = new List<VSub>(); public static VHold last;
	public VHold(Boolean fresh, VSub s, VBase b) {
		if (fresh) { sub = new VSub(); anyv = sub; } else { sub = s; anyv = b; }
		base = sub; face = sub; prop = sub; subs.add(sub); bases.add(b); anys.add(sub); subMap.put('k', sub); anyMap.put('k', sub);
		kept = sub; keptAny = sub; keptBase = sub; keptList = new List<VSub>{ sub }; last = this;
	}
	public void touchBase() { base.text = 't'; }
	public Integer look(VBase b) { return subs.size(); }
	public void addTo(VBase b) { bases.add(b); }
}`,
		"VOps": `public class VOps {
	public static List<String> marks = new List<String>();
	public static void base(VBase p) {}
	public static void object(Object p) {}
	public static void face(VFace p) {}
	public static void sub(VSub p) {}
	public static void write(VBase p) { p.text = p.text + 'w'; }
	public static void writeList(VBase p) { p.rows.add('w'); }
	public static void otherList(VBase p, List<String> log) { log.add('o'); }
	public static void rebind(VBase p, VBase q) { p = q; }
	public static void rebindTwo(VBase p, VBase q) { VBase t = p; p = q; q = t; p.text = 'r'; }
	public static VBase back(VBase p) { return p; }
	public static void holder(VHold h) {}
	public static void throwing(VBase p) { p.rows.add('t'); throw new IllegalArgumentException('t'); }
	public static void viaStatic() { VHold.kept.text = 'static'; }
	public static void viaStaticAdd() { VHold.kept.rows.add('s'); marks.add('m'); }
	public static void sortThem(List<VSub> all) { all.sort(); }
	public static void save(Account a) { insert a; }
	public static String over(VSub p) { return 'S'; }
	public static String over(VBase p) { return 'B'; }
	public static String over(VFace p) { return 'F'; }
	public static String over(Object p) { return 'O'; }
	public static String kinds(VHold h) {
		return over(h.sub) + over(h.base) + over(h.anyv) + over(h.face) + over(h.prop) + over(h.subs[0]) + over(h.bases[0]) + over(h.anys[0]) + over(h.subs.get(0)) + over(h.subMap.get('k')) + over(h.anyMap.get('k'))
			+ over(VHold.kept) + 'any ' + over(VHold.keptAny) + over(VHold.keptBase) + over(VHold.keptList[0]) + over(VHold.last.sub) + over(VHold.last.anyv);
	}
	public static String calls(VHold h) {
		String out = h.sub.f('x') + ',' + h.base.f('x') + ',' + h.prop.f('x') + ',' + h.subs[0].f('x') + ',' + h.bases[0].f('x') + ',' + h.subMap.get('k').f('x') + ',' + VHold.kept.f('x') + ',' + VHold.keptBase.f('x') + ',' + VHold.keptList[0].f('x') + ',' + VHold.last.sub.f('x') + ',' + h.face.me() + h.sub.me();
		return out + h.sub.open(h.sub) + h.sub.openSub(h.sub) + (h.anyv instanceof VSub) + (h.anyv instanceof Comparable) + (h.sub == h.base) + h.sub.equals(h.anyv);
	}
	public static String names(VHold h) {
		String out = new VMade(h.sub).how + new VMade(h.anyv).how + new VMade(h.base).how + new VMade(h.sub, 1).how + new VMade(h.anyv, 1).how;
		for (Object o : new List<Object>{ h.sub, h.anyv, h.base, VHold.kept, VHold.keptAny }) { out += over(o); try { Account a = (Account) o; } catch (TypeException e) { out += e.getMessage(); } }
		for (VSub s : h.subs) { out += over(s) + s.f('y'); }
		for (VBase s : h.bases) { out += over(s) + s.f('y'); }
		return out + (h.anyv == null ? '' : String.valueOf(h.anyv).substring(0, 5)) + JSON.serialize(h.sub.text) + ((VSub) h.anyv).f('c') + ((VBase) h.anyv).f('c');
	}
}`,
		"VMade": `public class VMade {
	public String how;
	public VMade(VSub p) { how = 's'; }
	public VMade(VBase p) { how = 'b'; }
	public VMade(Object p) { how = 'o'; }
	public VMade(VSub p, Integer n) { this(p); how += '1'; }
	public VMade(Object p, Integer n) { this(p); how += '2'; }
}`,
	}
	test := "@IsTest private class VTest {\n\tstatic void say(String at, VHold h) { System.debug(at + VOps.kinds(h) + ' ' + VOps.calls(h) + ' ' + VOps.names(h)); }\n"
	for _, name := range slices.Sorted(maps.Keys(calls)) {
		call := calls[name]
		for _, way := range []struct{ name, start string }{
			{"Fresh", "VHold h = new VHold(true, null, null); VSub s = h.sub; VBase b = h.sub; h.bases[0] = b;"},
			{"Local", "VSub s = new VSub(); VBase b = s; VHold h = new VHold(false, s, b);"},
			{"Object", "Object o = new VSub(); VBase b = (VBase) o; VSub s = (VSub) o; VHold h = new VHold(false, s, b); h.anyv = o; VHold.keptAny = o;"},
		} {
			test += fmt.Sprintf("\t@IsTest static void %s%s() {\n\t\tList<String> log = new List<String>();\n\t\t%s\n\t\tsay('before ', h);\n\t\tfor (Integer i = 0; i < 3; i++) {\n\t\t\t%s\n\t\t\tsay('after ' + i + ' ', h);\n\t\t}\n\t}\n", name, way.name, way.start, call)
		}
	}
	classes["VTest"] = test + "}\n"
	return boundProgram{name: "objectViews", classes: classes}
}

// Every kept call is the first use of a class in its test. The static code of the
// class writes a line, so a call that leaves it out or runs it late shows.
func firstUses() boundProgram {
	classes := map[string]string{
		"Say": `public without sharing class Say {
	public static String trail = '';
	public static Integer count = 0;
	public static void it(Object o) { trail += String.valueOf(o) + ';'; }
}`,
		"FirstUnder": `public class FirstUnder extends FirstLow { static { Say.it('init under'); } public static String under() { return go() + 'under'; } }`,
		"FirstUse": `public class FirstUse {
	public static String go() { return 'a' + FirstGo.go() + 'b'; }
	public static String made() { FirstNew f = new FirstNew(); return f.inst() + f.own; }
	public static String prop() { return FirstGet.prop + FirstGet.prop; }
	public static String low() { return FirstUnder.go() + FirstUnder.under(); }
	public static String mid(List<String> l) { String before = 'x' + l.size(); l.add(FirstMid.go()); return before + l.size() + FirstMid.went(); }
	public static String waits(List<String> l) { Integer n = l.size(); String s = deeper(l, 2); return n + s + l.size() + l; }
	static String deeper(List<String> l, Integer k) { List<String> mine = l; if (k > 0) { String back = deeper(l, k - 1); return back + mine.size(); } held.addAll(l); held = l; Say.count++; held.add('deep'); FirstWay.go(); return 'd' + mine.size(); }
	public static List<String> held = new List<String>();
	public static String records(Account a) { Account other = new Account(Name = 'o'); List<Account> all = new List<Account>{ a, other }; store(all); return (a.Id == all[0].Id) + '' + (other.Id != null) + a.Name; }
	static void store(List<Account> rows) { deepStore(new Map<String, List<Account>>{ 'k' => rows }); }
	static void deepStore(Map<String, List<Account>> m) { insert m.get('k'); for (Account a : [SELECT Id, Name FROM Account]) { m.get('k')[0].Name += a.Name.length(); } FirstRan.went(); }
}`,
	}
	for _, name := range []string{"Go", "New", "Get", "Low", "Mid", "Ran", "Way"} {
		classes["First"+name] = `public virtual class First` + name + ` { static Integer x = note(); static Integer note() { Say.it('init ` + name + `'); return Say.count; } public Integer own = 5; public static String go() { return 'go'; } public static String went() { return 'went' + x; } public static String prop { get { return 'prop'; } } public String inst() { return 'inst'; } }`
	}
	bodies := map[string]string{
		"goes":    "Say.it(FirstUse.go()); Say.it(FirstUse.go());",
		"made":    "Say.it(FirstUse.made()); Say.it(FirstUse.made());",
		"prop":    "Say.it(FirstUse.prop()); Say.it(FirstUse.prop());",
		"low":     "Say.it(FirstUse.low()); Say.it(FirstUse.low());",
		"mid":     "List<String> l = new List<String>{ 'l' }; Say.it(FirstUse.mid(l)); Say.it(FirstUse.mid(l)); Say.it(l);",
		"waits":   "List<String> l = new List<String>{ 'w' }; List<String> same = l; Say.it(FirstUse.waits(l)); Say.it(same.size()); Say.it(FirstUse.waits(same)); Say.it(l);",
		"records": "Account a = new Account(Name = 'r'); Account same = a; Say.it(FirstUse.records(a)); Say.it(same.Id == a.Id); Say.it(same.Name);",
	}
	test := "@IsTest private class FirstTest {\n"
	for _, name := range slices.Sorted(maps.Keys(bodies)) {
		test += "\t@IsTest static void " + name + "() { " + bodies[name] + " System.debug(Say.trail + Say.count); }\n"
	}
	classes["FirstTest"] = test + "}\n"
	return boundProgram{name: "firstUses", classes: classes}
}

// One path of names leads to objects of two classes, from locals of two types, from
// a field and from a static, and it is spelled in other ways than the declaration.
func pathsOfOneText() boundProgram {
	classes := map[string]string{
		"SubA": `public class SubA { public String f(Object o) { return 'a object'; } public String f(String o) { return 'a text'; } }`,
		"SubB": `public class SubB { public String f(Object o) { return 'b object'; } public String f(Integer o) { return 'b number'; } }`,
	}
	for _, x := range []string{"A", "B"} {
		classes["Hold"+x] = strings.ReplaceAll(`public class HoldX { public SubX sub = new SubX(); public HoldX next; public SubX got { get { return sub; } } public HoldX more() { next = new HoldX(); next.next = this; return this; } }`, "X", x)
	}
	answers := map[string]string{}
	test := "@IsTest private class PathTest {\n"
	for i, path := range []string{"h.sub", "H.sub", "h.SUB", "H.next.sub", "h.next.next.sub", "h.got", "H.got"} {
		name := fmt.Sprintf("Path%d", i)
		classes[name] = strings.NewReplacer("SELF", name, "ASK", path+".f('x') + ' ' + "+path+".f(1) + ';'").Replace(`public class SELF {
	static HoldA h = new HoldA().more();
	public static String a() { HoldA h = new HoldA().more(); return ASK; }
	public static String b() { HoldB h = new HoldB().more(); return ASK; }
	public static String c(HoldA h) { return ASK; }
	public static String c(HoldB h) { return ASK; }
	public static String d() { return ASK; }
	public static String e() { String out = ''; for (HoldB h : new List<HoldB>{ new HoldB().more() }) { out += ASK; } for (HoldA h : new List<HoldA>{ new HoldA().more() }) { out += ASK; } return out; }
}`)
		test += strings.ReplaceAll("\t@IsTest static void aFirst"+name+"() { System.debug(SELF.a() + SELF.b() + SELF.c(new HoldA().more()) + SELF.c(new HoldB().more()) + SELF.d() + SELF.e()); }\n"+
			"\t@IsTest static void bFirst"+name+"() { System.debug(SELF.b() + SELF.a() + SELF.d() + SELF.c(new HoldB().more()) + SELF.c(new HoldA().more()) + SELF.e()); }\n", "SELF", name)
		const a, b = "a text a object;", "b object b number;"
		answers["PathTest.aFirst"+name] = a + b + a + b + a + b + a
		answers["PathTest.bFirst"+name] = b + a + a + b + a + b + a
	}
	classes["PathTest"] = test + "}\n"
	return boundProgram{name: "pathsOfOneText", classes: classes, answers: answers}
}

// The code of a class means its own static by a plain name, for a read as for a
// write, whichever object the place has seen first. A field of that name in a
// subclass has nothing to do with it, and one in a base class only in front of a
// method call.
//
// NATIVE inherited_name_shadowing/org.tsv writeInst, compound, dInst*, nInst*, rPathCall, rRecordError, rSameOuterPrivate;
// static_with_the_name_of_a_subclass_field/org.tsv; lexical_inner_name/org.tsv WishLexWriteTest.
func staticsUnderFields() boundProgram {
	const first, second, own = "1,2,12,13,1,2,7,105,206", "12,13,23,24,2,4,7,105,206", "64,2,0,8"
	return boundProgram{name: "staticsUnderFields", answers: map[string]string{
		"NameTest.sub":     first + "|" + own + "|12",
		"NameTest.baseSub": first + "|" + second + "|" + own,
		"NameTest.subBase": first + "|" + second + "|" + own,
		"NameTest.turns":   "1,2,3,4,5,6,7,8,9,10,|64|10",
		"NameTest.under":   "5,1,5,5,2,3,own,2|5,1,5,5,2,3,own,2",
		"NameTest.inner":   "4,1,6,2,0,1;3,8|4,1,6,2,0,1;3,8",
		"NameTest.types":   "NameTag NameTag.Kind,NameTag NameTag.Kind,NameTag NameTag.Kind,NameTag NameTag.Kind",
	}, classes: map[string]string{
		"NameBox": `public class NameBox { public Integer n = 0; public NameBox next; public Integer tell() { return n; } }`,
		"NameTop": `public virtual class NameTop {
	public NameBox box = new NameBox();
	public List<String> rows = new List<String>{ 'top' };
	public Account rec = new Account(Name = 'top');
	public NameTop() { box.n = 1; box.next = new NameBox(); box.next.n = 2; }
}`,
		"NameTag":    `public class NameTag { public class Kind { } }`,
		"NameTagged": `public virtual class NameTagged { public NameTag nameTag; }`,
		"NameTyped": `public class NameTyped extends NameTagged {
	private static NameTag nameTag;
	public String name() { return NameTag.class.getName() + ' ' + NameTag.Kind.class.getName(); }
	private class Low extends NameTagged { String name() { return NameTag.class.getName() + ' ' + NameTag.Kind.class.getName(); } }
	public static String all() { return new NameTyped().name() + ',' + new Low().name(); }
}`,
		"NameOuter": `public class NameOuter {
	private static NameBox box = new NameBox();
	private static NameBox hid = new NameBox();
	private static Account rec = new Account(Name = 'own');
	private virtual class Low { private NameBox hid = new NameBox(); public Low() { hid.n = 8; } }
	private class Under extends Low { String ask() { hid.n = 3; return hid.n + ',' + hid.tell(); } }
	private class Nest extends NameTop {
		String ask() {
			box.n = 4;
			NameOuter.box.next = new NameBox();
			NameOuter.box.next.n = 6;
			rec.Name.addError('field');
			String out = box.n + ',' + box.tell() + ',' + box.next.n + ',' + box.next.tell();
			return out + ',' + NameOuter.rec.getErrors().size() + ',' + this.rec.getErrors().size();
		}
	}
	public static String all() { return new Nest().ask() + ';' + new Under().ask(); }
}`,
		"NameUnder": `public class NameUnder extends NameTop {
	private static NameBox box = new NameBox();
	private static List<String> rows = new List<String>{ 'own', 'b', 'c' };
	public String ask() {
		box.n = 5;
		String out = box.n + ',' + box.tell() + ',' + (box).tell() + ',' + box?.tell();
		rows.add('x');
		return out + ',' + rows.size() + ',' + (rows).size() + ',' + rows[0] + ',' + this.rows.size();
	}
}`,
		"NameBase": `public virtual class NameBase {
	public static Integer rank = 1;
	public static List<String> notes = new List<String>();
	public static NameBox box = new NameBox();
	public static Integer held = 0;
	public static Integer paid { get { return held; } set { held = value + 100; } }
	public static Integer turns = 0;
	public Integer turn() { turns++; return turns; }
	public String step() {
		String out = '';
		out += rank++;
		out += ',' + rank;
		rank += 10;
		out += ',' + rank;
		++rank;
		out += ',' + rank--;
		notes.add('n');
		out += ',' + notes.size();
		box.n = box.n + 1;
		box.n++;
		out += ',' + box.n;
		box.next = new NameBox();
		box.next.n = 7;
		out += ',' + box.next.n;
		paid = 5;
		out += ',' + paid;
		paid++;
		out += ',' + held;
		return out;
	}
}`,
		"NameSub": `public class NameSub extends NameBase {
	public Integer rank = 63;
	public Integer turns = 63;
	public List<String> notes = new List<String>{ 'a', 'b' };
	public NameBox box = new NameBox();
	public Integer paid = 8;
	public String own() { rank++; return rank + ',' + notes.size() + ',' + box.n + ',' + paid; }
	public Integer ownTurn() { turns++; return turns; }
}`,
		"NameTest": `@IsTest private class NameTest {
	@IsTest static void sub() { NameSub s = new NameSub(); System.debug(s.step() + '|' + s.own() + '|' + NameBase.rank); }
	@IsTest static void baseSub() { NameSub s = new NameSub(); System.debug(new NameBase().step() + '|' + s.step() + '|' + s.own()); }
	@IsTest static void subBase() { NameSub s = new NameSub(); System.debug(s.step() + '|' + new NameBase().step() + '|' + s.own()); }
	@IsTest static void types() { System.debug(NameTyped.all() + ',' + NameTyped.all()); }
	@IsTest static void inner() { System.debug(NameOuter.all() + '|' + NameOuter.all()); }
	@IsTest static void under() { System.debug(new NameUnder().ask() + '|' + new NameUnder().ask()); }
	@IsTest static void turns() {
		NameSub s = new NameSub();
		List<NameBase> all = new List<NameBase>{ s, new NameBase(), s, s, new NameBase() };
		String out = '';
		for (Integer i = 0; i < 2; i++) { for (NameBase one : all) { out += one.turn() + ','; } }
		System.debug(out + '|' + s.ownTurn() + '|' + NameBase.turns);
	}
}`}}
}

// Objects come to the org while a test runs, with the first insert that uses
// them. What the names in a method mean is asked before and after it.
func lateObjects() boundProgram {
	const account, task = "record 0 false Account true false", "task 1 true Task true true"
	answers := map[string]string{
		"LateTest.accountFirst": account + "|" + task + "|" + account + "|" + task,
		"LateTest.taskFirst":    task + "|" + account + "|" + task,
		"LateTest.others":       account + "|record 0 false Event true false|" + task + "|record 0 false Case true false",
	}
	return boundProgram{name: "lateObjects", answers: answers, classes: map[string]string{
		"LateAsk": `public class LateAsk {
	static String over(SObject s) { return 'record'; }
	static String over(Task t) { return 'task'; }
	public static String ask(SObject s) {
		List<Task> tasks = new List<Task>();
		if (s instanceof Task) { tasks.add((Task) s); }
		List<SObject> wide = tasks;
		return which(s, tasks) + ' ' + tasks.size() + ' ' + (s instanceof Task) + ' ' + s.getSObjectType() + ' ' + (wide instanceof List<Task>) + ' ' + named(tasks);
	}
	static String which(SObject s, List<Task> tasks) { return tasks.isEmpty() ? over(s) : over(tasks[0]); }
	static Boolean named(List<Task> tasks) { for (Task t : tasks) { if (t.Subject == 'late') { return true; } } return false; }
}`,
		"LateTest": `@IsTest private class LateTest {
	static String task() { insert new Task(Subject = 'late'); return LateAsk.ask([SELECT Id, Subject FROM Task LIMIT 1]); }
	@IsTest static void accountFirst() { System.debug(LateAsk.ask(new Account(Name = 'a')) + '|' + task() + '|' + LateAsk.ask(new Account(Name = 'b')) + '|' + LateAsk.ask([SELECT Id, Subject FROM Task LIMIT 1])); }
	@IsTest static void taskFirst() { System.debug(task() + '|' + LateAsk.ask(new Account(Name = 'a')) + '|' + LateAsk.ask([SELECT Id, Subject FROM Task LIMIT 1])); }
	@IsTest static void others() {
		String out = LateAsk.ask(new Account(Name = 'a'));
		insert new Event(Subject = 'e', DurationInMinutes = 5, ActivityDateTime = System.now());
		out += '|' + LateAsk.ask([SELECT Id FROM Event LIMIT 1]) + '|' + task();
		insert new Case(Subject = 'c');
		System.debug(out + '|' + LateAsk.ask([SELECT Id FROM Case LIMIT 1]));
	}
}`}}
}
