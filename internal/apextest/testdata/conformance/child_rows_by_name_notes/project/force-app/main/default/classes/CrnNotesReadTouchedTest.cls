@IsTest
private class CrnNotesReadTouchedTest {
    private static String queriedAnswer() {
        Type child = Type.forName('AttachedC' + 'ontentNote');
        Object o = child == null ? null : child.newInstance();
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
