@IsTest
private class Rp_locator {
    @IsTest static void obs() {
        Database.QueryLocator q = Database.getQueryLocator('SELECT Id FROM G2pMissing__c');
        System.assert(false, 'not reached');
    }
}
