package apextest

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// The classes use what a bound body has to get right: locals that share a name,
// collections and objects held twice, fields, statics, properties, exceptions
// through several frames, and every kind of loop and branch.
var boundTierClasses = map[string]string{
	"Meter": `public class Meter {
	public static void tell() {
		System.debug('used ' + Limits.getCpuTime() + ' ' + Limits.getQueries() + ' ' + Limits.getQueryRows() + ' ' + Limits.getDmlStatements() + ' ' +
			Limits.getDmlRows() + ' ' + Limits.getQueueableJobs());
	}
}`,
	"Cart": `public class Cart {
	public static Integer made = 0;
	public static List<String> log = new List<String>();
	public Integer total;
	public String owner;
	public List<Integer> prices = new List<Integer>();
	public Map<String, Integer> byName = new Map<String, Integer>();
	public Cart next;
	private Integer hidden = 0;
	public Integer doubled { get { return total * 2; } }
	public String label {
		get;
		set {
			label = value.toUpperCase();
		}
	}
	public Cart(String owner) {
		this.owner = owner;
		total = 0;
		made++;
	}
	public void add(String name, Integer price) {
		prices.add(price);
		byName.put(name, price);
		total += price;
		this.hidden++;
	}
	public Integer sum() {
		Integer result = 0;
		for (Integer price : prices) {
			result += price;
		}
		return result;
	}
	public static Integer fib(Integer n) {
		if (n < 2) {
			return n;
		}
		return fib(n - 1) + fib(n - 2);
	}
	public static void fail(Integer depth) {
		if (depth == 0) {
			Integer[] numbers = new Integer[]{1};
			numbers[5] = 0;
		}
		fail(depth - 1);
	}
}`,
	"TroubleException": `public class TroubleException extends Exception {
}`,
	"Walk": `public class Walk {
	public static String twoLogs(List<String> names) {
		String out = '';
		for (String log : names) {
			out += log;
		}
		for (String log : names) {
			out += log.toLowerCase();
		}
		return out;
	}
	public static Integer scopes(Integer n) {
		Integer total = 0;
		if (n > 0) {
			Integer twice = n * 2;
			total += twice;
		}
		Integer i = 0;
		while (i < n) {
			Integer step = i + 1;
			total += step;
			i++;
		}
		do {
			Integer step = 1;
			total -= step;
		} while (total > 100);
		for (Integer k = 0; k < n; k++) {
			if (k == 2) {
				continue;
			}
			if (k == 7) {
				break;
			}
			total += k;
		}
		return total;
	}
	public static String choose(Object value, Integer code) {
		switch on code {
			when 1, 2 {
				return 'low';
			}
			when 3 {
				return 'three';
			}
			when else {
				return value == null ? 'none' : String.valueOf(value);
			}
		}
	}
	public static String guard(Integer depth) {
		String seen = '';
		try {
			Cart.fail(depth);
		} catch (ListException e) {
			seen = e.getMessage() + '|' + e.getLineNumber() + '|' + e.getStackTraceString();
		} finally {
			seen += '|done';
		}
		try {
			throw new TroubleException('thrown ' + depth);
		} catch (TroubleException e) {
			seen += e.getMessage() + e.getTypeName() + e.getLineNumber();
		}
		return seen;
	}
}`,
	"Passing": `public class Passing {
	public static List<String> kept;
	public static void add(List<String> rows, String row) {
		rows.add(row);
	}
	public static void replace(List<String> rows) {
		rows = new List<String>{ 'replaced' };
		rows.add('again');
	}
	public static void keep(List<String> rows) {
		kept = rows;
	}
	public static void addToKept() {
		kept.add('kept');
	}
	public static void fill(Map<String, List<Integer>> byName, String name, Integer value) {
		if (!byName.containsKey(name)) {
			byName.put(name, new List<Integer>());
		}
		byName.get(name).add(value);
	}
	public static void rename(Cart cart) {
		cart.owner = cart.owner + '!';
		cart.prices.add(1);
		cart = new Cart('gone');
		cart.owner = 'unseen';
	}
	public static void spoil(List<String> rows) {
		rows.add('before');
		Integer[] none = new Integer[0];
		none[0] = 1;
	}
	public static Integer gather(List<Integer> seen, Integer n) {
		if (n > 0) {
			seen.add(n);
			gather(seen, n - 1);
		}
		return seen.size();
	}
	public static Long heap(List<String> mine) {
		return Limits.getHeapSize() + mine.size();
	}
	public static List<String> same(List<String> rows) {
		return rows;
	}
	public static String order(List<Cart> carts) {
		List<String> seen = new List<String>();
		String out = '';
		for (Cart cart : carts) {
			Integer before = count(seen);
			out += cart.owner + before;
			add(seen, cart.owner);
		}
		return out + seen;
	}
	private static Integer count(List<String> rows) {
		return rows.size();
	}
}`,
	"PassingTest": `@IsTest
private class PassingTest {
	@IsTest static void values() {
		List<String> rows = new List<String>{ 'first' };
		List<String> other = rows;
		Passing.add(rows, 'second');
		Passing.add(rows, 'third');
		Passing.replace(rows);
		System.debug(other);
		Passing.keep(rows);
		Passing.addToKept();
		Passing.addToKept();
		System.debug(rows.size() + ' ' + other + Passing.kept);
		Map<String, List<Integer>> byName = new Map<String, List<Integer>>();
		List<Integer> numbers = new List<Integer>();
		byName.put('a', numbers);
		for (Integer i = 0; i < 4; i++) {
			Passing.fill(byName, 'a', i);
			Passing.fill(byName, 'b', i * 2);
		}
		System.debug(byName);
		System.debug(numbers);
		Cart cart = new Cart('pat');
		Cart same = cart;
		Passing.rename(cart);
		Passing.rename(cart);
		System.debug(cart.owner + ' ' + same.owner + ' ' + same.prices);
		try {
			Passing.spoil(rows);
		} catch (ListException e) {
			System.debug(e.getMessage() + e.getStackTraceString());
		}
		System.debug(rows);
		List<Integer> seen = new List<Integer>();
		Integer count = Passing.gather(seen, 5);
		System.debug(count + ' ' + seen);
		List<String> back = Passing.same(rows);
		back.add('through');
		System.debug(rows);
		System.debug(Passing.order(new List<Cart>{ new Cart('a'), new Cart('b'), new Cart('c'), new Cart('d') }));
		System.debug(Passing.heap(rows) > 0);
		System.debug(Limits.getCpuTime() >= 0);
	}
}`,
	"Named": `public class Named {
	public enum Area { REL, AFFL }
	public class BrokenException extends Exception {
	}
	public static List<String> out = new List<String>();
	public static void report(Exception e, Area area) {
		report(e, area.name());
	}
	public static void report(Exception e, String area) {
		if (e != null) {
			out.add(area + ':' + describe(e));
		}
	}
	private static String describe(Exception e) {
		String kind = e.getTypeName();
		String text = e.getMessage();
		String trace = e.getStackTraceString();
		System.debug('**** ' + kind + '\n' + trace);
		if (String.isBlank(trace) || trace == '()') {
			return kind + text;
		}
		return kind + text + trace.length();
	}
	private static String describe(Object result, String kind, Id key) {
		return kind + result + key;
	}
	public static void raise(Integer n) {
		if (Math.mod(n, 2) == 0) {
			throw new BrokenException('even ' + n);
		}
		Integer[] none = new Integer[0];
		none[n] = 1;
	}
	public static String caught(Integer n) {
		String seen = '';
		List<String> kept = new List<String>();
		Integer count = n + 1;
		try {
			kept.add('in');
			raise(n);
		} catch (Exception e) {
			report(e, Area.REL);
			report(e, 'text');
			System.debug(e.getMessage() + count + kept);
			seen = describe(e);
			try {
				raise(n + 1);
			} catch (BrokenException nested) {
				report(nested, Area.AFFL);
				seen += e.getTypeName() + nested.getMessage() + count;
			} catch (Exception other) {
				seen += e.getTypeName() + other.getMessage() + kept.size();
			} finally {
				report(e, 'finally');
				seen += e.getMessage();
			}
		} finally {
			seen += count + kept.get(0);
		}
		try {
			try {
				raise(n);
			} catch (Exception e) {
				seen += e.getMessage();
				throw e;
			}
		} catch (Exception e) {
			seen += e.getMessage() + e.getStackTraceString();
		}
		for (Integer i = 0; i < 3; i++) {
			try {
				raise(i);
			} catch (BrokenException e) {
				report(e, 'loop ' + i);
			} catch (Exception e) {
				System.debug(e);
				report(e, Area.AFFL);
			}
		}
		return seen;
	}
	public static String queried(String name) {
		String seen = '';
		try {
			raise(2);
		} catch (BrokenException e) {
			Account row = new Account(Name = e.getMessage());
			insert row;
			for (Account found : [SELECT Name FROM Account WHERE Name = :e.getMessage() AND Id = :row.Id]) {
				seen += found.Name + e.getMessage() + name;
			}
			delete row;
		}
		return seen;
	}
	public static String rewritten(Integer n) {
		String seen = '';
		List<Integer> lines = new List<Integer>();
		for (Integer i = 0; i < n; i++) {
			try {
				throw new BrokenException('round ' + i);
			} catch (BrokenException e) {
				e.setMessage(e.getMessage() + ' again');
				lines.add(e.getLineNumber());
				Exception kept = e;
				report(kept, Area.REL);
				seen += kept.getMessage() + e.getMessage();
			}
		}
		return seen + lines;
	}
}`,
	"NamedTest": `@IsTest
private class NamedTest {
	@IsTest static void byName() {
		for (Integer i = 0; i < 4; i++) {
			System.debug(Named.caught(i));
		}
		System.debug(Named.rewritten(3));
		System.debug(Named.queried('x'));
		System.debug(Named.out);
	}
}`,
	"Shapes": `public class Shapes {
	public class Part {
		public Integer size = 1;
	}
	public static Part kept;
	public static String told(Object held) {
		try {
			String text = (String) held;
			return 'no error';
		} catch (TypeException e) {
			return e.getMessage();
		}
	}
	public static void take() {
		Part made = new Part();
		Part held = made;
		held = new Part();
		for (Part each : new List<Part>{ held, made }) {
			kept = each;
		}
		System.debug(told(held) + told(made) + told(kept));
		Set<System.Type> types = new Set<System.Type>();
		Map<String, Integer[]> rows = new Map<String, Integer[]>();
		Set<System.Type> again;
		again = types;
		System.debug(told(types) + told(rows) + told(again));
	}
}`,
	"ShapesTest": `@IsTest
private class ShapesTest {
	@IsTest static void values() {
		Shapes.take();
	}
}`,
	"Relay": `public virtual class Relay {
	public Relay relay;
	public String name;
	public Relay(String name) {
		this.name = name;
	}
	public virtual String told() {
		return name;
	}
	public virtual String told(Object what) {
		return name + ' object';
	}
	public String told(String what) {
		return name + ' text ' + what;
	}
	public String told(Integer what) {
		return name + ' number ' + what;
	}
	public String viaField() {
		return relay.told();
	}
	public String viaThis(Object what) {
		return told() + told(what) + this.told() + told('x') + told(3);
	}
	private static String describe(Object what) {
		return what instanceof String ? 'text' : 'other';
	}
	public static String each(List<Object> values) {
		String out = '';
		for (Object value : values) {
			out += describe(value) + String.valueOf(value);
		}
		return out;
	}
	public class Loud extends Relay {
		public Loud(String name) {
			super(name);
		}
		public override String told() {
			return super.told().toUpperCase();
		}
		public override String told(Object what) {
			return this.told() + super.told(what);
		}
	}
	public class Rows implements Iterator<SObject> {
		private Integer row = 0;
		public Boolean hasNext() {
			return row < 3;
		}
		public SObject next() {
			row++;
			return new Account(Name = 'row ' + row);
		}
	}
	public static String walk(Iterator<SObject> rows) {
		String out = '';
		while (rows.hasNext()) {
			out += ((Account) rows.next()).Name;
		}
		return out;
	}
}`,
	"Shaky": `public class Shaky {
	public static Integer zero = nothing();
	public static Integer broken = 1 / zero;
	public static String behind = 'behind';
	private static Integer nothing() {
		return 0;
	}
	public static String told() {
		return 'told ' + zero + broken + behind;
	}
}`,
	"Later": `public class Later implements Queueable {
	public static Integer seen = 0;
	public static List<String> said = new List<String>();
	private Integer size;
	private List<String> held;
	public Later(Integer size, List<String> held) {
		this.size = size;
		this.held = held;
	}
	public void execute(QueueableContext context) {
		for (Integer i = 0; i < size; i++) {
			seen++;
		}
		held.add('job ' + size);
		said.add('ran ' + size + ' ' + seen);
		System.debug('job ' + seen + said + held);
	}
}`,
	"Count": `public class Count implements Iterable<Integer> {
	private Integer last;
	public Count(Integer last) {
		this.last = last;
	}
	public Iterator<Integer> iterator() {
		return new Steps(last);
	}
	private class Steps implements Iterator<Integer> {
		private Integer step = 0;
		private Integer last;
		private Steps(Integer last) {
			this.last = last;
		}
		public Boolean hasNext() {
			return step < last;
		}
		public Integer next() {
			step++;
			return step;
		}
	}
}`,
	"Portions": `public class Portions implements Database.Batchable<Integer> {
	public static String told = '';
	public Iterable<Integer> start(Database.BatchableContext context) {
		return new Count(5);
	}
	public void execute(Database.BatchableContext context, List<Integer> scope) {
		Integer sum = 0;
		for (Integer value : scope) {
			sum += value;
		}
		told += sum + ';';
		System.debug('portion ' + scope + told);
	}
	public void finish(Database.BatchableContext context) {
		told += 'done';
		System.debug(told);
	}
}`,
	"Tally": `public class Tally {
	public static Integer total = 1;
	public static void add(List<Account> rows) {
		String word = 'class';
		for (Account row : rows) {
			total++;
			row.Description = word + total + Trigger.isInsert;
		}
		System.debug(word + total);
	}
}`,
	"BoundTierTest": `@IsTest
private class BoundTierTest {
	@IsTest static void jobs() {
		List<String> held = new List<String>{ 'test' };
		Later.seen = 10;
		Test.startTest();
		System.enqueueJob(new Later(2, held));
		Database.executeBatch(new Portions(), 10);
		Test.stopTest();
		System.debug(Later.seen + ' ' + Later.said + held + Portions.told);
		System.enqueueJob(new Later(5, held));
		Later.seen = 100;
	}
	@IsTest static void loopsOfThePlatformAndTriggers() {
		Integer total = 0;
		for (Integer value : new Count(4)) {
			total += value;
		}
		System.debug(total);
		List<Account> rows = new List<Account>{ new Account(Name = 'a'), new Account(Name = 'b') };
		insert rows;
		System.debug(Tally.total);
		for (Account row : [SELECT Name, Description FROM Account ORDER BY Name]) {
			System.debug(row.Name + row.Description);
		}
	}
	@IsTest static void reachedMethods() {
		Relay lead = new Relay('lead');
		Relay tail = new Relay.Loud('tail');
		Relay other = new Relay('other');
		lead.relay = lead;
		tail.relay = lead;
		other.relay = lead;
		for (Integer i = 0; i < 4; i++) {
			System.debug(lead.viaField() + tail.viaField());
			for (Relay each : new List<Relay>{ lead, tail, lead }) {
				System.debug(each.told() + each.viaThis('x') + each.viaThis(4) + each.told(i) + each.told('y'));
			}
			System.debug(Relay.walk(new Relay.Rows()));
			System.debug(other.viaField());
			tail.relay = tail;
		}
		System.debug(Relay.each(new List<Object>{ 'a', 1, 'b', 2.5, null }));
	}
	@IsTest static void failedStatics() {
		for (Integer i = 0; i < 4; i++) {
			try {
				System.debug(Shaky.told());
				System.debug(Shaky.zero + ' ' + Shaky.behind);
			} catch (Exception e) {
				System.debug(e.getTypeName() + e.getMessage());
			}
		}
	}
	@IsTest static void loopsAndLocals() {
		System.debug(Walk.twoLogs(new List<String>{ 'A', 'B' }));
		System.debug(Walk.scopes(9));
		System.debug(Walk.choose(null, 2) + Walk.choose(null, 3) + Walk.choose(null, 9) + Walk.choose(4, 9));
		Integer a = 2147483647;
		a++;
		Integer b = -a / 3;
		Long c = 4000000000L * 3;
		System.debug(a + ' ' + b + ' ' + c + ' ' + (a >>> 3) + ' ' + Math.mod(b, 7) + ' ' + Math.abs(b));
		String text = 'Hello';
		System.debug(text.substring(1, 3) + text.length() + text.startsWith('He') + (text == 'hello') + text.equals('hello'));
		System.debug(Cart.fib(12));
	}
	@IsTest static void sharedValues() {
		Cart basket = new Cart('pat');
		Cart other = basket;
		List<Integer> held = basket.prices;
		basket.add('tea', 3);
		other.add('jam', 4);
		held.add(5);
		System.debug(basket.total + ' ' + basket.sum() + ' ' + held.size() + ' ' + basket.doubled + ' ' + other.byName.get('jam'));
		System.debug(basket.byName.get('none'));
		System.debug(basket.byName.containsKey('tea'));
		basket.label = 'first';
		System.debug(basket.label + basket?.owner + basket.next?.owner + (basket.next?.total ?? 7));
		basket.next = new Cart('lee');
		basket.next.total = basket.total + 1;
		Cart.log.add(basket.next.owner);
		List<String> copy = Cart.log;
		copy.add('again');
		System.debug(Cart.log);
		System.debug(Cart.made + ' ' + basket.next.total);
		final Integer fixed = 5;
		Integer[] slots = new Integer[3];
		slots[0] = fixed;
		slots[1] = slots[0] + 1;
		System.debug(slots);
	}
	@IsTest static void failures() {
		System.debug(Walk.guard(3));
		Cart cart;
		try {
			System.debug(cart.total);
		} catch (NullPointerException e) {
			System.debug(e.getLineNumber() + e.getStackTraceString());
		}
		Integer used = Limits.getCpuTime();
		System.debug(used >= 0);
		System.assertEquals(1, Walk.scopes(1), 'scopes');
	}
}`,
}

