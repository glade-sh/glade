public class BoxedMembers {
    private static String pair(Object a, Object b) {
        Set<Object> keys = new Set<Object>{a};
        List<Object> items = new List<Object>{a};
        Map<Object,Integer> m = new Map<Object,Integer>{a=>1};
        Set<Object> other = new Set<Object>{b};
        String r = 'list=' + items.contains(b) + '/' + items.indexOf(b) + '/' + (items == new List<Object>{b});
        r += ' set=' + (keys == other) + '/' + (m.keySet() == other) + '/' + keys.add(b) + '/' + keys.size();
        r += ' map=' + (m == new Map<Object,Integer>{b=>1});
        return r;
    }
    public static String boxedPairs() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = text;
        String full = String.valueOf(k);
        return pair(k,text) + ' ' + pair(k,full) + ' ' + pair(text,k) + ' ' + pair(full,k);
    }
    public static String typedMembers() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = text;
        String full = String.valueOf(k);
        List<Id> ids = new List<Id>{k};
        List<String> strings = new List<String>{text};
        List<String> longer = new List<String>{full};
        return 'id=' + ids.contains(text) + '/' + ids.contains(full) + '/' + ids.contains(k)
            + ' text=' + strings.contains(k) + '/' + longer.contains(k)
            + ' same=' + (k == text) + '/' + (k == full);
    }
}
