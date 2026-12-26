@IsTest
private class ElmParameterT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        rows += '\nrecords(accs): ' + Elm.records(accs);
        rows += '\nrecords(recs): ' + Elm.records(recs);
        rows += '\nobjects(accs): ' + Elm.objects(accs);
        rows += '\nobjects(objs): ' + Elm.objects(objs);
        rows += '\nobjects(recs): ' + Elm.objects(recs);
        rows += '\nnarrow(accs): ' + Elm.narrow(accs);
        rows += '\nrecords(Elm.accounts()): ' + Elm.records(Elm.accounts());
        rows += '\nnarrow(recs): ' + Elm.narrow(recs);
        System.assert(false, rows);
    }
}
