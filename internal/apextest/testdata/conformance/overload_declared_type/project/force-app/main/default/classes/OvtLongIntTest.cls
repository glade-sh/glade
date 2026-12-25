@IsTest
private class OvtLongIntTest {
    private static Long kept;
    private static Integer keptNarrow;
    private class Box {
        public Long held;
        public Long prop { get; set; }
        public Long give() { return held; }
    }
    private static String classCallParam(Long given) {  return OvtLongInt.m(given); }
    private static String classCallReversedParam(Long given) {  return OvtLongIntRev.m(given); }
    private static String instanceCallParam(Long given) { OvtLongInt one = new OvtLongInt(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Long given) { OvtLongIntRev two = new OvtLongIntRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Long given) {  return new OvtLongInt(0, given).got; }
    private static String constructedReversedParam(Long given) {  return new OvtLongIntRev(0, given).got; }
    private static String classCallAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLongInt.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtLongInt.m(holder.held);
        out += ';static=' + OvtLongInt.m(kept);
        out += ';element=' + OvtLongInt.m(rows[0]);
        out += ';get=' + OvtLongInt.m(rows.get(0));
        out += ';mapValue=' + OvtLongInt.m(named.get('k'));
        out += ';property=' + OvtLongInt.m(holder.prop);
        out += ';result=' + OvtLongInt.m(holder.give());
        out += ';castUp=' + OvtLongInt.m((Long) narrow);
        out += ';nullWide=' + OvtLongInt.m(none);
        out += ';ternaryWide=' + OvtLongInt.m(yes ? wide : none);
        for (Long each : rows) { out += ';loop=' + OvtLongInt.m(each); }
        out += ';narrowLocal=' + OvtLongInt.m(narrow);
        out += ';narrowStatic=' + OvtLongInt.m(keptNarrow);
        out += ';nullNarrow=' + OvtLongInt.m(noneNarrow);
        out += ';literal=' + OvtLongInt.m(7);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLongIntRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtLongIntRev.m(holder.held);
        out += ';static=' + OvtLongIntRev.m(kept);
        out += ';element=' + OvtLongIntRev.m(rows[0]);
        out += ';get=' + OvtLongIntRev.m(rows.get(0));
        out += ';mapValue=' + OvtLongIntRev.m(named.get('k'));
        out += ';property=' + OvtLongIntRev.m(holder.prop);
        out += ';result=' + OvtLongIntRev.m(holder.give());
        out += ';castUp=' + OvtLongIntRev.m((Long) narrow);
        out += ';nullWide=' + OvtLongIntRev.m(none);
        out += ';ternaryWide=' + OvtLongIntRev.m(yes ? wide : none);
        for (Long each : rows) { out += ';loop=' + OvtLongIntRev.m(each); }
        out += ';narrowLocal=' + OvtLongIntRev.m(narrow);
        out += ';narrowStatic=' + OvtLongIntRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtLongIntRev.m(noneNarrow);
        out += ';literal=' + OvtLongIntRev.m(7);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        OvtLongInt one = new OvtLongInt(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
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
        out += ';castUp=' + one.i((Long) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Long each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(7);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        OvtLongIntRev two = new OvtLongIntRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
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
        out += ';castUp=' + two.i((Long) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Long each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(7);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLongInt(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtLongInt(0, holder.held).got;
        out += ';static=' + new OvtLongInt(0, kept).got;
        out += ';element=' + new OvtLongInt(0, rows[0]).got;
        out += ';get=' + new OvtLongInt(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLongInt(0, named.get('k')).got;
        out += ';property=' + new OvtLongInt(0, holder.prop).got;
        out += ';result=' + new OvtLongInt(0, holder.give()).got;
        out += ';castUp=' + new OvtLongInt(0, (Long) narrow).got;
        out += ';nullWide=' + new OvtLongInt(0, none).got;
        out += ';ternaryWide=' + new OvtLongInt(0, yes ? wide : none).got;
        for (Long each : rows) { out += ';loop=' + new OvtLongInt(0, each).got; }
        out += ';narrowLocal=' + new OvtLongInt(0, narrow).got;
        out += ';narrowStatic=' + new OvtLongInt(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLongInt(0, noneNarrow).got;
        out += ';literal=' + new OvtLongInt(0, 7).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Integer narrow = 7;
        Long wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Long> rows = new List<Long>{ narrow };
        Map<String, Long> named = new Map<String, Long>{ 'k' => narrow };
        Long none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLongIntRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtLongIntRev(0, holder.held).got;
        out += ';static=' + new OvtLongIntRev(0, kept).got;
        out += ';element=' + new OvtLongIntRev(0, rows[0]).got;
        out += ';get=' + new OvtLongIntRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLongIntRev(0, named.get('k')).got;
        out += ';property=' + new OvtLongIntRev(0, holder.prop).got;
        out += ';result=' + new OvtLongIntRev(0, holder.give()).got;
        out += ';castUp=' + new OvtLongIntRev(0, (Long) narrow).got;
        out += ';nullWide=' + new OvtLongIntRev(0, none).got;
        out += ';ternaryWide=' + new OvtLongIntRev(0, yes ? wide : none).got;
        for (Long each : rows) { out += ';loop=' + new OvtLongIntRev(0, each).got; }
        out += ';narrowLocal=' + new OvtLongIntRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtLongIntRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLongIntRev(0, noneNarrow).got;
        out += ';literal=' + new OvtLongIntRev(0, 7).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
