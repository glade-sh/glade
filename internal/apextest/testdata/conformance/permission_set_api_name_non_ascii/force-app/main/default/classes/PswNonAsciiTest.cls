@IsTest private class PswNonAsciiTest {
    static final String R = 'FIELD_INTEGRITY_EXCEPTION:Name:API Name: The Permission Set API Name ca';
    static String err(Database.Error e) { return String.valueOf(e.getStatusCode()) + ':' + String.join(e.getFields(), ',') + ':' + e.getMessage().left(40); }
    static String rows(List<Database.SaveResult> rs) {
        List<String> out = new List<String>();
        for (Database.SaveResult r : rs) out.add(r.isSuccess() ? 'ok' : err(r.getErrors()[0]));
        return String.join(out, ';');
    }
    static List<String> names() {
        return new List<String>{'Ñame', 'Abß', 'AbИмя', 'Ab名前', 'Ab１', 'Abé_c', 'Ab😀', 'Ab c'};
    }
    static String allRejected(Integer n) {
        List<String> out = new List<String>();
        for (Integer i = 0; i < n; i++) out.add(R);
        return String.join(out, ';');
    }
    @IsTest static void nonAsciiInsert() {
        List<String> ns = names();
        List<PermissionSet> sets = new List<PermissionSet>();
        for (Integer i = 0; i < ns.size(); i++) sets.add(new PermissionSet(Name = ns[i], Label = 'PswNa' + i));
        String got = rows(Database.insert(sets, false));
        System.debug('OBS|nonAsciiInsert|' + got);
        System.assertEquals(allRejected(ns.size()), got, 'nonAsciiInsert');
    }
    @IsTest static void nonAsciiUpdate() {
        List<String> ns = names();
        List<PermissionSet> base = new List<PermissionSet>();
        for (Integer i = 0; i < ns.size(); i++) base.add(new PermissionSet(Name = 'PswNaU' + i, Label = 'PswNaU' + i));
        insert base;
        List<PermissionSet> upd = new List<PermissionSet>();
        for (Integer i = 0; i < ns.size(); i++) upd.add(new PermissionSet(Id = base[i].Id, Name = ns[i]));
        String got = rows(Database.update(upd, false));
        System.debug('OBS|nonAsciiUpdate|' + got);
        System.assertEquals(allRejected(ns.size()), got, 'nonAsciiUpdate');
    }
}
