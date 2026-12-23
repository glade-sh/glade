public class TieProbeKit {
    public static final List<String> V = new List<String>{'q','Q','r','R','s','S','sS','Ss'};
    public static Map<Id, String> tag = new Map<Id, String>();
    public static List<String> names(Integer n) {
        List<String> out = new List<String>();
        for (Integer i = 0; i < n; i++) out.add(V[Math.mod(i * 5 + 2, V.size())]);
        return out;
    }
    public static List<String> withNulls(Integer n) {
        List<String> out = names(n);
        out[1] = null; out[6] = null; out[9] = null;
        return out;
    }
    public static Set<Id> accounts(List<String> names) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < names.size(); i++) rows.add(new Account(Name = 'Tie ' + names[i]));
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) tag.put(rows[i].Id, names[i] + '#' + (i + 1));
        return new Map<Id, Account>(rows).keySet();
    }
    public static Set<Id> cities(List<String> names) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < names.size(); i++) rows.add(new Account(Name = 'City ' + i, BillingCity = names[i]));
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) tag.put(rows[i].Id, (names[i] == null ? 'null' : names[i]) + '#' + (i + 1));
        return new Map<Id, Account>(rows).keySet();
    }
    public static String join(List<SObject> rows) {
        List<String> r = new List<String>();
        for (SObject s : rows) r.add(tag.get(s.Id));
        return String.join(r, '|');
    }
    public static String run(String soql, Set<Id> ids) {
        return join(Database.query(soql));
    }
    // Labels computed from stored data only, for async code where statics may not carry over.
    public static String labels(List<Account> rows, Set<Id> ids) {
        Map<Id, Integer> pos = new Map<Id, Integer>();
        Integer i = 0;
        for (Account a : [SELECT Id FROM Account WHERE Id IN :ids ORDER BY Id]) pos.put(a.Id, ++i);
        List<String> r = new List<String>();
        for (Account a : rows) r.add(a.Name.substring(4) + '#' + pos.get(a.Id));
        return String.join(r, '|');
    }
    public static void log(String key, String value) {
        insert new Contact(LastName = 'Log ' + key, Description = value);
    }
    public static String readLog(String key) {
        List<Contact> c = [SELECT Description FROM Contact WHERE LastName = :('Log ' + key) LIMIT 1];
        return c.isEmpty() ? 'missing' : c[0].Description;
    }
    public static void check(String name, String want, String got) {
        System.assertEquals(want, got, name);
    }
}
