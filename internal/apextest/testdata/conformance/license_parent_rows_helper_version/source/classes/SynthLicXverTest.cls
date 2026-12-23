@IsTest
private class SynthLicXverTest {
    static String lic(String h, String v) {
        Callable c = (Callable) Type.forName('SynthLic' + h + '_' + v).newInstance();
        String counts = (String) c.call('counts', null);
        return h + v + '=' + counts.split('/')[1];
    }
    @IsTest
    static void helperSavedVersionDecidesLicenseRows() {
        String actual = lic('Ho', '62') + ' ' + lic('Ho', '68') + ' ' + lic('Hw', '62') + ' ' + lic('Hw', '68');
        System.assertEquals('Ho62=0 Ho68=82 Hw62=0 Hw68=82', actual);
    }
}
