@IsTest
private class OvtIntTest {
    private static Object kept;
    private static Integer keptNarrow;
    private class Box {
        public Object held;
        public Object prop { get; set; }
        public Object give() { return held; }
    }
    private static String classCallParam(Object given) {  return OvtInt.m(given); }
    private static String classCallReversedParam(Object given) {  return OvtIntRev.m(given); }
    private static String instanceCallParam(Object given) { OvtInt one = new OvtInt(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Object given) { OvtIntRev two = new OvtIntRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Object given) {  return new OvtInt(0, given).got; }
    private static String constructedReversedParam(Object given) {  return new OvtIntRev(0, given).got; }
    private static String classCallAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtInt.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtInt.m(holder.held);
        out += ';static=' + OvtInt.m(kept);
        out += ';element=' + OvtInt.m(rows[0]);
        out += ';get=' + OvtInt.m(rows.get(0));
        out += ';mapValue=' + OvtInt.m(named.get('k'));
        out += ';property=' + OvtInt.m(holder.prop);
        out += ';result=' + OvtInt.m(holder.give());
        out += ';castUp=' + OvtInt.m((Object) narrow);
        out += ';nullWide=' + OvtInt.m(none);
        out += ';ternaryWide=' + OvtInt.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtInt.m(each); }
        out += ';narrowLocal=' + OvtInt.m(narrow);
        out += ';narrowStatic=' + OvtInt.m(keptNarrow);
        out += ';nullNarrow=' + OvtInt.m(noneNarrow);
        out += ';literal=' + OvtInt.m(7);
        out += ';castDown=' + OvtInt.m((Integer) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtIntRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtIntRev.m(holder.held);
        out += ';static=' + OvtIntRev.m(kept);
        out += ';element=' + OvtIntRev.m(rows[0]);
        out += ';get=' + OvtIntRev.m(rows.get(0));
        out += ';mapValue=' + OvtIntRev.m(named.get('k'));
        out += ';property=' + OvtIntRev.m(holder.prop);
        out += ';result=' + OvtIntRev.m(holder.give());
        out += ';castUp=' + OvtIntRev.m((Object) narrow);
        out += ';nullWide=' + OvtIntRev.m(none);
        out += ';ternaryWide=' + OvtIntRev.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtIntRev.m(each); }
        out += ';narrowLocal=' + OvtIntRev.m(narrow);
        out += ';narrowStatic=' + OvtIntRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtIntRev.m(noneNarrow);
        out += ';literal=' + OvtIntRev.m(7);
        out += ';castDown=' + OvtIntRev.m((Integer) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        OvtInt one = new OvtInt(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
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
        out += ';literal=' + one.i(7);
        out += ';castDown=' + one.i((Integer) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        OvtIntRev two = new OvtIntRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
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
        out += ';literal=' + two.i(7);
        out += ';castDown=' + two.i((Integer) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtInt(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtInt(0, holder.held).got;
        out += ';static=' + new OvtInt(0, kept).got;
        out += ';element=' + new OvtInt(0, rows[0]).got;
        out += ';get=' + new OvtInt(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtInt(0, named.get('k')).got;
        out += ';property=' + new OvtInt(0, holder.prop).got;
        out += ';result=' + new OvtInt(0, holder.give()).got;
        out += ';castUp=' + new OvtInt(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtInt(0, none).got;
        out += ';ternaryWide=' + new OvtInt(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtInt(0, each).got; }
        out += ';narrowLocal=' + new OvtInt(0, narrow).got;
        out += ';narrowStatic=' + new OvtInt(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtInt(0, noneNarrow).got;
        out += ';literal=' + new OvtInt(0, 7).got;
        out += ';castDown=' + new OvtInt(0, (Integer) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Integer narrow = 7;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtIntRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtIntRev(0, holder.held).got;
        out += ';static=' + new OvtIntRev(0, kept).got;
        out += ';element=' + new OvtIntRev(0, rows[0]).got;
        out += ';get=' + new OvtIntRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtIntRev(0, named.get('k')).got;
        out += ';property=' + new OvtIntRev(0, holder.prop).got;
        out += ';result=' + new OvtIntRev(0, holder.give()).got;
        out += ';castUp=' + new OvtIntRev(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtIntRev(0, none).got;
        out += ';ternaryWide=' + new OvtIntRev(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtIntRev(0, each).got; }
        out += ';narrowLocal=' + new OvtIntRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtIntRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtIntRev(0, noneNarrow).got;
        out += ';literal=' + new OvtIntRev(0, 7).got;
        out += ';castDown=' + new OvtIntRev(0, (Integer) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
