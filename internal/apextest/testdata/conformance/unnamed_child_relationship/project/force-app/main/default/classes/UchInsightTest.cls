@IsTest
private class UchInsightTest {
    private static String listedAnswer() {
        Integer named = 0;
        String names = '';
        for (Schema.ChildRelationship c : Account.SObjectType.getDescribe().getChildRelationships()) {
            if (String.valueOf(c.getChildSObject()) == 'AIInsightValue') { named++; names += c.getField() + '=' + c.getRelationshipName() + ' '; }
        }
        return 'object ' + Schema.getGlobalDescribe().containsKey('AIInsightValue') + ' ' + named + ' ' + names;
    }
    @IsTest static void listed() {
        String got;
        try { got = listedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String freshAnswer() {
        try { List<SObject> r = new Account().getSObjects('AIInsightValues'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void fresh() {
        String got;
        try { got = freshAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String freshTouchedAnswer() {
        Type child = Type.forName('AI' + 'InsightValue');
        Object o = child == null ? null : child.newInstance();
        try { List<SObject> r = new Account().getSObjects('AIInsightValues'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void freshTouched() {
        String got;
        try { got = freshTouchedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String queriedAnswer() {
        insert new Account(Name = 'a');
        SObject row = Database.query('SELECT Id FROM Account LIMIT 1')[0];
        try { List<SObject> r = row.getSObjects('AIInsightValues'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void queried() {
        String got;
        try { got = queriedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subqueryAnswer() {
        insert new Account(Name = 'a');
        try { return 'rows ' + Database.query('SELECT Id, (SELECT Id FROM AIInsightValues) FROM Account LIMIT 1').size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void subquery() {
        String got;
        try { got = subqueryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String strictJsonAnswer() {
        try { return JSON.serialize(JSON.deserializeStrict('{"AIInsightValues":{"totalSize":0,"done":true,"records":[]}}', Account.class)); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void strictJson() {
        String got;
        try { got = strictJsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String looseJsonAnswer() {
        try { return JSON.serialize(JSON.deserialize('{"AIInsightValues":{"totalSize":0,"done":true,"records":[]}}', Account.class)); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void looseJson() {
        String got;
        try { got = looseJsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
