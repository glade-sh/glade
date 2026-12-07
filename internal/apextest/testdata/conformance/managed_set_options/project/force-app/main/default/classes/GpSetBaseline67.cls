@IsTest
private class GpSetBaseline67 {
    // Baseline control: no QueryOptions reference. Deploys and runs
    // independently of the SET OPTIONS probes so a saved-67 compile failure
    // of those probes cannot erase the control or block the saved-68 case.
    @IsTest
    static void plainPackageQueries() {
        String qualified;
        String solo;
        try {
            qualified = 'ROWS=' + gladens004.QueryProbe67.countCollisionQualified();
        } catch (Exception e) {
            qualified = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        try {
            solo = 'ROWS=' + gladens004.QueryProbe67.countSoloUnset();
        } catch (Exception e) {
            solo = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'SET_OBS|class=GpSetBaseline67|qualified=' + qualified + '|soloUnset=' + solo);
    }
}
