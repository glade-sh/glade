public class Chg {
    // Three rows, named c, b and a in this order.
    public static final String QUERY = 'SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account';
    public static Id stored(Integer n) {
        Account p = new Account(Name = 'p');
        insert p;
        List<Contact> rows = new List<Contact>();
        for (Integer i = 0; i < n; i++) {
            rows.add(new Contact(LastName = 'abc'.substring(i, i + 1), AccountId = p.Id));
        }
        insert rows;
        return p.Id;
    }
    public static Account queried() {
        Id p = stored(3);
        return [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p];
    }
    public static Account readBefore() {
        Account a = queried();
        names(a.Contacts);
        return a;
    }
    public static Account dynamicQuery() {
        Id p = stored(3);
        return (Account) Database.query(QUERY + ' WHERE Id = :p')[0];
    }
    public static Account empty() {
        Id p = stored(0);
        return [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p];
    }
    public static Account notQueried() {
        Id p = stored(3);
        return [SELECT Id, Name FROM Account WHERE Id = :p];
    }
    public static Account cloned() {
        return queried().clone(true, true, true, true);
    }
    public static Account clonedShallow() {
        return queried().clone(true, false);
    }
    public static Account deepCloned() {
        return new List<Account>{ queried() }.deepClone(true, true, true)[0];
    }
    public static Account fromJson() {
        return (Account) JSON.deserialize(JSON.serialize(queried()), Account.class);
    }
    public static Account fromText() {
        return (Account) JSON.deserialize('{"attributes":{"type":"Account"},"Name":"p","Contacts":{"totalSize":3,"done":true,"records":[{"attributes":{"type":"Contact"},"LastName":"c"},{"attributes":{"type":"Contact"},"LastName":"b"},{"attributes":{"type":"Contact"},"LastName":"a"}]}}', Account.class);
    }
    public static Account made() {
        return new Account(Name = 'p');
    }
    public static Contact x() {
        return new Contact(LastName = 'x');
    }
    public static ChgTop__c customQueried() {
        ChgTop__c p = new ChgTop__c(Name = 'p');
        insert p;
        insert new List<ChgKid__c>{ new ChgKid__c(Name = 'a', Up__c = p.Id), new ChgKid__c(Name = 'b', Up__c = p.Id), new ChgKid__c(Name = 'c', Up__c = p.Id) };
        return [SELECT Id, Name, (SELECT Id, Name FROM Kids__r ORDER BY Name DESC) FROM ChgTop__c WHERE Id = :p.Id];
    }
    public static String names(List<SObject> rows) {
        if (rows == null) {
            return 'null';
        }
        String out = '';
        for (SObject s : rows) {
            out += s == null ? '-' : (String) s.get(s.getSObjectType() == Contact.SObjectType ? 'LastName' : 'Name');
        }
        return out == '' ? 'empty' : out;
    }
    public static String told(Account a) {
        return ' | record ' + names(a.Contacts) + ' | getSObjects ' + names(a.getSObjects('Contacts'));
    }
    public static String told(ChgTop__c a) {
        return ' | record ' + names(a.Kids__r) + ' | getSObjects ' + names(a.getSObjects('Kids__r'));
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage();
    }
}
