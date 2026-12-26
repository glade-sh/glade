@IsTest
private class ElmIteratorT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        Iterator<SObject> i = recs.iterator();
        rows += '\nrecs.iterator().next(): ' + Elm.k(i.next());
        Iterator<Account> j = accs.iterator();
        rows += '\naccs.iterator().next(): ' + Elm.k(j.next());
        System.assert(false, rows);
    }
}
