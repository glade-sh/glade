@IsTest
private class P_R08 {
    @IsTest static void t() {
        String r = String.valueOf(pkgabsent1.PrfProvider0.tryMake(Type.forName('pkgabsent1.PrfProvider0.WideInner01')));
        System.assert(false, 'OBS|S08|' + r);
    }
}
