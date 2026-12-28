public without sharing class SaveGrouping {
    public static String probe(String mode, Boolean same, Integer n, Boolean reject) {
        Account a = new Account(Name='first',AccountNumber=mode);
        Account b = new Account(Name='second',AccountNumber=mode);
        Account c = new Account(Name='empty',AccountNumber=mode);
        Account d = new Account(Name='skip');
        List<Account> parents = new List<Account>{a,b,c,d};
        insert parents;
        List<Contact> rows = new List<Contact>();
        for (Integer i=0; i<n; i++) rows.add(new Contact(LastName='accept',AccountId=a.Id));
        rows.add(new Contact(LastName=reject?'refuse':'accept',AccountId=b.Id));
        insert rows;
        a.Site='visited';
        b.Site=same?'visited':'changed';
        c.Site='visited';
        d.Site='visited';
        String answer = '';
        for (Database.SaveResult r : Database.update(parents,false)) {
            answer += r.isSuccess() ? 'ok ' : String.valueOf(r.getErrors()[0].getStatusCode())+' ';
        }
        Integer visited = [SELECT count() FROM Contact WHERE Id IN :rows AND Title='visited'];
        Integer changed = [SELECT count() FROM Account WHERE Id IN :parents AND Site!=null];
        return answer+'visited '+visited+' changed '+changed;
    }
}
