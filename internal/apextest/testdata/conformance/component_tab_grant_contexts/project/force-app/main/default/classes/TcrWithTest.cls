@IsTest private class TcrWithTest {
    @IsTest static void probe() { System.assertEquals('rly=2 other=1 two=1', TcrWith.obs(), 'OBS withSharingHelper'); }
}
