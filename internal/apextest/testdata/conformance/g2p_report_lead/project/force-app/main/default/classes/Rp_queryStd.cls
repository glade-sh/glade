@IsTest
private class Rp_queryStd {
    @IsTest static void obs() {
        List<SObject> rows = Database.query('SELECT Id FROM G2pMissingStd');
        System.assert(false, 'not reached ' + rows.size());
    }
}
