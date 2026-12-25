@IsTest
private class OvtTextTest {
    private static Object kept;
    private static String keptNarrow;
    private class Box {
        public Object held;
        public Object prop { get; set; }
        public Object give() { return held; }
    }
    private static String classCallParam(Object given) {  return OvtText.m(given); }
    private static String classCallReversedParam(Object given) {  return OvtTextRev.m(given); }
    private static String instanceCallParam(Object given) { OvtText one = new OvtText(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Object given) { OvtTextRev two = new OvtTextRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Object given) {  return new OvtText(0, given).got; }
    private static String constructedReversedParam(Object given) {  return new OvtTextRev(0, given).got; }
    private static String classCallAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtText.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtText.m(holder.held);
        out += ';static=' + OvtText.m(kept);
        out += ';element=' + OvtText.m(rows[0]);
        out += ';get=' + OvtText.m(rows.get(0));
        out += ';mapValue=' + OvtText.m(named.get('k'));
        out += ';property=' + OvtText.m(holder.prop);
        out += ';result=' + OvtText.m(holder.give());
        out += ';castUp=' + OvtText.m((Object) narrow);
        out += ';nullWide=' + OvtText.m(none);
        out += ';ternaryWide=' + OvtText.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtText.m(each); }
        out += ';narrowLocal=' + OvtText.m(narrow);
        out += ';narrowStatic=' + OvtText.m(keptNarrow);
        out += ';nullNarrow=' + OvtText.m(noneNarrow);
        out += ';literal=' + OvtText.m('x');
        out += ';castDown=' + OvtText.m((String) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtTextRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtTextRev.m(holder.held);
        out += ';static=' + OvtTextRev.m(kept);
        out += ';element=' + OvtTextRev.m(rows[0]);
        out += ';get=' + OvtTextRev.m(rows.get(0));
        out += ';mapValue=' + OvtTextRev.m(named.get('k'));
        out += ';property=' + OvtTextRev.m(holder.prop);
        out += ';result=' + OvtTextRev.m(holder.give());
        out += ';castUp=' + OvtTextRev.m((Object) narrow);
        out += ';nullWide=' + OvtTextRev.m(none);
        out += ';ternaryWide=' + OvtTextRev.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtTextRev.m(each); }
        out += ';narrowLocal=' + OvtTextRev.m(narrow);
        out += ';narrowStatic=' + OvtTextRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtTextRev.m(noneNarrow);
        out += ';literal=' + OvtTextRev.m('x');
        out += ';castDown=' + OvtTextRev.m((String) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        OvtText one = new OvtText(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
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
        out += ';literal=' + one.i('x');
        out += ';castDown=' + one.i((String) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        OvtTextRev two = new OvtTextRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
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
        out += ';literal=' + two.i('x');
        out += ';castDown=' + two.i((String) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtText(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtText(0, holder.held).got;
        out += ';static=' + new OvtText(0, kept).got;
        out += ';element=' + new OvtText(0, rows[0]).got;
        out += ';get=' + new OvtText(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtText(0, named.get('k')).got;
        out += ';property=' + new OvtText(0, holder.prop).got;
        out += ';result=' + new OvtText(0, holder.give()).got;
        out += ';castUp=' + new OvtText(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtText(0, none).got;
        out += ';ternaryWide=' + new OvtText(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtText(0, each).got; }
        out += ';narrowLocal=' + new OvtText(0, narrow).got;
        out += ';narrowStatic=' + new OvtText(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtText(0, noneNarrow).got;
        out += ';literal=' + new OvtText(0, 'x').got;
        out += ';castDown=' + new OvtText(0, (String) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        String narrow = 'x';
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        String noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtTextRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtTextRev(0, holder.held).got;
        out += ';static=' + new OvtTextRev(0, kept).got;
        out += ';element=' + new OvtTextRev(0, rows[0]).got;
        out += ';get=' + new OvtTextRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtTextRev(0, named.get('k')).got;
        out += ';property=' + new OvtTextRev(0, holder.prop).got;
        out += ';result=' + new OvtTextRev(0, holder.give()).got;
        out += ';castUp=' + new OvtTextRev(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtTextRev(0, none).got;
        out += ';ternaryWide=' + new OvtTextRev(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtTextRev(0, each).got; }
        out += ';narrowLocal=' + new OvtTextRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtTextRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtTextRev(0, noneNarrow).got;
        out += ';literal=' + new OvtTextRev(0, 'x').got;
        out += ';castDown=' + new OvtTextRev(0, (String) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
