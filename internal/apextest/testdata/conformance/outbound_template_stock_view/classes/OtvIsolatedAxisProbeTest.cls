@IsTest
private class OtvIsolatedAxisProbeTest {
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql, AccessLevel level) {
        try { return 'rows:' + Database.query(soql, level).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static final String BASE = 'SELECT Id FROM OutboundEngagementTmplView';
    @IsTest static void limitTwo() { System.assertEquals('System.QueryException', count(BASE + ' LIMIT 2')); }
    @IsTest static void orderBy() { System.assertEquals('System.QueryException', count(BASE + ' ORDER BY Id LIMIT 1')); }
    @IsTest static void accessSystem() { System.assertEquals('System.QueryException', countAccess(BASE + ' ORDER BY Id LIMIT 1', AccessLevel.SYSTEM_MODE)); }
    @IsTest static void countQuery() {
        String out;
        try { out = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView'); } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void runAsUser() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) { out = count(BASE + ' ORDER BY Id LIMIT 1'); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void relayWithoutSharing() {
        String out;
        try { out = 'rows:' + OtvWithoutSharingReader.read(BASE + ' LIMIT 1').size(); } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void triggerOrigin() {
        insert new Account(Name = 'Synthetic Otv');
        System.assertEquals('System.QueryException', OtvTriggerState.out);
    }
}
