package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

// Where the order of evaluation meets another rule. The rows of the capture
// sets do not reach these programs. Each has the answer it had before the order
// was followed, or the one that the recorded order gives.
func TestOrderOfEvaluationEdges(t *testing.T) {
	classes := map[string]string{
		"ReceiverBase":  "public virtual class ReceiverBase { public String word = 'base'; }",
		"ReceiverChild": "public class ReceiverChild extends ReceiverBase { private static String word { get { return 'static'; } } public String readIt() { return word.substring(0 + 0); } }",
		"ReceiverState": "public class ReceiverState { public static String currentText = 'old'; public static String readIt() { return currentText.substring(ColdArgument.startAt); } }",
		"ColdArgument":  "public class ColdArgument { public static Integer startAt = 0; static { ReceiverState.currentText = 'new'; } }",
		"ColdReceiver":  "public class ColdReceiver { public static String probeText = String.valueOf(Integer.valueOf('bad')); }",
		"TextState":     "public class TextState { public static String currentText = 'old'; public static String readIt() { Integer padding = 0; return currentText.substring(padding + ColdOffset.startAt); } }",
		"ColdOffset":    "public class ColdOffset { public Integer padding { get { return 9; } } public static Integer startAt = 0; static { TextState.currentText = 'new'; } }",
		"ColdRecord":    "public class ColdRecord { public static Integer broken = Integer.valueOf('bad'); public static Account row = new Account(); }",
		"NumberState":   "public class NumberState { public static List<Integer> numbers = new List<Integer>{ 1 }; public static void change() { List<Integer> original = numbers; try { numbers[ColdIndex.position] += 2; System.debug(original[0]); } catch (Exception e) { System.debug(e.getTypeName()); } } }",
		"ColdIndex":     "public class ColdIndex { public static Integer position = 0; static { NumberState.numbers = new List<Integer>(); } }",
		"AccountsState": "public class AccountsState { public static List<Account> records = new List<Account>{ new Account(AccountNumber = 'A') }; public static void run() { Account original = records[0]; records[0].AccountNumber += ColdSuffix.suffix; System.debug(original.AccountNumber); System.debug(records[0].AccountNumber); } }",
		"ColdSuffix":    "public class ColdSuffix { public static String suffix = 'X'; static { AccountsState.records[0] = new Account(AccountNumber = 'B'); } }",
		"Vault":         "public class Vault { public static String trail = ''; public static Vault vault { get { trail += 'G'; return new Vault(); } } public static Integer argument() { trail += 'A'; return 0; } public void take(Integer n) { } public static void probe() { vault.take(argument()); System.debug(trail); } }",
		"Other":         "public class Other { public String slot { get { return 'unused'; } } public String holder { get { return 'unused'; } } }",
		"CustomerTest": `@IsTest class CustomerTest {
	class Draft { public Account customer = new Account(Name='A'); }
	static Draft pending = new Draft();
	static Account customer { get { return pending.customer; } }
	static String advance() { pending.customer = new Account(Name='B'); return 'done'; }
	@IsTest static void run() {
		Draft d = pending;
		d.customer.put('Name', advance());
		System.debug(d.customer.Name);
	}
}`,
		"GroupTest": `@IsTest class GroupTest {
	static Integer reads = 0;
	class Item { public Integer n = 1; }
	class Box {
		public Item item = new Item();
		public Item chosen { get { GroupTest.reads++; return item; } }
	}
	@IsTest static void run() {
		List<Box> boxes = new List<Box>{new Box()};
		(boxes[0].chosen).n++;
		System.debug(reads);
	}
	@IsTest static void otherSteps() {
		List<Box> boxes = new List<Box>{new Box()};
		++(boxes[0].chosen).n;
		(boxes[0].chosen).n--;
		--(boxes[0].chosen).n;
		System.debug(reads);
		System.debug(boxes[0].item.n);
	}
}`,
		"RowCheck": `public class RowCheck {
	public static Account selectedRow;
	public static String message() {
		selectedRow = new Account(Name='B');
		return 'Invalid name';
	}
}`,
		"RowCheckTest": `@IsTest class RowCheckTest {
	@IsTest static void run() {
		Database.SaveResult saved = Database.insert(new Account(Name='A'), false);
		System.assertEquals(false, saved.isSuccess());
		System.assertEquals('Invalid name', saved.getErrors()[0].getMessage());
		System.assertEquals('Name', saved.getErrors()[0].getFields()[0]);
		System.assertEquals(false, RowCheck.selectedRow.hasErrors());
	}
}`,
		"PropertyTest": `@IsTest class PropertyTest {
	static Integer writes = 0;
	class Holder {
		public Account row {
			get { return new Account(); }
			set { PropertyTest.writes++; }
		}
	}
	static Holder selected = new Holder();
	@IsTest static void run() {
		PropertyTest.selected.row.addError('bad');
		System.debug(writes);
	}
}`,
		"QueryTest": `@IsTest class QueryTest {
	static Integer reads = 0;
	static Integer pageSize { get { reads++; return 10; } }
	@IsTest static void run() {
		List<Account> rows = Database.query('SELECT Id FROM Account LIMIT :pageSize');
		System.debug(reads);
	}
	@IsTest static void inlineLimit() {
		List<Account> rows = [SELECT Id FROM Account LIMIT :pageSize];
		System.debug(reads);
	}
}`,
		"IndexTest": `@IsTest class IndexTest {
	@IsTest static void run() {
		List<Integer> xs = new List<Integer>{1};
		Integer i = 0;
		xs[i] += 2;
		System.debug(xs[0]);
	}
}`,
		"SlotTest": `@IsTest class SlotTest {
	@IsTest static void run() {
		List<Integer> xs = new List<Integer>{0, 0};
		Integer a = Limits.getHeapSize();
		xs[0] = Limits.getHeapSize();
		Integer b = Limits.getHeapSize();
		xs[1] = Limits.getHeapSize();
		System.debug(xs[0] - a);
		System.debug(xs[1] - b);
	}
	@IsTest static void compound() {
		List<Integer> xs = new List<Integer>{0, 0};
		Integer a = Limits.getHeapSize();
		xs[0] += Limits.getHeapSize();
		Integer b = Limits.getHeapSize();
		xs[1] += Limits.getHeapSize();
		System.debug(xs[0] - a);
		System.debug(xs[1] - b);
	}
	@IsTest static void mixed() {
		List<Integer> xs = new List<Integer>{0, 0};
		Integer before = 0;
		before = Limits.getHeapSize();
		Integer baseline = Limits.getHeapSize();
		before = 0;
		xs[0] = Limits.getHeapSize();
		before = Limits.getHeapSize();
		xs[1] += Limits.getHeapSize();
		System.debug(xs[0] - baseline);
		System.debug(xs[1] - before);
	}
}`,
		// A test class that reads the heap runs in the interpreter alone.
		"HeapTest": `@IsTest private class HeapTest {
	static void grow() { List<Integer> held = new List<Integer>{ 0 }; Integer before = 0; before = Limits.getHeapSize(); held[0] += Limits.getHeapSize(); System.debug(held[0] - before); }
	static void put() { List<Integer> held = new List<Integer>{ 0 }; Integer before = 0; before = Limits.getHeapSize(); held[0] = Limits.getHeapSize(); System.debug(held[0] - before); }
	static void putComputed() { List<Integer> held = new List<Integer>{ 0 }; Integer before = 0; before = Limits.getHeapSize(); held[0 + 0] = Limits.getHeapSize(); System.debug(held[0] - before); }
	@IsTest static void compoundAssignment() { grow(); }
	@IsTest static void assignment() { put(); }
	@IsTest static void computedIndex() { putComputed(); }
	@IsTest static void assignmentAtTheEntry() { List<Integer> held = new List<Integer>{ 0 }; Integer before = 0; before = Limits.getHeapSize(); held[0] = Limits.getHeapSize(); System.debug(held[0] - before); }
	@IsTest static void compoundAtTheEntry() { List<Integer> held = new List<Integer>{ 0 }; Integer before = 0; before = Limits.getHeapSize(); held[0] += Limits.getHeapSize(); System.debug(held[0] - before); }
}`,
		"EdgeTest": `@IsTest private class EdgeTest {
	static Integer hits = 0; static Integer writes = 0; static String trail = '';
	static Account currentRow;
	static List<Integer> xs = new List<Integer>{ 1, 5 };
	String probeText { get { return 'unused'; } }
	static String probeWord { get { trail += 'G'; return 'abc'; } }
	static Account selectedRow { get { return new Account(); } set { writes++; } }
	class Box { public List<Integer> items { get { EdgeTest.hits++; return new List<Integer>{ 1 }; } } }
	class Reader { void readIt() { String s = probeWord.substring(EdgeTest.position()); } }
	static Integer position() { trail += 'A'; return 0; }
	static String fill() { currentRow = new Account(); return 'bad'; }
	static String term { get { return 'abc'; } }
	class Holder { public String caption; public Account row; }
	@IsTest static void searchWithANullList() { List<Id> excludedIds = null; try { Search.query('FIND {Acme} RETURNING Account(Id WHERE Id NOT IN :excludedIds)'); } catch (Exception e) { System.debug(e.getTypeName()); } }
	class Probe { public Integer amount { get { EdgeTest.hits++; return 1; } } }
	class Rows { public Account row = new Account(); }
	static Rows chosen { get { hits++; return hits == 1 ? new Rows() : null; } }
	@IsTest static void searchWithANullListAndAGetter() { List<Id> ids = null; try { Search.query('FIND {Acme} RETURNING Account(Id WHERE Id NOT IN :ids AND Name = :term)'); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void getterInTheIndex() { Probe p = new Probe(); List<Integer> counts = new List<Integer>{ 0 }; counts[JSON.serialize(p) == null ? 1 : 0] += 1; System.debug(hits); }
	@IsTest static void errorBehindAGetter() { try { chosen?.row.addError('bad'); System.debug('ok'); } catch (Exception e) { System.debug(e.getTypeName()); } System.debug(hits); }
	class ItemKey { public Boolean equals(Object other) { EdgeTest.hits++; return true; } }
	class Kept { public Account row { get { return new Account(); } set { EdgeTest.writes++; } } }
	@IsTest static void equalsInTheIndex() { ItemKey a = new ItemKey(); ItemKey b = new ItemKey(); List<Integer> counts = new List<Integer>{ 0, 0 }; counts[a == b ? 0 : 1] += 1; System.debug(hits); }
	@IsTest static void setterBehindSafeNavigation() { Kept h = new Kept(); h?.row.addError('bad'); System.debug(writes); }
	@IsTest static void errorOfNoRow() { try { [SELECT Account.Id FROM Contact WHERE Id = null]?.Account.addError('bad'); System.debug('ok'); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void suffixStartsAClass() { AccountsState.run(); }
	@IsTest static void errorOfAReplacedField() { Holder h = new Holder(); Account a = new Account(Name = 'A'); Account b = new Account(Name = 'B'); h.row = a; h?.row.addError((h.row = b).Name); System.debug(a.hasErrors()); System.debug(b.hasErrors()); }
	@IsTest static void queryInTheIndex() { List<Integer> buckets = new List<Integer>{ 0 }; Integer start = Limits.getQueries(); buckets[Database.countQuery('SELECT COUNT() FROM Account')] += 1; System.debug(Limits.getQueries() - start); }
	@IsTest static void randomIndex() { List<Integer> buckets = new List<Integer>(); for (Integer i = 0; i < 50; i++) { buckets.add(0); } Integer total = 0; for (Integer i = 0; i < 200; i++) { buckets[(Integer) (Math.random() * 50)] += 1; } for (Integer n : buckets) { total += n; } System.debug(total); }
	@IsTest static void localNamedLikeAnotherGetter() { Account slot = new Account(Name = 'a'); Account b = new Account(Name = 'b'); slot.put('Name', (slot = b).Name + '!'); System.debug(slot.Name); }
	@IsTest static void nullLocalNamedLikeAnotherGetter() { Holder holder = null; Integer zero = 0; try { String s = holder.caption.substring(1 / zero); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void argumentStartsAClassBesideALocal() { System.debug(TextState.readIt()); }
	@IsTest static void errorOfAReplacedLocal() { Account a = new Account(Name = 'a'); Account original = a; Account b = new Account(Name = 'b'); a.addError((a = b).Name); System.debug(original.hasErrors()); System.debug(b.hasErrors()); }
	@IsTest static void setterOfTheRecordOfAField() { selectedRow.Name.addError('bad'); System.debug(writes); }
	@IsTest static void fieldErrorOfAReplacedLocal() { Account a = new Account(Name = 'a'); Account b = new Account(Name = 'b'); a?.Name.addError((a = b).Name); System.debug(a.Name); }
	@IsTest static void coldRecordAndFailingMessage() { Integer zero = 0; try { ColdRecord.row.addError('' + 1 / zero); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void badBindsBehindAGetter() { List<Id> ids = null; List<String> names = new List<String>(); try { List<Account> rows = [SELECT Id FROM Account WHERE Name = :term AND Id IN :ids AND Site = :names[0]]; } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void indexStartsAClass() { NumberState.change(); }
	@IsTest static void getterNamedLikeItsClass() { Vault.probe(); }
	@IsTest static void replacedLocal() { Account a = new Account(Name = 'a'); Account b = new Account(Name = 'b'); a.put('Name', (a = b).Name + '!'); System.debug(a.Name); }
	@IsTest static void localNamedLikeAGetter() { Integer items = 0; List<Box> boxes = new List<Box>{ new Box() }; boxes[0].items[0] += 1; System.debug(hits); }
	@IsTest static void inheritedFieldBeforeStatic() { System.debug(new ReceiverChild().readIt()); }
	@IsTest static void getterOfTheOuterClass() { new Reader().readIt(); System.debug(trail); }
	@IsTest static void argumentStartsAClass() { System.debug(ReceiverState.readIt()); }
	@IsTest static void messageFillsTheRecord() { try { currentRow.addError(fill()); System.debug('ok'); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void setterOfTheRecord() { selectedRow.addError('bad'); System.debug(writes); }
	@IsTest static void nullIndex() { Integer i = null; for (Integer n = 0; n < 2; n++) { try { xs[i] += 2; } catch (Exception e) { System.debug(e.getTypeName() + ' ' + e.getMessage()); } } }
	@IsTest static void twoBadBinds() { List<Id> ids = null; List<String> names = new List<String>(); try { List<Account> rows = [SELECT Id FROM Account WHERE Id IN :ids AND Name = :names[0]]; } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void nullExceptionAsMessage() { Account a = new Account(); Exception problem = null; try { a.addError(problem); System.debug(a.hasErrors()); } catch (Exception e) { System.debug(e.getTypeName()); } }
	@IsTest static void coldReceiverAndFailingArgument() { Integer zero = 0; try { String s = ColdReceiver.probeText.substring(1 / zero); } catch (Exception e) { System.debug(e.getTypeName()); } }
}`,
	}
	want := map[string]string{
		"CustomerTest.run":      "B",
		"GroupTest.run":         "1",
		"GroupTest.otherSteps":  "3|0",
		"RowCheckTest.run":      "B",
		"PropertyTest.run":      "1",
		"QueryTest.run":         "3",
		"QueryTest.inlineLimit": "1",
		"IndexTest.run":         "3",
		"SlotTest.run":          "8|8",
		"SlotTest.compound":     "20|20",
		"SlotTest.mixed":        "8|8",

		"replacedLocal": "b", "localNamedLikeAGetter": "1", "inheritedFieldBeforeStatic": "base", "getterOfTheOuterClass": "GA", "argumentStartsAClass": "old", // EvalReceiver.cold
		"messageFillsTheRecord": "System.NullPointerException", // EvalErrorFill.receiver
		"setterOfTheRecord":     "1", "nullIndex": "System.ListException Null list index|System.ListException Null list index", "twoBadBinds": "System.NullPointerException",
		"nullExceptionAsMessage":         "System.NullPointerException", // EvalNull.nullException
		"coldReceiverAndFailingArgument": "System.MathException",
		"localNamedLikeAnotherGetter":    "b", "nullLocalNamedLikeAnotherGetter": "System.NullPointerException", "argumentStartsAClassBesideALocal": "old", // EvalReceiver.cold
		"errorOfAReplacedLocal":     "true|false",
		"setterOfTheRecordOfAField": "1", "fieldErrorOfAReplacedLocal": "b", "coldRecordAndFailingMessage": "System.MathException", "badBindsBehindAGetter": "System.NullPointerException",
		"indexStartsAClass": "3", "getterNamedLikeItsClass": "GA", "HeapTest.compoundAssignment": "16", "HeapTest.assignment": "8", "HeapTest.computedIndex": "8",
		"HeapTest.assignmentAtTheEntry": "8", "HeapTest.compoundAtTheEntry": "8", "searchWithANullList": "System.QueryException", "suffixStartsAClass": "AX|B", "errorOfAReplacedField": "true|false", "queryInTheIndex": "1", "searchWithANullListAndAGetter": "System.QueryException", "getterInTheIndex": "1", "errorBehindAGetter": "ok|1", "equalsInTheIndex": "1", "setterBehindSafeNavigation": "1", "errorOfNoRow": "ok", "randomIndex": "200",
	}
	root := writeApexProject(t, "62.0", classes)
	writeFile(t, filepath.Join(root, "force-app/main/default/triggers/CheckName.trigger"), `trigger CheckName on Account (before insert) {
	RowCheck.selectedRow = Trigger.new[0];
	RowCheck.selectedRow.Name.addError(RowCheck.message());
	System.debug(RowCheck.selectedRow.Name);
}`)
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, false)
			for name, answer := range want {
				if !strings.Contains(name, ".") {
					name = "EdgeTest." + name
				}
				if got := strings.Join(said[name], "|"); got != answer+"|ends pass" {
					t.Errorf("%s\ngot  %s\nwant %s", name, got, answer)
				}
			}
		})
	}
}

