@IsTest
private class OvtIdTextTest {
    private static String kept;
    private static Id keptNarrow;
    private class Box {
        public String held;
        public String prop { get; set; }
        public String give() { return held; }
    }
    private static String classCallParam(String given) {  return OvtIdText.m(given); }
    private static String classCallReversedParam(String given) {  return OvtIdTextRev.m(given); }
    private static String instanceCallParam(String given) { OvtIdText one = new OvtIdText(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(String given) { OvtIdTextRev two = new OvtIdTextRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(String given) {  return new OvtIdText(0, given).got; }
    private static String constructedReversedParam(String given) {  return new OvtIdTextRev(0, given).got; }
    private static String classCallAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtIdText.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtIdText.m(holder.held);
        out += ';static=' + OvtIdText.m(kept);
        out += ';element=' + OvtIdText.m(rows[0]);
        out += ';get=' + OvtIdText.m(rows.get(0));
        out += ';mapValue=' + OvtIdText.m(named.get('k'));
        out += ';property=' + OvtIdText.m(holder.prop);
        out += ';result=' + OvtIdText.m(holder.give());
        out += ';castUp=' + OvtIdText.m((String) narrow);
        out += ';nullWide=' + OvtIdText.m(none);
        out += ';ternaryWide=' + OvtIdText.m(yes ? wide : none);
        for (String each : rows) { out += ';loop=' + OvtIdText.m(each); }
        out += ';narrowLocal=' + OvtIdText.m(narrow);
        out += ';narrowStatic=' + OvtIdText.m(keptNarrow);
        out += ';nullNarrow=' + OvtIdText.m(noneNarrow);
        out += ';literal=' + OvtIdText.m('001000000000001AAA');
        out += ';castDown=' + OvtIdText.m((Id) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtIdTextRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtIdTextRev.m(holder.held);
        out += ';static=' + OvtIdTextRev.m(kept);
        out += ';element=' + OvtIdTextRev.m(rows[0]);
        out += ';get=' + OvtIdTextRev.m(rows.get(0));
        out += ';mapValue=' + OvtIdTextRev.m(named.get('k'));
        out += ';property=' + OvtIdTextRev.m(holder.prop);
        out += ';result=' + OvtIdTextRev.m(holder.give());
        out += ';castUp=' + OvtIdTextRev.m((String) narrow);
        out += ';nullWide=' + OvtIdTextRev.m(none);
        out += ';ternaryWide=' + OvtIdTextRev.m(yes ? wide : none);
        for (String each : rows) { out += ';loop=' + OvtIdTextRev.m(each); }
        out += ';narrowLocal=' + OvtIdTextRev.m(narrow);
        out += ';narrowStatic=' + OvtIdTextRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtIdTextRev.m(noneNarrow);
        out += ';literal=' + OvtIdTextRev.m('001000000000001AAA');
        out += ';castDown=' + OvtIdTextRev.m((Id) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        OvtIdText one = new OvtIdText(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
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
        out += ';castUp=' + one.i((String) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (String each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i('001000000000001AAA');
        out += ';castDown=' + one.i((Id) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        OvtIdTextRev two = new OvtIdTextRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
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
        out += ';castUp=' + two.i((String) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (String each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i('001000000000001AAA');
        out += ';castDown=' + two.i((Id) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtIdText(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtIdText(0, holder.held).got;
        out += ';static=' + new OvtIdText(0, kept).got;
        out += ';element=' + new OvtIdText(0, rows[0]).got;
        out += ';get=' + new OvtIdText(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtIdText(0, named.get('k')).got;
        out += ';property=' + new OvtIdText(0, holder.prop).got;
        out += ';result=' + new OvtIdText(0, holder.give()).got;
        out += ';castUp=' + new OvtIdText(0, (String) narrow).got;
        out += ';nullWide=' + new OvtIdText(0, none).got;
        out += ';ternaryWide=' + new OvtIdText(0, yes ? wide : none).got;
        for (String each : rows) { out += ';loop=' + new OvtIdText(0, each).got; }
        out += ';narrowLocal=' + new OvtIdText(0, narrow).got;
        out += ';narrowStatic=' + new OvtIdText(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtIdText(0, noneNarrow).got;
        out += ';literal=' + new OvtIdText(0, '001000000000001AAA').got;
        out += ';castDown=' + new OvtIdText(0, (Id) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        Id narrow = '001000000000001AAA';
        String wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<String> rows = new List<String>{ narrow };
        Map<String, String> named = new Map<String, String>{ 'k' => narrow };
        String none;
        Id noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtIdTextRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtIdTextRev(0, holder.held).got;
        out += ';static=' + new OvtIdTextRev(0, kept).got;
        out += ';element=' + new OvtIdTextRev(0, rows[0]).got;
        out += ';get=' + new OvtIdTextRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtIdTextRev(0, named.get('k')).got;
        out += ';property=' + new OvtIdTextRev(0, holder.prop).got;
        out += ';result=' + new OvtIdTextRev(0, holder.give()).got;
        out += ';castUp=' + new OvtIdTextRev(0, (String) narrow).got;
        out += ';nullWide=' + new OvtIdTextRev(0, none).got;
        out += ';ternaryWide=' + new OvtIdTextRev(0, yes ? wide : none).got;
        for (String each : rows) { out += ';loop=' + new OvtIdTextRev(0, each).got; }
        out += ';narrowLocal=' + new OvtIdTextRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtIdTextRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtIdTextRev(0, noneNarrow).got;
        out += ';literal=' + new OvtIdTextRev(0, '001000000000001AAA').got;
        out += ';castDown=' + new OvtIdTextRev(0, (Id) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
