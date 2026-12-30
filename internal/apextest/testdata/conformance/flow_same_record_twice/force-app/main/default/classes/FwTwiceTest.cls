@IsTest
private class FwTwiceTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String mode, Integer n, Boolean atomic) {
        insert new List<FwKid__c>{ new FwKid__c(Name = 'a'), new FwKid__c(Name = 'b') }; List<FwSrc__c> l = new List<FwSrc__c>(); for (Integer i = 0; i < n; i++) l.add(new FwSrc__c(Name = 's' + i, Mode__c = mode));
        FgState.log.clear(); mark(); Map<String, Integer> res = new Map<String, Integer>();
        try { for (Database.SaveResult s : Database.insert(l, atomic)) put(res, s.isSuccess() ? 'ok' : err(s.getErrors()[0])); } catch (DmlException e) { put(res, 'caught ' + e.getDmlType(0).name() + ' ' + e.getDmlMessage(0)); }
        String use = used(); List<String> kids = new List<String>(); for (FwKid__c k : [SELECT Name, Kind__c, Say__c FROM FwKid__c ORDER BY Name, Id]) kids.add(k.Name + '/' + k.Kind__c + (k.Say__c == null ? '' : '/' + k.Say__c));
        System.assert(false, 'OBS ' + use + ' trigger=' + String.join(FgState.log, ',') + ' kids=[' + String.join(kids, ' ; ') + '] saved=' + [SELECT COUNT() FROM FwSrc__c] + ' result=[' + note(res) + ']');
    }
    @IsTest static void DeleteTwice_partial() { go('DeleteTwice', 1, false); }
    @IsTest static void DeleteTwice_atomic() { go('DeleteTwice', 1, true); }
    @IsTest static void DeleteTwiceFault_partial() { go('DeleteTwiceFault', 1, false); }
    @IsTest static void DeleteTwiceFault_atomic() { go('DeleteTwiceFault', 1, true); }
    @IsTest static void DeleteSingle_partial() { go('DeleteSingle', 1, false); }
    @IsTest static void DeleteSingle_atomic() { go('DeleteSingle', 1, true); }
    @IsTest static void DeleteSingleFault_partial() { go('DeleteSingleFault', 1, false); }
    @IsTest static void DeleteSingleFault_atomic() { go('DeleteSingleFault', 1, true); }
    @IsTest static void DeleteMixed_partial() { go('DeleteMixed', 1, false); }
    @IsTest static void DeleteMixed_atomic() { go('DeleteMixed', 1, true); }
    @IsTest static void DeleteMixedFault_partial() { go('DeleteMixedFault', 1, false); }
    @IsTest static void DeleteMixedFault_atomic() { go('DeleteMixedFault', 1, true); }
    @IsTest static void UpdateTwice_partial() { go('UpdateTwice', 1, false); }
    @IsTest static void UpdateTwice_atomic() { go('UpdateTwice', 1, true); }
    @IsTest static void UpdateTwiceFault_partial() { go('UpdateTwiceFault', 1, false); }
    @IsTest static void UpdateTwiceFault_atomic() { go('UpdateTwiceFault', 1, true); }
    @IsTest static void UpdateSingle_partial() { go('UpdateSingle', 1, false); }
    @IsTest static void UpdateSingle_atomic() { go('UpdateSingle', 1, true); }
    @IsTest static void UpdateSingleFault_partial() { go('UpdateSingleFault', 1, false); }
    @IsTest static void UpdateSingleFault_atomic() { go('UpdateSingleFault', 1, true); }
    @IsTest static void UpdateMixed_partial() { go('UpdateMixed', 1, false); }
    @IsTest static void UpdateMixed_atomic() { go('UpdateMixed', 1, true); }
    @IsTest static void UpdateMixedFault_partial() { go('UpdateMixedFault', 1, false); }
    @IsTest static void UpdateMixedFault_atomic() { go('UpdateMixedFault', 1, true); }
    @IsTest static void EachDelete_partial() { go('EachDelete', 3, false); }
    @IsTest static void EachDelete_atomic() { go('EachDelete', 3, true); }
    @IsTest static void EachUpdate_partial() { go('EachUpdate', 3, false); }
    @IsTest static void EachUpdate_atomic() { go('EachUpdate', 3, true); }
    @IsTest static void EachDeleteFault_partial() { go('EachDeleteFault', 3, false); }
    @IsTest static void EachDeleteFault_atomic() { go('EachDeleteFault', 3, true); }
    @IsTest static void EachFilter_partial() { go('EachFilter', 3, false); }
    @IsTest static void EachFilter_atomic() { go('EachFilter', 3, true); }
}
