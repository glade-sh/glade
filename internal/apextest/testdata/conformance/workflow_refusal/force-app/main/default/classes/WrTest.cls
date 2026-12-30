@IsTest
private class WrTest {
    static SObject make(String o, String name, String note) { SObject r = (SObject) Type.forName(o).newInstance(); r.put('Name', name); r.put('Note__c', note); return r; }
    static void go(String o, String op, String veto, List<String> names, Boolean atomic) {
        List<SObject> l = (List<SObject>) Type.forName('List<' + o + '>').newInstance();
        for (String n : names) l.add(make(o, n, 'older'));
        if (op == 'update') insert l; else if (op == 'upsert') { SObject last = l[l.size() - 1]; insert last; }
        for (SObject r : l) r.put('Note__c', 'current');
        String got = ''; WrLog.veto = veto; WrLog.active = true;
        try {
            if (op == 'upsert') { for (Database.UpsertResult r : Database.upsert(l, atomic)) got += (r.isSuccess() ? '+' : '[' + r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage() + ' errors ' + r.getErrors().size() + ']') + (r.getId() == null ? 'null ' : 'id '); }
            else { List<Database.SaveResult> s = op == 'insert' ? Database.insert(l, atomic) : Database.update(l, atomic); for (Database.SaveResult r : s) got += (r.isSuccess() ? '+' : '[' + r.getErrors()[0].getStatusCode().name() + ' ' + r.getErrors()[0].getMessage() + ' errors ' + r.getErrors().size() + ']') + (r.getId() == null ? 'null ' : 'id '); }
        } catch (DmlException e) { got = 'caught ' + e.getNumDml() + ':'; for (Integer i = 0; i < e.getNumDml(); i++) got += ' ' + e.getDmlIndex(i) + (e.getDmlId(i) == null ? ' null ' : ' id ') + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i); }
        WrLog.active = false;
        List<String> kept = new List<String>();
        for (SObject r : l) kept.add(r.get('Name') + (r.Id == null ? ' null' : ' id'));
        List<String> stored = new List<String>();
        for (SObject r : Database.query('SELECT Name, Note__c, Fired__c, Score__c FROM ' + o + ' ORDER BY Name')) stored.add(r.get('Name') + ':' + r.get('Note__c') + '/' + r.get('Fired__c') + '/' + r.get('Score__c'));
        System.assert(false, 'OBS ' + String.join(WrLog.log, ' ') + ' result=' + got + ' input ' + String.join(kept, ',') + ' stored ' + String.join(stored, ' ') + ' marks=' + [SELECT COUNT() FROM WrMark__c] + ' statements=' + Limits.getDmlStatements() + '/' + Limits.getDmlRows());
    }
    @IsTest static void t_update_after_1partial() { go('WrT__c', 'update', 'after', new List<String>{ 'bad' }, false); }
    @IsTest static void t_update_after_1atomic() { go('WrT__c', 'update', 'after', new List<String>{ 'bad' }, true); }
    @IsTest static void t_update_after_2partial() { go('WrT__c', 'update', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void t_update_after_2atomic() { go('WrT__c', 'update', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void t_update_before_1partial() { go('WrT__c', 'update', 'before', new List<String>{ 'bad' }, false); }
    @IsTest static void t_update_before_1atomic() { go('WrT__c', 'update', 'before', new List<String>{ 'bad' }, true); }
    @IsTest static void t_update_before_2partial() { go('WrT__c', 'update', 'before', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void t_update_before_2atomic() { go('WrT__c', 'update', 'before', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void t_insert_after_1partial() { go('WrT__c', 'insert', 'after', new List<String>{ 'bad' }, false); }
    @IsTest static void t_insert_after_1atomic() { go('WrT__c', 'insert', 'after', new List<String>{ 'bad' }, true); }
    @IsTest static void t_insert_after_2partial() { go('WrT__c', 'insert', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void t_insert_after_2atomic() { go('WrT__c', 'insert', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void t_upsert_after_2partial() { go('WrT__c', 'upsert', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void t_upsert_after_2atomic() { go('WrT__c', 'upsert', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void s_update_after_1partial() { go('WrS__c', 'update', 'after', new List<String>{ 'bad' }, false); }
    @IsTest static void s_update_after_1atomic() { go('WrS__c', 'update', 'after', new List<String>{ 'bad' }, true); }
    @IsTest static void s_update_after_2partial() { go('WrS__c', 'update', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void s_update_after_2atomic() { go('WrS__c', 'update', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void s_update_before_1partial() { go('WrS__c', 'update', 'before', new List<String>{ 'bad' }, false); }
    @IsTest static void s_update_before_1atomic() { go('WrS__c', 'update', 'before', new List<String>{ 'bad' }, true); }
    @IsTest static void s_update_before_2partial() { go('WrS__c', 'update', 'before', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void s_update_before_2atomic() { go('WrS__c', 'update', 'before', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void s_insert_after_1partial() { go('WrS__c', 'insert', 'after', new List<String>{ 'bad' }, false); }
    @IsTest static void s_insert_after_1atomic() { go('WrS__c', 'insert', 'after', new List<String>{ 'bad' }, true); }
    @IsTest static void s_insert_after_2partial() { go('WrS__c', 'insert', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void s_insert_after_2atomic() { go('WrS__c', 'insert', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void s_upsert_after_2partial() { go('WrS__c', 'upsert', 'after', new List<String>{ 'bad', 'good' }, false); }
    @IsTest static void s_upsert_after_2atomic() { go('WrS__c', 'upsert', 'after', new List<String>{ 'bad', 'good' }, true); }
    @IsTest static void t_steps3_partial() { go('WrT__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'good' }, false); }
    @IsTest static void t_steps3_atomic() { go('WrT__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'good' }, true); }
    @IsTest static void t_steps5_partial() { go('WrT__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'bad3', 'bad4', 'good' }, false); }
    @IsTest static void t_steps5_atomic() { go('WrT__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'bad3', 'bad4', 'good' }, true); }
    @IsTest static void s_steps3_partial() { go('WrS__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'good' }, false); }
    @IsTest static void s_steps3_atomic() { go('WrS__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'good' }, true); }
    @IsTest static void s_steps5_partial() { go('WrS__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'bad3', 'bad4', 'good' }, false); }
    @IsTest static void s_steps5_atomic() { go('WrS__c', 'update', 'steps', new List<String>{ 'bad1', 'bad2', 'bad3', 'bad4', 'good' }, true); }
    @IsTest static void control() { SObject r = make('WrS__c', 'x', 'current'); insert r; System.assertEquals(true, [SELECT Fired__c FROM WrS__c].Fired__c); }
}
