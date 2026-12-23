@IsTest(SeeAllData=true)
private class OtvRowProbeTest {
    static List<SObject> read() {
        return Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1');
    }
    // HEAD: rows and distinct ids.
    @IsTest static void counts() {
        String out;
        try {
            List<SObject> templates = read();
            Set<Id> ids = new Set<Id>();
            for (SObject t : templates) ids.add((Id) t.get('Id'));
            out = templates.size() + '|' + ids.size();
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('15|15', out);
    }
    // HEAD reports UnsupportedFeature here; the assertion text records the native value.
    @IsTest static void sobjectType() {
        String out;
        try {
            out = String.valueOf(read()[0].getSObjectType());
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('HEAD:unsupported', out);
    }
    @IsTest static void typeForName() {
        String out;
        try {
            read();
            out = String.valueOf(Type.forName('OutboundEngagementTmplView') == null);
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('true', out);
    }
    @IsTest static void unqueriedField() {
        String out;
        try {
            out = String.valueOf(read()[0].get('Name'));
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('System.SObjectException', out);
    }
    // HEAD reports UnsupportedFeature here; the assertion text records the native value.
    @IsTest static void helperUsesRows() {
        String out;
        try {
            out = OtvRowHelper.describe(read());
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('HEAD:unsupported', out);
    }
}
