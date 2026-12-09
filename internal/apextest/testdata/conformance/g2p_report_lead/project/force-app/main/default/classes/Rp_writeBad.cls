@IsTest
private class Rp_writeBad {
    @IsTest static void obs() {
        Account a = new Account(Name = 'g2p013');
        a.put('NoSuchField__c', 'x');
        System.assert(false, 'not reached');
    }
}
