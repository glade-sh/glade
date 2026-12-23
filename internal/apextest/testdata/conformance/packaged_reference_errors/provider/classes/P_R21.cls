@IsTest
private class P_R21 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.tryMake(pkgabsent1.PrfProvider0.WideShutCtorInner.class));
        System.assert(false, 'OBS|S21|' + r);
    }
}
