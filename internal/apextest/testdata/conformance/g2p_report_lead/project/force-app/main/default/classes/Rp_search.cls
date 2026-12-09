@IsTest
private class Rp_search {
    @IsTest static void obs() {
        List<List<SObject>> rows = Search.query('FIND \'x\' RETURNING G2pMissing__c(Id)');
        System.assert(false, 'not reached ' + rows.size());
    }
}
