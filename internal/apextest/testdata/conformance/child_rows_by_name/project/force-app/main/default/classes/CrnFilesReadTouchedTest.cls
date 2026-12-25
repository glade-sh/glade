@IsTest
private class CrnFilesReadTouchedTest {
    private static String queriedAnswer() {
        Type child = Type.forName('CombinedA' + 'ttachment');
        Object o = child == null ? null : child.newInstance();
        insert new Account(Name = 'a');
        SObject row = Database.query('SELECT Id FROM Account LIMIT 1')[0];
        try { List<SObject> r = row.getSObjects('CombinedAttachments'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void queried() {
        String got;
        try { got = queriedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
