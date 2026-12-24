package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// runWithAndWithoutNamespace runs every test class of a project once without and
// once with a namespace, and expects tests passing methods.
func runWithAndWithoutNamespace(t *testing.T, tests int, classes map[string]string) {
	t.Helper()
	for _, namespace := range []string{"", "pcn"} {
		for _, api := range []string{"62.0", "68.0"} {
			t.Run(fmt.Sprintf("namespace=%q/%s", namespace, api), func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"namespace":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api, namespace))
				for name, body := range classes {
					path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
					writeFile(t, path, body)
					writeFile(t, path+"-meta.xml", `<ApexClass><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				}
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
				passed := 0
				for _, suite := range run.Suites {
					for _, testCase := range suite.Cases {
						if testCase.Status == testreport.StatusPass {
							passed++
							continue
						}
						message := testCase.Reason
						if testCase.Problem != nil {
							message = testreport.Reason(testCase.Problem.Message)
						}
						t.Errorf("%s: %s %q", testCase.MethodName, testCase.Status, message)
					}
				}
				if passed != tests {
					t.Errorf("passed = %d, want %d", passed, tests)
				}
			})
		}
	}
}

// The platform calls the iterator, the callbacks and the comparisons of a job.
// Such a call never comes from outside the namespace, whatever starts the job.
//
// NATIVE jobs internal/apextest/testdata/conformance/platform-calls-and-null-holders/org.tsv istest 62.0, 68.0
func TestPlatformCallsOfJobsStayInNamespace(t *testing.T) {
	runWithAndWithoutNamespace(t, 10, map[string]string{
		"PcnRange": `public with sharing class PcnRange {
    public with sharing class Walk implements Iterator<Integer>, Iterable<Integer> {
        private Integer at;
        public Walk(Integer at) { this.at = at; }
        public Iterator<Integer> iterator() { return this; }
        public Boolean hasNext() { return at < 3; }
        public Integer next() { return at++; }
    }
    public class Row implements Comparable {
        public Integer n;
        public Row(Integer n) { this.n = n; }
        public Integer compareTo(Object other) { return n - ((Row) other).n; }
        public Boolean equals(Object other) { return other instanceof Row && ((Row) other).n == n; }
        public Integer hashCode() { return n; }
        public override String toString() { return 'row' + n; }
    }
    public class ByNumber implements Comparator<Row> {
        public Integer compare(Row a, Row b) { return b.n - a.n; }
    }
}`,
		"PcnWork": `public with sharing class PcnWork {
    public static String trace(String tag) {
        Integer sum = 0;
        for (Integer i : new PcnRange.Walk(0)) { sum += i; }
        List<Integer> copied = new List<Integer>();
        Iterator<Integer> loop0 = new PcnRange.Walk(1);
        while (loop0.hasNext()) { copied.add(loop0.next()); }
        List<PcnRange.Row> rows = new List<PcnRange.Row>{ new PcnRange.Row(2), new PcnRange.Row(1) };
        rows.sort();
        String text = tag + sum + copied.size() + rows[0].n;
        rows.sort(new PcnRange.ByNumber());
        Set<PcnRange.Row> unique = new Set<PcnRange.Row>{ new PcnRange.Row(1), new PcnRange.Row(1) };
        Map<PcnRange.Row, Integer> byRow = new Map<PcnRange.Row, Integer>{ new PcnRange.Row(4) => 9 };
        return text + rows[0].n + unique.size() + byRow.get(new PcnRange.Row(4)) + String.valueOf(rows[0]);
    }
    public static final String EXPECTED = '321219row2';
    public static void log(String name) {
        insert new Account(Name = trace(name + ':'));
    }
}`,
		"PcnBatch": `public with sharing class PcnBatch implements Database.Batchable<Integer>, Database.Stateful {
    private Integer chain;
    private Integer seen = 0;
    public PcnBatch(Integer chain) { this.chain = chain; }
    public Iterable<Integer> start(Database.BatchableContext context) { return new PcnRange.Walk(0); }
    public void execute(Database.BatchableContext context, List<Integer> scope) { seen += scope.size(); }
    public void finish(Database.BatchableContext context) {
        PcnWork.log('batch' + chain + 'seen' + seen);
        if (chain > 0) { Database.executeBatch(new PcnBatch(chain - 1)); }
    }
}`,
		"PcnQueue": `public with sharing class PcnQueue implements Queueable, Finalizer {
    private Boolean chain;
    public PcnQueue(Boolean chain) { this.chain = chain; }
    public void execute(QueueableContext context) {
        System.attachFinalizer(new PcnQueue(false));
        PcnWork.log('queue');
        if (chain) { Database.executeBatch(new PcnBatch(0)); }
    }
    public void execute(FinalizerContext context) { PcnWork.log('finalizer'); }
}`,
		"PcnTimer": `public with sharing class PcnTimer implements Schedulable {
    public void execute(SchedulableContext context) {
        PcnWork.log('timer');
        Database.executeBatch(new PcnBatch(0));
    }
}`,
		"PcnJobTest": `@IsTest
private class PcnJobTest {
    static void check(String name) {
        List<Account> rows = [SELECT Name FROM Account WHERE Name LIKE :(name + ':%')];
        System.assertEquals(1, rows.size(), name + [SELECT Name FROM Account]);
        System.assertEquals(name + ':' + PcnWork.EXPECTED, rows[0].Name);
    }
    @IsTest static void batchAtStop() {
        Test.startTest();
        Database.executeBatch(new PcnBatch(0));
        Test.stopTest();
        check('batch0seen3');
    }
    @IsTest static void sizedBatchAtStop() {
        Test.startTest();
        Database.executeBatch(new PcnBatch(0), 3);
        Test.stopTest();
        check('batch0seen3');
    }
    @IsTest static void chainedBatch() {
        Test.startTest();
        Database.executeBatch(new PcnBatch(2));
        Test.stopTest();
        check('batch2seen3');
    }
    @IsTest static void batchAtEnd() { Database.executeBatch(new PcnBatch(1)); }
    @IsTest static void batchAfterStop() {
        Test.startTest();
        Test.stopTest();
        Database.executeBatch(new PcnBatch(0));
    }
    @IsTest static void queueToBatch() {
        Test.startTest();
        System.enqueueJob(new PcnQueue(true));
        Test.stopTest();
        check('queue');
        check('finalizer');
    }
    @IsTest static void queueAtEnd() { System.enqueueJob(new PcnQueue(true)); }
    @IsTest static void timerToBatch() {
        Test.startTest();
        System.schedule('pcn', '0 0 0 1 1 ? 2099', new PcnTimer());
        Test.stopTest();
        check('timer');
    }
    @IsTest static void timerAtEnd() { System.schedule('pcn', '0 0 0 1 1 ? 2099', new PcnTimer()); }
    @IsTest static void sync() { System.assertEquals(PcnWork.EXPECTED, PcnWork.trace('')); }
}`,
	})
}

// A public field may carry the name of its own type. A call behind the field
// goes to its value, and a null variable on the way throws.
//
// NATIVE fields internal/apextest/testdata/conformance/platform-calls-and-null-holders/org.tsv istest 62.0, 68.0
func TestCallsOnFieldNamedAsItsType(t *testing.T) {
	runWithAndWithoutNamespace(t, 33, map[string]string{
		"PcnThing": `public class PcnThing {
    public Integer n = 1;
    public Contact Contact;
    public PcnThing PcnThing;
    public Integer bump() { n++; return n; }
    public static String kind() { return 'kind'; }
}`,
		"PcnHolder": `public class PcnHolder {
    public Contact Contact;
    public PcnThing PcnThing;
    public PcnHolder Next;
    public class Deep { public PcnHolder PcnHolder; }
}`,
		"PcnFieldJob": `public class PcnFieldJob implements Database.Batchable<Integer>, Database.Stateful, Schedulable {
    PcnHolder holder;
    static PcnHolder shared;
    public PcnFieldJob(PcnHolder holder) { this.holder = holder; }
    public Iterable<Integer> start(Database.BatchableContext context) { read(); return new List<Integer>{ 1 }; }
    public void execute(Database.BatchableContext context, List<Integer> scope) { read(); }
    public void finish(Database.BatchableContext context) { read(); }
    public void execute(SchedulableContext context) { read(); Database.executeBatch(this); }
    public void read() {
        System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, holder.Contact?.getSObjectType());
        System.assertEquals(null, holder.Next?.Contact.getSObjectType());
        holder.PcnThing.bump();
        String fault;
        try { shared.Contact.getSObjectType(); } catch (NullPointerException e) { fault = e.getMessage(); }
        System.assertEquals('Attempt to de-reference a null object', fault);
        fault = null;
        try { holder.Next.Contact?.getSObjectType(); } catch (NullPointerException e) { fault = e.getMessage(); }
        System.assertEquals('Attempt to de-reference a null object', fault);
    }
}`,
		"PcnFieldQueue": `public class PcnFieldQueue implements Queueable, Finalizer {
    PcnHolder holder;
    public PcnFieldQueue(PcnHolder holder) { this.holder = holder; }
    public void execute(QueueableContext context) { System.attachFinalizer(this); new PcnFieldJob(holder).read(); System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType()); }
    public void execute(FinalizerContext context) { System.assertEquals(Contact.SObjectType, holder.Contact?.getSObjectType()); }
}`,
		"PcnStatics": `public class PcnStatics {
    public static Contact Contact;
    public static PcnThing PcnThing;
    public class Deep { }
    public static String name() { return 'deep'; }
}`,
		"PcnFieldTest": `@IsTest
private class PcnFieldTest {
    private static PcnHolder made() {
        PcnHolder holder = new PcnHolder();
        holder.Contact = new Contact(LastName = 'a');
        holder.PcnThing = new PcnThing();
        holder.PcnThing.Contact = new Contact(LastName = 'b');
        return holder;
    }
    private static String text(Object value) { return String.valueOf(value); }
    private PcnHolder held = made();
    private String fromField() { return text(held.Contact.getSObjectType()) + text(held.Contact?.getSObjectType()) + text(this.held.Contact.getSObjectType()); }
    @IsTest static void token() {
        PcnHolder holder = made();
        System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, holder.Contact?.getSObjectType());
        System.assertEquals('ContactContactContact', new PcnFieldTest().fromField());
    }
    @IsTest static void nullField() {
        PcnHolder holder = new PcnHolder();
        System.assertEquals(null, holder.Contact?.getSObjectType());
        System.assertEquals(null, holder.PcnThing?.bump());
        try { holder.Contact.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
        try { holder.PcnThing.bump(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    @IsTest static void recordCalls() {
        PcnHolder holder = made();
        holder.Contact.put('LastName', 'c');
        System.assertEquals('c', holder.Contact.get('LastName'));
        System.assertEquals('c', holder.Contact.clone().LastName);
        System.assertEquals(true, holder.Contact.isSet('LastName'));
        System.assertEquals(1, holder.Contact.getPopulatedFieldsAsMap().size());
        holder.Contact.LastName = 'd';
        System.assertEquals('d', holder.Contact.LastName);
    }
    @IsTest static void classCalls() {
        PcnHolder holder = made();
        System.assertEquals(2, holder.PcnThing.bump());
        System.assertEquals(3, holder.PcnThing?.bump());
        holder.PcnThing.n = 7;
        System.assertEquals(8, holder.PcnThing.bump());
        System.assertEquals('kind', PcnThing.kind());
    }
    @IsTest static void levels() {
        PcnHolder.Deep a = new PcnHolder.Deep();
        a.PcnHolder = made();
        System.assertEquals(Contact.SObjectType, a.PcnHolder.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, a.PcnHolder.Contact?.getSObjectType());
        System.assertEquals(Contact.SObjectType, a.PcnHolder.PcnThing.Contact.getSObjectType());
        System.assertEquals(2, a.PcnHolder.PcnThing.bump());
    }
    @IsTest static void assignment() {
        PcnHolder holder = made();
        Contact Contact = holder.Contact;
        SObjectType token = holder.Contact.getSObjectType();
        holder.Contact = new Contact(LastName = 'z');
        System.assertEquals('z', holder.Contact.LastName);
        System.assertEquals('a', Contact.LastName);
        System.assertEquals('Contact', token.getDescribe().getName());
    }
    @IsTest static void arguments() {
        PcnHolder holder = made();
        System.assertEquals('Contact', text(holder.Contact.getSObjectType()));
        System.assertEquals('ContactContact', String.join(new List<String>{ text(holder.Contact.getSObjectType()), text(holder.Contact?.getSObjectType()) }, ''));
    }
    @IsTest static void elements() {
        List<PcnHolder> holders = new List<PcnHolder>{ made() };
        System.assertEquals(Contact.SObjectType, holders[0].Contact.getSObjectType());
        System.assertEquals(2, holders[0].PcnThing.bump());
        for (PcnHolder holder : holders) { System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType()); }
    }
    class Local { public Account Account; public Opportunity Opportunity { get; set; } public Local(Account a) { this.Account = a; Opportunity = new Opportunity(); } SObjectType own() { return Account.getSObjectType(); } SObjectType own2() { return this.Account.getSObjectType(); } }
    @IsTest static void localNamedAsClass() {
        PcnHolder pcnHolder = made();
        System.assertEquals(Contact.SObjectType, pcnHolder.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, pcnHolder.Contact?.getSObjectType());
        System.assertEquals(2, pcnHolder.PcnThing.bump());
    }
    @IsTest static void innerHolder() {
        Local local = new Local(new Account());
        System.assertEquals(Account.SObjectType, local.Account.getSObjectType());
        System.assertEquals(Account.SObjectType, local.Account?.getSObjectType());
        System.assertEquals(Opportunity.SObjectType, local.Opportunity.getSObjectType());
        System.assertEquals(Account.SObjectType, local.own());
        System.assertEquals(Account.SObjectType, local.own2());
    }
    static PcnHolder shared = made();
    static PcnHolder empty;
    static PcnHolder lazy { get { if (lazy == null) { lazy = made(); } return lazy; } set; }
    PcnHolder absent;
    class Reader {
        PcnHolder holder;
        Reader(PcnHolder holder) { this.holder = holder; }
        SObjectType read() { return holder.Contact.getSObjectType(); }
        SObjectType safe() { return holder.Contact?.getSObjectType(); }
        SObjectType outer() { return shared.Contact.getSObjectType(); }
    }
    @IsTest static void staticHolder() {
        System.assertEquals(Contact.SObjectType, shared.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, shared.Contact?.getSObjectType());
        System.assertEquals(2, shared.PcnThing.bump());
    }
    @IsTest static void qualifiedStaticHolder() {
        System.assertEquals(Contact.SObjectType, PcnFieldTest.shared.Contact.getSObjectType());
        System.assertEquals(2, PcnFieldTest.shared.PcnThing?.bump());
    }
    @IsTest static void lazyHolder() {
        System.assertEquals(Contact.SObjectType, lazy.Contact.getSObjectType());
        System.assertEquals(Contact.SObjectType, lazy.Contact?.getSObjectType());
    }
    @IsTest static void innerReader() {
        Reader reader = new Reader(made());
        System.assertEquals(Contact.SObjectType, reader.read());
        System.assertEquals(Contact.SObjectType, reader.safe());
        System.assertEquals(Contact.SObjectType, reader.outer());
        System.assertEquals(Contact.SObjectType, reader.holder.Contact.getSObjectType());
    }
    @IsTest static void emptyStaticHolder() {
        try { empty.Contact.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    void readAbsent() { absent.Contact.getSObjectType(); }
    @IsTest static void emptyFieldHolder() {
        try { new PcnFieldTest().readAbsent(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    @IsTest static void emptyLocalHolder() {
        PcnHolder holder;
        try { holder.Contact.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
        try { holder.Contact?.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    @IsTest static void emptyStaticFieldOfHolder() {
        shared.Contact = null;
        System.assertEquals(null, shared.Contact?.getSObjectType());
        try { shared.Contact.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    static PcnHolder throwing { get { throw new IllegalArgumentException('getter'); } set; }
    static String fault(Integer at) {
        try {
            if (at == 0) { empty.PcnThing.bump(); }
            if (at == 1) { empty.PcnThing?.bump(); }
            if (at == 2) { PcnFieldTest.empty.Contact.getSObjectType(); }
            if (at == 3) { empty.Contact.put('LastName', 'x'); }
            if (at == 4) { text(empty.Contact.get('LastName')); }
            if (at == 5) { shared.Next.Contact.clone(); }
            if (at == 6) { shared.Next.Contact.isSet('LastName'); }
            if (at == 7) { EMPTY.CONTACT.getSObjectType(); }
            if (at == 8) { throwing.Contact.getSObjectType(); }
            if (at == 9) { shared.PcnThing.PcnThing.PcnThing.bump(); }
            return 'none';
        } catch (Exception e) { return e.getTypeName() + ':' + e.getMessage(); }
    }
    @IsTest static void faults() {
        for (Integer at = 0; at < 10; at++) {
            System.assertEquals(at == 8 ? 'System.IllegalArgumentException:getter' : 'System.NullPointerException:Attempt to de-reference a null object', fault(at), 'at ' + at);
        }
    }
    @IsTest static void safeHolder() {
        System.assertEquals(null, empty?.Contact?.getSObjectType());
        System.assertEquals(null, new PcnFieldTest().absent?.PcnThing?.bump());
    }
    class Kinds { public Token Token; }
    public class Token {
        public SObjectType getSObjectType() { return Contact.SObjectType; }
        public Boolean hasRows() { return true; }
    }
    static Kinds kinds;
    @IsTest static void ownMethod() {
        Kinds local = new Kinds();
        local.Token = new Token();
        System.assertEquals(Contact.SObjectType, local.Token.getSObjectType());
        System.assert(local.Token?.getSObjectType() != null && local.Token.hasRows());
        kinds = local;
        System.assertEquals(Contact.SObjectType, kinds.Token.getSObjectType());
        kinds.Token = null;
        System.assertEquals(null, kinds.Token?.getSObjectType());
    }
    @IsTest static void ownMethodOfNull() {
        try { kinds.Token.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
        try { kinds.Token?.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertNotEquals(null, e); }
    }
    @IsTest static void typePath() {
        System.assertEquals('deep', PcnStatics.name());
        System.assertEquals('kind', PcnThing.kind());
    }
    @IsTest static void lateBatch() { Database.executeBatch(new PcnFieldJob(made())); }
    @IsTest static void lateQueueable() { System.enqueueJob(new PcnFieldQueue(made())); }
    @IsTest static void lateSchedule() { System.schedule('pcn', '0 0 0 1 1 ? 2099', new PcnFieldJob(made())); }
    @IsTest static void stopSchedule() {
        Test.startTest();
        System.schedule('pcn', '0 0 0 1 1 ? 2099', new PcnFieldJob(made()));
        Test.stopTest();
    }
    static SObjectType viaParameter(PcnHolder holder) { return holder.Contact.getSObjectType(); }
    @IsTest static void parameter() { System.assertEquals(Contact.SObjectType, viaParameter(made())); }
    @IsTest static void condition() {
        PcnHolder holder = made();
        if (holder.Contact.getSObjectType() == Contact.SObjectType && holder.Contact?.getSObjectType() == Contact.getSObjectType()) { return; }
        System.assert(false);
    }
    @IsTest static void chainedDescribe() {
        PcnHolder holder = made();
        System.assertEquals('Contact', holder.Contact.getSObjectType().getDescribe().getName());
        System.assertEquals('Contact', holder.Contact?.getSObjectType().getDescribe().getName());
        System.assertEquals('Contact', holder.Contact?.getSObjectType()?.getDescribe()?.getName());
    }
    @IsTest static void afterInsert() {
        PcnHolder holder = made();
        insert holder.Contact;
        System.assertEquals(Contact.SObjectType, holder.Contact.Id.getSObjectType());
        System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType());
        holder.Contact = [SELECT Id, LastName FROM Contact WHERE Id = :holder.Contact.Id];
        System.assertEquals(Contact.SObjectType, holder.Contact.getSObjectType());
    }
    @IsTest static void unsetField() {
        PcnHolder holder = new PcnHolder();
        SObjectType token;
        try { token = holder.Contact.getSObjectType(); System.assert(false); } catch (NullPointerException e) { System.assertEquals(null, token); }
        holder.Next = made();
        System.assertEquals(Contact.SObjectType, holder.Next.Contact.getSObjectType());
    }
    @IsTest static void statics() {
        PcnStatics.Contact = new Contact(LastName = 's');
        PcnStatics.PcnThing = new PcnThing();
        System.assertEquals(Contact.SObjectType, PcnStatics.Contact.getSObjectType());
        System.assertEquals(2, PcnStatics.PcnThing.bump());
    }
}`,
	})
}
