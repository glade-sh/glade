@IsTest private class CtrGrantRelayTest {
    @IsTest static void probe() { System.assertEquals('ao=0 to=0 ot=1 fu=2 rly=0', CtrGrantHelper.obs(), 'OBS relayPartialGrants'); }
}
