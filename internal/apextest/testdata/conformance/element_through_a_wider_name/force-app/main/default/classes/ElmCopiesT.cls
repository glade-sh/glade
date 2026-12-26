@IsTest
private class ElmCopiesT {
    @IsTest
    static void answer() {
        Boolean yes = true;
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        rows += '\nrecs.clone()[0]: ' + Elm.k(recs.clone()[0]);
        rows += '\nrecs.deepClone()[0]: ' + Elm.k(recs.deepClone()[0]);
        rows += '\naccs.clone()[0]: ' + Elm.k(accs.clone()[0]);
        rows += '\nternary wide first: ' + Elm.k((yes ? recs : accs)[0]);
        rows += '\nternary narrow first: ' + Elm.k((yes ? accs : recs)[0]);
        System.assert(false, rows);
    }
}
