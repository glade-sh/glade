@IsTest(SeeAllData=true)
private inherited sharing class OtvInheritedSharingProbeTest {
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql, AccessLevel level) {
        try { return 'rows:' + Database.query(soql, level).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    @IsTest static void inheritedSharing() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')); }
}
