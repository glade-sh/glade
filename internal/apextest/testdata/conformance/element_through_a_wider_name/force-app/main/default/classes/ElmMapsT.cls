@IsTest
private class ElmMapsT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        Map<Id, Account> byId = new Map<Id, Account>{ null => accs[0] };
        Map<Id, SObject> wideById = byId;
        rows += '\nwideById.get(null): ' + Elm.k(wideById.get(null));
        rows += '\nwideById.values()[0]: ' + Elm.k(wideById.values()[0]);
        rows += '\nbyId.get(null): ' + Elm.k(byId.get(null));
        rows += '\nbyId.values()[0]: ' + Elm.k(byId.values()[0]);
        rows += '\nlist wideById.values(): ' + Elm.t(wideById.values());
        System.assert(false, rows);
    }
}
