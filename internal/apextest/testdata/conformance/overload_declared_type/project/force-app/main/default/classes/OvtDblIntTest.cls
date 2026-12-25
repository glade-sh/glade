@IsTest
private class OvtDblIntTest {
    private static Double kept;
    private static Integer keptNarrow;
    private class Box {
        public Double held;
        public Double prop { get; set; }
        public Double give() { return held; }
    }
    private static String classCallParam(Double given) {  return OvtDblInt.m(given); }
    private static String classCallReversedParam(Double given) {  return OvtDblIntRev.m(given); }
    private static String instanceCallParam(Double given) { OvtDblInt one = new OvtDblInt(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Double given) { OvtDblIntRev two = new OvtDblIntRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Double given) {  return new OvtDblInt(0, given).got; }
    private static String constructedReversedParam(Double given) {  return new OvtDblIntRev(0, given).got; }
    private static String classCallAnswer() {
        Integer narrow = 7;
        Double wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDblInt.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtDblInt.m(holder.held);
        out += ';static=' + OvtDblInt.m(kept);
        out += ';element=' + OvtDblInt.m(rows[0]);
        out += ';get=' + OvtDblInt.m(rows.get(0));
        out += ';mapValue=' + OvtDblInt.m(named.get('k'));
        out += ';property=' + OvtDblInt.m(holder.prop);
        out += ';result=' + OvtDblInt.m(holder.give());
        out += ';castUp=' + OvtDblInt.m((Double) narrow);
        out += ';nullWide=' + OvtDblInt.m(none);
        out += ';ternaryWide=' + OvtDblInt.m(yes ? wide : none);
        for (Double each : rows) { out += ';loop=' + OvtDblInt.m(each); }
        out += ';narrowLocal=' + OvtDblInt.m(narrow);
        out += ';narrowStatic=' + OvtDblInt.m(keptNarrow);
        out += ';nullNarrow=' + OvtDblInt.m(noneNarrow);
        out += ';literal=' + OvtDblInt.m(7);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Integer narrow = 7;
        Double wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtDblIntRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtDblIntRev.m(holder.held);
        out += ';static=' + OvtDblIntRev.m(kept);
        out += ';element=' + OvtDblIntRev.m(rows[0]);
        out += ';get=' + OvtDblIntRev.m(rows.get(0));
        out += ';mapValue=' + OvtDblIntRev.m(named.get('k'));
        out += ';property=' + OvtDblIntRev.m(holder.prop);
        out += ';result=' + OvtDblIntRev.m(holder.give());
        out += ';castUp=' + OvtDblIntRev.m((Double) narrow);
        out += ';nullWide=' + OvtDblIntRev.m(none);
        out += ';ternaryWide=' + OvtDblIntRev.m(yes ? wide : none);
        for (Double each : rows) { out += ';loop=' + OvtDblIntRev.m(each); }
        out += ';narrowLocal=' + OvtDblIntRev.m(narrow);
        out += ';narrowStatic=' + OvtDblIntRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtDblIntRev.m(noneNarrow);
        out += ';literal=' + OvtDblIntRev.m(7);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Integer narrow = 7;
        Double wide = narrow;
        OvtDblInt one = new OvtDblInt(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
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
        out += ';castUp=' + one.i((Double) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Double each : rows) { out += ';loop=' + one.i(each); }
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
        Double wide = narrow;
        OvtDblIntRev two = new OvtDblIntRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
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
        out += ';castUp=' + two.i((Double) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Double each : rows) { out += ';loop=' + two.i(each); }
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
        Double wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDblInt(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtDblInt(0, holder.held).got;
        out += ';static=' + new OvtDblInt(0, kept).got;
        out += ';element=' + new OvtDblInt(0, rows[0]).got;
        out += ';get=' + new OvtDblInt(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDblInt(0, named.get('k')).got;
        out += ';property=' + new OvtDblInt(0, holder.prop).got;
        out += ';result=' + new OvtDblInt(0, holder.give()).got;
        out += ';castUp=' + new OvtDblInt(0, (Double) narrow).got;
        out += ';nullWide=' + new OvtDblInt(0, none).got;
        out += ';ternaryWide=' + new OvtDblInt(0, yes ? wide : none).got;
        for (Double each : rows) { out += ';loop=' + new OvtDblInt(0, each).got; }
        out += ';narrowLocal=' + new OvtDblInt(0, narrow).got;
        out += ';narrowStatic=' + new OvtDblInt(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDblInt(0, noneNarrow).got;
        out += ';literal=' + new OvtDblInt(0, 7).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Integer narrow = 7;
        Double wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Double> rows = new List<Double>{ narrow };
        Map<String, Double> named = new Map<String, Double>{ 'k' => narrow };
        Double none;
        Integer noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtDblIntRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtDblIntRev(0, holder.held).got;
        out += ';static=' + new OvtDblIntRev(0, kept).got;
        out += ';element=' + new OvtDblIntRev(0, rows[0]).got;
        out += ';get=' + new OvtDblIntRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtDblIntRev(0, named.get('k')).got;
        out += ';property=' + new OvtDblIntRev(0, holder.prop).got;
        out += ';result=' + new OvtDblIntRev(0, holder.give()).got;
        out += ';castUp=' + new OvtDblIntRev(0, (Double) narrow).got;
        out += ';nullWide=' + new OvtDblIntRev(0, none).got;
        out += ';ternaryWide=' + new OvtDblIntRev(0, yes ? wide : none).got;
        for (Double each : rows) { out += ';loop=' + new OvtDblIntRev(0, each).got; }
        out += ';narrowLocal=' + new OvtDblIntRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtDblIntRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtDblIntRev(0, noneNarrow).got;
        out += ';literal=' + new OvtDblIntRev(0, 7).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
