public with sharing class ShMoreSee {
    public static Map<String, String> no = new Map<String, String>();
    static Set<Id> ask(String o, String how, List<Id> ids) {
        try {
            String q = 'SELECT Id FROM ' + o + ' WHERE Id IN :ids'; List<SObject> rows;
            if (how == 's') rows = Database.query(q, AccessLevel.SYSTEM_MODE); else if (how == 'u') rows = Database.query(q, AccessLevel.USER_MODE); else if (how == 'e') rows = Database.query(q + ' WITH SECURITY_ENFORCED'); else rows = Database.query(q);
            return new Map<Id, SObject>(rows).keySet();
        } catch (Exception e) { no.put(how + ' ' + o, e.getTypeName() + ' ' + e.getMessage().left(120)); return new Set<Id>(); }
    }
    public static Map<String, Set<Id>> hits(Map<String, List<Id>> recs) {
        Map<String, Set<Id>> m = new Map<String, Set<Id>>{ 's' => new Set<Id>(), 'u' => new Set<Id>(), 'e' => new Set<Id>(), 'd' => new Set<Id>() };
        for (String o : recs.keySet()) for (String how : m.keySet()) m.get(how).addAll(ask(o, how, recs.get(o)));
        return m;
    }
    public static Set<Id> edits(Map<String, List<Id>> recs) {
        Set<Id> ok = new Set<Id>();
        for (String o : recs.keySet()) { if (recs.get(o).isEmpty()) continue; List<SObject> l = new List<SObject>(); for (Id i : recs.get(o)) l.add(i.getSobjectType().newSObject(i)); for (Database.SaveResult r : Database.update(l, false, AccessLevel.USER_MODE)) if (r.isSuccess()) ok.add(r.getId()); }
        return ok;
    }
}