func TestBoundBodiesLeaveTheSameTraces(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	for name, source := range boundTierClasses {
		if strings.HasSuffix(name, "Test") {
			source = strings.ReplaceAll(source, "\n\t}\n", "\n\t\tMeter.tell();\n\t}\n")
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
	}
	// No class sees the variables of the trigger that calls it.
	writeFile(t, filepath.Join(root, "force-app/main/default/triggers/AccountTally.trigger"), `trigger AccountTally on Account (before insert) {
	Integer total = 40;
	String word = 'trigger';
	Tally.add(Trigger.new);
	System.debug(word + total + Tally.total);
}`)
	counts, restoreCounts := vm.CountBoundStatements()
	t.Cleanup(restoreCounts)
	for _, verify := range []bool{true, false} {
		t.Run(map[bool]string{true: "verified heap", false: "heap bound"}[verify], func(t *testing.T) {
			defer vm.SetHeapFullWalkVerification(verify, verify)()
			off := tierRun(t, root, false)
			boundBefore, _ := counts()
			on := tierRun(t, root, true)
			boundAfter, _ := counts()
			if boundAfter-boundBefore < 100 {
				t.Fatalf("%d statements ran bound", boundAfter-boundBefore)
			}
			if len(on) != len(off) || len(on) == 0 {
				t.Fatalf("%d records bound, %d interpreted", len(on), len(off))
			}
			for name, record := range on {
				other := off[name]
				if !slices.Equal(record.Debug, other.Debug) {
					t.Errorf("%s debug log:\nbound       %q\ninterpreted %q", name, record.Debug, other.Debug)
				}
				if !reflect.DeepEqual(record, other) {
					t.Errorf("%s:\nbound       %+v\ninterpreted %+v", name, record, other)
				}
			}
		})
	}
}

// tierRecord is what a test shows of the way it ran: how it ended and what it
// said. Every test method ends by telling the limits it has used.
type tierRecord struct {
	Status  testreport.Status
	Problem *testreport.Problem
	Debug   []string
}

// tierRun runs the project once with bound bodies on or off.
func tierRun(t *testing.T, root string, bound bool) map[string]tierRecord {
	t.Helper()
	defer vm.SetBoundTier(bound)()
	said := make(map[string][]string)
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, lines []string) {
		said[class+"."+method] = slices.Clone(lines)
	}})
	for _, fault := range vm.TakeSharedCollectionFaults() {
		t.Error(fault)
	}
	if summary := run.Summary(); summary.Total != 10 || summary.Passed != 9 {
		for _, excluded := range run.ExcludedClasses {
			t.Logf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
		}
		for _, suite := range run.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Logf("%s.%s: %s", c.ClassName, c.MethodName, c.Problem.Message)
				}
			}
		}
		t.Fatalf("bound %t: %+v", bound, summary)
	}
	records := make(map[string]tierRecord)
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			name := c.ClassName + "." + c.MethodName
			records[name] = tierRecord{Status: c.Status, Problem: c.Problem, Debug: said[name]}
		}
	}
	return records
}

