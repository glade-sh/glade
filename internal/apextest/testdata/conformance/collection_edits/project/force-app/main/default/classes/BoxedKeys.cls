public with sharing class BoxedKeys {
    private static String remove(Map<Id,Object> view, Object key) {
        try {
            return String.valueOf(view.remove((Id)key)) + '/' + view.size();
        } catch (Exception e) {
            return e.getTypeName() + ':' + e.getMessage() + '/' + view.size();
        }
    }
    public static String converted() {
        Map<Id,String> values = new Map<Id,String>();
        List<String> log = new List<String>();
        Id key = UserInfo.getUserId();
        for (Object part : new List<Object>{42,-9,15L,2.75,Double.valueOf('2.5'),true,false,'42',null,key,String.valueOf(key)}) {
            values.put(key,'v');
            log.add(remove(values,part));
        }
        return String.join(log,' ');
    }
    public static String swapped() {
        Id key = UserInfo.getUserId();
        String text = String.valueOf(key);
        Map<Object,Integer> m = new Map<Object,Integer>{text=>1};
        Map<Object,Object> v = m;
        String log = 'first=' + v.put(key,2) + '/' + m.size() + '/' + v.containsKey(text);
        Map<Object,Integer> more = new Map<Object,Integer>{key=>3};
        m.putAll(more);
        log += ' copy=' + m.size() + '/' + v.remove(text) + '/' + v.remove(key);
        m.put(key,4);
        return log + ' clone=' + m.clone().remove(text) + '/' + m.size() + '/' + v.remove(key);
    }
}
