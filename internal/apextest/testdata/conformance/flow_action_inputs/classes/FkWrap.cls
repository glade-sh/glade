public class FkWrap {
    public class Req { @InvocableVariable public Id fId; }
    @InvocableMethod(label='FkWrap') public static void call(List<Req> reqs) { List<Object> l = new List<Object>(); for (Req r : reqs) l.add(text(r)); FkLog.calls.add('size ' + l.size() + (l.size() > 5 ? '' : ' {' + join(l) + '}')); }
    static String join(List<Object> l) { List<String> s = new List<String>(); for (Object o : l) s.add(String.valueOf(o)); return String.join(s, ' ; '); }
    public static String text(Req r) { if (r == null) return 'null request'; List<String> z = new List<String>();
        if (r.fId != null) z.add('fId ' + FkLog.show(r.fId));
        return z.isEmpty() ? 'all fields null' : String.join(z, ', '); }
}
