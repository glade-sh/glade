@IsTest private class CtrGlobalTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', CtrGlobal.obs(), 'OBS globalHelper'); }
}
