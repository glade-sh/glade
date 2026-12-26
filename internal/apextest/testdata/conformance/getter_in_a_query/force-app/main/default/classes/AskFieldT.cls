@IsTest
private class AskFieldT {
    @IsTest
    static void field() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.Name.addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
