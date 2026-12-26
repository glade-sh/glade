@IsTest
private class AskTriggerT {
    @IsTest
    static void record() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('record');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void field() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('field');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldName() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('fieldName');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void messageRecord() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('messageRecord');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void message() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('message');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void messageField() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = AskErrors.saved('messageField');
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
