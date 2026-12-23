@isTest private class WxOriginProbeTest {
    static void go(String tag, String profileName, Boolean future) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m = tag + '|';
        System.runAs(u) {
            Test.startTest();
            if (future) WxCountJob.later(lid); else System.enqueueJob(new WxCountJob(lid));
            try { Test.stopTest(); m += 'none'; } catch (WxSignalException e) { m += e.getMessage(); } catch (Exception e) { m += 'X:' + e.getTypeName(); }
        }
        System.assertEquals(tag + '|q=0|all=0', m);
    }
    @isTest static void queueLogin() { go('queueLogin', 'Customer Community Login User', false); }
    @isTest static void queuePlus() { go('queuePlus', 'Customer Community Plus User', false); }
    @isTest static void futureLogin() { go('futureLogin', 'Customer Community Login User', true); }
    @isTest static void futurePlus() { go('futurePlus', 'Customer Community Plus User', true); }
}
