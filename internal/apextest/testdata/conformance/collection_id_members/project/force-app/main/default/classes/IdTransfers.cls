public class IdTransfers {
    private static String sizes(List<Object> values) {
        String r = '' + values.size();
        for (Object v : values) r += '/' + (v == null ? 0 : String.valueOf(v).length());
        return r;
    }
    private static String throughText(List<String> source) {
        List<Id> ids = new List<Id>();
        List<String> text = ids;
        String r = 'ok';
        try { text.addAll(source); } catch (Exception e) { r = e.getTypeName(); }
        return r + '/' + sizes(ids);
    }
    private static String throughId(List<String> source) {
        List<Id> ids = new List<Id>();
        String r = 'ok';
        try { ids.addAll(source); } catch (Exception e) { r = e.getTypeName(); }
        return r + '/' + sizes(ids);
    }
    public static String views() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        List<String> good = new List<String>{s,s};
        List<String> bad = new List<String>{s,'bad'};
        return throughText(good) + ' ' + throughText(bad) + ' ' + throughId(good) + ' ' + throughId(bad);
    }
    public static String sources() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        List<Object> r = new List<Id>();
        String status = 'ok';
        try { r.addAll(new List<Object>{1,s}); } catch (Exception e) { status = e.getTypeName(); }
        String answer = status + '/' + sizes(r);
        r = new List<Id>();
        status = 'ok';
        try { r.addAll(new List<Object>{false,s}); } catch (Exception e) { status = e.getTypeName(); }
        answer += ' ' + status + '/' + sizes(r);
        r = new List<Id>();
        status = 'ok';
        try { r.addAll(new List<String>{'bad',s}); } catch (Exception e) { status = e.getTypeName(); }
        return answer + ' ' + status + '/' + sizes(r);
    }
    public static String reads() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        List<Id> ids = new List<Id>();
        List<Object> wide = ids;
        wide.addAll(new List<Object>{s,s});
        String r = sizes(wide) + ' ' + String.valueOf(ids[0]).length() + '/' + String.valueOf(ids.get(1)).length();
        Id first = ids[0];
        return r + ' ' + String.valueOf(first).length() + ' ' + sizes(wide);
    }
}
