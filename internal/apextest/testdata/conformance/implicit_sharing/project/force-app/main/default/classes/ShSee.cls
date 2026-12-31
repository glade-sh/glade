public with sharing class ShSee {
    public static String refused; // from 67.0 Salesforce refuses WITH SECURITY_ENFORCED; the flag is then x
    static void ask(Map<String, Set<Id>> m, String how, List<Id> ids) {
        Set<Id> hit = new Set<Id>(); m.put(how, hit);
        for (String o : new List<String>{ 'Account', 'Contact', 'Case', 'Opportunity' }) {
            String q = 'SELECT Id FROM ' + o + ' WHERE Id IN :ids'; List<SObject> rows;
            if (how == 'sharing') rows = Database.query(q, AccessLevel.SYSTEM_MODE); else if (how == 'user') rows = Database.query(q, AccessLevel.USER_MODE); else { try { rows = Database.query(q + ' WITH SECURITY_ENFORCED'); } catch (QueryException e) { refused = e.getMessage(); rows = new List<SObject>(); } }
            for (SObject r : rows) hit.add(r.Id);
        }
    }
    public static Map<String, Set<Id>> hits(List<Id> ids) { Map<String, Set<Id>> m = new Map<String, Set<Id>>(); ask(m, 'sharing', ids); ask(m, 'user', ids); ask(m, 'enforced', ids); return m; }
}
