@IsTest private class WmTest {
    // kinds: the letter of each row in turn. w: the workflow only, m: the workflow and a flow that creates a mark, o: the workflow and a flow that writes the row, n: neither.
    static void go(String kinds, Integer n, String op, Boolean atomic) {
        List<WmRow__c> l = new List<WmRow__c>(); for (Integer i = 0; i < n; i++) l.add(new WmRow__c(Name = 'r' + i, Kind__c = kinds.substring(Math.mod(i, kinds.length()), Math.mod(i, kinds.length()) + 1), Tag__c = 'i', Num__c = i + 1));
        if (op == 'update') { List<String> k = new List<String>(); for (WmRow__c r : l) { k.add(r.Kind__c); r.Kind__c = 'n'; } insert l; for (Integer i = 0; i < n; i++) { l[i].Kind__c = k[i]; l[i].Tag__c = 'u'; } }
        WmLog.l.clear(); Integer q = Limits.getQueries(), s = Limits.getDmlStatements(), d = Limits.getDmlRows(), qr = Limits.getQueryRows(); Integer ok = 0; String e = '';
        try { if (op == 'insert') { for (Database.SaveResult r : Database.insert(l, atomic)) if (r.isSuccess()) ok++; else e = r.getErrors()[0].getMessage(); } else if (op == 'update') { for (Database.SaveResult r : Database.update(l, atomic)) if (r.isSuccess()) ok++; else e = r.getErrors()[0].getMessage(); } else { for (Database.UpsertResult r : Database.upsert(l, atomic)) if (r.isSuccess()) ok++; else e = r.getErrors()[0].getMessage(); } } catch (Exception x) { e = x.getTypeName() + ' ' + x.getMessage(); }
        String used = 'queries ' + (Limits.getQueries() - q) + ' statements ' + (Limits.getDmlStatements() - s) + ' rows ' + (Limits.getDmlRows() - d) + ' query rows ' + (Limits.getQueryRows() - qr);
        System.assert(false, 'OBS ok ' + ok + ' ' + e + ' | ' + String.join(WmLog.l, ' ') + ' | ' + used + ' | val ' + [SELECT count() FROM WmRow__c WHERE Val__c != null] + ' note ' + [SELECT count() FROM WmRow__c WHERE Note__c != null] + ' marks ' + [SELECT count() FROM WmMark__c]);
    }
    static void items(List<String> modes, Boolean atomic, Boolean nested) {
        List<WmItem__c> l = new List<WmItem__c>{ new WmItem__c(Name = 'lo'), new WmItem__c(Name = 'mid'), new WmItem__c(Name = 'hi') }; insert l; WmLog.l.clear(); if (nested) WmLog.mid = l[1].Id;
        for (Integer i = 0; i < 3; i++) l[i].Mode__c = modes[i]; String o = '';
        try { for (Database.SaveResult r : Database.update(new List<WmItem__c>{ l[1], l[2], l[0] }, atomic)) o += r.isSuccess() ? ' ok' : ' ' + r.getErrors()[0].getStatusCode() + ' {' + r.getErrors()[0].getMessage() + '}'; } catch (DmlException x) { o = ' caught ' + x.getDmlIndex(0) + ' ' + x.getDmlMessage(0); }
        String z = ''; for (WmItem__c i : [SELECT Name, Mode__c, Code__c FROM WmItem__c ORDER BY Name]) z += ' ' + i.Name + '=' + i.Mode__c + '/' + i.Code__c; String m = ''; for (WmMark__c i : [SELECT Name FROM WmMark__c ORDER BY Name]) m += ' ' + i.Name;
        System.assert(false, 'OBS mid, hi, lo:' + o + ' | ' + String.join(WmLog.l, ', ') + ' | stored' + z + ' | marks' + m);
    }
    @IsTest static void insert_w_3_atomic() { go('w', 3, 'insert', true); }
    @IsTest static void insert_w_3_partial() { go('w', 3, 'insert', false); }
    @IsTest static void insert_w_201_atomic() { go('w', 201, 'insert', true); }
    @IsTest static void insert_w_201_partial() { go('w', 201, 'insert', false); }
    @IsTest static void insert_m_3_atomic() { go('m', 3, 'insert', true); }
    @IsTest static void insert_m_3_partial() { go('m', 3, 'insert', false); }
    @IsTest static void insert_m_201_atomic() { go('m', 201, 'insert', true); }
    @IsTest static void insert_o_3_atomic() { go('o', 3, 'insert', true); }
    @IsTest static void insert_o_3_partial() { go('o', 3, 'insert', false); }
    @IsTest static void insert_o_201_atomic() { go('o', 201, 'insert', true); }
    @IsTest static void insert_wn_3_atomic() { go('wn', 3, 'insert', true); }
    @IsTest static void insert_wn_3_partial() { go('wn', 3, 'insert', false); }
    @IsTest static void insert_wn_201_atomic() { go('wn', 201, 'insert', true); }
    @IsTest static void insert_wn_201_partial() { go('wn', 201, 'insert', false); }
    @IsTest static void insert_mo_3_atomic() { go('mo', 3, 'insert', true); }
    @IsTest static void insert_mo_3_partial() { go('mo', 3, 'insert', false); }
    @IsTest static void insert_mo_201_atomic() { go('mo', 201, 'insert', true); }
    @IsTest static void insert_wmon_3_atomic() { go('wmon', 3, 'insert', true); }
    @IsTest static void insert_wmon_3_partial() { go('wmon', 3, 'insert', false); }
    @IsTest static void insert_wmon_201_atomic() { go('wmon', 201, 'insert', true); }
    @IsTest static void update_w_3_atomic() { go('w', 3, 'update', true); }
    @IsTest static void update_w_3_partial() { go('w', 3, 'update', false); }
    @IsTest static void update_w_201_atomic() { go('w', 201, 'update', true); }
    @IsTest static void update_w_201_partial() { go('w', 201, 'update', false); }
    @IsTest static void update_m_3_atomic() { go('m', 3, 'update', true); }
    @IsTest static void update_m_3_partial() { go('m', 3, 'update', false); }
    @IsTest static void update_m_201_atomic() { go('m', 201, 'update', true); }
    @IsTest static void update_o_3_atomic() { go('o', 3, 'update', true); }
    @IsTest static void update_o_3_partial() { go('o', 3, 'update', false); }
    @IsTest static void update_o_201_atomic() { go('o', 201, 'update', true); }
    @IsTest static void update_wn_3_atomic() { go('wn', 3, 'update', true); }
    @IsTest static void update_wn_3_partial() { go('wn', 3, 'update', false); }
    @IsTest static void update_wn_201_atomic() { go('wn', 201, 'update', true); }
    @IsTest static void update_wn_201_partial() { go('wn', 201, 'update', false); }
    @IsTest static void update_mo_3_atomic() { go('mo', 3, 'update', true); }
    @IsTest static void update_mo_3_partial() { go('mo', 3, 'update', false); }
    @IsTest static void update_mo_201_atomic() { go('mo', 201, 'update', true); }
    @IsTest static void update_wmon_3_atomic() { go('wmon', 3, 'update', true); }
    @IsTest static void update_wmon_3_partial() { go('wmon', 3, 'update', false); }
    @IsTest static void update_wmon_201_atomic() { go('wmon', 201, 'update', true); }
    @IsTest static void upsert_w_3_atomic() { go('w', 3, 'upsert', true); }
    @IsTest static void upsert_w_3_partial() { go('w', 3, 'upsert', false); }
    @IsTest static void upsert_w_201_atomic() { go('w', 201, 'upsert', true); }
    @IsTest static void upsert_w_201_partial() { go('w', 201, 'upsert', false); }
    @IsTest static void upsert_m_3_atomic() { go('m', 3, 'upsert', true); }
    @IsTest static void upsert_m_3_partial() { go('m', 3, 'upsert', false); }
    @IsTest static void upsert_m_201_atomic() { go('m', 201, 'upsert', true); }
    @IsTest static void insert_w_450_atomic() { go('w', 450, 'insert', true); }
    @IsTest static void update_w_450_atomic() { go('w', 450, 'update', true); }
    @IsTest static void update_w_1_atomic() { go('w', 1, 'update', true); }
    @IsTest static void update_m_1_atomic() { go('m', 1, 'update', true); }
    @IsTest static void item_take_claim_atomic() { items(new List<String>{ null, 'take', 'claim' }, true, false); }
    @IsTest static void item_take_claim_partial() { items(new List<String>{ null, 'take', 'claim' }, false, false); }
    @IsTest static void item_claim_take_atomic() { items(new List<String>{ null, 'claim', 'take' }, true, false); }
    @IsTest static void item_claim_take_partial() { items(new List<String>{ null, 'claim', 'take' }, false, false); }
    @IsTest static void item_log_claim_atomic() { items(new List<String>{ 'log', 'log', 'claim' }, true, false); }
    @IsTest static void item_log_claim_partial() { items(new List<String>{ 'log', 'log', 'claim' }, false, false); }
    @IsTest static void item_nested_atomic() { items(new List<String>{ null, null, 'claim' }, true, true); }
    @IsTest static void item_nested_partial() { items(new List<String>{ null, null, 'claim' }, false, true); }
}
