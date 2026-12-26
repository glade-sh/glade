@IsTest
private class ElmSetsT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        Set<SObject> few = new Set<SObject>(recs);
        for (SObject row : few) {
            rows += '\nfor SObject row, set: ' + Elm.k(row);
        }
        System.assert(false, rows);
    }
}
