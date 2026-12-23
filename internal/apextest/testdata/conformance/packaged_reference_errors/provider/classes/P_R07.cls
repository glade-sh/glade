@IsTest
private class P_R07 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.tryMake(Type.forName('pkgabsent1.PrfProvider0.MidInner001')));
        System.assert(false, 'OBS|S07|' + r);
    }
}
