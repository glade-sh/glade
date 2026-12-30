public class FqAct {
    public static List<String> log = new List<String>();
    public class Req { @InvocableVariable public Integer cnt; @InvocableVariable public String name; }
    @InvocableMethod(label='FqAct') public static void call(List<Req> l) { Integer c = 0, f = 0; for (Req r : l) { if (r.cnt != null) c += r.cnt; if (r.name != null) f++; } log.add(l.size() + ' interviews found ' + (c + f)); }
}
