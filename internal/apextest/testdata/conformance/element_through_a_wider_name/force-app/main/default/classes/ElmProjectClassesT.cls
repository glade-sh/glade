@IsTest
private class ElmProjectClassesT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        List<ElmSub> subs = new List<ElmSub>{ new ElmSub() };
        List<ElmBase> bases = subs;
        List<Object> objects = subs;
        rows += '\nbases[0]: ' + ElmBase.k(bases[0]);
        rows += '\nbases.get(0): ' + ElmBase.k(bases.get(0));
        rows += '\nobjects[0]: ' + ElmBase.k(objects[0]);
        rows += '\nsubs[0]: ' + ElmBase.k(subs[0]);
        rows += '\nsubs.get(0): ' + ElmBase.k(subs.get(0));
        rows += '\n((List<ElmBase>) subs)[0]: ' + ElmBase.k(((List<ElmBase>) subs)[0]);
        rows += '\n((List<ElmSub>) bases)[0]: ' + ElmBase.k(((List<ElmSub>) bases)[0]);
        rows += '\nbases(subs): ' + ElmBase.bases(subs);
        rows += '\nbases(bases): ' + ElmBase.bases(bases);
        for (ElmBase row : subs) {
            rows += '\nfor ElmBase row, subs: ' + ElmBase.k(row);
        }
        for (ElmBase row : bases) {
            rows += '\nfor ElmBase row, bases: ' + ElmBase.k(row);
        }
        for (ElmSub row : subs) {
            rows += '\nfor ElmSub row, subs: ' + ElmBase.k(row);
        }
        System.assert(false, rows);
    }
}
