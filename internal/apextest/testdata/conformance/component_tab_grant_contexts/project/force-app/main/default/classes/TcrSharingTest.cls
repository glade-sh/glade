@IsTest private with sharing class TcrSharingTest {
    @IsTest static void probe() { System.assertEquals('rly=2 other=1 two=1', TcrHelper.obs(), 'OBS withSharingTestClass'); }
}
