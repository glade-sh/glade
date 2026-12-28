public without sharing class EqualWrites {
    public static String probe(String route, Boolean validation) {
        Account a = new Account(Name='first'), b = new Account(Name='second',Site=validation?'accept':'reject');
        insert new List<Account>{a,b};
        String same = validation ? 'toolong' : 'same';
        List<Contact> requests = new List<Contact>{
            new Contact(LastName=route,AccountId=a.Id,Title='first',Description=same),
            new Contact(LastName=route,AccountId=b.Id,Title='second',Description=same),
            new Contact(LastName=route,Title='absent',Description=same),
            new Contact(LastName=route,Description=same),
            new Contact(LastName='skip',Description=same)
        };
        String answer = '';
        for (Database.SaveResult r : Database.insert(requests,false)) {
            answer += r.isSuccess() ? 'ok ' : String.valueOf(r.getErrors()[0].getStatusCode()) + ' ';
        }
        return answer + 'first ' + [SELECT ShortText__c FROM Account WHERE Id=:a.Id].ShortText__c;
    }
}
