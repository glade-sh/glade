@IsTest
private class TprRollT {
    static TprRollP__c p;
    static void note(String step) {
        TprRollP__c r = [SELECT MinB__c, MaxB__c, SumB__c, MinZ__c, MaxZ__c, SumZ__c, CntAll__c, CntB__c, CntBzero__c, CntZ__c, CntZzero__c FROM TprRollP__c WHERE Id = :p.Id];
        String s = step + ':';
        s += ' MinB=' + r.MinB__c;
        s += ' MaxB=' + r.MaxB__c;
        s += ' SumB=' + r.SumB__c;
        s += ' MinZ=' + r.MinZ__c;
        s += ' MaxZ=' + r.MaxZ__c;
        s += ' SumZ=' + r.SumZ__c;
        s += ' CntAll=' + r.CntAll__c;
        s += ' CntB=' + r.CntB__c;
        s += ' CntBzero=' + r.CntBzero__c;
        s += ' CntZ=' + r.CntZ__c;
        s += ' CntZzero=' + r.CntZzero__c;
        List<String> kids = new List<String>();
        for (TprRollC__c k : [SELECT Amount__c, Twice__c, TwiceZ__c FROM TprRollC__c WHERE Parent__c = :p.Id ORDER BY Name]) kids.add(k.Amount__c + '/' + k.Twice__c + '/' + k.TwiceZ__c);
        TprLog.add(s + ' | rows ' + String.join(kids, ' '));
    }
    static List<TprRollC__c> ready(Decimal a, Decimal b) {
        p = new TprRollP__c(Name = 'p'); insert p; note('no rows');
        List<TprRollC__c> l = new List<TprRollC__c>{new TprRollC__c(Name = '1', Parent__c = p.Id, Amount__c = a), new TprRollC__c(Name = '2', Parent__c = p.Id, Amount__c = b)};
        insert l; note('insert ' + a + ' and ' + b); return l;
    }
    static void set(TprRollC__c k, Decimal a) { update new TprRollC__c(Id = k.Id, Amount__c = a); note('row ' + k.Name + ' becomes ' + a); }
    @IsTest static void fiveAndBlank() { List<TprRollC__c> l = ready(5, null); l[0].Name = '1'; set(l[0], null); TprLog.done(); }
    @IsTest static void minusFiveAndBlank() { List<TprRollC__c> l = ready(-5, null); l[0].Name = '1'; set(l[0], null); TprLog.done(); }
    @IsTest static void blankAndBlank() { List<TprRollC__c> l = ready(null, null); l[0].Name = '1'; set(l[0], 0); set(l[0], null); TprLog.done(); }
    @IsTest static void deleteTheNumber() { List<TprRollC__c> l = ready(5, null); delete l[0]; note('delete row 1'); undelete l[0]; note('undelete row 1'); TprLog.done(); }
}