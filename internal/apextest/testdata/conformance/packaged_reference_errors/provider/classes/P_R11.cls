@IsTest
private class P_R11 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.selfSee());
        System.assert(false, 'OBS|S11|' + r);
    }
}
