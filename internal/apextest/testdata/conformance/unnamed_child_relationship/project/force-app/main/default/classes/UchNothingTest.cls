@IsTest
private class UchNothingTest {
    private static String strictJsonAnswer() {
        try { return JSON.serialize(JSON.deserializeStrict('{"NoSuchRows":{"totalSize":0,"done":true,"records":[]}}', User.class)); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void strictJson() {
        String got;
        try { got = strictJsonAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String subqueryAnswer() {
        try { return 'rows ' + Database.query('SELECT Id, (SELECT Id FROM NoSuchRows) FROM User LIMIT 1').size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void subquery() {
        String got;
        try { got = subqueryAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
