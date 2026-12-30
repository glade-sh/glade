@IsTest private class RqMany {
    // n rows under `parents` parents, a flow writes the row's own name to the parent: different values for the same parent
    static void go(Integer n, Integer parents, String op, Boolean whole) {
        List<RqP__c> ups = new List<RqP__c>(); for (Integer i = 0; i < parents; i++) ups.add(new RqP__c(Name = 'p' + (100 + i))); insert ups;
        List<RqC__c> rows = new List<RqC__c>(); for (Integer i = 0; i < n; i++) rows.add(new RqC__c(Name = 'n' + (1000 + i), Up__c = ups[Math.mod(i, parents)].Id, Amount__c = 1, Mode__c = op == 'update' ? null : 'note'));
        if (op == 'update') { insert rows; for (RqC__c r : rows) r.Mode__c = 'note'; }
        RqLog.active = true; Integer s = Limits.getDmlStatements(), w = Limits.getDmlRows(), q = Limits.getQueries(); Integer good = 0, bad = 0, first = -1, last = -1; Map<String, Integer> texts = new Map<String, Integer>();
        try { List<Database.SaveResult> l = op == 'update' ? Database.update(rows, whole) : Database.insert(rows, whole); for (Integer i = 0; i < l.size(); i++) if (l[i].isSuccess()) good++; else { bad++; if (first < 0) first = i; last = i; count(texts, l[i].getErrors()[0].getStatusCode() + ' ' + l[i].getErrors()[0].getMessage()); } }
        catch (DmlException e) { for (Integer i = 0; i < e.getNumDml(); i++) { bad++; if (first < 0) first = e.getDmlIndex(i); last = e.getDmlIndex(i); count(texts, 'caught ' + e.getDmlType(i) + ' ' + e.getDmlMessage(i)); } }
        catch (Exception e) { count(texts, e.getTypeName() + ' ' + e.getMessage()); }
        String used = 'statements ' + (Limits.getDmlStatements() - s) + ' rows ' + (Limits.getDmlRows() - w) + ' queries ' + (Limits.getQueries() - q);
        Integer turns = 0, kids = 0; for (String x : RqLog.log) if (x.startsWith('PB')) turns++; else if (x.startsWith('CB')) kids++;
        List<String> kept = new List<String>(); for (RqP__c p : [SELECT Name, Total__c, Note__c FROM RqP__c ORDER BY Name LIMIT 4]) kept.add(p.Name + ':' + p.Total__c + '/' + p.Note__c);
        List<String> t = new List<String>(); for (String k : texts.keySet()) t.add(texts.get(k) + ' x ' + k);
        System.assert(false, 'OBS ok ' + good + ' failed ' + bad + ' first ' + first + ' last ' + last + ' | ' + used + ' | before turns parent ' + turns + ' child ' + kids + ' | ' + String.join(kept, ' ') + ' | stored children ' + [SELECT COUNT() FROM RqC__c] + ' | ' + String.join(t, ' ; ').left(900) + ' | ' + String.join(RqLog.log, ' ').left(500) + ' ... ' + String.join(RqLog.log, ' ').right(500));
    }
    static void count(Map<String, Integer> m, String k) { k = k.replaceAll('[a-zA-Z0-9]{18}|a0[a-zA-Z0-9]{13}', '<id>'); m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    @IsTest static void n11_p1_insert_atomic() { go(11, 1, 'insert', true); }
    @IsTest static void n11_p1_insert_partial() { go(11, 1, 'insert', false); }
    @IsTest static void n12_p1_insert_atomic() { go(12, 1, 'insert', true); }
    @IsTest static void n12_p1_insert_partial() { go(12, 1, 'insert', false); }
    @IsTest static void n13_p1_insert_atomic() { go(13, 1, 'insert', true); }
    @IsTest static void n13_p1_insert_partial() { go(13, 1, 'insert', false); }
    @IsTest static void n14_p1_insert_atomic() { go(14, 1, 'insert', true); }
    @IsTest static void n14_p1_insert_partial() { go(14, 1, 'insert', false); }
    @IsTest static void n12_p2_insert_atomic() { go(12, 2, 'insert', true); }
    @IsTest static void n12_p2_insert_partial() { go(12, 2, 'insert', false); }
    @IsTest static void n13_p2_insert_atomic() { go(13, 2, 'insert', true); }
    @IsTest static void n13_p2_insert_partial() { go(13, 2, 'insert', false); }
    @IsTest static void n14_p2_insert_atomic() { go(14, 2, 'insert', true); }
    @IsTest static void n14_p2_insert_partial() { go(14, 2, 'insert', false); }
    @IsTest static void n200_p2_insert_atomic() { go(200, 2, 'insert', true); }
    @IsTest static void n200_p2_insert_partial() { go(200, 2, 'insert', false); }
    @IsTest static void n200_p2_update_atomic() { go(200, 2, 'update', true); }
    @IsTest static void n200_p2_update_partial() { go(200, 2, 'update', false); }
    @IsTest static void n200_p20_insert_atomic() { go(200, 20, 'insert', true); }
    @IsTest static void n200_p20_insert_partial() { go(200, 20, 'insert', false); }
    @IsTest static void n200_p20_update_atomic() { go(200, 20, 'update', true); }
    @IsTest static void n200_p20_update_partial() { go(200, 20, 'update', false); }
    @IsTest static void n200_p100_insert_atomic() { go(200, 100, 'insert', true); }
    @IsTest static void n200_p100_insert_partial() { go(200, 100, 'insert', false); }
    @IsTest static void n200_p100_update_atomic() { go(200, 100, 'update', true); }
    @IsTest static void n200_p100_update_partial() { go(200, 100, 'update', false); }
    @IsTest static void n200_p200_insert_atomic() { go(200, 200, 'insert', true); }
    @IsTest static void n200_p200_insert_partial() { go(200, 200, 'insert', false); }
    @IsTest static void n200_p200_update_atomic() { go(200, 200, 'update', true); }
    @IsTest static void n200_p200_update_partial() { go(200, 200, 'update', false); }
}
