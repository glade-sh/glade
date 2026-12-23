@IsTest private class RlyVirtualTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', RlyVirtual.obs(), 'OBS virtualHelper'); }
}
