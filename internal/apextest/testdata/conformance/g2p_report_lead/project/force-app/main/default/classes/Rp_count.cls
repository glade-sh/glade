@IsTest
private class Rp_count {
    @IsTest static void obs() {
        Integer n = Database.countQuery('SELECT COUNT() FROM G2pMissing__c');
        System.assert(false, 'not reached ' + n);
    }
}
