@IsTest
private class HidReadFirstT {
    static String tag = 'static';
    @IsTest
    static void readBeforeTheDeclaration() {
        String trail = '';
        try {
            Hid.fail('a');
        } catch (Exception e) {
            trail += tag + ' ';
            String tag = 'local';
            trail += tag + ' ';
        }
        System.assert(false, 'ROWS\nresult: ' + trail + tag);
    }
}
