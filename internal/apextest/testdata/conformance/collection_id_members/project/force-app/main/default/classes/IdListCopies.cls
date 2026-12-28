public with sharing class IdListCopies {
    private static String copy(List<Object> source) {
        List<Id> ids = new List<Id>();
        List<Object> w = ids;
        String r = 'ok';
        try { w.addAll(source); } catch (Exception e) { r = e.getTypeName(); }
        r += '/' + w.size();
        for (Integer i = 0; i < w.size(); i++) {
            r += '/' + (w[i] == null ? 0 : String.valueOf(w[i]).length());
        }
        return r;
    }
    public static String repeats() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        List<Object> w = new List<Id>();
        w.addAll(new List<Object>{s,s});
        return '' + String.valueOf(w[0]).length() + '/' + String.valueOf(w[1]).length()
            + ' ' + copy(new List<Object>{s}) + ' ' + copy(new List<Object>{s,k,s})
            + ' ' + copy(new List<Object>{null,s,s}) + ' ' + copy(new List<Object>{k,s});
    }
    public static String mixed() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        return copy(new List<Object>{'bad',s}) + ' ' + copy(new List<Object>{s,'bad'})
            + ' ' + copy(new List<Object>{null,'bad',s}) + ' ' + copy(new List<Object>{s,1,s})
            + ' ' + copy(new List<Object>());
    }
    public static String typed() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        return copy(new List<String>{s,s}) + ' ' + copy(new List<String>{s,'bad'})
            + ' ' + copy(new List<Id>{k,k}) + ' ' + copy(new List<Object>{String.valueOf(k),s});
    }
}
