@IsTest
private class P_R05 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.tryMake(Type.forName('pkgabsent1.PrfProvider0.ShutInner001')));
        System.assert(false, 'OBS|S05|' + r);
    }
}
