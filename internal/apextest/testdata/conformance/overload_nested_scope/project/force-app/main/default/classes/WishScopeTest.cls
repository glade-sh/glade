@IsTest
private class WishScopeTest {
    private static String qualifiedArgAnswer() {
        Object o = new WishArg();
        return WishStaticSub.go(o);
    }
    @IsTest static void qualifiedArg() {
        String got;
        try { got = qualifiedArgAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String unqualifiedArgAnswer() {
        Object o = new WishArg();
        return WishStaticSub.unqualified(o);
    }
    @IsTest static void unqualifiedArg() {
        String got;
        try { got = unqualifiedArgAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String qualifiedOtherAnswer() {
        Object o = new WishOther();
        return WishStaticSub.go(o);
    }
    @IsTest static void qualifiedOther() {
        String got;
        try { got = qualifiedOtherAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String unqualifiedOtherAnswer() {
        Object o = new WishOther();
        return WishStaticSub.unqualified(o);
    }
    @IsTest static void unqualifiedOther() {
        String got;
        try { got = unqualifiedOtherAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothInOneCallAnswer() {
        String out = '';
        for (Object o : new List<Object>{ new WishOther(), new WishArg(), new WishOther(), null }) { out += WishStaticSub.go(o) + ',' + WishStaticSub.unqualified(o) + ';'; }
        return out;
    }
    @IsTest static void bothInOneCall() {
        String got;
        try { got = bothInOneCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String otherDirectAnswer() {
        return WishStaticSub.go(new WishOther());
    }
    @IsTest static void otherDirect() {
        String got;
        try { got = otherDirectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String argDirectAnswer() {
        return WishStaticSub.go(new WishArg());
    }
    @IsTest static void argDirect() {
        String got;
        try { got = argDirectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String outerOnlyAnswer() {
        Object o = new WishArg();
        return 'object=' + new WishOuterAlone.Part().run(o) + ';arg=' + new WishOuterAlone.Part().runArg(new WishArg());
    }
    @IsTest static void outerOnly() {
        String got;
        try { got = outerOnlyAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String namedAnswer() {
        return 'named=' + new WishOuterNamed.Part().run() + ';own=' + new WishOuterNamed.Part().own();
    }
    @IsTest static void named() {
        String got;
        try { got = namedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
