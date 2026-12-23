@IsTest private class TcrAbstractTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1 two=0', TcrAbstract.obs(), 'OBS abstractHelper'); }
}
