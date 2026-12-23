public class CaseTieKit {
    public static Map<Id, String> tag = new Map<Id, String>();
    public static final List<String> V = new List<String>{'q','Q','r','R','s','S','sS','Ss'};
    public static List<String> names(Integer n) {
        List<String> out = new List<String>();
        for (Integer i = 0; i < n; i++) out.add(V[Math.mod(i * 5 + 2, V.size())]);
        return out;
    }
    public static Set<Id> accounts(List<String> names, String field) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < names.size(); i++) {
            Account a = new Account(Name = 'Tie ' + (field == 'Name' ? names[i] : 'n' + i));
            if (field == 'BillingCity') a.BillingCity = names[i];
            rows.add(a);
        }
        insert rows;
        for (Integer i = 0; i < rows.size(); i++) tag.put(rows[i].Id, (names[i] == null ? 'null' : names[i]) + '#' + (i + 1));
        return new Map<Id, Account>(rows).keySet();
    }
    public static String run(String soql, Set<Id> ids) {
        List<String> r = new List<String>();
        for (SObject s : Database.query(soql)) r.add(tag.get(s.Id));
        return String.join(r, '|');
    }
}
