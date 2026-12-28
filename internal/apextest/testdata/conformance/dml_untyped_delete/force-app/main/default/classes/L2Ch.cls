public class L2Ch {
    static List<String> log = new List<String>();
    static List<String> out = new List<String>();
    static Integer calls = 0;
    public static void seen(String at, List<SObject> l, Integer size) { calls++; log.add(at + l.size() + (l.size() == size ? '' : '/' + size)); }
    static void note(String s) { out.add(s + ': ' + String.join(log, ' ')); log.clear(); }
    static List<SObject> make(String o, Integer n) {
        List<SObject> l = (List<SObject>) Type.forName('List<' + o + '>').newInstance();
        for (Integer i = 0; i < n; i++) {
            SObject r = Schema.getGlobalDescribe().get(o).newSObject();
            if (o == 'Case') r.put('Subject', 'r' + i); else r.put(o == 'Contact' || o == 'Lead' ? 'LastName' : 'Name', 'r' + i);
            if (o == 'Lead') r.put('Company', 'c');
            if (o == 'Opportunity') { r.put('StageName', 'Prospecting'); r.put('CloseDate', Date.today()); }
            l.add(r);
        }
        insert l; note('insert'); return l;
    }
    static List<Id> ids(List<SObject> l) { List<Id> x = new List<Id>(); for (SObject r : l) x.add(r.Id); return x; }
    static List<SObject> bare(List<SObject> l) { List<SObject> x = (List<SObject>) Type.forName('List<' + l[0].getSObjectType() + '>').newInstance(); for (SObject r : l) x.add(r.getSObjectType().newSObject(r.Id)); return x; }
    public static void go(String o, Integer n, String form) {
        List<SObject> l = make(o, n);
        if (form == 'same') { update l; note('update'); delete l; note('delete'); undelete l; note('undelete'); }
        if (form == 'bare') { delete bare(l); note('delete'); undelete bare(l); note('undelete'); }
        if (form == 'database') { Database.delete(l); note('delete'); Database.undelete(l); note('undelete'); }
        if (form == 'partial') { Database.delete(l, false); note('delete'); Database.undelete(l, false); note('undelete'); }
        if (form == 'ids') { Database.delete(ids(l)); note('delete'); Database.undelete(ids(l)); note('undelete'); }
        if (form == 'idsPartial') { Database.delete(ids(l), false); note('delete'); Database.undelete(ids(l), false); note('undelete'); }
        if (form == 'query') { delete Database.query('SELECT Id FROM ' + o); note('delete'); undelete Database.query('SELECT Id FROM ' + o + ' WHERE IsDeleted = true ALL ROWS'); note('undelete'); }
        if (form == 'untyped') { List<SObject> x = new List<SObject>(); x.addAll(l); delete x; note('delete'); undelete x; note('undelete'); }
        if (form == 'started') { Test.startTest(); delete l; note('delete'); undelete l; note('undelete'); Test.stopTest(); }
        if (form == 'upsert') { if (o == 'Account') { upsert (List<Account>) l; } else { upsert (List<L2ChAll__c>) l; } note('upsert'); }
        System.assert(false, String.join(out, '\n'));
    }
    // Static forms, as in a test that is written out.
    public static void plain(Integer n) {
        List<Account> rows = new List<Account>(); for (Integer i = 0; i < n; i++) rows.add(new Account(Name = 'row ' + i));
        insert rows; note('insert'); delete rows; note('delete'); undelete rows; note('undelete'); delete [SELECT Id FROM Account]; note('delete query');
        System.assert(false, String.join(out, '\n'));
    }
}
