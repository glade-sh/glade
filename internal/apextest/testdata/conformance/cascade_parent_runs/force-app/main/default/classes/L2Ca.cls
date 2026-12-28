public class L2Ca {
    static Boolean off = true;
    static List<String> events = new List<String>();
    static List<String> out = new List<String>();
    static final Map<String, String> TO_P = new Map<String, String>{'B' => 'F3__c', 'M' => 'F9__c', 'Y' => 'F1__c', 'E' => 'F5__c'};
    public static void run(String kind, List<SObject> old, List<SObject> now) {
        if (off) return;
        List<String> s = new List<String>();
        for (Integer i = 0; i < now.size(); i++) { String t = (String) now[i].get('Name'); for (String k : TO_P.keySet()) if (old[i].get('S' + k + '__c') != now[i].get('S' + k + '__c')) t += ' ' + k + old[i].get('S' + k + '__c') + '>' + now[i].get('S' + k + '__c'); s.add(t); }
        events.add(kind + '[' + String.join(s, ', ') + ']');
    }
    static void step(String name, String how, List<SObject> l) {
        events.clear(); off = false; String r = '';
        try { if (how == 'delete') delete l; else undelete l; } catch (DmlException e) { r = ' ! ' + e.getDmlMessage(0); }
        off = true; out.add(name + ' ' + how + ': ' + String.join(events, ' ') + r);
    }
    // The child rows are inserted in the order of kinds, "<kind><parent><other>".
    public static void go(List<String> rows) {
        System.runAs(new User(Id = UserInfo.getUserId())) { insert new PermissionSetAssignment(AssigneeId = UserInfo.getUserId(), PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Ca'].Id); }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            List<L2CaP__c> p = new List<L2CaP__c>{new L2CaP__c(Name = 'p0'), new L2CaP__c(Name = 'p1')}; insert p;
            List<L2CaO__c> o = new List<L2CaO__c>{new L2CaO__c(Name = 'o0'), new L2CaO__c(Name = 'o1')}; insert o;
            Integer n = 1;
            for (String x : rows) { String k = x.left(1); SObject r = (SObject) Type.forName('L2Ca' + k + '__c').newInstance(); r.put('Name', x); r.put(TO_P.get(k), p[Integer.valueOf(x.substring(1, 2))].Id); r.put('Other__c', o[Integer.valueOf(x.substring(2, 3))].Id); r.put('Amount__c', n++); insert r; }
            step('p0', 'delete', new List<SObject>{new L2CaP__c(Id = p[0].Id)}); step('p0', 'undelete', new List<SObject>{new L2CaP__c(Id = p[0].Id)});
            step('o0', 'delete', new List<SObject>{new L2CaO__c(Id = o[0].Id)}); step('o0', 'undelete', new List<SObject>{new L2CaO__c(Id = o[0].Id)});
            step('p1p0', 'delete', new List<SObject>{new L2CaP__c(Id = p[1].Id), new L2CaP__c(Id = p[0].Id)}); step('p1p0', 'undelete', new List<SObject>{new L2CaP__c(Id = p[1].Id), new L2CaP__c(Id = p[0].Id)});
            step('o1o0', 'delete', new List<SObject>{new L2CaO__c(Id = o[1].Id), new L2CaO__c(Id = o[0].Id)}); step('o1o0', 'undelete', new List<SObject>{new L2CaO__c(Id = o[1].Id), new L2CaO__c(Id = o[0].Id)});
        }
        System.assert(false, '\n' + String.join(out, '\n'));
    }
    public static void about() {
        List<String> s = new List<String>();
        for (Schema.SObjectType t : new List<Schema.SObjectType>{L2CaP__c.SObjectType, L2CaO__c.SObjectType}) { String x = ''; for (Schema.ChildRelationship r : t.getDescribe().getChildRelationships()) if (('' + r.getChildSObject()).startsWith('L2Ca')) x += ' ' + r.getChildSObject() + '.' + r.getRelationshipName(); s.add(t + ':' + x); }
        for (String k : TO_P.keySet()) s.add(k + ' ' + Type.forName('L2Ca' + k + '__c').newInstance().toString().left(8) + ' ' + ((SObject) Type.forName('L2Ca' + k + '__c').newInstance()).getSObjectType().getDescribe().getKeyPrefix());
        System.assert(false, '\n' + String.join(s, '\n'));
    }
}
