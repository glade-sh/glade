@IsTest
private class AskFindT {
    @IsTest
    static void word() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void wordOfPart() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND :Ask.one.text IN ALL FIELDS RETURNING Account(Id)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void wordOfOwnGetter() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask a = new Ask();
                r = '' + [FIND :a.ownWord IN ALL FIELDS RETURNING Account(Id)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void wordOfMethod() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND :Ask.getWord() IN ALL FIELDS RETURNING Account(Id)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void wordInSum() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND :(Ask.word + 'x') IN ALL FIELDS RETURNING Account(Id)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereWord() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id WHERE Name = :Ask.word)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereWordOfPart() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id WHERE Name = :Ask.one.text)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereWords() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id WHERE Name IN :Ask.words)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfObject() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id LIMIT :Ask.few)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfObjectOfPart() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id LIMIT :Ask.one.count)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void offsetOfObject() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id LIMIT 2 OFFSET :Ask.skip)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfSearch() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id) LIMIT :Ask.few][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void all() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id WHERE Site = :Ask.other LIMIT :Ask.few OFFSET :Ask.skip)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void twoObjects() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [FIND 'abc' IN ALL FIELDS RETURNING Account(Id WHERE Name = :Ask.word), Contact(Id WHERE LastName = :Ask.other)][0].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualified() {
        Ask.rows(5);
        Test.setFixedSearchResults(new List<Id>(new Map<Id, Account>([SELECT Id FROM Account]).keySet()));
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + AskInside.unqualifiedFind();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
