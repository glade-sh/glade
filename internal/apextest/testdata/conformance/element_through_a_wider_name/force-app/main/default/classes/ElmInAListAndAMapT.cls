@IsTest
private class ElmInAListAndAMapT {
    @IsTest
    static void answer() {
        List<Account> accs = Elm.accounts();
        List<SObject> recs = accs;
        List<Object> objs = accs;
        String rows = 'ROWS';
        List<List<SObject>> groups = new List<List<SObject>>();
        groups.add(accs);
        Map<String, List<SObject>> named = new Map<String, List<SObject>>();
        named.put('k', accs);
        List<List<Object>> wide = new List<List<Object>>();
        wide.add(accs);
        rows += '\ngroups[0][0]: ' + Elm.k(groups[0][0]);
        rows += '\ngroups.get(0).get(0): ' + Elm.k(groups.get(0).get(0));
        rows += '\nnamed.get(k)[0]: ' + Elm.k(named.get('k')[0]);
        rows += '\nnamed.values()[0][0]: ' + Elm.k(named.values()[0][0]);
        rows += '\nwide[0][0]: ' + Elm.k(wide[0][0]);
        for (List<SObject> group1 : groups) {
            rows += '\nfor group of groups, [0]: ' + Elm.k(group1[0]);
            for (SObject row : group1) {
                rows += '\nfor row of group: ' + Elm.k(row);
            }
        }
        rows += '\nlist groups[0]: ' + Elm.t(groups[0]);
        System.assert(false, rows);
    }
}