// A trigger body is interpreted. The methods it calls are bound like any other.
func TestHandlersCalledFromATriggerRunBound(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "triggers/AccountSum.trigger"), `trigger AccountSum on Account (before insert) {
	AccountSums.fill(Trigger.new);
}`)
	writeFile(t, filepath.Join(base, "classes/AccountSums.cls"), `public class AccountSums {
	public static void fill(List<Account> rows) {
		for (Account row : rows) {
			Integer total = 0;
			for (Integer i = 0; i < 500; i++) {
				total += i;
			}
			row.Description = String.valueOf(total);
		}
	}
}`)
	writeFile(t, filepath.Join(base, "classes/AccountSumsTest.cls"), `@IsTest
private class AccountSumsTest {
	@IsTest static void fills() {
		insert new Account(Name = 'One');
		System.assertEquals('124750', [SELECT Description FROM Account].Description);
	}
}`)
	counts, restore := vm.CountBoundStatements()
	defer restore()
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	if run.Summary().Passed != 1 {
		t.Fatalf("%+v %+v", run.Summary(), run.Suites)
	}
	if bound, interpreted := counts(); bound < 500 {
		t.Fatalf("%d statements ran bound, %d interpreted: %v", bound, interpreted, vm.BoundRefusals())
	}
}

// ConnectApi has a class Topic. A name like that loads it on the way, in the
// middle of a test, and bodies called after that run bound as well: from a test
// method, and from static code that loads it.
func TestBodiesRunBoundAfterAPlatformClassIsLoaded(t *testing.T) {
	const passes = 200
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default/classes")
	for name, source := range map[string]string{
		"Topic": `public virtual class Topic {
	public Integer num = 1;
	public Integer getNum() { return num; }
	public Integer doubled() { return getNum() + this.getNum(); }
}`,
		"TopicStart": `public class TopicStart {
	public static Integer sum = start();
	static Integer start() { Topic topic = new Topic(); Integer s = 0; for (Integer i = 0; i < 200; i++) { s += topic.getNum(); } return s; }
}`,
		"TopicTest": `@IsTest private class TopicTest {
	@IsTest static void fromATest() { Topic topic = new Topic(); Integer s = 0; for (Integer i = 0; i < 200; i++) { s += topic.doubled(); } System.assertEquals(400, s); }
}`,
		"TopicStartTest": `@IsTest private class TopicStartTest {
	@IsTest static void fromStaticCode() { System.assertEquals(200, TopicStart.sum); }
}`,
	} {
		writeFile(t, filepath.Join(base, name+".cls"), source)
	}
	for method, bodies := range map[string]int64{"fromATest": 3 * passes, "fromStaticCode": passes} {
		before := vm.BoundRefusals()
		counts, restore := vm.CountBoundStatements()
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedMethod: method})
		bound, interpreted := counts()
		restore()
		if run.Summary().Passed != 1 {
			t.Fatalf("%s: %+v", method, run.Summary())
		}
		refused := vm.BoundRefusals()
		for why, n := range before {
			if refused[why] -= n; refused[why] == 0 {
				delete(refused, why)
			}
		}
		if interpreted > 20 || bound < bodies {
			t.Errorf("%s: %d statements ran bound, %d interpreted, bodies refused: %v", method, bound, interpreted, refused)
		}
	}
}

