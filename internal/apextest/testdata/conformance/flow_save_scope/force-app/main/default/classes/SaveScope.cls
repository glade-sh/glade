public without sharing class SaveScope {
    public static String probe(String route, Boolean reject, Boolean extra, Boolean missing) {
        Savepoint point = Database.setSavepoint();
        Account a = new Account(Name='first'), b = new Account(Name='second',Site=reject?'reject':'accept');
        insert new List<Account>{a,b};
        if (extra) insert new Account(Name='first');
        List<Contact> requests = new List<Contact>{
            new Contact(LastName=route,AccountId=missing?null:a.Id,Title=missing?'absent':'first',Description='one'),
            new Contact(LastName=route,AccountId=b.Id,Title='second',Description=reject?'two':'toolong'),
            new Contact(LastName='skip',Title='other')
        };
        String answer = '';
        for (Database.SaveResult r : Database.insert(requests,false)) {
            answer += r.isSuccess() ? 'ok ' : String.valueOf(r.getErrors()[0].getStatusCode()) + ' ';
        }
        Integer changed = 0;
        for (Account row : [SELECT ShortText__c FROM Account WHERE Name='first']) if (row.ShortText__c=='one') changed++;
        Integer left = [SELECT count() FROM Account WHERE Name='first'];
        Database.rollback(point);
        return answer+'changed '+changed+' left '+left;
    }
    public static String repeated() {
        Account a = new Account(Name='repeat');
        insert a;
        insert new List<Contact>{new Contact(LastName='repeat',AccountId=a.Id,Description='A'),
            new Contact(LastName='repeat',AccountId=a.Id,Description='B'),
            new Contact(LastName='repeat',AccountId=a.Id,Description='A')};
        return [SELECT Description FROM Account WHERE Id=:a.Id].Description;
    }
}
