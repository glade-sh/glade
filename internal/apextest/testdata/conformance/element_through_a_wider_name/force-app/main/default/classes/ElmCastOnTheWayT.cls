@IsTest
private class ElmCastOnTheWayT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        rows += '\n((List<SObject>) accs)[0]: ' + Elm.k(((List<SObject>) accs)[0]);
        rows += '\n((List<SObject>) accs).get(0): ' + Elm.k(((List<SObject>) accs).get(0));
        rows += '\n((List<Account>) recs)[0]: ' + Elm.k(((List<Account>) recs)[0]);
        rows += '\n((List<Account>) recs).get(0): ' + Elm.k(((List<Account>) recs).get(0));
        rows += '\n((List<Object>) accs)[0]: ' + Elm.k(((List<Object>) accs)[0]);
        rows += '\n((List<Object>) accs).get(0): ' + Elm.k(((List<Object>) accs).get(0));
        rows += '\n((List<Account>) objs)[0]: ' + Elm.k(((List<Account>) objs)[0]);
        rows += '\n(Account) recs[0]: ' + Elm.k((Account) recs[0]);
        rows += '\n(SObject) accs[0]: ' + Elm.k((SObject) accs[0]);
        rows += '\n(Object) accs[0]: ' + Elm.k((Object) accs[0]);
        System.assert(false, rows);
    }
}
