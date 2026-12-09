@IsTest
private class Rp_readBad {
    @IsTest static void obs() {
        Account a = new Account(Name = 'g2p013');
        Object o = a.get('NoSuchField__c');
        System.assert(false, 'not reached');
    }
}
