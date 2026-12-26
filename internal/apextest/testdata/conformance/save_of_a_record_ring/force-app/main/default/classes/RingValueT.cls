@IsTest
private class RingValueT {
    @IsTest
    static void recordEqualsClone() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + (Ring.a1 == c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void recordEqualsItself() {
        Ring.two();
        String r = 'done';
        try {
            r = (Ring.a1 == Ring.a1) + ' ' + (Ring.a1 == Ring.a1.Parent.Parent) + ' ' + (Ring.a1 === Ring.a1.Parent.Parent);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void withoutRingEqualsClone() {
        Ring.two();
        Ring.a2.Parent = null;
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = (Ring.a1 == c) + ' ' + (Ring.a1.Parent == c.Parent) + ' ' + (Ring.a1 == Ring.a1.clone(true, false)) + ' ' + (new Set<Account>{ Ring.a1, c }.size());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void withoutParentEqualsClone() {
        Ring.two();
        Ring.a1.Parent = null;
        Account c = Ring.a1.clone(true, true);
        Account plain1 = new Account(Id = Ring.a1.Id, Name = 'one');
        String r = 'done';
        try {
            r = (Ring.a1 == c) + ' ' + (Ring.a1 == plain1) + ' ' + (new Set<Account>{ Ring.a1, c, plain1 }.size());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void withoutRingSameParent() {
        Ring.two();
        Ring.a2.Parent = null;
        Account c = new Account(Id = Ring.a1.Id, Name = 'one', Parent = Ring.a2);
        Account d = new Account(Id = Ring.a1.Id, Name = 'one', Parent = new Account(Id = Ring.a2.Id, Name = 'two'));
        String r = 'done';
        try {
            r = (Ring.a1 == c) + ' ' + (Ring.a1 == d) + ' ' + (Ring.a1.hashCode() == c.hashCode()) + ' ' + (Ring.a1.hashCode() == d.hashCode());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void ringSameParent() {
        Ring.two();
        Account c = new Account(Id = Ring.a1.Id, Name = 'one', Parent = Ring.a2);
        String r = 'done';
        try {
            r = (Ring.a1 == c) + ' ' + (Ring.a1.hashCode() == c.hashCode()) + ' ' + (new Set<Account>{ Ring.a1, c }.size());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void recordNotEquals() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + (Ring.a1 != c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void recordEqualsOther() {
        Ring.two();
        String r = 'done';
        try {
            r = '' + (Ring.a1 == Ring.a2);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void listEquals() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + (new List<Account>{ Ring.a1 } == new List<Account>{ c });
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void equalsMethod() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + Ring.a1.equals(c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void hashCode() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = (Ring.a1.hashCode() == Ring.a1.hashCode()) + ' ' + (Ring.a1.hashCode() == c.hashCode());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void setSize() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + new Set<Account>{ Ring.a1, c }.size();
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void setContains() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = '' + new Set<Account>{ Ring.a1 }.contains(c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void mapKey() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = new Map<Account, String>{ Ring.a1 => 'found' }.get(c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void listIndexOf() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            r = new List<Account>{ Ring.a2, Ring.a1 }.indexOf(c) + ' ' + new List<Account>{ Ring.a2 }.contains(c);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonSerialize() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain(JSON.serialize(Ring.a1));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonPretty() {
        Ring.two();
        String r = 'done';
        try {
            r = '' + JSON.serializePretty(Ring.a1).length();
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonOfList() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain(JSON.serialize(new List<Account>{ Ring.a1, Ring.a2 }));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonOfThree() {
        Ring.two();
        String r = 'done';
        try {
            Ring.a3 = new Account(Name = 'three');
            insert Ring.a3;
            Ring.a2.Parent = Ring.a3;
            Ring.a3.Parent = Ring.a1;
            r = Ring.plain(JSON.serialize(Ring.a1));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonOfItself() {
        Ring.two();
        String r = 'done';
        try {
            Ring.a1.Parent = Ring.a1;
            r = Ring.plain(JSON.serialize(Ring.a1));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonOfTwiceTheSame() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain(JSON.serialize(new List<Account>{ new Account(Name = 'x', Parent = new Account(Name = 'up')), new Account(Name = 'y') }));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonGenerator() {
        Ring.two();
        String r = 'done';
        try {
            JSONGenerator g = JSON.createGenerator(false);
            g.writeObject(Ring.a1);
            r = Ring.plain(g.getAsString());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void jsonRoundTrip() {
        Ring.two();
        String r = 'done';
        try {
            Account back = (Account) JSON.deserialize(JSON.serialize(Ring.a1), Account.class);
            r = back.Name + ' ' + (back.Parent == null ? 'null' : back.Parent.Name) + ' ' + (back.Parent?.Parent == null ? 'null' : back.Parent.Parent.Name);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void textValueOf() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain(String.valueOf(Ring.a1));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void textConcat() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain('' + Ring.a1);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void textOfList() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain('' + new List<Account>{ Ring.a1, Ring.a2 });
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void textOfSet() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain('' + new Set<Account>{ Ring.a1 });
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void textOfMap() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain('' + Ring.a1.getPopulatedFieldsAsMap());
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void debugged() {
        Ring.two();
        String r = 'done';
        try {
            System.debug(Ring.a1);
            r = 'went on';
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void sorted() {
        Ring.two();
        String r = 'done';
        try {
            List<Account> rows = new List<Account>{ Ring.a2, Ring.a1 };
            rows.sort();
            r = rows[0].Name + ' ' + rows[1].Name;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void formatted() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.plain(String.format('{0}', new List<Object>{ Ring.a1 }));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void enqueued() {
        Ring.two();
        String r = 'done';
        try {
            Test.startTest();
            System.enqueueJob(new RingJob(Ring.a1));
            Test.stopTest();
            r = 'ran ' + [SELECT COUNT() FROM Account WHERE Name = 'by the job'];
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void heap() {
        Ring.two();
        String r = 'done';
        try {
            r = '' + (Limits.getHeapSize() > 0);
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void fieldWalk() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.a1.Parent.Parent.Parent.Parent.Name + ' ' + Ring.a1.getSObject('Parent').getSObject('Parent').get('Name');
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
}
