@IsTest
private class Rp_readRel {
    @IsTest static void obs() {
        insert new Account(Name = 'g2p013');
        Contact c = new Contact(LastName = 'x', AccountId = [SELECT Id FROM Account LIMIT 1].Id); insert c;
        Contact q = [SELECT Id FROM Contact LIMIT 1];
        String n = q.Account.Name;
        System.assert(false, 'not reached ' + n);
    }
}
