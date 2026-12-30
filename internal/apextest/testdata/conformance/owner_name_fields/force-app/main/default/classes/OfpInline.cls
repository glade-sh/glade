public with sharing class OfpInline {
    static String say(Case c) { return 'ok, Alias ' + (c.Owner.Alias == null ? 'null' : 'value') + ', Profile.Name ' + (c.Owner.Profile == null ? 'Profile null' : c.Owner.Profile.Name == null ? 'null' : 'value'); }
    public static String plain() { Case c = [SELECT Owner.Alias, Owner.Profile.Name FROM Case LIMIT 1]; return say(c); }
    public static String userMode() { Case c = [SELECT Owner.Alias, Owner.Profile.Name FROM Case WITH USER_MODE LIMIT 1]; return say(c); }
}