// A catch variable is a local like any other. addError runs in the interpreter,
// which asks for it by name, here inside two blocks of the catch body.
func TestCatchVariableReachesAnInterpretedCallBelowATrigger(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "triggers/AccountGuard.trigger"), `trigger AccountGuard on Account (before insert) {
	AccountGuards.run(Trigger.new, null);
}`)
	writeFile(t, filepath.Join(base, "classes/AccountGuards.cls"), `public class AccountGuards {
	public class GuardException extends Exception {
	}
	public static void run(List<Account> newList, List<Account> oldList) {
		try {
			for (Account row : newList) {
				if (row.Name.startsWith('bad')) {
					throw new GuardException('refused ' + row.Name);
				}
			}
		} catch (Exception e) {
			System.debug(e.getMessage() + e.getStackTraceString());
			if (newList != null) {
				List<SObject> populated = newList == null || newList.isEmpty() ? oldList : newList;
				if (populated.size() == 1) {
					populated[0].addError(e);
					return;
				} else {
					throw e;
				}
			} else {
				throw e;
			}
		}
	}
}`)
	writeFile(t, filepath.Join(base, "classes/AccountGuardsTest.cls"), `@IsTest
private class AccountGuardsTest {
	@IsTest static void refusesOneAndMany() {
		for (List<Account> rows : new List<List<Account>>{
			new List<Account>{ new Account(Name = 'bad') },
			new List<Account>{ new Account(Name = 'good'), new Account(Name = 'bad too') }
		}) {
			try {
				insert rows;
			} catch (DmlException e) {
				System.debug(e.getMessage());
			}
		}
	}
}`)
	said := map[bool][]string{}
	for _, bound := range []bool{false, true} {
		restore := vm.SetBoundTier(bound)
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(_, _ string, lines []string) {
			said[bound] = slices.Clone(lines)
		}})
		restore()
		if run.Summary().Passed != 1 {
			t.Fatalf("bound %t: %+v %+v", bound, run.Summary(), run.Suites)
		}
	}
	if !slices.Equal(said[true], said[false]) || len(said[true]) == 0 {
		t.Fatalf("bound       %q\ninterpreted %q", said[true], said[false])
	}
}
