@IsTest
private class ChgAssignedT {
    @IsTest
    static void refused() {
        Account a = new Account(Name = 'p');
        a.Contacts = new List<Contact>{ Chg.x() };
        System.assert(false, 'ROWS\nresult: ' + Chg.told(a));
    }
}
