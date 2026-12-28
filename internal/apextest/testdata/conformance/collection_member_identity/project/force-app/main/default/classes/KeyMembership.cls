public with sharing class KeyMembership {
    private static String one(Object stored, Object lookup, Boolean live) {
        Map<Object,Integer> m = new Map<Object,Integer>{stored=>1};
        Set<Object> keys = live ? m.keySet() : new Set<Object>{stored};
        List<Object> items = new List<Object>{lookup};
        String r = '' + keys.contains(lookup) + '/' + keys.containsAll(items) + '/';
        r += keys.removeAll(items) + '/' + keys.size() + '/' + m.size();
        m.put(stored,1);
        keys = live ? m.keySet() : new Set<Object>{stored};
        return r + ':' + keys.retainAll(items) + '/' + keys.size() + '/' + m.size();
    }
    public static String check(Boolean live) {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id key = text;
        String full = String.valueOf(key);
        return one(key,text,live) + ' ' + one(key,full,live)
            + ' ' + one(text,key,live) + ' ' + one(full,key,live)
            + ' ' + one(key,UserInfo.getUserId(),live);
    }
    public static String together() {
        String text = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id key = text;
        String full = String.valueOf(key);
        Map<Object,Integer> m = new Map<Object,Integer>{key=>1,text=>2};
        Set<Object> keys = m.keySet();
        String r = 'remove=' + keys.remove(text) + '/' + m.size() + '/' + m.get(key) + '/' + m.get(text);
        m.put(text,2);
        return r + ' full=' + keys.remove(full) + '/' + m.size() + '/' + m.get(key) + '/' + m.get(text);
    }
}
