@IsTest
private class ElmLoopsT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        for (SObject row : accs) {
            rows += '\nfor SObject row, accs: ' + Elm.k(row);
        }
        for (SObject row : recs) {
            rows += '\nfor SObject row, recs: ' + Elm.k(row);
        }
        for (Object row : objs) {
            rows += '\nfor Object row, objs: ' + Elm.k(row);
        }
        for (Account row : accs) {
            rows += '\nfor Account row, accs: ' + Elm.k(row);
        }
        for (Object row : accs) {
            rows += '\nfor Object row, accs: ' + Elm.k(row);
        }
        for (Object row : recs) {
            rows += '\nfor Object row, recs: ' + Elm.k(row);
        }
        for (SObject row : Elm.widened(accs)) {
            rows += '\nfor SObject row, widened(accs): ' + Elm.k(row);
        }
        System.assert(false, rows);
    }
}
