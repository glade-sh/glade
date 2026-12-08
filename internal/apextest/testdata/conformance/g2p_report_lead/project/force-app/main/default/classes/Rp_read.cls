@IsTest
private class Rp_read {
    @IsTest static void obs() {
        insert new Account(Name = 'g2p013');
        Account a = [SELECT Id FROM Account LIMIT 1];
        String n = a.Name;
        System.assert(false, 'not reached ' + n);
    }
}
