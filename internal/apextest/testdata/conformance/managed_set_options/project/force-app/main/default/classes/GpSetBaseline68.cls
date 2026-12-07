@IsTest
private class GpSetBaseline68 {
    // Saved-68 twin of the baseline control (identical body).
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
        System.assert(false, 'SET_OBS|class=GpSetBaseline68|qualified=' + qualified + '|soloUnset=' + solo);
    }
}
