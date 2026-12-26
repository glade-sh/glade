@IsTest
private class ElmHeldElsewhereT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        Elm.kept = accs;
        Elm.property = accs;
        Elm e = new Elm();
        e.own = accs;
        rows += '\nElm.kept[0]: ' + Elm.k(Elm.kept[0]);
        rows += '\nElm.property[0]: ' + Elm.k(Elm.property[0]);
        rows += '\ne.own[0]: ' + Elm.k(e.own[0]);
        rows += '\ne.own.get(0): ' + Elm.k(e.own.get(0));
        rows += '\nElm.kept.get(0): ' + Elm.k(Elm.kept.get(0));
        System.assert(false, rows);
    }
}
