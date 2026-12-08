@IsTest
private class Rp_searchOk {
    @IsTest static void obs() {
        List<List<SObject>> rows = Search.query('FIND \'x\' RETURNING Account(Id)');
        System.assert(false, 'reached ' + rows.size());
    }
}
