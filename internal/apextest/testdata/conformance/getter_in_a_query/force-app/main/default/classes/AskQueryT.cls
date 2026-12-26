@IsTest
private class AskQueryT {
    @IsTest
    static void limitOnly() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT :Ask.few].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfPart() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT :Ask.one.count].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfOwnGetter() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Ask a = new Ask();
                r = '' + [SELECT Id FROM Account LIMIT :a.ownFew].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitOfMethod() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT :Ask.getFew()].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitInSum() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT :(Ask.few + 1)].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void offset() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT 1 OFFSET :Ask.few].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void offsetOfPart() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT 1 OFFSET :Ask.one.count].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void limitAndOffset() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account LIMIT :Ask.few OFFSET :Ask.skip].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereLimitOffset() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word AND Site = :Ask.other LIMIT :Ask.few OFFSET :Ask.skip].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereLimitOffsetOrder() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Site = :Ask.other OR Name = :Ask.word ORDER BY Id LIMIT :Ask.few OFFSET :Ask.skip].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereEquals() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereSameTwice() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word OR Site = :Ask.word].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereIn() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name IN :Ask.words].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereInList() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name IN (:Ask.word, :Ask.other)].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void whereLimitStatic() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT :Ask.few].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void innerQueryLimit() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id, (SELECT Id FROM Contacts LIMIT :Ask.few) FROM Account].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void innerQueryWhere() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id, (SELECT Id FROM Contacts WHERE LastName = :Ask.word) FROM Account].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void semiJoin() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Id FROM Account WHERE Id NOT IN (SELECT AccountId FROM Contact WHERE LastName = :Ask.word)].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void havingCount() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT Name, COUNT(Id) FROM Account GROUP BY Name HAVING COUNT(Id) > :Ask.skip].size();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void count() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT COUNT() FROM Account WHERE Name = :Ask.word];
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void countLimit() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + [SELECT COUNT() FROM Account LIMIT :Ask.few];
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void oneRecord() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Account a = [SELECT Id, Name FROM Account WHERE Name = :Ask.word LIMIT 1];
                r = a.Name;
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void fieldOfQuery() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = [SELECT Name FROM Account WHERE Name = :Ask.word LIMIT 1].Name;
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void locator() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                Database.QueryLocator l = Database.getQueryLocator([SELECT Id FROM Account WHERE Name = :Ask.word]);
                r = 'locator';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void deleted() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                delete [SELECT Id FROM Account WHERE Name = :Ask.word LIMIT 1];
                r = 'deleted';
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedWord() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + AskInside.unqualifiedWord();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void unqualifiedLimit() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + AskInside.unqualifiedLimit();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void ownLimit() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + new AskInside().ownLimit();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
    @IsTest
    static void thisLimit() {
        Ask.rows(5);
        String rows = 'ROWS';
        for (String mode : Ask.MODES) {
            Ask.start(mode);
            String r = '';
            try {
                r = '' + new AskInside().thisLimit();
            } catch (Exception e) {
                r += Ask.said(e);
            }
            rows += Ask.line(r);
        }
        System.assert(false, rows);
    }
}
