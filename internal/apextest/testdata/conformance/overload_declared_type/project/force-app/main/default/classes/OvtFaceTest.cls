@IsTest
private class OvtFaceTest {
    private static OvtShape kept;
    private static OvtChild keptNarrow;
    private class Box {
        public OvtShape held;
        public OvtShape prop { get; set; }
        public OvtShape give() { return held; }
    }
    private static String classCallParam(OvtShape given) {  return OvtFace.m(given); }
    private static String classCallReversedParam(OvtShape given) {  return OvtFaceRev.m(given); }
    private static String instanceCallParam(OvtShape given) { OvtFace one = new OvtFace(0, keptNarrow); return one.i(given); }
    private static String instanceCallReversedParam(OvtShape given) { OvtFaceRev two = new OvtFaceRev(0, keptNarrow); return two.i(given); }
    private static String constructedParam(OvtShape given) {  return new OvtFace(0, given).got; }
    private static String constructedReversedParam(OvtShape given) {  return new OvtFaceRev(0, given).got; }
    private static String classCallAnswer() {
        OvtChild narrow = new OvtChild();
        OvtShape wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtFace.m(wide);
        out += ';param=' + classCallParam(narrow);
        out += ';field=' + OvtFace.m(holder.held);
        out += ';static=' + OvtFace.m(kept);
        out += ';element=' + OvtFace.m(rows[0]);
        out += ';get=' + OvtFace.m(rows.get(0));
        out += ';mapValue=' + OvtFace.m(named.get('k'));
        out += ';property=' + OvtFace.m(holder.prop);
        out += ';result=' + OvtFace.m(holder.give());
        out += ';castUp=' + OvtFace.m((OvtShape) narrow);
        out += ';nullWide=' + OvtFace.m(none);
        out += ';ternaryWide=' + OvtFace.m(yes ? wide : none);
        for (OvtShape each : rows) { out += ';loop=' + OvtFace.m(each); }
        out += ';narrowLocal=' + OvtFace.m(narrow);
        out += ';narrowStatic=' + OvtFace.m(keptNarrow);
        out += ';nullNarrow=' + OvtFace.m(noneNarrow);
        out += ';literal=' + OvtFace.m(new OvtChild());
        out += ';castDown=' + OvtFace.m((OvtChild) wide);
        return out;
    }
    @IsTest static void classCall() {
        String got;
        try { got = classCallAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String classCallReversedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtShape wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + OvtFaceRev.m(wide);
        out += ';param=' + classCallReversedParam(narrow);
        out += ';field=' + OvtFaceRev.m(holder.held);
        out += ';static=' + OvtFaceRev.m(kept);
        out += ';element=' + OvtFaceRev.m(rows[0]);
        out += ';get=' + OvtFaceRev.m(rows.get(0));
        out += ';mapValue=' + OvtFaceRev.m(named.get('k'));
        out += ';property=' + OvtFaceRev.m(holder.prop);
        out += ';result=' + OvtFaceRev.m(holder.give());
        out += ';castUp=' + OvtFaceRev.m((OvtShape) narrow);
        out += ';nullWide=' + OvtFaceRev.m(none);
        out += ';ternaryWide=' + OvtFaceRev.m(yes ? wide : none);
        for (OvtShape each : rows) { out += ';loop=' + OvtFaceRev.m(each); }
        out += ';narrowLocal=' + OvtFaceRev.m(narrow);
        out += ';narrowStatic=' + OvtFaceRev.m(keptNarrow);
        out += ';nullNarrow=' + OvtFaceRev.m(noneNarrow);
        out += ';literal=' + OvtFaceRev.m(new OvtChild());
        out += ';castDown=' + OvtFaceRev.m((OvtChild) wide);
        return out;
    }
    @IsTest static void classCallReversed() {
        String got;
        try { got = classCallReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String instanceCallAnswer() {
        OvtChild narrow = new OvtChild();
        OvtShape wide = narrow;
        OvtFace one = new OvtFace(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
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
        out += ';castUp=' + one.i((OvtShape) narrow);
        out += ';nullWide=' + one.i(none);
        out += ';ternaryWide=' + one.i(yes ? wide : none);
        for (OvtShape each : rows) { out += ';loop=' + one.i(each); }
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
        OvtShape wide = narrow;
        OvtFaceRev two = new OvtFaceRev(0, narrow);
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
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
        out += ';castUp=' + two.i((OvtShape) narrow);
        out += ';nullWide=' + two.i(none);
        out += ';ternaryWide=' + two.i(yes ? wide : none);
        for (OvtShape each : rows) { out += ';loop=' + two.i(each); }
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
        OvtShape wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtFace(0, wide).got;
        out += ';param=' + constructedParam(narrow);
        out += ';field=' + new OvtFace(0, holder.held).got;
        out += ';static=' + new OvtFace(0, kept).got;
        out += ';element=' + new OvtFace(0, rows[0]).got;
        out += ';get=' + new OvtFace(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtFace(0, named.get('k')).got;
        out += ';property=' + new OvtFace(0, holder.prop).got;
        out += ';result=' + new OvtFace(0, holder.give()).got;
        out += ';castUp=' + new OvtFace(0, (OvtShape) narrow).got;
        out += ';nullWide=' + new OvtFace(0, none).got;
        out += ';ternaryWide=' + new OvtFace(0, yes ? wide : none).got;
        for (OvtShape each : rows) { out += ';loop=' + new OvtFace(0, each).got; }
        out += ';narrowLocal=' + new OvtFace(0, narrow).got;
        out += ';narrowStatic=' + new OvtFace(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtFace(0, noneNarrow).got;
        out += ';literal=' + new OvtFace(0, new OvtChild()).got;
        out += ';castDown=' + new OvtFace(0, (OvtChild) wide).got;
        return out;
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedReversedAnswer() {
        OvtChild narrow = new OvtChild();
        OvtShape wide = narrow;
        kept = narrow;
        keptNarrow = narrow;
        Box holder = new Box();
        holder.held = narrow;
        holder.prop = narrow;
        List<OvtShape> rows = new List<OvtShape>{ narrow };
        Map<String, OvtShape> named = new Map<String, OvtShape>{ 'k' => narrow };
        OvtShape none;
        OvtChild noneNarrow;
        Boolean yes = true;
        String out = '';
        out += 'local=' + new OvtFaceRev(0, wide).got;
        out += ';param=' + constructedReversedParam(narrow);
        out += ';field=' + new OvtFaceRev(0, holder.held).got;
        out += ';static=' + new OvtFaceRev(0, kept).got;
        out += ';element=' + new OvtFaceRev(0, rows[0]).got;
        out += ';get=' + new OvtFaceRev(0, rows.get(0)).got;
        out += ';mapValue=' + new OvtFaceRev(0, named.get('k')).got;
        out += ';property=' + new OvtFaceRev(0, holder.prop).got;
        out += ';result=' + new OvtFaceRev(0, holder.give()).got;
        out += ';castUp=' + new OvtFaceRev(0, (OvtShape) narrow).got;
        out += ';nullWide=' + new OvtFaceRev(0, none).got;
        out += ';ternaryWide=' + new OvtFaceRev(0, yes ? wide : none).got;
        for (OvtShape each : rows) { out += ';loop=' + new OvtFaceRev(0, each).got; }
        out += ';narrowLocal=' + new OvtFaceRev(0, narrow).got;
        out += ';narrowStatic=' + new OvtFaceRev(0, keptNarrow).got;
        out += ';nullNarrow=' + new OvtFaceRev(0, noneNarrow).got;
        out += ';literal=' + new OvtFaceRev(0, new OvtChild()).got;
        out += ';castDown=' + new OvtFaceRev(0, (OvtChild) wide).got;
        return out;
    }
    @IsTest static void constructedReversed() {
        String got;
        try { got = constructedReversedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
