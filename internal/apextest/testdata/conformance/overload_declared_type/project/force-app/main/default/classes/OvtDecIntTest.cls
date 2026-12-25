@IsTest
private class OvtDecIntTest {
    private static Decimal kept;
    private static Integer keptNarrow;
    private class Box {
        public Decimal held;
        public Decimal prop { get; set; }
        public Decimal give() { return held; }
    }
    private static String classCallParam(Decimal given) {  return OvtDecInt.m(given); }
    private static String classCallReversedParam(Decimal given) {  return OvtDecIntRev.m(given); }
    private static String instanceCallParam(Decimal given) { OvtDecInt one = new OvtDecInt(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Decimal given) { OvtDecIntRev two = new OvtDecIntRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Decimal given) {  return new OvtDecInt(0, given).got; }
    private static String constructedReversedParam(Decimal given) {  return new OvtDecIntRev(0, given).got; }
    private static String classCallAnswer() {
        Integer narrow = 7;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDecInt.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtDecInt.m(holder.held);
        out += ';static=' + OvtDecInt.m(kept);
        out += ';element=' + OvtDecInt.m(rows[0]);
        out += ';get=' + OvtDecInt.m(rows.get(0));
        out += ';mapValue=' + OvtDecInt.m(named.get('k'));
        out += ';property=' + OvtDecInt.m(holder.prop);
        out += ';result=' + OvtDecInt.m(holder.give());
        out += ';castUp=' + OvtDecInt.m((Decimal) narrow);
        out += ';nullWide=' + OvtDecInt.m(none);
        out += ';ternaryWide=' + OvtDecInt.m(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + OvtDecInt.m(each); }
        out += ';narrowLocal=' + OvtDecInt.m(narrow);
        out += ';narrowStatic=' + OvtDecInt.m(keptNarrow);
        out += ';nullNarrow=' + OvtDecInt.m(noneNarrow);
        out += ';literal=' + OvtDecInt.m(7);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Integer narrow = 7;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDecIntRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtDecIntRev.m(holder.held);
        out += ';static=' + OvtDecIntRev.m(kept);
        out += ';element=' + OvtDecIntRev.m(rows[0]);
        out += ';get=' + OvtDecIntRev.m(rows.get(0));
        out += ';mapValue=' + OvtDecIntRev.m(named.get('k'));
        out += ';property=' + OvtDecIntRev.m(holder.prop);
        out += ';result=' + OvtDecIntRev.m(holder.give());
        out += ';castUp=' + OvtDecIntRev.m((Decimal) narrow);
        out += ';nullWide=' + OvtDecIntRev.m(none);
        out += ';ternaryWide=' + OvtDecIntRev.m(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + OvtDecIntRev.m(each); }
        out += ';narrowLocal=' + OvtDecIntRev.m(narrow);
        out += ';narrowStatic=' + OvtDecIntRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtDecIntRev.m(noneNarrow);
        out += ';literal=' + OvtDecIntRev.m(7);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Integer narrow = 7;
        Decimal wide = narrow;
        OvtDecInt one = new OvtDecInt(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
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
        out += ';castUp=' + one.i((Decimal) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + one.i(each); }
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
        Decimal wide = narrow;
        OvtDecIntRev two = new OvtDecIntRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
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
        out += ';castUp=' + two.i((Decimal) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Decimal each : rows) { out += ';loop=' + two.i(each); }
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
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDecInt(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtDecInt(0, holder.held).got;
        out += ';static=' + new OvtDecInt(0, kept).got;
        out += ';element=' + new OvtDecInt(0, rows[0]).got;
        out += ';get=' + new OvtDecInt(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDecInt(0, named.get('k')).got;
        out += ';property=' + new OvtDecInt(0, holder.prop).got;
        out += ';result=' + new OvtDecInt(0, holder.give()).got;
        out += ';castUp=' + new OvtDecInt(0, (Decimal) narrow).got;
        out += ';nullWide=' + new OvtDecInt(0, none).got;
        out += ';ternaryWide=' + new OvtDecInt(0, yes ? wide : none).got;
        for (Decimal each : rows) { out += ';loop=' + new OvtDecInt(0, each).got; }
        out += ';narrowLocal=' + new OvtDecInt(0, narrow).got;
        out += ';narrowStatic=' + new OvtDecInt(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDecInt(0, noneNarrow).got;
        out += ';literal=' + new OvtDecInt(0, 7).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Integer narrow = 7;
        Decimal wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Decimal> rows = new List<Decimal>{ narrow };
        Map<String, Decimal> named = new Map<String, Decimal>{ 'k' => narrow };
        Decimal none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDecIntRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtDecIntRev(0, holder.held).got;
        out += ';static=' + new OvtDecIntRev(0, kept).got;
        out += ';element=' + new OvtDecIntRev(0, rows[0]).got;
        out += ';get=' + new OvtDecIntRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDecIntRev(0, named.get('k')).got;
        out += ';property=' + new OvtDecIntRev(0, holder.prop).got;
        out += ';result=' + new OvtDecIntRev(0, holder.give()).got;
        out += ';castUp=' + new OvtDecIntRev(0, (Decimal) narrow).got;
        out += ';nullWide=' + new OvtDecIntRev(0, none).got;
        out += ';ternaryWide=' + new OvtDecIntRev(0, yes ? wide : none).got;
        for (Decimal each : rows) { out += ';loop=' + new OvtDecIntRev(0, each).got; }
        out += ';narrowLocal=' + new OvtDecIntRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtDecIntRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDecIntRev(0, noneNarrow).got;
        out += ';literal=' + new OvtDecIntRev(0, 7).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
