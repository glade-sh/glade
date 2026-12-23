@IsTest(SeeAllData=true)
private class OtvDmlProbeTest {
    static List<SObject> rows(List<SObject> templates, Integer n, Boolean spread) {
        Schema.SObjectType typ = Schema.getGlobalDescribe().get('OutboundEngmtContentRsrc');
        List<SObject> rs = new List<SObject>();
        for (Integer i = 0; i < n; i++) {
            SObject r = typ.newSObject();
            r.put('Name', 'Synthetic ' + i);
            r.put('OutboundEngagementTmplViewId', templates[spread ? i : 0].get('Id'));
            rs.add(r);
        }
        return rs;
    }
    static String states(Database.SaveResult[] saves) {
        List<String> out = new List<String>();
        for (Database.SaveResult s : saves) {
            out.add(s.isSuccess() ? 'OK' : String.valueOf(s.getErrors()[0].getStatusCode()));
        }
        return String.join(out, ',');
    }
    static String run(String mode, Integer n, Boolean spread) {
        String out;
        try {
            List<SObject> templates = Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1');
            List<SObject> rs = rows(templates, n, spread);
            if (mode == 'partialDefault') {
                out = states(Database.insert(rs, false));
            } else if (mode == 'partialSystem') {
                out = states(Database.insert(rs, false, AccessLevel.SYSTEM_MODE));
            } else if (mode == 'allOrNoneSystem') {
                out = states(Database.insert(rs, true, AccessLevel.SYSTEM_MODE));
            } else {
                insert rs;
                out = 'OK';
            }
        } catch (DmlException e) {
            out = e.getTypeName() + ':' + String.valueOf(e.getDmlType(0));
        } catch (Exception e) {
            out = e.getTypeName();
        }
        return mode + '|' + n + '|' + out;
    }
    @IsTest static void partialDefault() { System.assertEquals('partialDefault|1|FIELD_INTEGRITY_EXCEPTION', run('partialDefault', 1, false)); }
    @IsTest static void allOrNoneSystem() { System.assertEquals('allOrNoneSystem|1|System.DmlException:FIELD_INTEGRITY_EXCEPTION', run('allOrNoneSystem', 1, false)); }
    @IsTest static void statement() { System.assertEquals('statement|1|System.DmlException:FIELD_INTEGRITY_EXCEPTION', run('statement', 1, false)); }
    @IsTest static void partialSystemOne() { System.assertEquals('partialSystem|1|OK', run('partialSystem', 1, false)); }
    @IsTest static void partialSystemSpread() { System.assertEquals('partialSystem|2|OK,OK', run('partialSystem', 2, true)); }
}
