@IsTest(SeeAllData=true)
private without sharing class OtvWithoutSharingProbeTest {
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql, AccessLevel level) {
        try { return 'rows:' + Database.query(soql, level).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    @IsTest static void withoutSharing() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')); }
}
