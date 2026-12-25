@IsTest
private class CrnNotesReadTest {
    private static String queriedAnswer() {
        insert new Case();
        SObject row = Database.query('SELECT Id FROM Case LIMIT 1')[0];
        try { List<SObject> r = row.getSObjects('AttachedContentNotes'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void queried() {
        String got;
        try { got = queriedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
