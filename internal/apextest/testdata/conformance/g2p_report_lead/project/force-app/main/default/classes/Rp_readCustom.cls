@IsTest
private class Rp_readCustom {
    @IsTest static void obs() {
        insert new Account(Name = 'g2p013');
        Account a = [SELECT Id FROM Account LIMIT 1];
        Object n = a.get('Name');
        System.assert(false, 'not reached ' + n);
    }
}
