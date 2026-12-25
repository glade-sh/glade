@IsTest
private class OvtLObjTest {
    private static List<Object> kept;
    private static List<String> keptNarrow;
    private class Box {
        public List<Object> held;
        public List<Object> prop { get; set; }
        public List<Object> give() { return held; }
    }
    private static String classCallParam(List<Object> given) {  return OvtLObj.m(given); }
    private static String classCallReversedParam(List<Object> given) {  return OvtLObjRev.m(given); }
    private static String instanceCallParam(List<Object> given) { OvtLObj one = new OvtLObj(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(List<Object> given) { OvtLObjRev two = new OvtLObjRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(List<Object> given) {  return new OvtLObj(0, given).got; }
    private static String constructedReversedParam(List<Object> given) {  return new OvtLObjRev(0, given).got; }
    private static String classCallAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLObj.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtLObj.m(holder.held);
        out += ';static=' + OvtLObj.m(kept);
        out += ';element=' + OvtLObj.m(rows[0]);
        out += ';get=' + OvtLObj.m(rows.get(0));
        out += ';mapValue=' + OvtLObj.m(named.get('k'));
        out += ';property=' + OvtLObj.m(holder.prop);
        out += ';result=' + OvtLObj.m(holder.give());
        out += ';castUp=' + OvtLObj.m((List<Object>) narrow);
        out += ';nullWide=' + OvtLObj.m(none);
        out += ';ternaryWide=' + OvtLObj.m(yes ? wide : none);
        for (List<Object> each : rows) { out += ';loop=' + OvtLObj.m(each); }
        out += ';narrowLocal=' + OvtLObj.m(narrow);
        out += ';narrowStatic=' + OvtLObj.m(keptNarrow);
        out += ';nullNarrow=' + OvtLObj.m(noneNarrow);
        out += ';literal=' + OvtLObj.m(new List<String>{ 'x' });
        out += ';castDown=' + OvtLObj.m((List<String>) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtLObjRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtLObjRev.m(holder.held);
        out += ';static=' + OvtLObjRev.m(kept);
        out += ';element=' + OvtLObjRev.m(rows[0]);
        out += ';get=' + OvtLObjRev.m(rows.get(0));
        out += ';mapValue=' + OvtLObjRev.m(named.get('k'));
        out += ';property=' + OvtLObjRev.m(holder.prop);
        out += ';result=' + OvtLObjRev.m(holder.give());
        out += ';castUp=' + OvtLObjRev.m((List<Object>) narrow);
        out += ';nullWide=' + OvtLObjRev.m(none);
        out += ';ternaryWide=' + OvtLObjRev.m(yes ? wide : none);
        for (List<Object> each : rows) { out += ';loop=' + OvtLObjRev.m(each); }
        out += ';narrowLocal=' + OvtLObjRev.m(narrow);
        out += ';narrowStatic=' + OvtLObjRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtLObjRev.m(noneNarrow);
        out += ';literal=' + OvtLObjRev.m(new List<String>{ 'x' });
        out += ';castDown=' + OvtLObjRev.m((List<String>) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        OvtLObj one = new OvtLObj(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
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
        out += ';castUp=' + one.i((List<Object>) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (List<Object> each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new List<String>{ 'x' });
        out += ';castDown=' + one.i((List<String>) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        OvtLObjRev two = new OvtLObjRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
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
        out += ';castUp=' + two.i((List<Object>) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (List<Object> each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new List<String>{ 'x' });
        out += ';castDown=' + two.i((List<String>) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLObj(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtLObj(0, holder.held).got;
        out += ';static=' + new OvtLObj(0, kept).got;
        out += ';element=' + new OvtLObj(0, rows[0]).got;
        out += ';get=' + new OvtLObj(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLObj(0, named.get('k')).got;
        out += ';property=' + new OvtLObj(0, holder.prop).got;
        out += ';result=' + new OvtLObj(0, holder.give()).got;
        out += ';castUp=' + new OvtLObj(0, (List<Object>) narrow).got;
        out += ';nullWide=' + new OvtLObj(0, none).got;
        out += ';ternaryWide=' + new OvtLObj(0, yes ? wide : none).got;
        for (List<Object> each : rows) { out += ';loop=' + new OvtLObj(0, each).got; }
        out += ';narrowLocal=' + new OvtLObj(0, narrow).got;
        out += ';narrowStatic=' + new OvtLObj(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLObj(0, noneNarrow).got;
        out += ';literal=' + new OvtLObj(0, new List<String>{ 'x' }).got;
        out += ';castDown=' + new OvtLObj(0, (List<String>) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        List<String> narrow = new List<String>{ 'x' };
        List<Object> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<Object>> rows = new List<List<Object>>{ narrow };
        Map<String, List<Object>> named = new Map<String, List<Object>>{ 'k' => narrow };
        List<Object> none;
        List<String> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtLObjRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtLObjRev(0, holder.held).got;
        out += ';static=' + new OvtLObjRev(0, kept).got;
        out += ';element=' + new OvtLObjRev(0, rows[0]).got;
        out += ';get=' + new OvtLObjRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtLObjRev(0, named.get('k')).got;
        out += ';property=' + new OvtLObjRev(0, holder.prop).got;
        out += ';result=' + new OvtLObjRev(0, holder.give()).got;
        out += ';castUp=' + new OvtLObjRev(0, (List<Object>) narrow).got;
        out += ';nullWide=' + new OvtLObjRev(0, none).got;
        out += ';ternaryWide=' + new OvtLObjRev(0, yes ? wide : none).got;
        for (List<Object> each : rows) { out += ';loop=' + new OvtLObjRev(0, each).got; }
        out += ';narrowLocal=' + new OvtLObjRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtLObjRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtLObjRev(0, noneNarrow).got;
        out += ';literal=' + new OvtLObjRev(0, new List<String>{ 'x' }).got;
        out += ';castDown=' + new OvtLObjRev(0, (List<String>) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
