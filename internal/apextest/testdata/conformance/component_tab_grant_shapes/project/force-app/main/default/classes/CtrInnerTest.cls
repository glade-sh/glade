@IsTest private class CtrInnerTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', new CtrOuter.Nested().obs(), 'OBS innerClassMethod'); }
}
