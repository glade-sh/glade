@IsTest
private class OtvWideIsolatedProbeTest {
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countOf(String soql) {
        try { return 'count:' + Database.countQuery(soql); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql) {
        try { return 'count:' + Database.countQuery(soql, AccessLevel.SYSTEM_MODE); } catch (Exception e) { return e.getTypeName(); }
    }
    @IsTest static void plainShape() { System.assertEquals('rows:0', count('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')); }
    @IsTest static void countShapes() {
        String out = countOf('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null')
            + ',' + countOf('SELECT COUNT() FROM OutboundEngagementTmplView LIMIT 1')
            + ',' + countAccess('SELECT COUNT() FROM OutboundEngagementTmplView');
        System.assertEquals('count:0,count:0,count:0', out);
    }
}
