@isTest private class WyAsyncProbeTest {
    static void go(String tag, String profileName, Boolean future, Integer mode, String expected) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m = tag + '|';
        System.runAs(u) {
            Test.startTest();
            if (future) WyJob.later(lid, mode); else System.enqueueJob(new WyJob(lid, mode));
            try { Test.stopTest(); m += 'none'; } catch (WxSignalException e) { m += e.getMessage(); } catch (Exception e) { m += 'X:' + e.getTypeName(); }
        }
        System.assertEquals(tag + '|' + expected, m);
    }
    @isTest static void queueWithLogin() { go('queueWithLogin', 'Customer Community Login User', false, 0, 'q=0|all=0'); }
    @isTest static void queueInheritedPlus() { go('queueInheritedPlus', 'Customer Community Plus User', false, 1, 'q=1|all=1'); }
    @isTest static void futureWithPlus() { go('futureWithPlus', 'Customer Community Plus User', true, 0, 'q=0|all=0'); }
    @isTest static void futureInheritedLogin() { go('futureInheritedLogin', 'Customer Community Login User', true, 1, 'q=1|all=1'); }
}
