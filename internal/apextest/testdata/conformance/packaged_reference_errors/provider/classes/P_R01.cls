@IsTest
private class P_R01 {
    @IsTest static void t() {
        String r = String.valueOf(new pkgabsent1.PrfProvider0.WideInner01().size());
        System.assert(false, 'OBS|S01|' + r);
    }
}
