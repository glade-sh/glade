@IsTest private class RlySetupTest {
    @TestSetup static void setup() { insert new Account(Name = RlyHelper.obs()); }
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', [SELECT Name FROM Account LIMIT 1].Name, 'OBS testSetup'); }
}
