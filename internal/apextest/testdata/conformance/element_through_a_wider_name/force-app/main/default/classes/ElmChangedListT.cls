@IsTest
private class ElmChangedListT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        recs.add(new Account(Name = 'm'));
        rows += '\nrecs[1]: ' + Elm.k(recs[1]);
        rows += '\naccs[1]: ' + Elm.k(accs[1]);
        rows += '\nrecs.remove(1): ' + Elm.k(recs.remove(1));
        rows += '\naccs.remove(0): ' + Elm.k(accs.remove(0));
        System.assert(false, rows);
    }
}
