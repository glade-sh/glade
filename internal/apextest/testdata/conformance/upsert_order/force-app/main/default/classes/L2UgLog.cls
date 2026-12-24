public class L2UgLog {
    public static System.Savepoint made;
    public static List<L2Row__c> nested;
    public static String nestedHow;
    static String say(Exception e) { return L2UgTest.clean(e.getTypeName() + ' ' + e.getMessage()); }
    // More modes of a row, each named by what its trigger does.
    public static void act(Boolean isBefore, L2Row__c r) {
        String m = r.Mode__c;
        if (L2UfLog.off || m == null) return;
        if (m == (isBefore ? 'asb' : 'asa')) System.assert(false, 'asserted');
        if (isBefore && m == 'svm') { made = Database.setSavepoint(); L2UfLog.events.add('made'); }
        if (isBefore && m == 'svr') try { Database.rollback(made); L2UfLog.events.add('rolled back'); } catch (Exception e) { L2UfLog.events.add(say(e)); }
        if (isBefore && m == 'svi') { System.Savepoint s = Database.setSavepoint(); insert new L2Mark__c(Name = 'i'); Database.rollback(s); L2UfLog.events.add('inside ' + [SELECT COUNT() FROM L2Mark__c]); }
        if (isBefore && m == 'late') { if (!refused) r.addError('refused late'); refused = true; }
        if (m == 'svb') { if (isBefore) made = Database.setSavepoint(); else back(made); }
        if (!isBefore && (m == 'svn' || m == 'svo')) {
            made = Database.setSavepoint(); L2UfLog.off = true; insert new L2Mark__c(Name = 'o'); L2UfLog.off = false;
            L2Row__c within = new L2Row__c(Name = 'inner', Parent__c = r.Parent__c, Amount__c = 5, Mode__c = 'svr');
            if (m == 'svn') upsert new List<L2Row__c>{within}; else insert within;
            L2UfLog.events.add('marks ' + [SELECT COUNT() FROM L2Mark__c] + ' rows ' + [SELECT COUNT() FROM L2Row__c]);
        }
        if (nested == null || m != 'va' && m != 'vt' || isBefore) return;
        List<L2Row__c> l = nested; nested = null;
        Integer st = Limits.getDmlStatements(), dr = Limits.getDmlRows();
        if (m == 'vt') { upsert l; return; }
        List<String> s = new List<String>();
        try {
            if (nestedHow == 'statement') upsert l;
            else for (Database.UpsertResult u : nestedHow == 'all ext' ? Database.upsert(l, L2Row__c.Ext__c, true) : Database.upsert(l, nestedHow == 'all')) s.add(u.isSuccess() ? 'ok' + (u.isCreated() ? ' new' : '') : '' + u.getErrors()[0].getStatusCode());
        } catch (DmlException e) { s.add(say(e)); for (Integer x = 0; x < e.getNumDml(); x++) s.add(e.getDmlIndex(x) + ' ' + e.getDmlStatusCode(x)); }
        String ids = '';
        for (L2Row__c n : l) ids += n.Id == null ? '-' : 'i';
        L2UfLog.events.add('nested ' + String.join(s, ' ') + ' ids ' + ids + ' limits ' + (Limits.getDmlStatements() - st) + '/' + (Limits.getDmlRows() - dr) + ' rows ' + [SELECT COUNT() FROM L2Row__c]);
    }
    public static Boolean refused = false;
    public static void back(System.Savepoint s) { try { Database.rollback(s); L2UfLog.events.add('rolled back'); } catch (Exception e) { L2UfLog.events.add(say(e)); } }
    public static void parent(Boolean isBefore, List<L2Parent__c> rows) {
        if (L2UfLog.off) return;
        for (L2Parent__c p : rows) {
            if (isBefore && p.Name == 'pe') p.addError('parent refused');
            if (!isBefore && p.Name == 'px') throw new L2UfLog.BoomException('parent boom');
        }
    }
}
