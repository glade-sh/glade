@IsTest
private class AskLoopT {
    @IsTest
    static void loopWord() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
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
    static void loopWordOfPart() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.one.text]) {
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
    static void loopWords() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name IN :Ask.words]) {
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
    static void loopLimit() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account LIMIT :Ask.few]) {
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
    static void loopLimitOffset() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word LIMIT :Ask.few OFFSET :Ask.skip]) {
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
    static void loopOfLists() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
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
    @IsTest
    static void loopNoRows() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = 'nobody' AND Site = :Ask.other]) {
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
    static void loopMethod() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.getWord()]) {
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
    static void loopTextOfQuery() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : Database.query('SELECT Id FROM Account WHERE Name = \'' + Ask.word + '\'')) {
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
    static void loopFind() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : (List<Account>) [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)][0]) {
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
    static void loopBreak() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Integer n = 0;
                try {
                    for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                        n++;
                        break;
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
