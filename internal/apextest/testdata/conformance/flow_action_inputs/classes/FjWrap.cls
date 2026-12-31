public class FjWrap {
    public class Req { @InvocableVariable public List<Id> fIdList; @InvocableVariable public List<String> fStringList; }
    @InvocableMethod(label='FjWrap') public static void call(List<Req> reqs) { List<Object> l = new List<Object>(); for (Req r : reqs) l.add(text(r)); FjLog.calls.add('size ' + l.size() + (l.size() > 5 ? '' : ' {' + join(l) + '}')); }
    static String join(List<Object> l) { List<String> s = new List<String>(); for (Object o : l) s.add(String.valueOf(o)); return String.join(s, ' ; '); }
    public static String text(Req r) { if (r == null) return 'null request'; List<String> z = new List<String>();
        if (r.fIdList != null) z.add('fIdList ' + FjLog.show(r.fIdList));
        if (r.fStringList != null) z.add('fStringList ' + FjLog.show(r.fStringList));
        return z.isEmpty() ? 'all fields null' : String.join(z, ', '); }
}
