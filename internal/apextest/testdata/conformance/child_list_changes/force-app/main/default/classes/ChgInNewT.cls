@IsTest
private class ChgInNewT {
    @IsTest
    static void refused() {
        Account a = new Account(Name = 'p', Contacts = new List<Contact>{ Chg.x() });
        System.assert(false, 'ROWS\nresult: ' + Chg.told(a));
    }
}
