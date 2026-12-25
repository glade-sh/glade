@IsTest
private class OvtDecLongTest {
    private static Decimal kept;
    private static Long keptNarrow;
    private class Box {
        public Decimal held;
        public Decimal prop { get; set; }
        public Decimal give() { return held; }
    }
    private static String classCallParam(Decimal given) {  return OvtDecLong.m(given); }
    private static String classCallReversedParam(Decimal given) {  return OvtDecLongRev.m(given); }
    private static String instanceCallParam(Decimal given) { OvtDecLong one = new OvtDecLong(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Decimal given) { OvtDecLongRev two = new OvtDecLongRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Decimal given) {  return new OvtDecLong(0, given).got; }
    private static String constructedReversedParam(Decimal given) {  return new OvtDecLongRev(0, given).got; }
    private static String classCallAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDecLong.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtDecLong.m(holder.held);
        out += ';static=' + OvtDecLong.m(kept);
        out += ';element=' + OvtDecLong.m(rows[0]);
        out += ';get=' + OvtDecLong.m(rows.get(0));
        out += ';mapValue=' + OvtDecLong.m(named.get('k'));
        out += ';property=' + OvtDecLong.m(holder.prop);
        out += ';result=' + OvtDecLong.m(holder.give());
        out += ';castUp=' + OvtDecLong.m((Decimal) narrow);
        out += ';nullWide=' + OvtDecLong.m(none);
        out += ';ternaryWide=' + OvtDecLong.m(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + OvtDecLong.m(each); }
        out += ';narrowLocal=' + OvtDecLong.m(narrow);
        out += ';narrowStatic=' + OvtDecLong.m(keptNarrow);
        out += ';nullNarrow=' + OvtDecLong.m(noneNarrow);
        out += ';literal=' + OvtDecLong.m(7L);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDecLongRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtDecLongRev.m(holder.held);
        out += ';static=' + OvtDecLongRev.m(kept);
        out += ';element=' + OvtDecLongRev.m(rows[0]);
        out += ';get=' + OvtDecLongRev.m(rows.get(0));
        out += ';mapValue=' + OvtDecLongRev.m(named.get('k'));
        out += ';property=' + OvtDecLongRev.m(holder.prop);
        out += ';result=' + OvtDecLongRev.m(holder.give());
        out += ';castUp=' + OvtDecLongRev.m((Decimal) narrow);
        out += ';nullWide=' + OvtDecLongRev.m(none);
        out += ';ternaryWide=' + OvtDecLongRev.m(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + OvtDecLongRev.m(each); }
        out += ';narrowLocal=' + OvtDecLongRev.m(narrow);
        out += ';narrowStatic=' + OvtDecLongRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtDecLongRev.m(noneNarrow);
        out += ';literal=' + OvtDecLongRev.m(7L);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        OvtDecLong one = new OvtDecLong(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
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
        out += ';castUp=' + one.i((Decimal) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(7L);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        OvtDecLongRev two = new OvtDecLongRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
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
        out += ';castUp=' + two.i((Decimal) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(7L);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDecLong(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtDecLong(0, holder.held).got;
        out += ';static=' + new OvtDecLong(0, kept).got;
        out += ';element=' + new OvtDecLong(0, rows[0]).got;
        out += ';get=' + new OvtDecLong(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDecLong(0, named.get('k')).got;
        out += ';property=' + new OvtDecLong(0, holder.prop).got;
        out += ';result=' + new OvtDecLong(0, holder.give()).got;
        out += ';castUp=' + new OvtDecLong(0, (Decimal) narrow).got;
        out += ';nullWide=' + new OvtDecLong(0, none).got;
        out += ';ternaryWide=' + new OvtDecLong(0, yes ? wide : none).got;
        for (Decimal each : rows) { out += ';loop=' + new OvtDecLong(0, each).got; }
        out += ';narrowLocal=' + new OvtDecLong(0, narrow).got;
        out += ';narrowStatic=' + new OvtDecLong(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDecLong(0, noneNarrow).got;
        out += ';literal=' + new OvtDecLong(0, 7L).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Long narrow = 7L;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Long noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDecLongRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtDecLongRev(0, holder.held).got;
        out += ';static=' + new OvtDecLongRev(0, kept).got;
        out += ';element=' + new OvtDecLongRev(0, rows[0]).got;
        out += ';get=' + new OvtDecLongRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDecLongRev(0, named.get('k')).got;
        out += ';property=' + new OvtDecLongRev(0, holder.prop).got;
        out += ';result=' + new OvtDecLongRev(0, holder.give()).got;
        out += ';castUp=' + new OvtDecLongRev(0, (Decimal) narrow).got;
        out += ';nullWide=' + new OvtDecLongRev(0, none).got;
        out += ';ternaryWide=' + new OvtDecLongRev(0, yes ? wide : none).got;
        for (Decimal each : rows) { out += ';loop=' + new OvtDecLongRev(0, each).got; }
        out += ';narrowLocal=' + new OvtDecLongRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtDecLongRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDecLongRev(0, noneNarrow).got;
        out += ';literal=' + new OvtDecLongRev(0, 7L).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
