public without sharing class CounterRows {
    public static String run(List<String> kinds, Integer total, Integer parents) {
        List<Account> accounts = new List<Account>();
        for (Integer i = 0; i < parents; i++) accounts.add(new Account(Name = 'parent' + i, NumberOfEmployees = 0));
        insert accounts;
        List<Contact> rows = new List<Contact>();
        for (Integer i = 0; i < total; i++) {
            rows.add(new Contact(LastName = kinds[Math.mod(i, kinds.size())] + i, AccountId = accounts[Math.mod(i, parents)].Id));
        }
        Integer queries = Limits.getQueries();
        Integer statements = Limits.getDmlStatements();
        Integer written = Limits.getDmlRows();
        String result = 'done';
        try {
            insert rows;
        } catch (DmlException e) {
            result = e.getDmlStatusCode(0);
        }
        String out = result + ' soql ' + (Limits.getQueries() - queries) + ' dml ' + (Limits.getDmlStatements() - statements) + ' rows ' + (Limits.getDmlRows() - written);
        out += ' counts';
        for (Account a : [SELECT NumberOfEmployees FROM Account ORDER BY Name]) out += ' ' + a.NumberOfEmployees;
        Map<String, Integer> marks = new Map<String, Integer>();
        for (Contact c : [SELECT LastName, Department FROM Contact]) {
            String mark = c.Department == null ? 'null' : c.Department == 'none' ? 'none' : 'sibling';
            marks.put(mark, marks.containsKey(mark) ? marks.get(mark) + 1 : 1);
        }
        for (String mark : new List<String>{'null', 'none', 'sibling'}) if (marks.containsKey(mark)) out += ' ' + mark + ' ' + marks.get(mark);
        return out;
    }
}
