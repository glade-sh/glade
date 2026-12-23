@IsTest(SeeAllData=true) private class RlySeeAllTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', RlyHelper.obs(), 'OBS seeAllData'); }
}
