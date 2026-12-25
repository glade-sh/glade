@IsTest
private class OvtExcTest {
    private static Exception kept;
    private static DmlException keptNarrow;
    private class Box {
        public Exception held;
        public Exception prop { get; set; }
        public Exception give() { return held; }
    }
    private static String classCallParam(Exception given) {  return OvtExc.m(given); }
    private static String classCallReversedParam(Exception given) {  return OvtExcRev.m(given); }
    private static String instanceCallParam(Exception given) { OvtExc one = new OvtExc(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(Exception given) { OvtExcRev two = new OvtExcRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(Exception given) {  return new OvtExc(0, given).got; }
    private static String constructedReversedParam(Exception given) {  return new OvtExcRev(0, given).got; }
    private static String classCallAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtExc.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtExc.m(holder.held);
        out += ';static=' + OvtExc.m(kept);
        out += ';element=' + OvtExc.m(rows[0]);
        out += ';get=' + OvtExc.m(rows.get(0));
        out += ';mapValue=' + OvtExc.m(named.get('k'));
        out += ';property=' + OvtExc.m(holder.prop);
        out += ';result=' + OvtExc.m(holder.give());
        out += ';castUp=' + OvtExc.m((Exception) narrow);
        out += ';nullWide=' + OvtExc.m(none);
        out += ';ternaryWide=' + OvtExc.m(yes ? wide : none);
        for (Exception each : rows) { out += ';loop=' + OvtExc.m(each); }
        out += ';narrowLocal=' + OvtExc.m(narrow);
        out += ';narrowStatic=' + OvtExc.m(keptNarrow);
        out += ';nullNarrow=' + OvtExc.m(noneNarrow);
        out += ';literal=' + OvtExc.m(new DmlException());
        out += ';castDown=' + OvtExc.m((DmlException) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtExcRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtExcRev.m(holder.held);
        out += ';static=' + OvtExcRev.m(kept);
        out += ';element=' + OvtExcRev.m(rows[0]);
        out += ';get=' + OvtExcRev.m(rows.get(0));
        out += ';mapValue=' + OvtExcRev.m(named.get('k'));
        out += ';property=' + OvtExcRev.m(holder.prop);
        out += ';result=' + OvtExcRev.m(holder.give());
        out += ';castUp=' + OvtExcRev.m((Exception) narrow);
        out += ';nullWide=' + OvtExcRev.m(none);
        out += ';ternaryWide=' + OvtExcRev.m(yes ? wide : none);
        for (Exception each : rows) { out += ';loop=' + OvtExcRev.m(each); }
        out += ';narrowLocal=' + OvtExcRev.m(narrow);
        out += ';narrowStatic=' + OvtExcRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtExcRev.m(noneNarrow);
        out += ';literal=' + OvtExcRev.m(new DmlException());
        out += ';castDown=' + OvtExcRev.m((DmlException) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        OvtExc one = new OvtExc(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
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
        out += ';castUp=' + one.i((Exception) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (Exception each : rows) { out += ';loop=' + one.i(each); }
        out += ';narrowLocal=' + one.i(narrow);
        out += ';narrowStatic=' + one.i(keptNarrow);
        out += ';nullNarrow=' + one.i(noneNarrow);
        out += ';literal=' + one.i(new DmlException());
        out += ';castDown=' + one.i((DmlException) wide);
        return out;
    }
    @IsTest static void instanceCall() {
        String got;
        try { got = instanceCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallReversedAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        OvtExcRev two = new OvtExcRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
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
        out += ';castUp=' + two.i((Exception) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (Exception each : rows) { out += ';loop=' + two.i(each); }
        out += ';narrowLocal=' + two.i(narrow);
        out += ';narrowStatic=' + two.i(keptNarrow);
        out += ';nullNarrow=' + two.i(noneNarrow);
        out += ';literal=' + two.i(new DmlException());
        out += ';castDown=' + two.i((DmlException) wide);
        return out;
    }
    @IsTest static void instanceCallReversed() {
        String got;
        try { got = instanceCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtExc(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtExc(0, holder.held).got;
        out += ';static=' + new OvtExc(0, kept).got;
        out += ';element=' + new OvtExc(0, rows[0]).got;
        out += ';get=' + new OvtExc(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtExc(0, named.get('k')).got;
        out += ';property=' + new OvtExc(0, holder.prop).got;
        out += ';result=' + new OvtExc(0, holder.give()).got;
        out += ';castUp=' + new OvtExc(0, (Exception) narrow).got;
        out += ';nullWide=' + new OvtExc(0, none).got;
        out += ';ternaryWide=' + new OvtExc(0, yes ? wide : none).got;
        for (Exception each : rows) { out += ';loop=' + new OvtExc(0, each).got; }
        out += ';narrowLocal=' + new OvtExc(0, narrow).got;
        out += ';narrowStatic=' + new OvtExc(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtExc(0, noneNarrow).got;
        out += ';literal=' + new OvtExc(0, new DmlException()).got;
        out += ';castDown=' + new OvtExc(0, (DmlException) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        DmlException narrow = new DmlException();
        Exception wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<Exception> rows = new List<Exception>{ narrow };
        Map<String, Exception> named = new Map<String, Exception>{ 'k' => narrow };
        Exception none;
        DmlException noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtExcRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtExcRev(0, holder.held).got;
        out += ';static=' + new OvtExcRev(0, kept).got;
        out += ';element=' + new OvtExcRev(0, rows[0]).got;
        out += ';get=' + new OvtExcRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtExcRev(0, named.get('k')).got;
        out += ';property=' + new OvtExcRev(0, holder.prop).got;
        out += ';result=' + new OvtExcRev(0, holder.give()).got;
        out += ';castUp=' + new OvtExcRev(0, (Exception) narrow).got;
        out += ';nullWide=' + new OvtExcRev(0, none).got;
        out += ';ternaryWide=' + new OvtExcRev(0, yes ? wide : none).got;
        for (Exception each : rows) { out += ';loop=' + new OvtExcRev(0, each).got; }
        out += ';narrowLocal=' + new OvtExcRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtExcRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtExcRev(0, noneNarrow).got;
        out += ';literal=' + new OvtExcRev(0, new DmlException()).got;
        out += ';castDown=' + new OvtExcRev(0, (DmlException) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
