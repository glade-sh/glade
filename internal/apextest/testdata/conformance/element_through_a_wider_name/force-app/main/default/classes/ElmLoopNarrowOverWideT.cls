@IsTest
private class ElmLoopNarrowOverWideT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        for (Account row : recs) {
            rows += '\nfor Account row, recs: ' + Elm.k(row);
        }
        System.assert(false, rows);
    }
}
