@isTest private without sharing class WyHelperLateProbeTest {
    static void go(String tag, String profileName, String expected) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m = tag + '|';
        System.runAs(u) {
            String q, a;
            try { q = String.valueOf(Database.countQuery('SELECT count() FROM Lead WHERE Id = \'' + lid + '\'')); } catch (Exception e) { q = 'E'; }
            try { a = String.valueOf(Database.countQuery('SELECT count() FROM Lead')); } catch (Exception e) { a = 'E'; }
            m += 'q=' + q + '|all=' + a;
        }
        System.assertEquals(tag + '|' + expected, m);
    }
    @isTest static void helperLogin() { go('helperLogin', 'Customer Community Login User', 'q=0|all=0'); }
    @isTest static void helperPlus() { go('helperPlus', 'Customer Community Plus User', 'q=0|all=0'); }
}
