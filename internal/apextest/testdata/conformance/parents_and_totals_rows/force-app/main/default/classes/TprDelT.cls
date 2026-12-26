@IsTest
private class TprDelT {
    static TprDelP__c p; static TprDelC__c c;
    static void state(String step) {
        List<TprDelP__c> ps = [SELECT Note__c, R__c, IsDeleted FROM TprDelP__c WHERE Id = :p.Id ALL ROWS];
        List<TprDelC__c> cs = [SELECT IsDeleted FROM TprDelC__c WHERE Id = :c.Id ALL ROWS];
        TprLog.add(step + ': parent ' + (ps.isEmpty() ? 'gone' : 'deleted=' + ps[0].IsDeleted + ' note=' + ps[0].Note__c + ' R=' + ps[0].R__c) + ', child ' + (cs.isEmpty() ? 'gone' : 'deleted=' + cs[0].IsDeleted));
    }
    static void run(Decimal amount, Boolean refuse, String how) {
        p = new TprDelP__c(Name = 'p'); insert p; c = new TprDelC__c(Name = 'c', Parent__c = p.Id, Amount__c = amount); insert c; p = [SELECT Id FROM TprDelP__c WHERE Id = :p.Id];
        TprDel.active = true; TprDel.refuse = refuse;
        List<SObject> l = how.startsWith('pc') ? new List<SObject>{p, c} : how.startsWith('cp') ? new List<SObject>{c, p} : new List<SObject>{c};
        try {
            if (how.endsWith('partial')) { for (Database.DeleteResult r : Database.delete(l, false)) TprLog.add('result ' + (r.isSuccess() ? 'ok' : TprLog.v(r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage()))); }
            else { delete l; TprLog.add('statement ok'); }
        } catch (Exception e) { TprLog.fail('delete', e); }
        state('after delete');
        TprDel.refuse = false;
        try { if (how.startsWith('c ')) undelete c; else undelete p; TprLog.add('undelete ok'); } catch (Exception e) { TprLog.fail('undelete', e); }
        state('after undelete');
        TprLog.done();
    }
    @IsTest static void childParentZero() { run(0, false, 'cp'); }
    @IsTest static void childParentFive() { run(5, false, 'cp'); }
    @IsTest static void childParentZeroRefusing() { run(0, true, 'cp'); }
    @IsTest static void childParentFiveRefusing() { run(5, true, 'cp'); }
    @IsTest static void parentChildZero() { run(0, false, 'pc'); }
    @IsTest static void parentChildFive() { run(5, false, 'pc'); }
    @IsTest static void childParentZeroPartial() { run(0, false, 'cp partial'); }
    @IsTest static void childParentFivePartialRefusing() { run(5, true, 'cp partial'); }
    @IsTest static void childAloneZero() { run(0, false, 'c alone'); }
    @IsTest static void childAloneFive() { run(5, false, 'c alone'); }
    @IsTest static void childAloneFiveRefusing() { run(5, true, 'c alone'); }
}