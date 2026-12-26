@IsTest
private class AskErrorT {
    @IsTest
    static void record() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordOfPart() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.one.record.addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordOfOwnGetter() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask a = new Ask();
                a.ownRecord.addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordOfMethod() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.getRecord().addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordOfList() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.records[0].addError('x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordFieldName() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.addError('Name', 'x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordFieldToken() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.addError(Account.Name, 'x');
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordWithException() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.addError(new IllegalArgumentException('x'));
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void recordMessage() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask.record1.addError(Ask.word);
                r = 'went on';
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
                Account a = new Account();
                a.addError(Ask.word);
                r = a.getErrors().size() + ' errors';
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
                Account a = new Account();
                a.Name.addError(Ask.word);
                r = a.getErrors().size() + ' errors';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void nullVariable() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Account a;
                a.addError(Ask.word);
                r = 'went on';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void hasErrors() {
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + Ask.record1.hasErrors();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
