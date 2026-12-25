@IsTest
private class OvtIterTest {
    private static Iterable<Account> kept;
    private static List<Account> keptNarrow;
    private class Box {
        public Iterable<Account> held;
        public Iterable<Account> prop { get; set; }
        public Iterable<Account> give() { return held; }
    }
    private static String classCallParam(Iterable<Account> given) {  return OvtIter.m(given); }
    private static String classCallReversedParam(Iterable<Account> given) {  return OvtIterRev.m(given); }
    private static String instanceCallParam(Iterable<Account> given) { OvtIter one = new OvtIter(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Iterable<Account> given) { OvtIterRev two = new OvtIterRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Iterable<Account> given) {  return new OvtIter(0, given).got; }
    private static String constructedReversedParam(Iterable<Account> given) {  return new OvtIterRev(0, given).got; }
    private static String classCallAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        Iterable<Account> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtIter.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtIter.m(holder.held);
        out += ';static=' + OvtIter.m(kept);
        out += ';element=' + OvtIter.m(rows[0]);
        out += ';get=' + OvtIter.m(rows.get(0));
        out += ';mapValue=' + OvtIter.m(named.get('k'));
        out += ';property=' + OvtIter.m(holder.prop);
        out += ';result=' + OvtIter.m(holder.give());
        out += ';castUp=' + OvtIter.m((Iterable<Account>) narrow);
        out += ';nullWide=' + OvtIter.m(none);
        out += ';ternaryWide=' + OvtIter.m(yes ? wide : none);
        for (Iterable<Account> each : rows) { out += ';loop=' + OvtIter.m(each); }
        out += ';narrowLocal=' + OvtIter.m(narrow);
        out += ';narrowStatic=' + OvtIter.m(keptNarrow);
        out += ';nullNarrow=' + OvtIter.m(noneNarrow);
        out += ';literal=' + OvtIter.m(new List<Account>{ new Account() });
        out += ';castDown=' + OvtIter.m((List<Account>) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        Iterable<Account> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtIterRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtIterRev.m(holder.held);
        out += ';static=' + OvtIterRev.m(kept);
        out += ';element=' + OvtIterRev.m(rows[0]);
        out += ';get=' + OvtIterRev.m(rows.get(0));
        out += ';mapValue=' + OvtIterRev.m(named.get('k'));
        out += ';property=' + OvtIterRev.m(holder.prop);
        out += ';result=' + OvtIterRev.m(holder.give());
        out += ';castUp=' + OvtIterRev.m((Iterable<Account>) narrow);
        out += ';nullWide=' + OvtIterRev.m(none);
        out += ';ternaryWide=' + OvtIterRev.m(yes ? wide : none);
        for (Iterable<Account> each : rows) { out += ';loop=' + OvtIterRev.m(each); }
        out += ';narrowLocal=' + OvtIterRev.m(narrow);
        out += ';narrowStatic=' + OvtIterRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtIterRev.m(noneNarrow);
        out += ';literal=' + OvtIterRev.m(new List<Account>{ new Account() });
        out += ';castDown=' + OvtIterRev.m((List<Account>) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        Iterable<Account> wide = narrow;
        OvtIter one = new OvtIter(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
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
        out += ';castUp=' + one.i((Iterable<Account>) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Iterable<Account> each : rows) { out += ';loop=' + one.i(each); }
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
        Iterable<Account> wide = narrow;
        OvtIterRev two = new OvtIterRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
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
        out += ';castUp=' + two.i((Iterable<Account>) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Iterable<Account> each : rows) { out += ';loop=' + two.i(each); }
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
        Iterable<Account> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtIter(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtIter(0, holder.held).got;
        out += ';static=' + new OvtIter(0, kept).got;
        out += ';element=' + new OvtIter(0, rows[0]).got;
        out += ';get=' + new OvtIter(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtIter(0, named.get('k')).got;
        out += ';property=' + new OvtIter(0, holder.prop).got;
        out += ';result=' + new OvtIter(0, holder.give()).got;
        out += ';castUp=' + new OvtIter(0, (Iterable<Account>) narrow).got;
        out += ';nullWide=' + new OvtIter(0, none).got;
        out += ';ternaryWide=' + new OvtIter(0, yes ? wide : none).got;
        for (Iterable<Account> each : rows) { out += ';loop=' + new OvtIter(0, each).got; }
        out += ';narrowLocal=' + new OvtIter(0, narrow).got;
        out += ';narrowStatic=' + new OvtIter(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtIter(0, noneNarrow).got;
        out += ';literal=' + new OvtIter(0, new List<Account>{ new Account() }).got;
        out += ';castDown=' + new OvtIter(0, (List<Account>) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        List<Account> narrow = new List<Account>{ new Account() };
        Iterable<Account> wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Iterable<Account>> rows = new List<Iterable<Account>>{ narrow };
        Map<String, Iterable<Account>> named = new Map<String, Iterable<Account>>{ 'k' => narrow };
        Iterable<Account> none;
        List<Account> noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtIterRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtIterRev(0, holder.held).got;
        out += ';static=' + new OvtIterRev(0, kept).got;
        out += ';element=' + new OvtIterRev(0, rows[0]).got;
        out += ';get=' + new OvtIterRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtIterRev(0, named.get('k')).got;
        out += ';property=' + new OvtIterRev(0, holder.prop).got;
        out += ';result=' + new OvtIterRev(0, holder.give()).got;
        out += ';castUp=' + new OvtIterRev(0, (Iterable<Account>) narrow).got;
        out += ';nullWide=' + new OvtIterRev(0, none).got;
        out += ';ternaryWide=' + new OvtIterRev(0, yes ? wide : none).got;
        for (Iterable<Account> each : rows) { out += ';loop=' + new OvtIterRev(0, each).got; }
        out += ';narrowLocal=' + new OvtIterRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtIterRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtIterRev(0, noneNarrow).got;
        out += ';literal=' + new OvtIterRev(0, new List<Account>{ new Account() }).got;
        out += ';castDown=' + new OvtIterRev(0, (List<Account>) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