func TestOrderOfEvaluationPaths(t *testing.T) {
	root := writeApexProject(t, "62.0", map[string]string{
		"SearchTerm": `public class SearchTerm {
	public static void run() {
		String searchTerm = 'old';
		System.debug(searchTerm.startsWith(searchTerm = 'new'));
	}
}`,
		"ReviewDraft": `public class ReviewDraft {
	public Account row = new Account(Name='A');
	public String message() {
		row = new Account(Name='B');
		return 'Invalid';
	}
	public static void run() {
		List<ReviewDraft> drafts = new List<ReviewDraft>{new ReviewDraft()};
		Account original = drafts[0].row;
		drafts[0].row.addError(drafts[0].message());
		System.debug(original.hasErrors());
		System.debug(drafts[0].row.hasErrors());
	}
}`,
		"ValidationSink": `public class ValidationSink {
	public ValidationSink child {
		get { return new ValidationSink(); }
		set { System.debug('setter'); }
	}
	public void addError(String message) { System.debug(message); }
	public static void run() {
		ValidationSink sink = new ValidationSink();
		sink.child.addError('bad');
	}
}`,
		"ReceiverTest": `@IsTest class ReceiverTest {
	@IsTest static void localBeforeClass() { SearchTerm.run(); }
	@IsTest static void indexedHolder() { ReviewDraft.run(); }
	@IsTest static void ordinaryMethod() { ValidationSink.run(); }
}`,
		"IndexReadingTest": `@IsTest private class IndexReadingTest {
	static Integer sampled = 0;
	class Fragment {
		public override String toString() {
			IndexReadingTest.sampled = Limits.getHeapSize();
			return '';
		}
	}
	static void measure() {
		List<String> xs = new List<String>{''};
		Fragment part = new Fragment();
		Integer prior = 0;
		xs[0] = '' + part;
		xs[0] = '' + part;
		prior = sampled;
		xs[0] = '' + PART;
		System.debug(sampled - prior);
	}
	@IsTest static void run() { measure(); }
}`,
		"QueryOrderTest": `@IsTest class QueryOrderTest {
	static Integer reads = 0;
	static String region { get { reads++; return 'West'; } }
	static String broken { get { reads++; throw new IllegalArgumentException('late'); } }
	@IsTest static void run() {
		List<Id> ids = null;
		try {
			List<Account> rows = [SELECT Id FROM Account WHERE Id IN :ids AND Site = :region];
		} catch (Exception e) { System.debug(e.getTypeName()); }
		System.debug(reads);
	}
	@IsTest static void laterFailure() {
		List<Id> ids = null;
		try {
			List<Account> rows = [SELECT Id FROM Account WHERE Id NOT IN :ids AND Site = :broken];
		} catch (Exception e) { System.debug(e.getTypeName()); }
		System.debug(reads);
	}
}`,
		"AccountCheck": `public class AccountCheck {
	public Account row;
	public String message() {
		row = new Account(Name = 'Replacement');
		return 'Invalid account';
	}
}`,
		"AccountCheckTest": `@IsTest class AccountCheckTest {
	@IsTest static void run() {
		Database.SaveResult r = Database.insert(new Account(Name = 'Original'), false);
		System.debug(r.isSuccess());
	}
	@IsTest static void outsideTrigger() {
		AccountCheck check = new AccountCheck();
		Account original = new Account();
		check.row = original;
		check.row.addError(check.message());
		System.debug(original.hasErrors());
		System.debug(check.row.hasErrors());
	}
}`,
		"DraftTest": `@IsTest class DraftTest {
	static Integer writes = 0;
	static Integer reads = 0;
	class Draft {
		public Account row {
			get { return new Account(); }
			set { DraftTest.writes++; }
		}
	}
	static Draft activeDraft { get { reads++; return new Draft(); } }
	@IsTest static void run() {
		activeDraft.row.addError('Invalid');
		System.debug(writes);
		System.debug(reads);
	}
	@IsTest static void safeRecord() {
		activeDraft?.row.addError('Invalid');
		System.debug(writes);
		System.debug(reads);
	}
	@IsTest static void field() {
		activeDraft.row.Name.addError('Invalid');
		System.debug(writes);
		System.debug(reads);
	}
}`,
		"RenderTest": `@IsTest class RenderTest {
	static Integer rendered = 0;
	class Line { public String bodyText = ''; }
	class Fragment {
		public override String toString() {
			RenderTest.rendered++;
			return 'X';
		}
	}
	@IsTest static void run() {
		List<Line> lines = new List<Line>{new Line(), new Line()};
		Fragment part = new Fragment();
		lines[rendered].bodyText += '' + part;
		System.debug(lines[0].bodyText + '|' + lines[1].bodyText);
	}
}`,
		"SequenceTest": `@IsTest class SequenceTest {
	class Counter { public Integer n = 1; }
	class Job { public Counter counter = new Counter(); }
	@IsTest static void grouped() {
		List<Job> jobs = new List<Job>{new Job()};
		Integer ticket = ++(jobs[0].counter).n;
		System.debug('issued');
	}
	@IsTest static void plain() {
		List<Job> jobs = new List<Job>{new Job()};
		Integer ticket = ++jobs[0].counter.n;
		System.debug('issued');
	}
}`,
		"IndexCostTest": `@IsTest class IndexCostTest {
	@IsTest static void run() {
		List<Integer> xs = new List<Integer>{0, 0};
		Integer i = 0;
		xs[i + 1] = 7;
		System.debug(xs[1]);
	}
}`,
	})
	writeFile(t, filepath.Join(root, "force-app/main/default/triggers/CheckAccount.trigger"), `trigger CheckAccount on Account (before insert) {
	AccountCheck check = new AccountCheck();
	check.row = Trigger.new[0];
	check.row.addError(check.message());
	System.debug(Trigger.new[0].hasErrors());
	System.debug(check.row.hasErrors());
}`)
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, false)
			for name, want := range map[string]string{
				"ReceiverTest.localBeforeClass":   "false",
				"ReceiverTest.indexedHolder":      "true|false",
				"ReceiverTest.ordinaryMethod":     "bad",
				"IndexReadingTest.run":            "0",
				"QueryOrderTest.run":              "System.NullPointerException|0",
				"QueryOrderTest.laterFailure":     "System.NullPointerException|0",
				"AccountCheckTest.run":            "true|false|false",
				"AccountCheckTest.outsideTrigger": "true|false",
				"DraftTest.run":                   "1|1",
				"DraftTest.safeRecord":            "1|1",
				"DraftTest.field":                 "1|1",
				"RenderTest.run":                  "X|",
				"IndexCostTest.run":               "7",
			} {
				if got := strings.Join(said[name], "|"); got != want+"|ends pass" {
					t.Errorf("%s got %q, want %q", name, got, want+"|ends pass")
				}
			}
			for _, name := range []string{"SequenceTest.grouped", "SequenceTest.plain"} {
				got := said[name]
				if len(got) != 3 || got[0] != "ends fail" || nullOrderOutcome(got[1]) != "Internal Salesforce Error: N-N (803832293) (803832293)" {
					t.Errorf("%s got %q, want increment fault 803832293 before debug", name, got)
				}
			}
		})
	}
}

