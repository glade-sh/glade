@IsTest(SeeAllData=true)
private class OtvAxisProbeTest {
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql, AccessLevel level) {
        try { return 'rows:' + Database.query(soql, level).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static List<SObject> rows(String soql) { return Database.query(soql); }
    static final String BASE = 'SELECT Id FROM OutboundEngagementTmplView';
    @IsTest static void orderBy() { System.assertEquals('System.QueryException', count(BASE + ' ORDER BY Id LIMIT 1')); }
    @IsTest static void orderByDescLimitTwo() { System.assertEquals('System.QueryException', count(BASE + ' ORDER BY Id DESC LIMIT 2')); }
    @IsTest static void accessSystem() { System.assertEquals('System.QueryException', countAccess(BASE + ' LIMIT 1', AccessLevel.SYSTEM_MODE)); }
    @IsTest static void accessUser() { System.assertEquals('System.QueryException', countAccess(BASE + ' LIMIT 1', AccessLevel.USER_MODE)); }
    @IsTest static void offsetOne() { System.assertEquals('System.QueryException', count(BASE + ' LIMIT 1 OFFSET 1')); }
    @IsTest static void whereIdNull() { System.assertEquals('System.QueryException', count(BASE + ' WHERE Id = null')); }
    @IsTest static void countQuery() {
        String out;
        try { out = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView'); } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void loopReturnedList() {
        String out;
        try { Integer n = 0; for (SObject r : rows(BASE + ' LIMIT 1')) n++; out = 'rows:' + n; } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void triggerOrigin() {
        insert new Account(Name = 'Synthetic Otv');
        System.assertEquals('System.QueryException', OtvTriggerState.out);
    }
}
