@IsTest
private class OvtORecTest {
    private static Object kept;
    private static SObject keptNarrow;
    private class Box {
        public Object held;
        public Object prop { get; set; }
        public Object give() { return held; }
    }
    private static String classCallParam(Object given) {  return OvtORec.m(given); }
    private static String classCallReversedParam(Object given) {  return OvtORecRev.m(given); }
    private static String instanceCallParam(Object given) { OvtORec one = new OvtORec(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Object given) { OvtORecRev two = new OvtORecRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Object given) {  return new OvtORec(0, given).got; }
    private static String constructedReversedParam(Object given) {  return new OvtORecRev(0, given).got; }
    private static String classCallAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtORec.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtORec.m(holder.held);
        out += ';static=' + OvtORec.m(kept);
        out += ';element=' + OvtORec.m(rows[0]);
        out += ';get=' + OvtORec.m(rows.get(0));
        out += ';mapValue=' + OvtORec.m(named.get('k'));
        out += ';property=' + OvtORec.m(holder.prop);
        out += ';result=' + OvtORec.m(holder.give());
        out += ';castUp=' + OvtORec.m((Object) narrow);
        out += ';nullWide=' + OvtORec.m(none);
        out += ';ternaryWide=' + OvtORec.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtORec.m(each); }
        out += ';narrowLocal=' + OvtORec.m(narrow);
        out += ';narrowStatic=' + OvtORec.m(keptNarrow);
        out += ';nullNarrow=' + OvtORec.m(noneNarrow);
        out += ';literal=' + OvtORec.m(new Account());
        out += ';castDown=' + OvtORec.m((SObject) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtORecRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtORecRev.m(holder.held);
        out += ';static=' + OvtORecRev.m(kept);
        out += ';element=' + OvtORecRev.m(rows[0]);
        out += ';get=' + OvtORecRev.m(rows.get(0));
        out += ';mapValue=' + OvtORecRev.m(named.get('k'));
        out += ';property=' + OvtORecRev.m(holder.prop);
        out += ';result=' + OvtORecRev.m(holder.give());
        out += ';castUp=' + OvtORecRev.m((Object) narrow);
        out += ';nullWide=' + OvtORecRev.m(none);
        out += ';ternaryWide=' + OvtORecRev.m(yes ? wide : none);
        for (Object each : rows) { out += ';loop=' + OvtORecRev.m(each); }
        out += ';narrowLocal=' + OvtORecRev.m(narrow);
        out += ';narrowStatic=' + OvtORecRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtORecRev.m(noneNarrow);
        out += ';literal=' + OvtORecRev.m(new Account());
        out += ';castDown=' + OvtORecRev.m((SObject) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        OvtORec one = new OvtORec(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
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
        out += ';literal=' + one.i(new Account());
        out += ';castDown=' + one.i((SObject) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        OvtORecRev two = new OvtORecRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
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
        out += ';literal=' + two.i(new Account());
        out += ';castDown=' + two.i((SObject) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtORec(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtORec(0, holder.held).got;
        out += ';static=' + new OvtORec(0, kept).got;
        out += ';element=' + new OvtORec(0, rows[0]).got;
        out += ';get=' + new OvtORec(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtORec(0, named.get('k')).got;
        out += ';property=' + new OvtORec(0, holder.prop).got;
        out += ';result=' + new OvtORec(0, holder.give()).got;
        out += ';castUp=' + new OvtORec(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtORec(0, none).got;
        out += ';ternaryWide=' + new OvtORec(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtORec(0, each).got; }
        out += ';narrowLocal=' + new OvtORec(0, narrow).got;
        out += ';narrowStatic=' + new OvtORec(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtORec(0, noneNarrow).got;
        out += ';literal=' + new OvtORec(0, new Account()).got;
        out += ';castDown=' + new OvtORec(0, (SObject) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        SObject narrow = new Account();
        Object wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Object> rows = new List<Object>{ narrow };
        Map<String, Object> named = new Map<String, Object>{ 'k' => narrow };
        Object none;
        SObject noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtORecRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtORecRev(0, holder.held).got;
        out += ';static=' + new OvtORecRev(0, kept).got;
        out += ';element=' + new OvtORecRev(0, rows[0]).got;
        out += ';get=' + new OvtORecRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtORecRev(0, named.get('k')).got;
        out += ';property=' + new OvtORecRev(0, holder.prop).got;
        out += ';result=' + new OvtORecRev(0, holder.give()).got;
        out += ';castUp=' + new OvtORecRev(0, (Object) narrow).got;
        out += ';nullWide=' + new OvtORecRev(0, none).got;
        out += ';ternaryWide=' + new OvtORecRev(0, yes ? wide : none).got;
        for (Object each : rows) { out += ';loop=' + new OvtORecRev(0, each).got; }
        out += ';narrowLocal=' + new OvtORecRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtORecRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtORecRev(0, noneNarrow).got;
        out += ';literal=' + new OvtORecRev(0, new Account()).got;
        out += ';castDown=' + new OvtORecRev(0, (SObject) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
