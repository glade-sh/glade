@IsTest
private class P_R19 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.selfSee());
        System.assert(false, 'OBS|S19|' + r);
    }
}
