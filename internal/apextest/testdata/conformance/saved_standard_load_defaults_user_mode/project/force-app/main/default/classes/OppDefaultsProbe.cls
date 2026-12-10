public class OppDefaultsProbe {
    static String err(Exception e) { return e.getTypeName() + ':' + e.getMessage().left(160); }
    static SObject make(String tn) {
        SObject d = Schema.getGlobalDescribe().get(tn).newSObject(null, true);
        if (tn == 'Opportunity') { d.put('Name', 'dflt'); d.put('StageName', 'Prospecting'); d.put('CloseDate', Date.today()); }
        if (tn == 'Case') { d.put('Origin', 'Web'); }
        if (tn == 'Account') { d.put('Name', 'dflt'); }
        return d;
    }
    public static Map<String,Object> observe() {
        Map<String,Object> o = new Map<String,Object>();
        for (String tn : new List<String>{'Account', 'Opportunity', 'Case'}) {
            try { Database.insert(new List<SObject>{ make(tn) }, AccessLevel.USER_MODE); o.put(tn + '_userAll', 'ok'); } catch (Exception e) { o.put(tn + '_userAll', err(e)); }
            try {
                List<Database.SaveResult> r = Database.insert(new List<SObject>{ make(tn) }, false, AccessLevel.USER_MODE);
                o.put(tn + '_userPartial', r[0].isSuccess() ? 'ok' : r[0].getErrors()[0].getMessage().left(160) + '|' + r[0].getErrors()[0].getFields());
            } catch (Exception e) { o.put(tn + '_userPartial', err(e)); }
            try { SObject s = make(tn); insert as user s; o.put(tn + '_stmtUser', 'ok'); } catch (Exception e) { o.put(tn + '_stmtUser', err(e)); }
            try { SObject s = make(tn); insert s; o.put(tn + '_stmt', 'ok'); } catch (Exception e) { o.put(tn + '_stmt', err(e)); }
            try { Database.insert(new List<SObject>{ make(tn) }, AccessLevel.SYSTEM_MODE); o.put(tn + '_system', 'ok'); } catch (Exception e) { o.put(tn + '_system', err(e)); }
        }
        return o;
    }
}
