public class ShortKey {
    private static String probe(Map<Object,Integer> m, Object key) {
        Map<Object,Object> wide = m;
        return '' + m.get(key) + '/' + wide.containsKey(key) + '/' + wide.remove(key) + '/' + m.size();
    }
    public static String forms() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = text;
        String full = String.valueOf(k);
        return 'short=' + probe(new Map<Object,Integer>{k=>1},text)
            + ' id=' + probe(new Map<Object,Integer>{text=>2},k)
            + ' full=' + probe(new Map<Object,Integer>{k=>3},full)
            + ' reverse=' + probe(new Map<Object,Integer>{full=>4},k)
            + ' same=' + probe(new Map<Object,Integer>{k=>5},UserInfo.getUserId());
    }
    public static String edits() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = Id.valueOf(text);
        String full = String.valueOf(k);
        Map<Object,Integer> m = new Map<Object,Integer>();
        m.put(k,1);
        String r = 'before=' + m.get(text) + '/' + m.containsKey(text) + '/' + m.get(full);
        m.put(text,2);
        m.putAll(new Map<Object,Integer>{full=>3});
        Map<Object,Integer> c = new Map<Object,Integer>(m);
        return r + ' after=' + m.size() + '/' + m.get(k) + '/' + m.get(text) + '/' + m.get(full)
            + ' copy=' + probe(c,k) + '/' + probe(c,text);
    }
    public static String keys() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = text;
        String full = String.valueOf(k);
        Map<Object,Integer> m = new Map<Object,Integer>{k=>1};
        Set<Object> keys = m.keySet();
        String r = 'has=' + keys.contains(text) + '/' + keys.contains(full) + '/' + keys.contains(k);
        return r + ' drop=' + keys.remove(text) + '/' + keys.remove(full) + '/' + m.size();
    }
}
