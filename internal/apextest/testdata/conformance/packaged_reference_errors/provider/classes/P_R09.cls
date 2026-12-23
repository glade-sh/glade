@IsTest
private class P_R09 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.tryMake(Type.forName('pkgabsent1.PrfProvider0.WideShutCtorInner')));
        System.assert(false, 'OBS|S09|' + r);
    }
}
