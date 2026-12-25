@IsTest
private class CrnContactsNewTouchedTest {
    private static String freshAnswer() {
        Type child = Type.forName('Con' + 'tact');
        Object o = child == null ? null : child.newInstance();
        SObject fresh = new Account();
        try { List<SObject> r = fresh.getSObjects('Contacts'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void fresh() {
        String got;
        try { got = freshAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
