@IsTest private class RlyPlainTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', RlyHelper.obs(), 'OBS plain'); }
}
