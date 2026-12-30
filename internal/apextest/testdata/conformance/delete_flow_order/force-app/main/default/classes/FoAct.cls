public class FoAct {
    public class Req { @InvocableVariable public String step; @InvocableVariable public String name; @InvocableVariable public Decimal tot; @InvocableVariable public Decimal rel; @InvocableVariable public String note; }
    @InvocableMethod(label='FoAct') public static void call(List<Req> l) {
        List<String> n = new List<String>(); List<String> t = new List<String>(); for (Req r : l) { n.add(r.name); if (r.tot != null || r.rel != null) t.add(r.tot + '/' + r.rel); if (r.note != null) t.add(r.note); }
        FoState.add('F' + l[0].step + '(' + FoState.few(n) + ')' + (t.isEmpty() ? '' : '<' + FoState.few(t) + '>'));
    }
}
