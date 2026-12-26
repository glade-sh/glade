@IsTest
private class AskLoopBigT {
    @IsTest
    static void loop401() {
        Ask.rows(401);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                        n++;
                    }
                } finally {
                    r = 'turns ' + n + ' ';
                }
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void loopOfLists401() {
        Ask.rows(401);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (List<Account> a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                        n++;
                    }
                } finally {
                    r = 'turns ' + n + ' ';
                }
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
