@IsTest(SeeAllData=true)
private class OtvWideProbeTest {
    static final String BASE = 'SELECT Id FROM OutboundEngagementTmplView';
    static String count(String soql) {
        try { return 'rows:' + Database.query(soql).size(); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countOf(String soql) {
        try { return 'count:' + Database.countQuery(soql); } catch (Exception e) { return e.getTypeName(); }
    }
    static String countAccess(String soql) {
        try { return 'count:' + Database.countQuery(soql, AccessLevel.SYSTEM_MODE); } catch (Exception e) { return e.getTypeName(); }
    }
    static String insertRows(String mode) {
        String out;
        try {
            List<SObject> templates = Database.query(BASE);
            Schema.SObjectType typ = Schema.getGlobalDescribe().get('OutboundEngmtContentRsrc');
            List<SObject> rs = new List<SObject>();
            for (Integer i = 0; i < 2; i++) {
                SObject r = typ.newSObject();
                r.put('Name', 'Synthetic wide ' + i);
                r.put('OutboundEngagementTmplViewId', templates[i].get('Id'));
                rs.add(r);
            }
            if (mode == 'partialDefault') {
                List<String> states = new List<String>();
                for (Database.SaveResult s : Database.insert(rs, false)) {
                    states.add(s.isSuccess() ? 'OK' : String.valueOf(s.getErrors()[0].getStatusCode()));
                }
                out = String.join(states, ',');
            } else {
                insert rs;
                out = 'OK';
            }
        } catch (DmlException e) {
            out = e.getTypeName() + ':' + String.valueOf(e.getDmlType(0));
        } catch (Exception e) {
            out = e.getTypeName();
        }
        return mode + '|2|' + out;
    }
    // Org shape: plain Developer, no LiveAgent or LiveMessage.
    @IsTest static void plainShape() { System.assertEquals('rows:15', count(BASE + ' LIMIT 1')); }
    // WHERE on Id with bound values.
    @IsTest static void whereIdValues() {
        String out;
        try {
            List<SObject> rows = Database.query(BASE);
            Id firstId = (Id) rows[0].get('Id');
            List<Id> twoIds = new List<Id>{ (Id) rows[0].get('Id'), (Id) rows[1].get('Id') };
            Integer eq = Database.query(BASE + ' WHERE Id = :firstId').size();
            Integer inList = Database.query(BASE + ' WHERE Id IN :twoIds').size();
            Integer ne = Database.query(BASE + ' WHERE Id != :firstId LIMIT 1').size();
            out = 'eq:' + eq + '|in:' + inList + '|ne:' + ne;
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('eq:1|in:2|ne:14', out);
    }
    // COUNT() with a filter, with LIMIT, and with an AccessLevel argument.
    @IsTest static void countShapes() {
        String out = countOf('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null')
            + ',' + countOf('SELECT COUNT() FROM OutboundEngagementTmplView LIMIT 1')
            + ',' + countAccess('SELECT COUNT() FROM OutboundEngagementTmplView');
        System.assertEquals('System.ExternalObjectException,System.ExternalObjectException,System.ExternalObjectException', out);
    }
    // The id the view returns.
    @IsTest static void idShape() {
        String out;
        try {
            Id i = (Id) Database.query(BASE + ' LIMIT 1')[0].get('Id');
            out = String.valueOf(i.getSObjectType()) + '|' + String.valueOf(i).left(3) + '|' + String.valueOf(i).length();
        } catch (Exception e) {
            out = e.getTypeName();
        }
        System.assertEquals('AIMetric|a00|18', out);
    }
    // Two rows on the routes captured with one row.
    @IsTest static void insertTwoPartialDefault() { System.assertEquals('partialDefault|2|OK,OK', insertRows('partialDefault')); }
    @IsTest static void insertTwoStatement() { System.assertEquals('statement|2|OK', insertRows('statement')); }
}
