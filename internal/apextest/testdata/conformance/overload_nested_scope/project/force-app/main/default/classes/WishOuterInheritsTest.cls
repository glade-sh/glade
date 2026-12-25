@IsTest
private class WishOuterInheritsTest {
    private static String withArgAnswer() {
        Object o = new WishArg();
        return new WishOuterInherits.Part().run(o) + ',' + new WishOuterInherits.Part().runArg(new WishArg());
    }
    @IsTest static void withArg() {
        String got;
        try { got = withArgAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String withOtherAnswer() {
        Object o = new WishOther();
        return new WishOuterInherits.Part().run(o) + ',' + new WishOuterInherits.Part().runArg(new WishArg());
    }
    @IsTest static void withOther() {
        String got;
        try { got = withOtherAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
