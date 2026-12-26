@IsTest
private class ElmWideLocalT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        rows += '\nrecs[0]: ' + Elm.k(recs[0]);
        rows += '\nrecs.get(0): ' + Elm.k(recs.get(0));
        rows += '\nobjs[0]: ' + Elm.k(objs[0]);
        rows += '\nobjs.get(0): ' + Elm.k(objs.get(0));
        rows += '\naccs[0]: ' + Elm.k(accs[0]);
        rows += '\naccs.get(0): ' + Elm.k(accs.get(0));
        rows += '\nlist recs: ' + Elm.t(recs);
        rows += '\nlist objs: ' + Elm.t(objs);
        rows += '\nlist accs: ' + Elm.t(accs);
        System.assert(false, rows);
    }
}
