@IsTest
private class Rp_writeRO {
    @IsTest static void obs() {
        insert new Account(Name = 'g2p013');
        Account a = [SELECT Id FROM Account LIMIT 1];
        a.put('CreatedDate', Datetime.now());
        System.assert(false, 'not reached');
    }
}
