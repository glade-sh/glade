public class KeyChanges {
    public static String byId() {
        Id k = UserInfo.getUserId();
        Map<Id,String> m = new Map<Id,String>{ k => 'a', null => 'n' };
        Map<Id,Object> view = m;
        String s = 'direct=' + m.remove(k) + '/' + m.size();
        m.put(k,'b');
        s += ' wide=' + view.get(k) + '/' + view.remove(k) + '/' + m.size() + '/' + view.size();
        s += ' absent=' + view.remove(k) + ' null=' + view.remove(null);
        m.put(k,'c');
        Object b = k;
        s += ' boxed=' + view.containsKey((Id)b) + '/' + view.get((Id)b) + '/' + view.remove((Id)b) + '/' + m.size();
        return s;
    }
    public static String byText() {
        Id k = UserInfo.getUserId();
        String full = String.valueOf(k);
        String shortKey = full.substring(0,15);
        Map<Id,String> m = new Map<Id,String>();
        Map<Id,Object> view = m;
        List<String> answers = new List<String>();
        for (Object b : new List<Object>{ k,full,shortKey,'bad',0,null }) {
            m.put(k,'a');
            try {
                answers.add(view.get((Id)b) + '/' + view.containsKey((Id)b) + '/' + view.remove((Id)b) + '/' + m.size());
            } catch (Exception e) { answers.add(e.getTypeName() + ':' + e.getMessage() + '/' + m.size()); }
        }
        m.put(k,'b');
        answers.add('typed=' + view.get(shortKey) + '/' + view.remove(shortKey) + '/' + m.size());
        m.put(k,'c');
        answers.add('full=' + view.remove(full) + '/' + m.size());
        return String.join(answers,' ');
    }
    public static String byString() {
        Id k = UserInfo.getUserId();
        String full = String.valueOf(k);
        String shortKey = full.substring(0,15);
        Map<String,String> m = new Map<String,String>{ full => 'f', shortKey => 's' };
        Map<String,Object> view = m;
        String s = 'direct=' + m.get(k) + '/' + m.remove(k) + '/' + m.size();
        m.put(full,'f');
        s += ' wide=' + view.containsKey(k) + '/' + view.get(k) + '/' + view.remove(k) + '/' + m.size();
        m.put(full,'f');
        Object b = k;
        s += ' boxed=' + view.get((String)b) + '/' + view.remove((String)b) + '/' + m.size();
        return s + ' short=' + view.remove(shortKey);
    }
    public static String byObject() {
        Id k = UserInfo.getUserId();
        String full = String.valueOf(k);
        Object b = k;
        Map<Object,String> m = new Map<Object,String>{k => 'i'};
        Map<Object,Object> view = m;
        String s = 'asText=' + view.get(full) + '/' + view.remove(full) + '/' + m.size();
        m.put(full,'s');
        s += ' asId=' + view.get(b) + '/' + view.remove(b) + '/' + m.size();
        m.put(k,'i');
        m.put(full,'s');
        return s + ' both=' + m.size() + '/' + view.remove(k) + '/' + m.remove(full);
    }
}
