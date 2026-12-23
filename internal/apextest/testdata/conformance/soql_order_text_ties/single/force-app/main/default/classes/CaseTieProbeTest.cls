@IsTest private class CaseTieProbeTest {
    static Map<Id, String> tag = new Map<Id, String>();
    static Set<Id> seed(List<String> names, Boolean together) {
        List<Account> rows = new List<Account>();
        for (String n : names) rows.add(new Account(Name = 'Tie ' + n));
        if (together) { insert rows; } else { for (Account a : rows) insert a; }
        for (Integer i = 0; i < rows.size(); i++) tag.put(rows[i].Id, rows[i].Name.substring(4) + '#' + (i + 1));
        return new Map<Id, Account>(rows).keySet();
    }
    static String run(String soql, Set<Id> ids) {
        List<String> r = new List<String>();
        for (Account a : Database.query(soql)) r.add(tag.get(a.Id));
        return String.join(r, '|');
    }
    static String all(Set<Id> ids) {
        String base = 'SELECT Id, Name FROM Account WHERE Id IN :ids ORDER BY Name';
        List<String> r = new List<String>();
        for (Account a : [SELECT Id, Name FROM Account WHERE Id IN :ids ORDER BY Name]) r.add(tag.get(a.Id));
        String typedAsc = String.join(r, '|');
        r = new List<String>();
        for (Account a : [SELECT Id, Name FROM Account WHERE Id IN :ids ORDER BY Name DESC]) r.add(tag.get(a.Id));
        return 'asc=' + run(base, ids) + ' desc=' + run(base + ' DESC', ids)
            + ' typedAsc=' + typedAsc + ' typedDesc=' + String.join(r, '|')
            + ' ascLim3=' + run(base + ' LIMIT 3', ids) + ' descLim3=' + run(base + ' DESC LIMIT 3', ids)
            + ' ascId=' + run(base + ', Id', ids) + ' ascIdDesc=' + run(base + ', Id DESC', ids)
            + ' ascNullsLast=' + run(base + ' ASC NULLS LAST', ids);
    }
    @IsTest static void sevenEach() {
        System.assert(false, 'sevenEach ' + all(seed(new List<String>{'b','B','a','A','SERVICE','Service','service'}, false)));
    }
    @IsTest static void sevenReverse() {
        System.assert(false, 'sevenReverse ' + all(seed(new List<String>{'service','Service','SERVICE','A','a','B','b'}, false)));
    }
    @IsTest static void sevenBulk() {
        System.assert(false, 'sevenBulk ' + all(seed(new List<String>{'b','B','a','A','SERVICE','Service','service'}, true)));
    }
    @IsTest static void pairLowerFirst() {
        System.assert(false, 'pairLowerFirst ' + all(seed(new List<String>{'a','A'}, false)));
    }
    @IsTest static void pairUpperFirst() {
        System.assert(false, 'pairUpperFirst ' + all(seed(new List<String>{'A','a'}, false)));
    }
    @IsTest static void trioOnly() {
        System.assert(false, 'trioOnly ' + all(seed(new List<String>{'SERVICE','Service','service'}, false)));
    }
    @IsTest static void fourSame() {
        System.assert(false, 'fourSame ' + all(seed(new List<String>{'k','K','k','K'}, true)));
    }
    @IsTest static void exactDuplicates() {
        System.assert(false, 'exactDuplicates ' + all(seed(new List<String>{'m','m','m','m','m'}, true)));
    }
}
