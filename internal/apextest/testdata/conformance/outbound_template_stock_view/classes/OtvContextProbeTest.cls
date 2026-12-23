@IsTest(SeeAllData=true)
private class OtvContextProbeTest {
    static String count(String soql) {
        try {
            return 'rows:' + Database.query(soql).size();
        } catch (Exception e) {
            return e.getTypeName();
        }
    }
    @IsTest static void limitTwo() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView LIMIT 2')); }
    @IsTest static void noLimit() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView')); }
    @IsTest static void whereClause() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView WHERE Id != null LIMIT 1')); }
    @IsTest static void userMode() { System.assertEquals('System.QueryException', count('SELECT Id FROM OutboundEngagementTmplView WITH USER_MODE LIMIT 1')); }
    @IsTest static void relay() {
        String out;
        try { out = 'rows:' + OtvRowHelper.read().size(); } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.QueryException', out);
    }
    @IsTest static void runAsUser() {
        String out;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            out = count('SELECT Id FROM OutboundEngagementTmplView LIMIT 1');
        }
        System.assertEquals('System.QueryException', out);
    }
}
