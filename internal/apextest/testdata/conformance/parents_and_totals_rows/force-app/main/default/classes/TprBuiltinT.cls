@IsTest
private class TprBuiltinT {
    static Opportunity o; static PricebookEntry e; static List<String> out = new List<String>();
    static void ready() {
        Id book = Test.getStandardPricebookId();
        Product2 p = new Product2(Name = 'p', IsActive = true); insert p;
        e = new PricebookEntry(Pricebook2Id = book, Product2Id = p.Id, UnitPrice = 1, IsActive = true); insert e;
        o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1), Pricebook2Id = book); insert o;
    }
    static OpportunityLineItem line(Decimal price) { return new OpportunityLineItem(OpportunityId = o.Id, PricebookEntryId = e.Id, Quantity = 1, UnitPrice = price); }
    static void note(String step) {
        out.add(step + ': ' + String.join(TprBt.events, ' ') + ' | amount ' + [SELECT Amount FROM Opportunity WHERE Id = :o.Id].Amount + ' lines ' + [SELECT COUNT() FROM OpportunityLineItem WHERE OpportunityId = :o.Id]);
        TprBt.events.clear();
    }
    static String why(Exception x) { return TprLog.v(x.getTypeName() + ' ' + x.getMessage()); }
    static String ok(Database.DeleteResult r) { return r.isSuccess() ? 'ok' : TprLog.v(r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()); }
    static String ok(Database.UndeleteResult r) { return r.isSuccess() ? 'ok' : TprLog.v(r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()); }
    static void done() { System.assert(false, '\n' + String.join(out, '\n')); }
    @IsTest static void deleteAndUndelete() {
        ready(); TprBt.active = true;
        List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)};
        try {
            insert l; note('insert'); delete l[1]; note('delete'); undelete l[1]; note('undelete');
            delete l; note('delete both'); undelete l; note('undelete both');
            delete o; note('delete the opportunity'); undelete o; note('undelete the opportunity');
        } catch (Exception x) { note(why(x)); }
        done();
    }
    @IsTest static void equalTotals() {
        ready(); TprBt.active = true;
        OpportunityLineItem five = line(5), zero = line(0);
        try {
            insert five; note('insert 5'); insert zero; note('insert 0'); update new OpportunityLineItem(Id = zero.Id, Description = 'd'); note('update another field');
            delete zero; note('delete 0'); undelete zero; note('undelete 0');
            update new OpportunityLineItem(Id = five.Id, UnitPrice = 5); note('update to the same price');
        } catch (Exception x) { note(why(x)); }
        done();
    }
    @IsTest static void refusedDelete() {
        ready(); List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)}; insert l; TprBt.active = true; TprBt.refuse = true;
        try { Database.DeleteResult r = Database.delete(l[1], false); note('part one ' + ok(r)); } catch (Exception x) { note('part one threw ' + why(x)); }
        try { List<String> s = new List<String>(); for (Database.DeleteResult x : Database.delete(l, false)) s.add(ok(x)); note('part both ' + String.join(s, ' / ')); } catch (Exception x) { note('part both threw ' + why(x)); }
        try { delete l[1]; note('statement one ok'); } catch (Exception x) { note('statement one ' + why(x)); }
        try { delete l; note('statement both ok'); } catch (Exception x) { note('statement both ' + why(x)); }
        done();
    }
    @IsTest static void refusedUndelete() {
        ready(); List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)}; insert l; delete l[1]; TprBt.active = true; TprBt.refuse = true;
        try { Database.UndeleteResult r = Database.undelete(l[1], false); note('part one ' + ok(r)); } catch (Exception x) { note('part one threw ' + why(x)); }
        try { undelete l[1]; note('statement one ok'); } catch (Exception x) { note('statement one ' + why(x)); }
        done();
    }
    @IsTest static void refusedUndeleteBoth() {
        ready(); List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)}; insert l; delete l; TprBt.active = true; TprBt.refuse = true;
        try { List<String> s = new List<String>(); for (Database.UndeleteResult x : Database.undelete(l, false)) s.add(ok(x)); note('part both ' + String.join(s, ' / ')); } catch (Exception x) { note('part both threw ' + why(x)); }
        try { undelete l; note('statement both ok'); } catch (Exception x) { note('statement both ' + why(x)); }
        done();
    }
    @IsTest static void refusedLine() {
        ready(); OpportunityLineItem one = line(1); insert one; TprBt.active = true;
        OpportunityLineItem bad = line(10); bad.Description = 'bad';
        List<String> s = new List<String>();
        try { for (Database.SaveResult x : Database.insert(new List<OpportunityLineItem>{line(3), bad}, false)) s.add(TprLog.errors(x)); note('insert part ' + String.join(s, ' / ')); } catch (Exception x) { note('insert part threw ' + why(x)); }
        try { s.clear(); for (Database.SaveResult x : Database.update(new List<OpportunityLineItem>{new OpportunityLineItem(Id = one.Id, UnitPrice = 2), new OpportunityLineItem(Id = [SELECT Id FROM OpportunityLineItem WHERE UnitPrice = 3].Id, UnitPrice = 9, Description = 'bad')}, false)) s.add(TprLog.errors(x)); note('update part ' + String.join(s, ' / ')); } catch (Exception x) { note('update part threw ' + why(x)); }
        bad = line(10); bad.Description = 'bad';
        try { s.clear(); for (Database.UpsertResult x : Database.upsert(new List<OpportunityLineItem>{new OpportunityLineItem(Id = one.Id, UnitPrice = 4), bad}, false)) s.add(x.isSuccess() ? 'ok' : '' + x.getErrors()[0].getStatusCode()); note('upsert part ' + String.join(s, ' / ')); } catch (Exception x) { note('upsert part threw ' + why(x)); }
        done();
    }
}