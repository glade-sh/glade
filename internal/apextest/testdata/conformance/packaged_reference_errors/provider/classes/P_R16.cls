@IsTest
private class P_R16 {
    @IsTest static void t() {
        String r = String.valueOf(new pkgabsent1.PrfControl0.Leaf().name());
        System.assert(false, 'OBS|S16|' + r);
    }
}
