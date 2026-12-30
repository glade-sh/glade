public class FqRun {
    static List<FqSrc__c> make(String mode, Integer n, Boolean same) {
        List<FqSrc__c> l = new List<FqSrc__c>(); List<FqKid__c> k = new List<FqKid__c>();
        for (Integer i = 0; i < n; i++) { String s = 's' + String.valueOf(1000 + (same ? 0 : i)).substring(1); l.add(new FqSrc__c(Name = s, Mode__c = mode, Note__c = 'none' + i)); if (!same || i == 0) for (Integer j = 0; j < 7; j++) k.add(new FqKid__c(Name = s + '-' + j, Key__c = s, Kind__c = j < 5 ? 'x' : 'y', Amt__c = j)); }
        for (Integer j = 0; j < 10; j++) k.add(new FqKid__c(Name = 'z' + j, Key__c = 'zz', Kind__c = 'z', Amt__c = j)); insert k; return l;
    }
    public static String go(String kind, String mode, Integer n, Boolean same, Boolean atomic) {
        List<FqSrc__c> l = make(mode, n, same); if (kind == 'Before' || kind == 'Delete') insert l; List<String> keys = new List<String>(); for (FqSrc__c s : l) keys.add(s.Name); FqAct.log.clear(); Integer ok = 0; String bad = '';
        Integer q = Limits.getQueries(), y = Limits.getQueryRows(), a = Limits.getAggregateQueries(), s = Limits.getDmlStatements(), w = Limits.getDmlRows();
        if (kind == 'After') { for (Database.SaveResult x : Database.insert(l, atomic)) if (x.isSuccess()) ok++; else bad = x.getErrors()[0].getMessage(); }
        if (kind == 'Before') { for (Database.SaveResult x : Database.update(l, atomic)) if (x.isSuccess()) ok++; else bad = x.getErrors()[0].getMessage(); }
        if (kind == 'Delete') { for (Database.DeleteResult x : Database.delete(l, atomic)) if (x.isSuccess()) ok++; else bad = x.getErrors()[0].getMessage(); }
        if (kind == 'Start') for (String k : keys) { Flow.Interview.createInterview(mode, new Map<String, Object>{ 'key' => k }).start(); ok++; }
        if (kind == 'Bulk') { FqBulk.run(mode, keys); ok = n; }
        String o = 'queries=' + (Limits.getQueries() - q) + ' queryRows=' + (Limits.getQueryRows() - y) + ' aggregate=' + (Limits.getAggregateQueries() - a) + ' statements=' + (Limits.getDmlStatements() - s) + ' rows=' + (Limits.getDmlRows() - w);
        String seen = ''; if (kind == 'Before') { Integer c = 0; for (FqSrc__c x : [SELECT Note__c, Cnt__c FROM FqSrc__c]) c += x.Cnt__c != null ? x.Cnt__c.intValue() : x.Note__c.startsWith('s') ? 1 : 0; seen = ' found ' + c; }
        return o + ' ok=' + ok + (bad == '' ? '' : ' error ' + bad) + seen + ' [' + String.join(FqAct.log, ' ; ') + '] kids left ' + [SELECT COUNT() FROM FqKid__c] + ' marked ' + [SELECT COUNT() FROM FqKid__c WHERE Note__c != null];
    }
}
