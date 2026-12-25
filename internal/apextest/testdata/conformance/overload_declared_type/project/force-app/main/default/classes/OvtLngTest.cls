@IsTest
private class OvtLngTest {
    private static Object kept;
    private static Long keptNarrow;
    private class Box {
        public Object held;
        public Object prop { get; set; }
        public Object give() { return held; }
    }
    private static String classCallParam(Object given) {  return OvtLng.m(given); }
    private static String classCallReversedParam(Object given) {  return OvtLngRev.m(given); }
    private static String instanceCallParam(Object given) { OvtLng one = new OvtLng(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Object given) { OvtLngRev two = new OvtLngRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Object given) {  return new OvtLng(0, given).got; }
    private static String constructedReversedParam(Object given) {  return new OvtLngRev(0, given).got; }
    private static String classCallAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLng.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtLng.m(holder.held);
        out += ';static=' + OvtLng.m(kept);
        out += ';element=' + OvtLng.m(rows[0]);
        out += ';get=' + OvtLng.m(rows.get(0));
        out += ';mapValue=' + OvtLng.m(named.get('k'));
        out += ';property=' + OvtLng.m(holder.prop);
        out += ';result=' + OvtLng.m(holder.give());
        out += ';castUp=' + OvtLng.m((Object) narrow);
        out += ';nullWide=' + OvtLng.m(none);
        out += ';ternaryWide=' + OvtLng.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtLng.m(each); }
        out += ';narrowLocal=' + OvtLng.m(narrow);
        out += ';narrowStatic=' + OvtLng.m(keptNarrow);
        out += ';nullNarrow=' + OvtLng.m(noneNarrow);
        out += ';literal=' + OvtLng.m(7L);
        out += ';castDown=' + OvtLng.m((Long) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLngRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtLngRev.m(holder.held);
        out += ';static=' + OvtLngRev.m(kept);
        out += ';element=' + OvtLngRev.m(rows[0]);
        out += ';get=' + OvtLngRev.m(rows.get(0));
        out += ';mapValue=' + OvtLngRev.m(named.get('k'));
        out += ';property=' + OvtLngRev.m(holder.prop);
        out += ';result=' + OvtLngRev.m(holder.give());
        out += ';castUp=' + OvtLngRev.m((Object) narrow);
        out += ';nullWide=' + OvtLngRev.m(none);
        out += ';ternaryWide=' + OvtLngRev.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtLngRev.m(each); }
        out += ';narrowLocal=' + OvtLngRev.m(narrow);
        out += ';narrowStatic=' + OvtLngRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtLngRev.m(noneNarrow);
        out += ';literal=' + OvtLngRev.m(7L);
        out += ';castDown=' + OvtLngRev.m((Long) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        OvtLng one = new OvtLng(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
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
        out += ';literal=' + one.i(7L);
        out += ';castDown=' + one.i((Long) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        OvtLngRev two = new OvtLngRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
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
        out += ';literal=' + two.i(7L);
        out += ';castDown=' + two.i((Long) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLng(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtLng(0, holder.held).got;
        out += ';static=' + new OvtLng(0, kept).got;
        out += ';element=' + new OvtLng(0, rows[0]).got;
        out += ';get=' + new OvtLng(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLng(0, named.get('k')).got;
        out += ';property=' + new OvtLng(0, holder.prop).got;
        out += ';result=' + new OvtLng(0, holder.give()).got;
        out += ';castUp=' + new OvtLng(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtLng(0, none).got;
        out += ';ternaryWide=' + new OvtLng(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtLng(0, each).got; }
        out += ';narrowLocal=' + new OvtLng(0, narrow).got;
        out += ';narrowStatic=' + new OvtLng(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLng(0, noneNarrow).got;
        out += ';literal=' + new OvtLng(0, 7L).got;
        out += ';castDown=' + new OvtLng(0, (Long) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Long narrow = 7L;
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLngRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtLngRev(0, holder.held).got;
        out += ';static=' + new OvtLngRev(0, kept).got;
        out += ';element=' + new OvtLngRev(0, rows[0]).got;
        out += ';get=' + new OvtLngRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLngRev(0, named.get('k')).got;
        out += ';property=' + new OvtLngRev(0, holder.prop).got;
        out += ';result=' + new OvtLngRev(0, holder.give()).got;
        out += ';castUp=' + new OvtLngRev(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtLngRev(0, none).got;
        out += ';ternaryWide=' + new OvtLngRev(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtLngRev(0, each).got; }
        out += ';narrowLocal=' + new OvtLngRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtLngRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLngRev(0, noneNarrow).got;
        out += ';literal=' + new OvtLngRev(0, 7L).got;
        out += ';castDown=' + new OvtLngRev(0, (Long) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
