@IsTest
private class OvtSubTest {
    private static OvtParent kept;
    private static OvtChild keptNarrow;
    private class Box {
        public OvtParent held;
        public OvtParent prop { get; set; }
        public OvtParent give() { return held; }
    }
    private static String classCallParam(OvtParent given) {  return OvtSub.m(given); }
    private static String classCallReversedParam(OvtParent given) {  return OvtSubRev.m(given); }
    private static String instanceCallParam(OvtParent given) { OvtSub one = new OvtSub(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(OvtParent given) { OvtSubRev two = new OvtSubRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(OvtParent given) {  return new OvtSub(0, given).got; }
    private static String constructedReversedParam(OvtParent given) {  return new OvtSubRev(0, given).got; }
    private static String classCallAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtSub.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtSub.m(holder.held);
        out += ';static=' + OvtSub.m(kept);
        out += ';element=' + OvtSub.m(rows[0]);
        out += ';get=' + OvtSub.m(rows.get(0));
        out += ';mapValue=' + OvtSub.m(named.get('k'));
        out += ';property=' + OvtSub.m(holder.prop);
        out += ';result=' + OvtSub.m(holder.give());
        out += ';castUp=' + OvtSub.m((OvtParent) narrow);
        out += ';nullWide=' + OvtSub.m(none);
        out += ';ternaryWide=' + OvtSub.m(yes ? wide : none);
        for (OvtParent each : rows) { out += ';loop=' + OvtSub.m(each); }
        out += ';narrowLocal=' + OvtSub.m(narrow);
        out += ';narrowStatic=' + OvtSub.m(keptNarrow);
        out += ';nullNarrow=' + OvtSub.m(noneNarrow);
        out += ';literal=' + OvtSub.m(new OvtChild());
        out += ';castDown=' + OvtSub.m((OvtChild) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtSubRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtSubRev.m(holder.held);
        out += ';static=' + OvtSubRev.m(kept);
        out += ';element=' + OvtSubRev.m(rows[0]);
        out += ';get=' + OvtSubRev.m(rows.get(0));
        out += ';mapValue=' + OvtSubRev.m(named.get('k'));
        out += ';property=' + OvtSubRev.m(holder.prop);
        out += ';result=' + OvtSubRev.m(holder.give());
        out += ';castUp=' + OvtSubRev.m((OvtParent) narrow);
        out += ';nullWide=' + OvtSubRev.m(none);
        out += ';ternaryWide=' + OvtSubRev.m(yes ? wide : none);
        for (OvtParent each : rows) { out += ';loop=' + OvtSubRev.m(each); }
        out += ';narrowLocal=' + OvtSubRev.m(narrow);
        out += ';narrowStatic=' + OvtSubRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtSubRev.m(noneNarrow);
        out += ';literal=' + OvtSubRev.m(new OvtChild());
        out += ';castDown=' + OvtSubRev.m((OvtChild) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        OvtSub one = new OvtSub(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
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
        out += ';castUp=' + one.i((OvtParent) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (OvtParent each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new OvtChild());
        out += ';castDown=' + one.i((OvtChild) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        OvtSubRev two = new OvtSubRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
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
        out += ';castUp=' + two.i((OvtParent) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (OvtParent each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new OvtChild());
        out += ';castDown=' + two.i((OvtChild) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtSub(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtSub(0, holder.held).got;
        out += ';static=' + new OvtSub(0, kept).got;
        out += ';element=' + new OvtSub(0, rows[0]).got;
        out += ';get=' + new OvtSub(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtSub(0, named.get('k')).got;
        out += ';property=' + new OvtSub(0, holder.prop).got;
        out += ';result=' + new OvtSub(0, holder.give()).got;
        out += ';castUp=' + new OvtSub(0, (OvtParent) narrow).got;
        out += ';nullWide=' + new OvtSub(0, none).got;
        out += ';ternaryWide=' + new OvtSub(0, yes ? wide : none).got;
        for (OvtParent each : rows) { out += ';loop=' + new OvtSub(0, each).got; }
        out += ';narrowLocal=' + new OvtSub(0, narrow).got;
        out += ';narrowStatic=' + new OvtSub(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtSub(0, noneNarrow).got;
        out += ';literal=' + new OvtSub(0, new OvtChild()).got;
        out += ';castDown=' + new OvtSub(0, (OvtChild) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtParent wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtParent> rows = new List<OvtParent>{ narrow };
        Map<String, OvtParent> named = new Map<String, OvtParent>{ 'k' => narrow };
        OvtParent none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtSubRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtSubRev(0, holder.held).got;
        out += ';static=' + new OvtSubRev(0, kept).got;
        out += ';element=' + new OvtSubRev(0, rows[0]).got;
        out += ';get=' + new OvtSubRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtSubRev(0, named.get('k')).got;
        out += ';property=' + new OvtSubRev(0, holder.prop).got;
        out += ';result=' + new OvtSubRev(0, holder.give()).got;
        out += ';castUp=' + new OvtSubRev(0, (OvtParent) narrow).got;
        out += ';nullWide=' + new OvtSubRev(0, none).got;
        out += ';ternaryWide=' + new OvtSubRev(0, yes ? wide : none).got;
        for (OvtParent each : rows) { out += ';loop=' + new OvtSubRev(0, each).got; }
        out += ';narrowLocal=' + new OvtSubRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtSubRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtSubRev(0, noneNarrow).got;
        out += ';literal=' + new OvtSubRev(0, new OvtChild()).got;
        out += ';castDown=' + new OvtSubRev(0, (OvtChild) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
