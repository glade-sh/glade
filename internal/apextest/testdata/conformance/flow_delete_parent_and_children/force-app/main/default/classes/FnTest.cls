@IsTest
private class FnTest {
    static List<String> out = new List<String>();
    static String limitsNow() { return Limits.getQueries() + '/' + Limits.getDmlStatements() + '/' + Limits.getDmlRows(); }
    static Integer q0; static Integer s0; static Integer r0;
    static void mark() { q0 = Limits.getQueries(); s0 = Limits.getDmlStatements(); r0 = Limits.getDmlRows(); }
    static String used() { return 'queries=' + (Limits.getQueries() - q0) + ' statements=' + (Limits.getDmlStatements() - s0) + ' rows=' + (Limits.getDmlRows() - r0); }
    static String note(Map<String, Integer> m) { List<String> l = new List<String>(); for (String k : m.keySet()) l.add(k + ' x' + m.get(k)); return String.join(l, ' ; '); }
    static void put(Map<String, Integer> m, String k) { m.put(k, (m.containsKey(k) ? m.get(k) : 0) + 1); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' ' + e.getMessage() + ' ' + e.getFields(); }

    static void go(String obj, String order, Boolean atomic) {
        SObject p = (SObject) Type.forName(obj).newInstance(); p.put('Name', 'p'); insert p;
        Integer many = order == 'many' ? 200 : 2; List<SObject> kids = (List<SObject>) Type.forName('List<' + obj + '>').newInstance();
        for (Integer i = 1; i <= many; i++) { SObject c = (SObject) Type.forName(obj).newInstance(); c.put('Name', 'c' + i); c.put('Parent__c', p.Id); kids.add(c); } insert kids;
        List<SObject> l = (List<SObject>) Type.forName('List<' + obj + '>').newInstance();
        if (order == 'p12') { l.add(p); l.addAll(kids); } else if (order == '1p2') { l.add(kids[0]); l.add(p); l.add(kids[1]); } else if (order == 'p') l.add(p); else { l.addAll(kids); l.add(p); }
        Map<String, Integer> res = new Map<String, Integer>(); mark();
        try { List<Database.DeleteResult> rs = Database.delete(l, atomic); for (Integer i = 0; i < rs.size(); i++) put(res, (String.valueOf(l[i].get('Name')) == 'p' ? 'p' : 'child') + ' ' + (rs[i].isSuccess() ? 'ok' : err(rs[i].getErrors()[0]))); }
        catch (DmlException e) { List<String> x = new List<String>(); for (Integer i = 0; i < e.getNumDml(); i++) x.add('index ' + e.getDmlIndex(i) + ' (' + l[e.getDmlIndex(i)].get('Name') + ') ' + e.getDmlType(i).name() + ' ' + e.getDmlMessage(i)); put(res, 'caught ' + String.join(x, ' & ')); }
        String use = used(); List<String> left = new List<String>(); Integer orphans = 0; for (SObject s : Database.query('SELECT Name, Parent__c FROM ' + obj + ' ORDER BY Name LIMIT 5')) left.add((String) s.get('Name') + (s.get('Parent__c') == null ? '' : '>p'));
        System.assert(false, 'OBS [' + note(res) + '] left ' + Database.countQuery('SELECT COUNT() FROM ' + obj) + ' ' + String.join(left, ',') + ' ' + use + ' triggers ' + String.join(FnState.log, ','));
    }
    @IsTest static void fn_p12_partial () { go('FnNode__c', 'p12', false); }
    @IsTest static void fn_p12_atomic () { go('FnNode__c', 'p12', true); }
    @IsTest static void fn_c12p_partial () { go('FnNode__c', '12p', false); }
    @IsTest static void fn_c12p_atomic () { go('FnNode__c', '12p', true); }
    @IsTest static void fn_c1p2_partial () { go('FnNode__c', '1p2', false); }
    @IsTest static void fn_c1p2_atomic () { go('FnNode__c', '1p2', true); }
    @IsTest static void fn_many_partial () { go('FnNode__c', 'many', false); }
    @IsTest static void fn_many_atomic () { go('FnNode__c', 'many', true); }
    @IsTest static void fn_p_partial () { go('FnNode__c', 'p', false); }
    @IsTest static void fn_p_atomic () { go('FnNode__c', 'p', true); }
    @IsTest static void fr_c12p_partial () { go('FrNode__c', '12p', false); }
    @IsTest static void fr_c12p_atomic () { go('FrNode__c', '12p', true); }
    @IsTest static void fr_p12_partial () { go('FrNode__c', 'p12', false); }
    @IsTest static void fr_p12_atomic () { go('FrNode__c', 'p12', true); }
    @IsTest static void fr_c1p2_partial () { go('FrNode__c', '1p2', false); }
    @IsTest static void fr_c1p2_atomic () { go('FrNode__c', '1p2', true); }
    @IsTest static void fr_many_partial () { go('FrNode__c', 'many', false); }
    @IsTest static void fr_many_atomic () { go('FrNode__c', 'many', true); }
    @IsTest static void fr_p_partial () { go('FrNode__c', 'p', false); }
    @IsTest static void fr_p_atomic () { go('FrNode__c', 'p', true); }
    @IsTest static void fs_c12p_partial () { go('FsNode__c', '12p', false); }
    @IsTest static void fs_c12p_atomic () { go('FsNode__c', '12p', true); }
    @IsTest static void fs_p12_partial () { go('FsNode__c', 'p12', false); }
    @IsTest static void fs_p12_atomic () { go('FsNode__c', 'p12', true); }
    @IsTest static void fs_c1p2_partial () { go('FsNode__c', '1p2', false); }
    @IsTest static void fs_c1p2_atomic () { go('FsNode__c', '1p2', true); }
    @IsTest static void fs_many_partial () { go('FsNode__c', 'many', false); }
    @IsTest static void fs_many_atomic () { go('FsNode__c', 'many', true); }
    @IsTest static void fs_p_partial () { go('FsNode__c', 'p', false); }
    @IsTest static void fs_p_atomic () { go('FsNode__c', 'p', true); }
}
