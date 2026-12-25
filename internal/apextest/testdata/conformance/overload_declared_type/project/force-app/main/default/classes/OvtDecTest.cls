@IsTest
private class OvtDecTest {
    private static Object kept;
    private static Decimal keptNarrow;
    private class Box {
        public Object held;
        public Object prop { get; set; }
        public Object give() { return held; }
    }
    private static String classCallParam(Object given) {  return OvtDec.m(given); }
    private static String classCallReversedParam(Object given) {  return OvtDecRev.m(given); }
    private static String instanceCallParam(Object given) { OvtDec one = new OvtDec(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Object given) { OvtDecRev two = new OvtDecRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Object given) {  return new OvtDec(0, given).got; }
    private static String constructedReversedParam(Object given) {  return new OvtDecRev(0, given).got; }
    private static String classCallAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDec.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtDec.m(holder.held);
        out += ';static=' + OvtDec.m(kept);
        out += ';element=' + OvtDec.m(rows[0]);
        out += ';get=' + OvtDec.m(rows.get(0));
        out += ';mapValue=' + OvtDec.m(named.get('k'));
        out += ';property=' + OvtDec.m(holder.prop);
        out += ';result=' + OvtDec.m(holder.give());
        out += ';castUp=' + OvtDec.m((Object) narrow);
        out += ';nullWide=' + OvtDec.m(none);
        out += ';ternaryWide=' + OvtDec.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtDec.m(each); }
        out += ';narrowLocal=' + OvtDec.m(narrow);
        out += ';narrowStatic=' + OvtDec.m(keptNarrow);
        out += ';nullNarrow=' + OvtDec.m(noneNarrow);
        out += ';literal=' + OvtDec.m(7.5);
        out += ';castDown=' + OvtDec.m((Decimal) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDecRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtDecRev.m(holder.held);
        out += ';static=' + OvtDecRev.m(kept);
        out += ';element=' + OvtDecRev.m(rows[0]);
        out += ';get=' + OvtDecRev.m(rows.get(0));
        out += ';mapValue=' + OvtDecRev.m(named.get('k'));
        out += ';property=' + OvtDecRev.m(holder.prop);
        out += ';result=' + OvtDecRev.m(holder.give());
        out += ';castUp=' + OvtDecRev.m((Object) narrow);
        out += ';nullWide=' + OvtDecRev.m(none);
        out += ';ternaryWide=' + OvtDecRev.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtDecRev.m(each); }
        out += ';narrowLocal=' + OvtDecRev.m(narrow);
        out += ';narrowStatic=' + OvtDecRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtDecRev.m(noneNarrow);
        out += ';literal=' + OvtDecRev.m(7.5);
        out += ';castDown=' + OvtDecRev.m((Decimal) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        OvtDec one = new OvtDec(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + one.i(wide);
        out += ';param=' + instanceCallParam(narrow);
        out += ';field=' + one.i(holder.held);
        out += ';static=' + one.i(kept);
        out += ';element=' + one.i(rows[0]);
        out += ';get=' + one.i(rows.get(0));
        out += ';mapValue=' + one.i(named.get('k'));
        out += ';property=' + one.i(holder.prop);
        out += ';result=' + one.i(holder.give());
        out += ';castUp=' + one.i((Object) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(7.5);
        out += ';castDown=' + one.i((Decimal) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        OvtDecRev two = new OvtDecRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + two.i(wide);
        out += ';param=' + instanceCallReversedParam(narrow);
        out += ';field=' + two.i(holder.held);
        out += ';static=' + two.i(kept);
        out += ';element=' + two.i(rows[0]);
        out += ';get=' + two.i(rows.get(0));
        out += ';mapValue=' + two.i(named.get('k'));
        out += ';property=' + two.i(holder.prop);
        out += ';result=' + two.i(holder.give());
        out += ';castUp=' + two.i((Object) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(7.5);
        out += ';castDown=' + two.i((Decimal) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDec(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtDec(0, holder.held).got;
        out += ';static=' + new OvtDec(0, kept).got;
        out += ';element=' + new OvtDec(0, rows[0]).got;
        out += ';get=' + new OvtDec(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDec(0, named.get('k')).got;
        out += ';property=' + new OvtDec(0, holder.prop).got;
        out += ';result=' + new OvtDec(0, holder.give()).got;
        out += ';castUp=' + new OvtDec(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtDec(0, none).got;
        out += ';ternaryWide=' + new OvtDec(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtDec(0, each).got; }
        out += ';narrowLocal=' + new OvtDec(0, narrow).got;
        out += ';narrowStatic=' + new OvtDec(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDec(0, noneNarrow).got;
        out += ';literal=' + new OvtDec(0, 7.5).got;
        out += ';castDown=' + new OvtDec(0, (Decimal) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Decimal narrow = 7.5;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Decimal noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDecRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtDecRev(0, holder.held).got;
        out += ';static=' + new OvtDecRev(0, kept).got;
        out += ';element=' + new OvtDecRev(0, rows[0]).got;
        out += ';get=' + new OvtDecRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDecRev(0, named.get('k')).got;
        out += ';property=' + new OvtDecRev(0, holder.prop).got;
        out += ';result=' + new OvtDecRev(0, holder.give()).got;
        out += ';castUp=' + new OvtDecRev(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtDecRev(0, none).got;
        out += ';ternaryWide=' + new OvtDecRev(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtDecRev(0, each).got; }
        out += ';narrowLocal=' + new OvtDecRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtDecRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDecRev(0, noneNarrow).got;
        out += ';literal=' + new OvtDecRev(0, 7.5).got;
        out += ';castDown=' + new OvtDecRev(0, (Decimal) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
