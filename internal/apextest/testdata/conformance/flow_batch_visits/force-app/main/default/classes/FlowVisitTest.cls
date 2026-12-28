@IsTest private class FlowVisitTest {
    static void visit(String tag, Integer n, Boolean atomic) {
        Account a = new Account(Name='target', NumberOfEmployees=0);
        insert a;
        insert new List<Account>{new Account(Name='loop'),new Account(Name='loop')};
        List<Contact> rows = new List<Contact>();
        for (Integer i=0;i<n;i++) rows.add(new Contact(LastName=tag+i,AccountId=a.Id));
        if (tag=='update' || tag=='remove') insert rows;
        Integer q = Limits.getQueries(), d=Limits.getDmlStatements(), w=Limits.getDmlRows();
        if (tag=='update') Database.update(rows,atomic);
        else if (tag=='remove') Database.delete(rows,atomic);
        else Database.insert(rows,atomic);
        String result = 'queries ' + (Limits.getQueries()-q) + ' dml ' + (Limits.getDmlStatements()-d) + ' rows ' + (Limits.getDmlRows()-w);
        System.assert(false,'ROWS\nresult: '+result+' counter '+[SELECT NumberOfEmployees FROM Account WHERE Id=:a.Id].NumberOfEmployees);
    }
    @IsTest static void none() {visit('none',3,false);}
    @IsTest static void partial() {visit('write',201,false);}
    @IsTest static void twice() {visit('repeat',3,true);}
    @IsTest static void repeated() {visit('repeat',201,false);}
    @IsTest static void updateMany() {visit('update',201,false);}
    @IsTest static void deleteFew() {visit('remove',3,true);}
    @IsTest static void deleteMany() {visit('remove',201,false);}
    @IsTest static void loopOne() {visit('each',1,true);}
    @IsTest static void loopMany() {visit('each',3,true);}
}
