public without sharing class OfKit {
    public static List<String> fired = new List<String>(); public static List<String> l = new List<String>(); static User me;
    public static User self() { if (me == null) me = [SELECT Id, Name, Email, Alias, FirstName, LastName, Profile.Name, UserRole.Name FROM User WHERE Id = :UserInfo.getUserId()]; return me; }
    // The values of the user who runs the test are hidden behind a word.
    public static String mask(Object v) {
        if (v == null) return 'null'; if (v instanceof Boolean || v instanceof Integer) return String.valueOf(v); String s = String.valueOf(v); if (s == '') return 'empty'; User u = self();
        if (s == String.valueOf(u.Id)) return 'RUNNER id'; if (s == u.Name) return 'RUNNER name'; if (s == u.Email) return 'RUNNER email'; if (s == u.Alias) return 'RUNNER alias'; if (s == u.FirstName) return 'RUNNER first name'; if (s == u.Profile.Name) return 'RUNNER profile'; if (u.UserRole != null && s == u.UserRole.Name) return 'RUNNER role';
        return s instanceof Id ? 'an id' : s;
    }
    public static String at(SObject r, String path) {
        List<String> p = path.split('\\.'); SObject x = r;
        for (Integer i = 0; i < p.size() - 1; i++) { x = x.getSObject(p[i]); if (x == null) return p[i] + ' null'; }
        Object v; try { v = x.get(p[p.size() - 1]); } catch (Exception e) { return x.getSObjectType() + ' !' + e.getMessage(); }
        return x.getSObjectType() + ' ' + mask(v);
    }
    public static String no(Exception e) { return '!' + e.getTypeName() + ' ' + e.getMessage(); }
    public static void ask(String q, List<String> paths) { ask(q, paths, null); }
    public static void ask(String q, List<String> paths, AccessLevel a) {
        List<String> o = new List<String>();
        try { for (SObject r : a == null ? Database.query(q) : Database.query(q, a)) { List<String> c = new List<String>(); for (String p : paths) c.add(p.startsWith('=') ? p.substring(1) + ' ' + mask(r.get(p.substring(1))) : at(r, p)); o.add(String.join(c, ', ')); } } catch (Exception e) { o.add(no(e)); }
        l.add(q + ' => ' + (o.isEmpty() ? 'no rows' : String.join(o, ' / ')));
    }
    public static void count(String q, Object v) { try { l.add(q + ' => ' + Database.countQuery(q)); } catch (Exception e) { l.add(q + ' => ' + no(e)); } }
    public static void done() { System.assert(false, 'OBS\n' + String.join(l, '\n')); }
    public static SObject make(String o, Id owner) { SObject r = o == 'Case' ? (SObject) new Case(Subject = 's') : new OfRow__c(Name = 'r'); if (owner != null) r.put('OwnerId', owner); Database.insert(r, AccessLevel.SYSTEM_MODE); return r; }
    public static void both() { make('Case', UserInfo.getUserId()); make('OfRow__c', UserInfo.getUserId()); }
    public static User user(String last) {
        User u = new User(FirstName = 'First' + last, LastName = last, Alias = last.toLowerCase().left(8), Email = last.toLowerCase() + '@example.invalid', Username = last + Math.abs(Crypto.getRandomLong()) + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8');
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; } return u;
    }
}
