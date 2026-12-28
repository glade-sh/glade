public class NestedIdKeys {
    private static String pair(List<Object> a, List<Object> b) {
        Map<List<Object>,Integer> m = new Map<List<Object>,Integer>{a=>1};
        String r = '' + (a == b) + '/' + m.get(b) + '/' + m.containsKey(b) + '/' + m.remove(b) + '/' + m.size();
        m.put(a,2);
        r += ':' + m.put(b,3) + '/' + m.get(a) + '/' + m.size();
        Map<List<Object>,Integer> copied = new Map<List<Object>,Integer>();
        copied.putAll(m);
        return r + '/' + copied.remove(a) + '/' + copied.size() + '/' + m.clone().remove(a);
    }
    public static String lists() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        List<Object> a = new List<Object>{k};
        List<Object> b = new List<Object>{String.valueOf(k)};
        List<Object> c = new List<Object>{s};
        return pair(a,b) + ' ' + pair(b,a) + ' ' + pair(a,c) + ' ' + pair(c,a);
    }
    public static String nested() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        List<Object> a = new List<Object>{k};
        List<Object> b = new List<Object>{String.valueOf(k)};
        List<Object> c = new List<Object>{s};
        return pair(new List<Object>{a,null,2},new List<Object>{b,null,2}) + ' '
            + pair(new List<Object>{a},new List<Object>{c}) + ' '
            + pair(new List<Object>{new Set<Object>{k}},new List<Object>{new Set<Object>{String.valueOf(k)}});
    }
    private static String setsOf(Object a, Object b) {
        Set<Object> left = new Set<Object>{a,1};
        Set<Object> right = new Set<Object>{1,b};
        Map<Set<Object>,Integer> m = new Map<Set<Object>,Integer>{left=>1};
        String r = '' + (left == right) + '/' + m.get(right) + '/' + m.remove(right) + '/' + m.size();
        m.put(left,2);
        return r + ':' + m.put(right,3) + '/' + m.size();
    }
    public static String sets() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        String full = String.valueOf(k);
        return setsOf(k,full) + ' ' + setsOf(full,k) + ' ' + setsOf(k,s) + ' '
            + setsOf(new List<Object>{k},new List<Object>{full});
    }
    public static String boxed() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        Object a = new List<Object>{k};
        Object b = new List<Object>{String.valueOf(k)};
        Object c = new List<Object>{s};
        Map<Object,Integer> m = new Map<Object,Integer>{a=>1,c=>2};
        Set<Object> keys = m.keySet();
        return '' + m.get(b) + '/' + keys.contains(b) + '/' + keys.remove(b) + '/' + m.size() + '/' + m.get(c);
    }
}
