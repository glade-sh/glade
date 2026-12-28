public without sharing class SaveOrder {
    public static String calls = '';
    public static String results(List<Database.SaveResult> saved) {
        String answer = '';
        for (Database.SaveResult r : saved) {
            answer += r.isSuccess() ? 'ok ' : String.valueOf(r.getErrors()[0].getStatusCode()) + ' ';
        }
        return answer;
    }
    public static String peers(Boolean both) {
        Account a = new Account(Name='same', AccountNumber='follow', Description='same');
        Account b = new Account(Name='same', AccountNumber='follow', Description=both ? 'same' : 'absent');
        List<Account> parents = new List<Account>{a,b};
        insert parents;
        calls = '';
        String saved = results(Database.update(parents,false));
        Integer visited = [SELECT count() FROM Account WHERE Id IN :parents AND Site='visited'];
        return saved + calls + ' visited ' + visited;
    }
    public static String children(Integer n, Boolean failFirst, Boolean failLast) {
        Account a = new Account(Name='one',AccountNumber='children');
        Account b = new Account(Name='two',AccountNumber='children');
        List<Account> parents = new List<Account>{a,b};
        insert parents;
        List<Contact> rows = new List<Contact>();
        for (Integer i=0; i<n; i++) {
            rows.add(new Contact(LastName=failFirst && i==0 ? 'refuse' : 'accept',AccountId=a.Id));
        }
        rows.add(new Contact(LastName=failLast ? 'refuse' : 'accept',AccountId=b.Id));
        insert rows;
        a.Site='changed';
        b.Site='changed';
        String saved = results(Database.update(parents,false));
        Integer visited = [SELECT count() FROM Contact WHERE Id IN :rows AND Title='visited'];
        Integer changed = [SELECT count() FROM Account WHERE Id IN :parents AND Site='changed'];
        return saved + 'visited ' + visited + ' changed ' + changed;
    }
    public static String copyText(String left, String right) {
        Account a = new Account(Name='one'), b = new Account(Name='two');
        insert new List<Account>{a,b};
        List<Contact> rows = new List<Contact>{
            new Contact(LastName='copy',AccountId=a.Id,Description=left),
            new Contact(LastName='copy',AccountId=b.Id,Description=right)
        };
        String saved = results(Database.insert(rows,false));
        return saved + [SELECT ShortText__c FROM Account WHERE Id=:a.Id].ShortText__c +
            '/' + [SELECT ShortText__c FROM Account WHERE Id=:b.Id].ShortText__c;
    }
    public static String finish(Integer n) {
        List<Account> parents = new List<Account>();
        for (Integer i=0; i<n; i++) parents.add(new Account(Name='parent'));
        insert parents;
        List<Contact> children = new List<Contact>();
        for (Account a : parents) children.add(new Contact(LastName='finish',AccountId=a.Id));
        calls = '';
        Integer statements = Limits.getDmlStatements();
        insert children;
        Integer marked = 0;
        for (Account a : [SELECT Description FROM Account WHERE Id IN :parents]) if (a.Description=='marked') marked++;
        return calls + ' dml ' + (Limits.getDmlStatements()-statements) + ' marked ' + marked;
    }
    public static String shared(String values) {
        Account a = new Account(Name='shared');
        insert a;
        List<Contact> rows = new List<Contact>();
        for (Integer i=0; i<values.length(); i++) {
            rows.add(new Contact(LastName='copy',AccountId=a.Id,Description=values.substring(i,i+1)));
        }
        calls = '';
        insert rows;
        return calls + ' final ' + [SELECT ShortText__c FROM Account WHERE Id=:a.Id].ShortText__c;
    }
}
