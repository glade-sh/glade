@IsTest private class CtrInheritedTest {
    @IsTest static void probe() { System.assertEquals('rly=0 other=1', CtrInherited.obs(), 'OBS inheritedSharingHelper'); }
}
