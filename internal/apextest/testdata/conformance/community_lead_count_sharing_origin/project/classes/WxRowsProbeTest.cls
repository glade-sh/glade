@isTest private class WxRowsProbeTest {
    static void go(String tag, String profileName, Integer n) {
        User u = WxSeed.portalUser(profileName, n);
        String m = tag + '|';
        System.runAs(u) {
            m += 'all=' + WxSeed.all();
            if (n > 0) {
                Id lid = WxSeed.leadIds[n - 1];
                m += '|q=' + WxSeed.byId(lid);
                String b;
                try { b = String.valueOf(Database.countQuery('SELECT count() FROM Lead WHERE Id = :lid')); } catch (Exception e) { b = 'E'; }
                m += '|bind=' + b;
            }
        }
        System.assertEquals(n > 0 ? tag + '|all=0|q=0|bind=0' : tag + '|all=0', m);
    }
    @isTest static void login0() { go('login0', 'Customer Community Login User', 0); }
    @isTest static void login3() { go('login3', 'Customer Community Login User', 3); }
    @isTest static void plus0() { go('plus0', 'Customer Community Plus User', 0); }
    @isTest static void plus3() { go('plus3', 'Customer Community Plus User', 3); }
}
