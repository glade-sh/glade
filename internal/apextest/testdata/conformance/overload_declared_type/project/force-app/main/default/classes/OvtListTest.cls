@IsTest
private class OvtListTest {
    private static List<SObject> kept;
    private static List<Account> keptNarrow;
    private class Box {
        public List<SObject> held;
        public List<SObject> prop { get; set; }
        public List<SObject> give() { return held; }
    }
    private static String classCallParam(List<SObject> given) {  return OvtList.m(given); }
    private static String classCallReversedParam(List<SObject> given) {  return OvtListRev.m(given); }
    private static String instanceCallParam(List<SObject> given) { OvtList one = new OvtList(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(List<SObject> given) { OvtListRev two = new OvtListRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(List<SObject> given) {  return new OvtList(0, given).got; }
    private static String constructedReversedParam(List<SObject> given) {  return new OvtListRev(0, given).got; }
    private static String classCallAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtList.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtList.m(holder.held);
        out += ';static=' + OvtList.m(kept);
        out += ';element=' + OvtList.m(rows[0]);
        out += ';get=' + OvtList.m(rows.get(0));
        out += ';mapValue=' + OvtList.m(named.get('k'));
        out += ';property=' + OvtList.m(holder.prop);
        out += ';result=' + OvtList.m(holder.give());
        out += ';castUp=' + OvtList.m((List<SObject>) narrow);
        out += ';nullWide=' + OvtList.m(none);
        out += ';ternaryWide=' + OvtList.m(yes ? wide : none);
        for (List<SObject> each : rows) { out += ';loop=' + OvtList.m(each); }
        out += ';narrowLocal=' + OvtList.m(narrow);
        out += ';narrowStatic=' + OvtList.m(keptNarrow);
        out += ';nullNarrow=' + OvtList.m(noneNarrow);
        out += ';literal=' + OvtList.m(new List<Account>{ new Account() });
        out += ';castDown=' + OvtList.m((List<Account>) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtListRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtListRev.m(holder.held);
        out += ';static=' + OvtListRev.m(kept);
        out += ';element=' + OvtListRev.m(rows[0]);
        out += ';get=' + OvtListRev.m(rows.get(0));
        out += ';mapValue=' + OvtListRev.m(named.get('k'));
        out += ';property=' + OvtListRev.m(holder.prop);
        out += ';result=' + OvtListRev.m(holder.give());
        out += ';castUp=' + OvtListRev.m((List<SObject>) narrow);
        out += ';nullWide=' + OvtListRev.m(none);
        out += ';ternaryWide=' + OvtListRev.m(yes ? wide : none);
        for (List<SObject> each : rows) { out += ';loop=' + OvtListRev.m(each); }
        out += ';narrowLocal=' + OvtListRev.m(narrow);
        out += ';narrowStatic=' + OvtListRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtListRev.m(noneNarrow);
        out += ';literal=' + OvtListRev.m(new List<Account>{ new Account() });
        out += ';castDown=' + OvtListRev.m((List<Account>) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        OvtList one = new OvtList(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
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
        out += ';castUp=' + one.i((List<SObject>) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (List<SObject> each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new List<Account>{ new Account() });
        out += ';castDown=' + one.i((List<Account>) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        OvtListRev two = new OvtListRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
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
        out += ';castUp=' + two.i((List<SObject>) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (List<SObject> each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new List<Account>{ new Account() });
        out += ';castDown=' + two.i((List<Account>) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtList(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtList(0, holder.held).got;
        out += ';static=' + new OvtList(0, kept).got;
        out += ';element=' + new OvtList(0, rows[0]).got;
        out += ';get=' + new OvtList(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtList(0, named.get('k')).got;
        out += ';property=' + new OvtList(0, holder.prop).got;
        out += ';result=' + new OvtList(0, holder.give()).got;
        out += ';castUp=' + new OvtList(0, (List<SObject>) narrow).got;
        out += ';nullWide=' + new OvtList(0, none).got;
        out += ';ternaryWide=' + new OvtList(0, yes ? wide : none).got;
        for (List<SObject> each : rows) { out += ';loop=' + new OvtList(0, each).got; }
        out += ';narrowLocal=' + new OvtList(0, narrow).got;
        out += ';narrowStatic=' + new OvtList(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtList(0, noneNarrow).got;
        out += ';literal=' + new OvtList(0, new List<Account>{ new Account() }).got;
        out += ';castDown=' + new OvtList(0, (List<Account>) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        List<SObject> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<List<SObject>> rows = new List<List<SObject>>{ narrow };
        Map<String, List<SObject>> named = new Map<String, List<SObject>>{ 'k' => narrow };
        List<SObject> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtListRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtListRev(0, holder.held).got;
        out += ';static=' + new OvtListRev(0, kept).got;
        out += ';element=' + new OvtListRev(0, rows[0]).got;
        out += ';get=' + new OvtListRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtListRev(0, named.get('k')).got;
        out += ';property=' + new OvtListRev(0, holder.prop).got;
        out += ';result=' + new OvtListRev(0, holder.give()).got;
        out += ';castUp=' + new OvtListRev(0, (List<SObject>) narrow).got;
        out += ';nullWide=' + new OvtListRev(0, none).got;
        out += ';ternaryWide=' + new OvtListRev(0, yes ? wide : none).got;
        for (List<SObject> each : rows) { out += ';loop=' + new OvtListRev(0, each).got; }
        out += ';narrowLocal=' + new OvtListRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtListRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtListRev(0, noneNarrow).got;
        out += ';literal=' + new OvtListRev(0, new List<Account>{ new Account() }).got;
        out += ';castDown=' + new OvtListRev(0, (List<Account>) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
