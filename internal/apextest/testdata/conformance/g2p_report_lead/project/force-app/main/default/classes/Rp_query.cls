@IsTest
private class Rp_query {
    @IsTest static void obs() {
        List<SObject> rows = Database.query('SELECT Id FROM G2pMissing__c');
        System.assert(false, 'not reached ' + rows.size());
    }
}