// A variable can have the name of a platform class. Its methods are those of
// the project then, and run once. An error on a record that a getter returned
// leaves alone what the message put behind the property.
func TestOrderOfEvaluationNames(t *testing.T) {
	root := writeApexProject(t, "62.0", map[string]string{
		"Meter": `public class Meter {
	public Integer calls = 0;
	public Integer n = 1;
	public Integer abs(Integer x) { return calls++; }
	public Integer max(Integer x, Integer y) { return n; }
	public Integer min(Integer x, Integer y) { MathTest.xs = new List<Integer>{0}; return 0; }
}`,
		"MathTest": `@IsTest class MathTest {
	public static List<Integer> xs = new List<Integer>{0};
	class Box { public Integer qty = 5; }
	class Owner {
		Meter Math = new Meter();
		void run() {
			List<Box> boxes = new List<Box>{new Box()};
			boxes[Math.abs(0)].qty -= 1;
			System.debug(boxes[0].qty);
			System.debug(Math.calls);
		}
		void list() {
			List<Integer> first = xs;
			xs[Math.min(0, 0)] = 7;
			System.debug(first[0]);
			System.debug(xs[0]);
		}
	}
	@IsTest static void index() {
		Meter Math = new Meter();
		List<Box> boxes = new List<Box>{new Box()};
		boxes[Math.abs(0)].qty -= 1;
		System.debug(boxes[0].qty);
		System.debug(Math.calls);
	}
	@IsTest static void replaced() {
		Meter Math = new Meter();
		Meter other = new Meter();
		other.n = 2;
		System.debug(Math.max((Math = other).n, 0));
	}
	@IsTest static void list() {
		Meter Math = new Meter();
		List<Integer> first = xs;
		xs[Math.min(0, 0)] = 7;
		System.debug(first[0]);
		System.debug(xs[0]);
	}
	@IsTest static void fieldIndex() { new Owner().run(); }
	@IsTest static void fieldList() { new Owner().list(); }
	@IsTest static void platform() {
		List<Box> boxes = new List<Box>{new Box()};
		boxes[Math.abs(0)].qty -= 1;
		System.debug(boxes[0].qty);
	}
}`,
		"Shelf": `public class Shelf {
	public static Integer reads = 0;
	public static Integer writes = 0;
	public static Shelf only = new Shelf();
	public static Account shared = new Account(Name='A');
	public static Account top {
		get { reads++; return shared; }
		set { writes++; shared = value; }
	}
	public Account current = new Account(Name='A');
	public Account row {
		get { reads++; return current; }
		set { writes++; current = value; }
	}
	public String move() { current = new Account(Name='B'); return 'bad'; }
	public override String toString() { return move(); }
	public static String moveTop() { shared = new Account(Name='B'); return 'bad'; }
	public void say(Account first) {
		System.debug(current.Name);
		System.debug(first.hasErrors());
		System.debug(current.hasErrors());
		System.debug(reads);
		System.debug(writes);
	}
}`,
		"ShelfTest": `@IsTest class ShelfTest {
	@IsTest static void indexed() {
		List<Shelf> xs = new List<Shelf>{new Shelf()};
		Account first = xs[0].current;
		xs[0].row.addError(xs[0].move());
		xs[0].say(first);
	}
	@IsTest static void indexedLiteral() {
		List<Shelf> xs = new List<Shelf>{new Shelf()};
		Account first = xs[0].current;
		xs[0].row.addError('bad');
		xs[0].say(first);
	}
	@IsTest static void named() {
		Shelf s = new Shelf();
		Account first = s.current;
		s.row.addError(s.move());
		s.say(first);
	}
	@IsTest static void safe() {
		Shelf s = new Shelf();
		Account first = s.current;
		s?.row.addError(s.move());
		s.say(first);
	}
	@IsTest static void safeLiteral() {
		Shelf s = new Shelf();
		Account first = s.current;
		s?.row.addError('bad');
		s.say(first);
	}
	@IsTest static void namedText() {
		Shelf s = new Shelf();
		Account first = s.current;
		s.row.addError('' + s);
		s.say(first);
	}
	@IsTest static void namedLiteral() {
		Shelf s = new Shelf();
		Account first = s.current;
		s.row.addError('bad');
		s.say(first);
	}
	@IsTest static void namedField() {
		Shelf s = new Shelf();
		Account first = s.current;
		s.row.Name.addError(s.move());
		s.say(first);
	}
	@IsTest static void path() {
		Account first = Shelf.only.current;
		Shelf.only.row.addError(Shelf.only.move());
		Shelf.only.say(first);
	}
	@IsTest static void staticProperty() {
		Account first = Shelf.shared;
		Shelf.top.addError(Shelf.moveTop());
		System.debug(Shelf.shared.Name);
		System.debug(first.hasErrors());
		System.debug(Shelf.shared.hasErrors());
		System.debug(Shelf.reads);
	}
}`,
	})
	for tier, bound := range map[string]bool{"interpreter": false, "bound": true} {
		t.Run(tier, func(t *testing.T) {
			said := runProgram(t, root, bound, false)
			for name, want := range map[string]string{
				"MathTest.index":           "4|1",
				"MathTest.replaced":        "1",
				"MathTest.list":            "7|0",
				"MathTest.fieldIndex":      "4|1",
				"MathTest.fieldList":       "7|0",
				"MathTest.platform":        "4",
				"ShelfTest.indexed":        "B|true|false|1|0",
				"ShelfTest.indexedLiteral": "A|true|true|1|0",
				"ShelfTest.named":          "B|true|false|1|0",
				"ShelfTest.namedText":      "B|true|false|1|0",
				"ShelfTest.safe":           "B|true|false|1|0",
				"ShelfTest.safeLiteral":    "A|true|true|1|1",
				"ShelfTest.namedLiteral":   "A|true|true|1|1",
				"ShelfTest.namedField":     "B|true|false|1|0",
				"ShelfTest.path":           "B|true|false|1|0",
				"ShelfTest.staticProperty": "B|true|false|1",
			} {
				if got := strings.Join(said[name], "|"); got != want+"|ends pass" {
					t.Errorf("%s got %q, want %q", name, got, want+"|ends pass")
				}
			}
		})
	}
}
