@IsTest
private class OvtRecTest {
    private static SObject kept;
    private static Account keptNarrow;
    private class Box {
        public SObject held;
        public SObject prop { get; set; }
        public SObject give() { return held; }
    }
    private static String classCallParam(SObject given) {  return OvtRec.m(given); }
    private static String classCallReversedParam(SObject given) {  return OvtRecRev.m(given); }
    private static String instanceCallParam(SObject given) { OvtRec one = new OvtRec(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(SObject given) { OvtRecRev two = new OvtRecRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(SObject given) {  return new OvtRec(0, given).got; }
    private static String constructedReversedParam(SObject given) {  return new OvtRecRev(0, given).got; }
    private static String classCallAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtRec.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtRec.m(holder.held);
        out += ';static=' + OvtRec.m(kept);
        out += ';element=' + OvtRec.m(rows[0]);
        out += ';get=' + OvtRec.m(rows.get(0));
        out += ';mapValue=' + OvtRec.m(named.get('k'));
        out += ';property=' + OvtRec.m(holder.prop);
        out += ';result=' + OvtRec.m(holder.give());
        out += ';castUp=' + OvtRec.m((SObject) narrow);
        out += ';nullWide=' + OvtRec.m(none);
        out += ';ternaryWide=' + OvtRec.m(yes ? wide : none);
        for (SObject each : rows) { out += ';loop=' + OvtRec.m(each); }
        out += ';narrowLocal=' + OvtRec.m(narrow);
        out += ';narrowStatic=' + OvtRec.m(keptNarrow);
        out += ';nullNarrow=' + OvtRec.m(noneNarrow);
        out += ';literal=' + OvtRec.m(new Account());
        out += ';castDown=' + OvtRec.m((Account) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtRecRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtRecRev.m(holder.held);
        out += ';static=' + OvtRecRev.m(kept);
        out += ';element=' + OvtRecRev.m(rows[0]);
        out += ';get=' + OvtRecRev.m(rows.get(0));
        out += ';mapValue=' + OvtRecRev.m(named.get('k'));
        out += ';property=' + OvtRecRev.m(holder.prop);
        out += ';result=' + OvtRecRev.m(holder.give());
        out += ';castUp=' + OvtRecRev.m((SObject) narrow);
        out += ';nullWide=' + OvtRecRev.m(none);
        out += ';ternaryWide=' + OvtRecRev.m(yes ? wide : none);
        for (SObject each : rows) { out += ';loop=' + OvtRecRev.m(each); }
        out += ';narrowLocal=' + OvtRecRev.m(narrow);
        out += ';narrowStatic=' + OvtRecRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtRecRev.m(noneNarrow);
        out += ';literal=' + OvtRecRev.m(new Account());
        out += ';castDown=' + OvtRecRev.m((Account) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        OvtRec one = new OvtRec(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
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
        out += ';castUp=' + one.i((SObject) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (SObject each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new Account());
        out += ';castDown=' + one.i((Account) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        OvtRecRev two = new OvtRecRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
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
        out += ';castUp=' + two.i((SObject) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (SObject each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new Account());
        out += ';castDown=' + two.i((Account) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtRec(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtRec(0, holder.held).got;
        out += ';static=' + new OvtRec(0, kept).got;
        out += ';element=' + new OvtRec(0, rows[0]).got;
        out += ';get=' + new OvtRec(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtRec(0, named.get('k')).got;
        out += ';property=' + new OvtRec(0, holder.prop).got;
        out += ';result=' + new OvtRec(0, holder.give()).got;
        out += ';castUp=' + new OvtRec(0, (SObject) narrow).got;
        out += ';nullWide=' + new OvtRec(0, none).got;
        out += ';ternaryWide=' + new OvtRec(0, yes ? wide : none).got;
        for (SObject each : rows) { out += ';loop=' + new OvtRec(0, each).got; }
        out += ';narrowLocal=' + new OvtRec(0, narrow).got;
        out += ';narrowStatic=' + new OvtRec(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtRec(0, noneNarrow).got;
        out += ';literal=' + new OvtRec(0, new Account()).got;
        out += ';castDown=' + new OvtRec(0, (Account) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Account narrow = new Account();
        SObject wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<SObject> rows = new List<SObject>{ narrow };
        Map<String, SObject> named = new Map<String, SObject>{ 'k' => narrow };
        SObject none;
        Account noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtRecRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtRecRev(0, holder.held).got;
        out += ';static=' + new OvtRecRev(0, kept).got;
        out += ';element=' + new OvtRecRev(0, rows[0]).got;
        out += ';get=' + new OvtRecRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtRecRev(0, named.get('k')).got;
        out += ';property=' + new OvtRecRev(0, holder.prop).got;
        out += ';result=' + new OvtRecRev(0, holder.give()).got;
        out += ';castUp=' + new OvtRecRev(0, (SObject) narrow).got;
        out += ';nullWide=' + new OvtRecRev(0, none).got;
        out += ';ternaryWide=' + new OvtRecRev(0, yes ? wide : none).got;
        for (SObject each : rows) { out += ';loop=' + new OvtRecRev(0, each).got; }
        out += ';narrowLocal=' + new OvtRecRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtRecRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtRecRev(0, noneNarrow).got;
        out += ';literal=' + new OvtRecRev(0, new Account()).got;
        out += ';castDown=' + new OvtRecRev(0, (Account) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
