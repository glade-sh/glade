@IsTest private class GladeStatusCodeProbeTest {
    @IsTest static void observe() {
        System.assert(false, 'OBS|' + JSON.serialize(GladeStatusCodeProbe.observe()));
    }
}
