@IsTest
private class OvtLClsTest {
    private static List<OvtParent> kept;
    private static List<OvtChild> keptNarrow;
    private class Box {
        public List<OvtParent> held;
        public List<OvtParent> prop { get; set; }
        public List<OvtParent> give() { return held; }
    }
    private static String classCallParam(List<OvtParent> given) {  return OvtLCls.m(given); }
    private static String classCallReversedParam(List<OvtParent> given) {  return OvtLClsRev.m(given); }
    private static String instanceCallParam(List<OvtParent> given) { OvtLCls one = new OvtLCls(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(List<OvtParent> given) { OvtLClsRev two = new OvtLClsRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(List<OvtParent> given) {  return new OvtLCls(0, given).got; }
    private static String constructedReversedParam(List<OvtParent> given) {  return new OvtLClsRev(0, given).got; }
    private static String classCallAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLCls.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtLCls.m(holder.held);
        out += ';static=' + OvtLCls.m(kept);
        out += ';element=' + OvtLCls.m(rows[0]);
        out += ';get=' + OvtLCls.m(rows.get(0));
        out += ';mapValue=' + OvtLCls.m(named.get('k'));
        out += ';property=' + OvtLCls.m(holder.prop);
        out += ';result=' + OvtLCls.m(holder.give());
        out += ';castUp=' + OvtLCls.m((List<OvtParent>) narrow);
        out += ';nullWide=' + OvtLCls.m(none);
        out += ';ternaryWide=' + OvtLCls.m(yes ? wide : none);
        for (List<OvtParent> each : rows) { out += ';loop=' + OvtLCls.m(each); }
        out += ';narrowLocal=' + OvtLCls.m(narrow);
        out += ';narrowStatic=' + OvtLCls.m(keptNarrow);
        out += ';nullNarrow=' + OvtLCls.m(noneNarrow);
        out += ';literal=' + OvtLCls.m(new List<OvtChild>{ new OvtChild() });
        out += ';castDown=' + OvtLCls.m((List<OvtChild>) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLClsRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtLClsRev.m(holder.held);
        out += ';static=' + OvtLClsRev.m(kept);
        out += ';element=' + OvtLClsRev.m(rows[0]);
        out += ';get=' + OvtLClsRev.m(rows.get(0));
        out += ';mapValue=' + OvtLClsRev.m(named.get('k'));
        out += ';property=' + OvtLClsRev.m(holder.prop);
        out += ';result=' + OvtLClsRev.m(holder.give());
        out += ';castUp=' + OvtLClsRev.m((List<OvtParent>) narrow);
        out += ';nullWide=' + OvtLClsRev.m(none);
        out += ';ternaryWide=' + OvtLClsRev.m(yes ? wide : none);
        for (List<OvtParent> each : rows) { out += ';loop=' + OvtLClsRev.m(each); }
        out += ';narrowLocal=' + OvtLClsRev.m(narrow);
        out += ';narrowStatic=' + OvtLClsRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtLClsRev.m(noneNarrow);
        out += ';literal=' + OvtLClsRev.m(new List<OvtChild>{ new OvtChild() });
        out += ';castDown=' + OvtLClsRev.m((List<OvtChild>) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        OvtLCls one = new OvtLCls(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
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
        out += ';castUp=' + one.i((List<OvtParent>) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (List<OvtParent> each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new List<OvtChild>{ new OvtChild() });
        out += ';castDown=' + one.i((List<OvtChild>) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        OvtLClsRev two = new OvtLClsRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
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
        out += ';castUp=' + two.i((List<OvtParent>) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (List<OvtParent> each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new List<OvtChild>{ new OvtChild() });
        out += ';castDown=' + two.i((List<OvtChild>) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLCls(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtLCls(0, holder.held).got;
        out += ';static=' + new OvtLCls(0, kept).got;
        out += ';element=' + new OvtLCls(0, rows[0]).got;
        out += ';get=' + new OvtLCls(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLCls(0, named.get('k')).got;
        out += ';property=' + new OvtLCls(0, holder.prop).got;
        out += ';result=' + new OvtLCls(0, holder.give()).got;
        out += ';castUp=' + new OvtLCls(0, (List<OvtParent>) narrow).got;
        out += ';nullWide=' + new OvtLCls(0, none).got;
        out += ';ternaryWide=' + new OvtLCls(0, yes ? wide : none).got;
        for (List<OvtParent> each : rows) { out += ';loop=' + new OvtLCls(0, each).got; }
        out += ';narrowLocal=' + new OvtLCls(0, narrow).got;
        out += ';narrowStatic=' + new OvtLCls(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLCls(0, noneNarrow).got;
        out += ';literal=' + new OvtLCls(0, new List<OvtChild>{ new OvtChild() }).got;
        out += ';castDown=' + new OvtLCls(0, (List<OvtChild>) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        List<OvtChild> narrow = new List<OvtChild>{ new OvtChild() };
        List<OvtParent> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<OvtParent>> rows = new List<List<OvtParent>>{ narrow };
        Map<String, List<OvtParent>> named = new Map<String, List<OvtParent>>{ 'k' => narrow };
        List<OvtParent> none;
        List<OvtChild> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLClsRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtLClsRev(0, holder.held).got;
        out += ';static=' + new OvtLClsRev(0, kept).got;
        out += ';element=' + new OvtLClsRev(0, rows[0]).got;
        out += ';get=' + new OvtLClsRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLClsRev(0, named.get('k')).got;
        out += ';property=' + new OvtLClsRev(0, holder.prop).got;
        out += ';result=' + new OvtLClsRev(0, holder.give()).got;
        out += ';castUp=' + new OvtLClsRev(0, (List<OvtParent>) narrow).got;
        out += ';nullWide=' + new OvtLClsRev(0, none).got;
        out += ';ternaryWide=' + new OvtLClsRev(0, yes ? wide : none).got;
        for (List<OvtParent> each : rows) { out += ';loop=' + new OvtLClsRev(0, each).got; }
        out += ';narrowLocal=' + new OvtLClsRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtLClsRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLClsRev(0, noneNarrow).got;
        out += ';literal=' + new OvtLClsRev(0, new List<OvtChild>{ new OvtChild() }).got;
        out += ';castDown=' + new OvtLClsRev(0, (List<OvtChild>) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
