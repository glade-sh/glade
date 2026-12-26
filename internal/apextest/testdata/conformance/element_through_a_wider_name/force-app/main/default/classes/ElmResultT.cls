@IsTest
private class ElmResultT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        rows += '\nwidened(accs)[0]: ' + Elm.k(Elm.widened(accs)[0]);
        rows += '\nwidened(accs).get(0): ' + Elm.k(Elm.widened(accs).get(0));
        rows += '\nwidest(accs)[0]: ' + Elm.k(Elm.widest(accs)[0]);
        rows += '\nnarrowed(recs)[0]: ' + Elm.k(Elm.narrowed(recs)[0]);
        rows += '\nnarrowed(recs).get(0): ' + Elm.k(Elm.narrowed(recs).get(0));
        rows += '\naccounts()[0]: ' + Elm.k(Elm.accounts()[0]);
        System.assert(false, rows);
    }
}
