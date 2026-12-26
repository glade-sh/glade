@IsTest
private class AskFieldNullVariableT {
    @IsTest
    static void field() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Account a;
                a.Name.addError(Ask.word);
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
