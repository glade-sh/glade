@IsTest(SeeAllData=true)
private class OtvRangeIdProbeTest {
    @IsTest static void stockIdShape() {
        String out;
        try {
            Id i = (Id) Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')[0].get('Id');
            out = String.valueOf(i.getSObjectType()) + '|' + String.valueOf(i).left(3) + '|' + String.valueOf(i).length();
        } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('OutboundEngagementTmplView|1z9|18', out);
    }
    @IsTest static void literalPrefix() {
        String out;
        try { out = String.valueOf(Id.valueOf('1z9000000000001').getSObjectType()); } catch (Exception e) { out = e.getTypeName(); }
        System.assertEquals('System.SObjectException', out);
    }
}
