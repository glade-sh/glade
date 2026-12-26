@IsTest
private class ChcT {
    @IsTest
    static void nothing0() {
        System.assert(false, ChcRun.change(0, 'nothing'));
    }
    @IsTest
    static void addMap0() {
        System.assert(false, ChcRun.change(0, 'add map'));
    }
    @IsTest
    static void addRecord0() {
        System.assert(false, ChcRun.change(0, 'add record'));
    }
    @IsTest
    static void nothing1() {
        System.assert(false, ChcRun.change(1, 'nothing'));
    }
    @IsTest
    static void removeMap1() {
        System.assert(false, ChcRun.change(1, 'remove map'));
    }
    @IsTest
    static void removeRecord1() {
        System.assert(false, ChcRun.change(1, 'remove record'));
    }
    @IsTest
    static void removeFromMap1() {
        System.assert(false, ChcRun.change(1, 'remove fromMap'));
    }
    @IsTest
    static void removeFromRecord1() {
        System.assert(false, ChcRun.change(1, 'remove fromRecord'));
    }
    @IsTest
    static void removeField1() {
        System.assert(false, ChcRun.change(1, 'remove field'));
    }
    @IsTest
    static void addMap1() {
        System.assert(false, ChcRun.change(1, 'add map'));
    }
    @IsTest
    static void addRecord1() {
        System.assert(false, ChcRun.change(1, 'add record'));
    }
    @IsTest
    static void clear1() {
        System.assert(false, ChcRun.change(1, 'clear'));
    }
    @IsTest
    static void nothing2() {
        System.assert(false, ChcRun.change(2, 'nothing'));
    }
    @IsTest
    static void removeMap2() {
        System.assert(false, ChcRun.change(2, 'remove map'));
    }
    @IsTest
    static void removeRecord2() {
        System.assert(false, ChcRun.change(2, 'remove record'));
    }
    @IsTest
    static void removeFromMap2() {
        System.assert(false, ChcRun.change(2, 'remove fromMap'));
    }
    @IsTest
    static void removeFromRecord2() {
        System.assert(false, ChcRun.change(2, 'remove fromRecord'));
    }
    @IsTest
    static void removeField2() {
        System.assert(false, ChcRun.change(2, 'remove field'));
    }
    @IsTest
    static void addMap2() {
        System.assert(false, ChcRun.change(2, 'add map'));
    }
    @IsTest
    static void addRecord2() {
        System.assert(false, ChcRun.change(2, 'add record'));
    }
    @IsTest
    static void clear2() {
        System.assert(false, ChcRun.change(2, 'clear'));
    }
    @IsTest
    static void otherLists() {
        ChcRun.stored(2);
        String rows = 'ROWS';
        rows += '\nmade one: ' + ChcRun.cast1(new List<Contact>{ new Contact(LastName = 'a') });
        rows += '\nmade two: ' + ChcRun.cast1(new List<Contact>{ new Contact(LastName = 'a'), new Contact(LastName = 'a') });
        rows += '\nmade none: ' + ChcRun.cast1(new List<Contact>());
        rows += '\nmade as SObject: ' + ChcRun.cast1(new List<SObject>{ new Contact(LastName = 'a') });
        rows += '\nmade as SObject of two types: ' + ChcRun.cast1(new List<SObject>{ new Contact(LastName = 'a'), new Account(Name = 'b') });
        rows += '\nqueried one: ' + ChcRun.cast1([SELECT LastName FROM Contact WHERE LastName = 'c0']);
        rows += '\nqueried two: ' + ChcRun.cast1([SELECT LastName FROM Contact]);
        rows += '\nqueried none: ' + ChcRun.cast1([SELECT LastName FROM Contact WHERE LastName = 'x']);
        rows += '\nqueried by text: ' + ChcRun.cast1(Database.query('SELECT LastName FROM Contact WHERE LastName = \'c0\''));
        rows += '\nqueried, then a clone: ' + ChcRun.cast1([SELECT LastName FROM Contact WHERE LastName = 'c0'].clone());
        rows += '\nqueried, then deepClone: ' + ChcRun.cast1([SELECT LastName FROM Contact WHERE LastName = 'c0'].deepClone());
        System.assert(false, rows);
    }
    @IsTest
    static void otherListsMore() {
        ChcRun.stored(2);
        String rows = 'ROWS';
        rows += '\nnew list of queried: ' + ChcRun.cast1(new List<Contact>([SELECT LastName FROM Contact WHERE LastName = 'c0']));
        rows += '\nset of one: ' + ChcRun.cast1(new Set<Contact>{ new Contact(LastName = 'a') });
        rows += '\nlist in list: ' + ChcRun.cast1(new List<List<Contact>>{ new List<Contact>{ new Contact(LastName = 'a') } });
        rows += '\nrecord: ' + ChcRun.cast1(new Contact(LastName = 'a'));
        rows += '\nlist of one null: ' + ChcRun.cast1(new List<Contact>{ null });
        rows += '\nfrom JSON: ' + ChcRun.cast1(JSON.deserialize('[{"LastName":"a"}]', List<Contact>.class));
        rows += '\nchild list from JSON: ' + ChcRun.cast1(((Account) JSON.deserialize('{"attributes":{"type":"Account"},"Contacts":{"totalSize":1,"done":true,"records":[{"attributes":{"type":"Contact"},"LastName":"a"}]}}', Account.class)).getPopulatedFieldsAsMap().get('Contacts'));
        {
            List<Contact> held = new List<Contact>{ new Contact(LastName = 'a'), new Contact(LastName = 'a') };
            held.remove(0);
            rows += '\nmade, cut to one: ' + ChcRun.cast1(held);
        }
        {
            List<Contact> held = [SELECT LastName FROM Contact ORDER BY LastName];
            held.remove(0);
            rows += '\nqueried, cut to one: ' + ChcRun.cast1(held);
        }
        {
            List<Contact> held = new List<Contact>{ new Contact(LastName = 'a') };
            held.add(new Contact(LastName = 'z'));
            rows += '\nmade, grown to two: ' + ChcRun.cast1(held);
        }
        {
            List<Contact> held = [SELECT LastName FROM Contact WHERE LastName = 'c0'];
            held.add(new Contact(LastName = 'z'));
            rows += '\nqueried, grown to two: ' + ChcRun.cast1(held);
        }
        System.assert(false, rows);
    }
}
