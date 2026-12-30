public class BsLog {
    public static String events = ''; public static Integer runs = 0;
    static String errs(List<Database.Error> l) { List<String> r = new List<String>(); for (Database.Error e : l) r.add(e.getStatusCode() + ' ' + e.getMessage() + ' ' + e.getFields()); return String.join(r, ' & '); }
    // how: ins, upd, ups (by key), upi (by Id); modes: one letter for each row, g good, b refused, f refused with a field error
    public static String run(String how, String modes, String call) {
        List<BsRow__c> rows = new List<BsRow__c>(); Boolean stored = how != 'ins';
        for (Integer i = 0; i < modes.length(); i++) rows.add(new BsRow__c(Name = 'r' + i, Key__c = 'k' + i, Mode__c = 'good'));
        if (stored) insert (how == 'ups' || how == 'upi') && rows.size() > 1 ? new List<BsRow__c>{ rows[0], rows[1] } : rows;
        if (how == 'ups') { List<BsRow__c> n = new List<BsRow__c>(); for (BsRow__c r : rows) n.add(new BsRow__c(Name = r.Name, Key__c = r.Key__c)); rows = n; }
        for (Integer i = 0; i < modes.length(); i++) { String m = modes.substring(i, i + 1); rows[i].Mode__c = m == 'b' ? 'bad' : m == 'f' ? 'badf' : 'good2'; }
        events = ''; runs = 0; List<String> out = new List<String>();
        Integer q = Limits.getQueries(), s = Limits.getDmlStatements(), w = Limits.getDmlRows();
        try {
            if (call == 'statement') { if (how == 'ins') insert rows; else if (how == 'upd') update rows; else if (how == 'ups') upsert rows Key__c; else upsert rows; out.add('done'); }
            else if (call == 'single') { Database.SaveResult r = how == 'ins' ? Database.insert(rows[0], false) : Database.update(rows[0], false); out.add(r.isSuccess() ? 'ok' : 'id=' + (r.getId() != null) + ' ' + errs(r.getErrors())); }
            else {
                Boolean all = call == 'all';
                if (how == 'ins' || how == 'upd') for (Database.SaveResult r : how == 'ins' ? Database.insert(rows, all) : Database.update(rows, all)) out.add(r.isSuccess() ? 'ok' : 'id=' + (r.getId() != null) + ' ' + errs(r.getErrors()));
                else for (Database.UpsertResult r : how == 'ups' ? Database.upsert(rows, BsRow__c.Key__c, all) : Database.upsert(rows, all)) out.add(r.isSuccess() ? 'ok' : 'id=' + (r.getId() != null) + ' ' + errs(r.getErrors()));
            }
        } catch (DmlException e) {
            List<String> l = new List<String>(); for (Integer i = 0; i < e.getNumDml(); i++) l.add(e.getDmlIndex(i) + ' id=' + (e.getDmlId(i) != null) + ' ' + e.getDmlType(i) + ' ' + e.getDmlMessage(i) + ' ' + e.getDmlFieldNames(i));
            out.add('DmlException ' + e.getMessage() + ' {' + String.join(l, ' & ') + '}');
        } catch (Exception e) { out.add(e.getTypeName() + ' ' + e.getMessage()); }
        String lim = 'queries ' + (Limits.getQueries() - q) + ' statements ' + (Limits.getDmlStatements() - s) + ' rows ' + (Limits.getDmlRows() - w);
        List<String> left = new List<String>(); for (BsRow__c r : [SELECT Name, Mode__c, Seen__c FROM BsRow__c ORDER BY Name]) left.add(r.Name + ' ' + r.Mode__c + ' ' + r.Seen__c);
        return how + ' ' + modes + ' ' + call + ': [' + String.join(out, ' | ') + '] ' + lim + ' triggers' + events + ' static ' + runs + ' stored [' + String.join(left, ', ') + ']';
    }
}
