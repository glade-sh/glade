package apextest

import "testing"

// A static map that is held as another type than it was made with is one map.
// Its writes index only the new entry, and no answer depends on that.
func TestStaticMapHeldAsAnotherTypeAnswersAsOneMap(t *testing.T) {
	root := writeApexProject(t, "60.0", map[string]string{
		"MadeBase": `public virtual class MadeBase { public List<String> names = new List<String>(); }`,
		"MadeSub":  `public class MadeSub extends MadeBase { }`,
		"MadeHold": `public class MadeHold {
    public class Item { public List<String> names = new List<String>(); }
    public static Map<String, Item> make() { return new Map<String, Item>(); }
}`,
		"MadeTypeTest": `@IsTest
private class MadeTypeTest {
    static Map<String, Map<String, MadeHold.Item>> items = new Map<String, Map<String, MadeHold.Item>>{ 'a' => MadeHold.make() };
    static Map<String, MadeBase> bases = new Map<String, MadeSub>();
    static Map<String, SObject> records = new Map<String, Account>();

    @IsTest static void putAndOverwrite() {
        Map<String, MadeHold.Item> held = items.get('a');
        MadeHold.Item first = new MadeHold.Item();
        for (Integer i = 0; i < 30; i++) { items.get('a').put('k' + i, new MadeHold.Item()); }
        System.assertEquals(null, items.get('a').put('x', first));
        first.names.add('one');
        System.assertEquals(1, items.get('a').get('x').names.size());
        MadeHold.Item second = new MadeHold.Item();
        System.assertEquals(first, held.put('x', second));
        second.names.add('two');
        first.names.add('gone');
        System.assertEquals('two', items.get('a').get('x').names[0]);
        System.assertEquals(1, items.get('a').get('x').names.size());
        System.assertEquals(31, items.get('a').size());
        items.put('b', held);
        held.put('y', first);
        System.assertEquals(2, items.get('b').get('y').names.size());
        System.assertEquals(32, items.get('a').size());
    }

    @IsTest static void removeAndClone() {
        MadeSub one = new MadeSub();
        bases.put('one', one);
        bases.put('two', one);
        Map<String, MadeBase> copy = bases.clone();
        System.assertEquals(one, bases.remove('one'));
        one.names.add('n');
        System.assertEquals(1, bases.get('two').names.size());
        System.assertEquals(1, copy.get('one').names.size());
        copy.put('three', new MadeSub());
        System.assertEquals(1, bases.size());
        System.assertEquals(3, copy.size());
        bases.clear();
        System.assertEquals(3, copy.size());
        System.assertEquals(0, bases.size());
    }

    @IsTest static void keepsWritesAfterCaughtFailures() {
        MadeSub kept = new MadeSub();
        try {
            bases.put('kept', kept);
            insert new Account();
            System.assert(false);
        } catch (DmlException e) {
            bases.get('kept').names.add('caught');
        }
        System.assertEquals('caught', kept.names[0]);
        Savepoint sp = Database.setSavepoint();
        bases.put('later', kept);
        insert new Account(Name = 'gone');
        Database.rollback(sp);
        kept.names.add('rolled back');
        System.assertEquals(2, bases.get('later').names.size());
        System.assertEquals(0, [SELECT COUNT() FROM Account]);
        System.assertEquals(2, bases.size());
    }

    @IsTest static void startsEmptyInEveryTest() {
        System.assertEquals(0, bases.size());
        System.assertEquals(0, items.get('a').size());
        bases.put('mine', new MadeSub());
    }

    @IsTest static void startsEmptyInEveryTestAgain() {
        System.assertEquals(0, bases.size());
        System.assertEquals(0, items.get('a').size());
        bases.put('mine', new MadeSub());
    }

    @IsTest static void keepsItsMadeType() {
        bases.put('one', new MadeSub());
        Object seen = bases;
        System.assertEquals(true, seen instanceof Map<String, MadeSub>);
        records.put('one', new Account(Name = 'one'));
        String refused = '';
        try {
            records.put('wrong', new Contact());
        } catch (TypeException e) {
            refused = e.getMessage();
        }
        System.assert(refused.startsWith('Collection store exception putting '), refused);
        System.assertEquals(1, records.size());
        records.put('two', new Account(Name = 'two'));
        System.assertEquals(2, records.size());
    }
}`,
	})
	inBothTiers(t, func(t *testing.T) {
		run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
		if s := run.Summary(); s.Total != 6 || s.Passed != 6 {
			t.Fatalf("%+v: %s", s, firstRunProblem(run))
		}
	})
}
