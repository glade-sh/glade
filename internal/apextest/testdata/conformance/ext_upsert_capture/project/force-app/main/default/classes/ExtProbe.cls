public class ExtProbe {
    static Integer n = 0;
    static String salt = String.valueOf(Math.abs(Crypto.getRandomInteger()));
    static String ex(Exception e) { return e.getTypeName() + '|' + e.getMessage(); }
    static String errs(List<Database.Error> es) { return es[0].getStatusCode() + '|' + es[0].getMessage() + '|' + es[0].getFields(); }
    static String idk(Id i, Id baseId) { return i == baseId ? 'base' : (i == null ? 'null' : 'new'); }
    static String state(String ext) {
        List<Ext_Item__c> l = [SELECT Id, Name, Text__c FROM Ext_Item__c WHERE Ext__c = :ext WITH SYSTEM_MODE];
        return 'n=' + l.size() + (l.isEmpty() ? '' : ' name=' + l[0].Name + ' text=' + l[0].Text__c);
    }
    static Ext_Item__c mk(String kind, String ext, Id baseId) {
        if (kind == 'upd') { return new Ext_Item__c(Name = 'changed', Ext__c = ext, Text__c = 'y'); }
        if (kind == 'ins') { return new Ext_Item__c(Name = 'fresh', Ext__c = ext + 'n', Text__c = 'y'); }
        if (kind == 'ctl') { return new Ext_Item__c(Name = 'changed', Ext__c = ext); }
        return new Ext_Item__c(Id = baseId, Name = 'changed', Ext__c = ext, Text__c = 'y');
    }
    public static String invalidSelector() {
        Schema.SObjectField selector = Ext_Item__c.SObjectType.getDescribe().fields.getMap().get('Text__c');
        try {
            Database.upsert(new List<Ext_Item__c>{new Ext_Item__c(Name = 'invalid selector')}, selector, true, AccessLevel.USER_MODE);
            return 'no exception';
        } catch (Exception e) {
            return ex(e);
        }
    }
    public static List<String> run() {
        List<String> out = new List<String>();
        for (String kind : new List<String>{'upd', 'ins', 'ctl', 'updId'}) {
            for (String op : new List<String>{'stmt', 'dbDefault', 'dbFalse', 'dbUser', 'dbFalseUser', 'stmtUser'}) {
                n++;
                String ext = 'e' + salt + '_' + n;
                Ext_Item__c base = new Ext_Item__c(Name = 'base', Ext__c = ext);
                Database.insert(base, AccessLevel.SYSTEM_MODE);
                String key = op + '_' + kind;
                try {
                    Ext_Item__c r = mk(kind, ext, base.Id);
                    if (op == 'stmt') { upsert r Ext_Item__c.Ext__c; out.add(key + '=ok id=' + idk(r.Id, base.Id)); }
                    else if (op == 'stmtUser') { upsert as user r Ext_Item__c.Ext__c; out.add(key + '=ok id=' + idk(r.Id, base.Id)); }
                    else {
                        Database.UpsertResult[] u;
                        if (op == 'dbDefault') { u = Database.upsert(new List<Ext_Item__c>{r}, Ext_Item__c.Ext__c); }
                        else if (op == 'dbFalse') { u = Database.upsert(new List<Ext_Item__c>{r}, Ext_Item__c.Ext__c, false); }
                        else if (op == 'dbUser') { u = Database.upsert(new List<Ext_Item__c>{r}, Ext_Item__c.Ext__c, true, AccessLevel.USER_MODE); }
                        else { u = Database.upsert(new List<Ext_Item__c>{r}, Ext_Item__c.Ext__c, false, AccessLevel.USER_MODE); }
                        out.add(key + '=' + (u[0].isSuccess() ? 'ok created=' + u[0].isCreated() + ' id=' + idk(u[0].getId(), base.Id) : 'rowErr ' + errs(u[0].getErrors())));
                    }
                } catch (Exception e) { out.add(key + '=EX ' + ex(e)); }
                out.add(key + '.state=' + state(ext) + ' | newExt ' + state(ext + 'n'));
            }
        }
        return out;
    }
}
