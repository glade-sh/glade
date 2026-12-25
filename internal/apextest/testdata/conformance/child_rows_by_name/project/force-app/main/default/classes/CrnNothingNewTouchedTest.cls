@IsTest
private class CrnNothingNewTouchedTest {
    private static String freshAnswer() {
        Type child = Type.forName('NoSuc' + 'hThing');
        Object o = child == null ? null : child.newInstance();
        SObject fresh = new Case();
        try { List<SObject> r = fresh.getSObjects('NoSuchRows'); return r == null ? 'null' : 'size ' + r.size(); } catch (Exception e) { return e.getTypeName() + ': ' + e.getMessage(); }
    }
    @IsTest static void fresh() {
        String got;
        try { got = freshAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
