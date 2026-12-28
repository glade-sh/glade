@IsTest private class CallerReadTest {
    static void drive(String kind, Integer count) {
        List<Contact> children = new List<Contact>();
        List<Account> parents = new List<Account>();
        for (Integer i=0; i<count; i++) {
            children.add(new Contact(LastName=kind+i));
            parents.add(new Account(Name=kind+i));
        }
        insert children;
        insert parents;
        Integer dml = Limits.getDmlStatements();
        Integer kept = [SELECT count() FROM Contact];
        Integer marked = [SELECT count() FROM Contact WHERE Department='done'];
        System.assert(false, 'ROWS\nresult: dml '+dml+' kept '+kept+' marked '+marked+ReadLog.calls);
    }
    @IsTest static void control() { drive('other',2); }
    @IsTest static void checkUpdateLocalOne() { drive('UpdateLocal',1); }
    @IsTest static void checkUpdateLocalPair() { drive('UpdateLocal',2); }
    @IsTest static void checkUpdateLocalMany() { drive('UpdateLocal',5); }
    @IsTest static void checkUpdateReadOne() { drive('UpdateRead',1); }
    @IsTest static void checkUpdateReadPair() { drive('UpdateRead',2); }
    @IsTest static void checkUpdateReadMany() { drive('UpdateRead',5); }
    @IsTest static void checkDeleteLocalOne() { drive('DeleteLocal',1); }
    @IsTest static void checkDeleteLocalPair() { drive('DeleteLocal',2); }
    @IsTest static void checkDeleteLocalMany() { drive('DeleteLocal',5); }
    @IsTest static void checkDeleteReadOne() { drive('DeleteRead',1); }
    @IsTest static void checkDeleteReadPair() { drive('DeleteRead',2); }
    @IsTest static void checkDeleteReadMany() { drive('DeleteRead',5); }
}
