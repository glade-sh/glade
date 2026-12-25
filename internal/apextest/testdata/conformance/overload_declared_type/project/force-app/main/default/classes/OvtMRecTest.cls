@IsTest
private class OvtMRecTest {
    private static Map<Id, SObject> kept;
    private static Map<Id, Account> keptNarrow;
    private class Box {
        public Map<Id, SObject> held;
        public Map<Id, SObject> prop { get; set; }
        public Map<Id, SObject> give() { return held; }
    }
    private static String classCallParam(Map<Id, SObject> given) {  return OvtMRec.m(given); }
    private static String classCallReversedParam(Map<Id, SObject> given) {  return OvtMRecRev.m(given); }
    private static String instanceCallParam(Map<Id, SObject> given) { OvtMRec one = new OvtMRec(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Map<Id, SObject> given) { OvtMRecRev two = new OvtMRecRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Map<Id, SObject> given) {  return new OvtMRec(0, given).got; }
    private static String constructedReversedParam(Map<Id, SObject> given) {  return new OvtMRecRev(0, given).got; }
    private static String classCallAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtMRec.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtMRec.m(holder.held);
        out += ';static=' + OvtMRec.m(kept);
        out += ';element=' + OvtMRec.m(rows[0]);
        out += ';get=' + OvtMRec.m(rows.get(0));
        out += ';mapValue=' + OvtMRec.m(named.get('k'));
        out += ';property=' + OvtMRec.m(holder.prop);
        out += ';result=' + OvtMRec.m(holder.give());
        out += ';castUp=' + OvtMRec.m((Map<Id, SObject>) narrow);
        out += ';nullWide=' + OvtMRec.m(none);
        out += ';ternaryWide=' + OvtMRec.m(yes ? wide : none);
        for (Map<Id, SObject> each : rows) { out += ';loop=' + OvtMRec.m(each); }
        out += ';narrowLocal=' + OvtMRec.m(narrow);
        out += ';narrowStatic=' + OvtMRec.m(keptNarrow);
        out += ';nullNarrow=' + OvtMRec.m(noneNarrow);
        out += ';literal=' + OvtMRec.m(new Map<Id, Account>());
        out += ';castDown=' + OvtMRec.m((Map<Id, Account>) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtMRecRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtMRecRev.m(holder.held);
        out += ';static=' + OvtMRecRev.m(kept);
        out += ';element=' + OvtMRecRev.m(rows[0]);
        out += ';get=' + OvtMRecRev.m(rows.get(0));
        out += ';mapValue=' + OvtMRecRev.m(named.get('k'));
        out += ';property=' + OvtMRecRev.m(holder.prop);
        out += ';result=' + OvtMRecRev.m(holder.give());
        out += ';castUp=' + OvtMRecRev.m((Map<Id, SObject>) narrow);
        out += ';nullWide=' + OvtMRecRev.m(none);
        out += ';ternaryWide=' + OvtMRecRev.m(yes ? wide : none);
        for (Map<Id, SObject> each : rows) { out += ';loop=' + OvtMRecRev.m(each); }
        out += ';narrowLocal=' + OvtMRecRev.m(narrow);
        out += ';narrowStatic=' + OvtMRecRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtMRecRev.m(noneNarrow);
        out += ';literal=' + OvtMRecRev.m(new Map<Id, Account>());
        out += ';castDown=' + OvtMRecRev.m((Map<Id, Account>) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        OvtMRec one = new OvtMRec(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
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
        out += ';castUp=' + one.i((Map<Id, SObject>) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Map<Id, SObject> each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new Map<Id, Account>());
        out += ';castDown=' + one.i((Map<Id, Account>) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        OvtMRecRev two = new OvtMRecRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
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
        out += ';castUp=' + two.i((Map<Id, SObject>) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Map<Id, SObject> each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new Map<Id, Account>());
        out += ';castDown=' + two.i((Map<Id, Account>) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtMRec(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtMRec(0, holder.held).got;
        out += ';static=' + new OvtMRec(0, kept).got;
        out += ';element=' + new OvtMRec(0, rows[0]).got;
        out += ';get=' + new OvtMRec(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtMRec(0, named.get('k')).got;
        out += ';property=' + new OvtMRec(0, holder.prop).got;
        out += ';result=' + new OvtMRec(0, holder.give()).got;
        out += ';castUp=' + new OvtMRec(0, (Map<Id, SObject>) narrow).got;
        out += ';nullWide=' + new OvtMRec(0, none).got;
        out += ';ternaryWide=' + new OvtMRec(0, yes ? wide : none).got;
        for (Map<Id, SObject> each : rows) { out += ';loop=' + new OvtMRec(0, each).got; }
        out += ';narrowLocal=' + new OvtMRec(0, narrow).got;
        out += ';narrowStatic=' + new OvtMRec(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtMRec(0, noneNarrow).got;
        out += ';literal=' + new OvtMRec(0, new Map<Id, Account>()).got;
        out += ';castDown=' + new OvtMRec(0, (Map<Id, Account>) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Map<Id, Account> narrow = new Map<Id, Account>();
        Map<Id, SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Map<Id, SObject>> rows = new List<Map<Id, SObject>>{ narrow };
        Map<String, Map<Id, SObject>> named = new Map<String, Map<Id, SObject>>{ 'k' => narrow };
        Map<Id, SObject> none;
        Map<Id, Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtMRecRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtMRecRev(0, holder.held).got;
        out += ';static=' + new OvtMRecRev(0, kept).got;
        out += ';element=' + new OvtMRecRev(0, rows[0]).got;
        out += ';get=' + new OvtMRecRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtMRecRev(0, named.get('k')).got;
        out += ';property=' + new OvtMRecRev(0, holder.prop).got;
        out += ';result=' + new OvtMRecRev(0, holder.give()).got;
        out += ';castUp=' + new OvtMRecRev(0, (Map<Id, SObject>) narrow).got;
        out += ';nullWide=' + new OvtMRecRev(0, none).got;
        out += ';ternaryWide=' + new OvtMRecRev(0, yes ? wide : none).got;
        for (Map<Id, SObject> each : rows) { out += ';loop=' + new OvtMRecRev(0, each).got; }
        out += ';narrowLocal=' + new OvtMRecRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtMRecRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtMRecRev(0, noneNarrow).got;
        out += ';literal=' + new OvtMRecRev(0, new Map<Id, Account>()).got;
        out += ';castDown=' + new OvtMRecRev(0, (Map<Id, Account>) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
