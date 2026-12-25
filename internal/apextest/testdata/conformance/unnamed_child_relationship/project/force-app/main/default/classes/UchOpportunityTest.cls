@IsTest
private class UchOpportunityTest {
    private static String listedAnswer() {
        Integer named = 0;
        String names = '';
        for (Schema.ChildRelationship c : User.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(c.getChildSObject()) == 'Opportunity') { named++; names += c.getField() + '=' + c.getRelationshipName() + ' '; }
        }
        return 'object ' + Schema.getGlobalDescribe().containsKey('Opportunity') + ' ' + named + ' ' + names;
    }
    @IsTest static void listed() {
        String got;
        try { got = listedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String freshAnswer() {
        try { List<SObject> r = new User().getSObjects('Opportunities'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void fresh() {
        String got;
        try { got = freshAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String freshTouchedAnswer() {
        Type child = Type.forName('Op' + 'portunity');
        Object o = child == null ? null : child.newInstance();
        try { List<SObject> r = new User().getSObjects('Opportunities'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void freshTouched() {
        String got;
        try { got = freshTouchedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String queriedAnswer() {
        SObject row = Database.query('SELECT Id FROM User LIMIT 1')[0];
        try { List<SObject> r = row.getSObjects('Opportunities'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void queried() {
        String got;
        try { got = queriedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subqueryAnswer() {
        try { return 'rows ' + Database.query('SELECT Id, (SELECT Id FROM Opportunities) FROM User LIMIT 1').size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void subquery() {
        String got;
        try { got = subqueryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String strictJsonAnswer() {
        try { return JSON.serialize(JSON.deserializeStrict('{"Opportunities":{"totalSize":0,"done":true,"records":[]}}', User.class)); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void strictJson() {
        String got;
        try { got = strictJsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String looseJsonAnswer() {
        try { return JSON.serialize(JSON.deserialize('{"Opportunities":{"totalSize":0,"done":true,"records":[]}}', User.class)); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void looseJson() {
        String got;
        try { got = looseJsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
