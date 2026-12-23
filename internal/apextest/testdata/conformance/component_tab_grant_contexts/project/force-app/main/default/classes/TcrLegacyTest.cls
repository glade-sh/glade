@IsTest private class TcrLegacyTest {
    static testMethod void probe() { System.assertEquals('rly=0 other=1 two=0', TcrHelper.obs(), 'OBS legacyTestMethod'); }
}
