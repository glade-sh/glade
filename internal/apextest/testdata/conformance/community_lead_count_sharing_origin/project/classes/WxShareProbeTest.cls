@isTest private class WxShareProbeTest {
    static void go(String tag, String profileName, Integer mode) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m = tag + '|';
        System.runAs(u) {
            if (mode == 0) m += WxWithCounter.run(lid);
            else if (mode == 1) m += WxWithoutCounter.run(lid);
            else m += WxInheritedCounter.run(lid);
        }
        System.assertEquals(tag + '|q=0|all=0', m);
    }
    @isTest static void withLogin() { go('withLogin', 'Customer Community Login User', 0); }
    @isTest static void withPlus() { go('withPlus', 'Customer Community Plus User', 0); }
    @isTest static void withoutLogin() { go('withoutLogin', 'Customer Community Login User', 1); }
    @isTest static void withoutPlus() { go('withoutPlus', 'Customer Community Plus User', 1); }
    @isTest static void inheritedLogin() { go('inheritedLogin', 'Customer Community Login User', 2); }
    @isTest static void inheritedPlus() { go('inheritedPlus', 'Customer Community Plus User', 2); }
}
