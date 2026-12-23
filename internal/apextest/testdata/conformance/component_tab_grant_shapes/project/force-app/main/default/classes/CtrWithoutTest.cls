@IsTest private class CtrWithoutTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', CtrWithout.obs(), 'OBS withoutSharingHelper'); }
}
