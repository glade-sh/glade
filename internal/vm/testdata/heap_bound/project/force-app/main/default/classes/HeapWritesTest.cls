// Native code that writes into Apex values between two statements: the Ids and
// system fields of a DML statement, its trigger records, a rewritten map.
@IsTest
private class HeapWritesTest {
    private static Map<String, List<String>> registry = new Map<String, List<String>>();

    private static void fill() {
        for (Integer i = 0; i < 200; i++) {
            registry.put('key' + i, new List<String>{ 'a' + i, 'b' + i, 'c' + i });
        }
    }

    @IsTest static void statements() {
        fill();
        List<Account> saved = new List<Account>();
        for (Integer i = 0; i < 20; i++) {
            Account a = new Account(Name = 'Account ' + i);
            saved.add(a);
            insert a;
            a.Description = 'd'.repeat(50 + i);
            update a;
        }
        insert new Account(Name = 'Not kept');
        delete saved;
        undelete saved;
        System.assertEquals(21, [SELECT COUNT() FROM Account]);
    }

    @IsTest static void triggerRecords() {
        fill();
        List<Lead> people = new List<Lead>();
        for (Integer i = 0; i < 10; i++) {
            people.add(new Lead(LastName = 'Person ' + i, Company = 'Company'));
        }
        insert people;
        for (Integer i = 0; i < 10; i++) {
            people[i].FirstName = 'n'.repeat(i + 1);
            update people[i];
        }
        System.assertEquals(40, HeapWritesHolder.kept.size());
        System.assertEquals(10, HeapWritesHolder.keptById.size());
    }

    @IsTest static void databaseMethods() {
        fill();
        List<Account> all = new List<Account>();
        for (Integer i = 0; i < 10; i++) {
            List<Account> rows = new List<Account>{ new Account(Name = 'Row ' + i), new Account(Name = 'Other ' + i) };
            all.addAll(rows);
            Database.insert(rows, false);
            rows[0].Description = 'changed '.repeat(i + 1);
            Database.update(rows, false);
            Database.upsert(rows[1]);
            Database.delete(rows[1].Id);
        }
        System.assertEquals(10, [SELECT COUNT() FROM Account]);
        System.assertNotEquals(null, all[19].Id);
    }

    @IsTest static void listArguments() {
        fill();
        List<Object> words = new List<Object>{ 'one', 'two' };
        Integer length = 0;
        for (Integer i = 0; i < 20; i++) {
            words.add('word ' + i);
            length += String.format('{0} {1}', words).length();
            List<Object> copy = (List<Object>) JSON.deserializeUntyped(JSON.serialize(words));
            System.assertEquals(words, copy);
            List<Schema.DescribeSObjectResult> described = Schema.describeSObjects(new List<String>{ 'Account' });
            length += described.size();
        }
        System.assertEquals(20 * 8, length);
    }

    @IsTest static void paths() {
        fill();
        Integer n = 0;
        for (Integer i = 0; i < 20; i++) {
            HeapWritesHolder.Kind kind = HeapWritesHolder.Kind.valueOf(Math.mod(i, 2) == 0 ? 'ONE' : 'TWO');
            HeapWritesHolder.instance.note(kind.name() + 'x'.repeat(i));
            HeapWritesHolder.instance.last.add(String.valueOf(i));
            n += HeapWritesHolder.Kind.values().size() + HeapWritesHolder.class.getName().length();
        }
        System.assertEquals(40, HeapWritesHolder.instance.last.size());
        System.assertEquals(20 * 18, n);
    }

    @IsTest static void typedMaps() {
        fill();
        Account a = new Account(Name = 'Map');
        insert a;
        HeapWritesHolder holder = HeapWritesHolder.instance;
        for (Integer i = 0; i < 20; i++) {
            Map<Id, List<Account>> given = new Map<Id, List<Account>>{ a.Id => new List<Account>{ a } };
            holder.rows = holder.same(given);
            holder.rows.get(a.Id).add(new Account(Name = 'More ' + i));
        }
        System.assertEquals(2, holder.rows.get(a.Id).size());
    }
}
