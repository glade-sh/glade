@IsTest
private class GpLoadedDefaults {
    @IsTest static void probe() {
        System.assert(false, 'OBS|' + GpMaker.defaults());
    }
}
