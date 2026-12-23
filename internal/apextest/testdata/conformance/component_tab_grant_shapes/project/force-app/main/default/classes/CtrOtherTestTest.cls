@IsTest private class CtrOtherTestTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', CtrOtherTest.obs(), 'OBS otherTestClassHelper'); }
}
