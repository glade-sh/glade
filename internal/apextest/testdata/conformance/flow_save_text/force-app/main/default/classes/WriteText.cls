public without sharing class WriteText {
    public static String check(String route, String left, String right, Boolean reject) {
        Account a = new Account(Name='first'), b = new Account(Name='second',Site=reject?'reject':'accept');
        insert new List<Account>{a,b};
        List<Contact> requests = new List<Contact>{
            new Contact(LastName=route,AccountId=a.Id,Title='first',Description=left),
            new Contact(LastName=route,AccountId=b.Id,Title='second',Description=right),
            new Contact(LastName=route,Title='absent',Description=right),
            new Contact(LastName='skip')
        };
        String answer = '';
        for (Database.SaveResult r : Database.insert(requests,false)) {
            answer += r.isSuccess() ? 'ok ' : String.valueOf(r.getErrors()[0].getStatusCode()) + ' ';
        }
        return answer + [SELECT ShortText__c FROM Account WHERE Id=:a.Id].ShortText__c +
            '/' + [SELECT ShortText__c FROM Account WHERE Id=:b.Id].ShortText__c;
    }
}
