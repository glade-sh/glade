@IsTest(SeeAllData=true)
private with sharing class OtvSharingProbeTest {
    @IsTest static void withSharing() {
        String out;
        try {
            out = 'rows:' + Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1').size();
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('System.QueryException', out);
    }
}
