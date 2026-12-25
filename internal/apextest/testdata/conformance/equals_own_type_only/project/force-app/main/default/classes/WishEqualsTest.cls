@IsTest
private class WishEqualsTest {
    private static String declaredEqualAnswer() {
        return '' + new WishEquals(1).equals(new WishEquals(1));
    }
    @IsTest static void declaredEqual() {
        String got;
        try { got = declaredEqualAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String declaredUnequalAnswer() {
        return '' + new WishEquals(1).equals(new WishEquals(2));
    }
    @IsTest static void declaredUnequal() {
        String got;
        try { got = declaredUnequalAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String declaredNullAnswer() {
        WishEquals w;
        return '' + new WishEquals(1).equals(w);
    }
    @IsTest static void declaredNull() {
        String got;
        try { got = declaredNullAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String nullLiteralAnswer() {
        return '' + new WishEquals(1).equals(null);
    }
    @IsTest static void nullLiteral() {
        String got;
        try { got = nullLiteralAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String throughObjectAnswer() {
        Object a = new WishEquals(1); Object b = new WishEquals(1);
        return '' + a.equals(b);
    }
    @IsTest static void throughObject() {
        String got;
        try { got = throughObjectAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String operatorAnswer() {
        return 'equal=' + (new WishEquals(1) == new WishEquals(1)) + ';unequal=' + (new WishEquals(1) == new WishEquals(2)) + ';not=' + (new WishEquals(1) != new WishEquals(1));
    }
    @IsTest static void operator() {
        String got;
        try { got = operatorAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String operatorObjectsAnswer() {
        Object a = new WishEquals(1); Object b = new WishEquals(1);
        return 'both=' + (a == b) + ';left=' + (new WishEquals(1) == b) + ';right=' + (a == new WishEquals(1));
    }
    @IsTest static void operatorObjects() {
        String got;
        try { got = operatorObjectsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String operatorNullAnswer() {
        WishEquals none;
        return 'left=' + (none == new WishEquals(1)) + ';right=' + (new WishEquals(1) == none);
    }
    @IsTest static void operatorNull() {
        String got;
        try { got = operatorNullAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String setsAnswer() {
        Set<WishEquals> s = new Set<WishEquals>{ new WishEquals(1), new WishEquals(1), new WishEquals(2) };
        Set<Object> t = new Set<Object>{ new WishEquals(1), new WishEquals(1) };
        return 'size=' + s.size() + ';contains=' + s.contains(new WishEquals(1)) + ';objects=' + t.size();
    }
    @IsTest static void sets() {
        String got;
        try { got = setsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String mapsAnswer() {
        Map<WishEquals, String> m = new Map<WishEquals, String>{ new WishEquals(1) => 'a' };
        m.put(new WishEquals(1), 'b');
        return 'size=' + m.size() + ';get=' + m.get(new WishEquals(1));
    }
    @IsTest static void maps() {
        String got;
        try { got = mapsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String listsAnswer() {
        List<WishEquals> l = new List<WishEquals>{ new WishEquals(1) };
        return 'contains=' + l.contains(new WishEquals(1)) + ';index=' + l.indexOf(new WishEquals(1)) + ';equal=' + (l == new List<WishEquals>{ new WishEquals(1) });
    }
    @IsTest static void lists() {
        String got;
        try { got = listsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String assertEqualsAnswer() {
        Boolean ok = true;
        System.assertEquals(new WishEquals(1), new WishEquals(1));
        return 'passed';
    }
    @IsTest static void assertEquals() {
        String got;
        try { got = assertEqualsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String bothAnswer() {
        Object o = new WishEqualsBoth(1);
        WishEqualsBoth b = new WishEqualsBoth(1);
        return 'object=' + new WishEqualsBoth(1).equals(o) + ';declared=' + new WishEqualsBoth(1).equals(b) + ';operator=' + (new WishEqualsBoth(1) == b) + ';operatorObject=' + (new WishEqualsBoth(1) == o) + ';set=' + new Set<WishEqualsBoth>{ new WishEqualsBoth(1), b }.size();
    }
    @IsTest static void both() {
        String got;
        try { got = bothAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String objectOnlyAnswer() {
        Object o = new WishEqualsObject(1);
        return 'object=' + new WishEqualsObject(1).equals(o) + ';declared=' + new WishEqualsObject(1).equals(new WishEqualsObject(1)) + ';operator=' + (new WishEqualsObject(1) == new WishEqualsObject(1)) + ';set=' + new Set<WishEqualsObject>{ new WishEqualsObject(1), new WishEqualsObject(1) }.size();
    }
    @IsTest static void objectOnly() {
        String got;
        try { got = objectOnlyAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String noHashAnswer() {
        return 'declared=' + new WishEqualsNoHash(1).equals(new WishEqualsNoHash(1)) + ';operator=' + (new WishEqualsNoHash(1) == new WishEqualsNoHash(1)) + ';set=' + new Set<WishEqualsNoHash>{ new WishEqualsNoHash(1), new WishEqualsNoHash(1) }.size();
    }
    @IsTest static void noHash() {
        String got;
        try { got = noHashAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String inheritedAnswer() {
        return 'declared=' + new WishEqualsSub(1).equals(new WishEqualsSub(1)) + ';operator=' + (new WishEqualsSub(1) == new WishEqualsSub(1)) + ';set=' + new Set<WishEqualsSub>{ new WishEqualsSub(1), new WishEqualsSub(1) }.size();
    }
    @IsTest static void inherited() {
        String got;
        try { got = inheritedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String noneAnswer() {
        Object o = new WishEqualsNone(1);
        WishEqualsNone n = new WishEqualsNone(1); Object same = n;
        return 'object=' + new WishEqualsNone(1).equals(o) + ';declared=' + new WishEqualsNone(1).equals(new WishEqualsNone(1)) + ';same=' + n.equals(same) + ';operator=' + (new WishEqualsNone(1) == new WishEqualsNone(1)) + ';set=' + new Set<WishEqualsNone>{ new WishEqualsNone(1), new WishEqualsNone(1) }.size();
    }
    @IsTest static void none() {
        String got;
        try { got = noneAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
