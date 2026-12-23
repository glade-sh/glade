@isTest private class WyRelayProbeTest {
    static void go(String tag, String profileName, Integer mode, String expected) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m = tag + '|';
        System.runAs(u) {
            if (mode == 0) m += WyBindCounter.run(lid);
            else if (mode == 1) m += WyWithRelay.toWithout(lid);
            else if (mode == 2) m += WyWithoutRelay.toInherited(lid);
            else m += WyWithoutRelay.toWith(lid);
        }
        System.assertEquals(tag + '|' + expected, m);
    }
    @isTest static void bindWithoutLogin() { go('bindWithoutLogin', 'Customer Community Login User', 0, 'q=1|all=1'); }
    @isTest static void withToWithoutPlus() { go('withToWithoutPlus', 'Customer Community Plus User', 1, 'q=1|all=1'); }
    @isTest static void withoutToInheritedLogin() { go('withoutToInheritedLogin', 'Customer Community Login User', 2, 'q=1|all=1'); }
    @isTest static void withoutToWithPlus() { go('withoutToWithPlus', 'Customer Community Plus User', 3, 'q=0|all=0'); }
}
