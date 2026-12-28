public with sharing class KeyText {
    private static String probe(Object stored, Object lookup) {
        Map<Object,String> m = new Map<Object,String>{stored=>'v'};
        Map<Object,Object> wide = m;
        String r = '' + m.get(lookup) + '/' + m.containsKey(lookup) + '/' + m.remove(lookup) + '/' + m.size();
        m.put(stored,'w');
        return r + '/' + wide.remove(lookup) + '/' + m.size();
    }
    public static String spelling() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        String f = String.valueOf(k);
        return probe(k,s) + ' ' + probe(s,k) + ' ' + probe(k,f) + ' ' + probe(f,k)
            + ' ' + probe(s,s) + ' ' + probe(f,s);
    }
    public static String displayed() {
        List<Object> key = new List<Object>{'x',1};
        String shown = String.valueOf(key);
        Map<Object,String> m = new Map<Object,String>{key=>'list', shown=>'text'};
        String r = '' + m.remove(shown) + '/' + m.get(key) + '/' + m.size();
        return r + ' ' + probe(key,shown) + ' ' + probe(key,key.clone()) + ' ' + probe(1,'1');
    }
}
