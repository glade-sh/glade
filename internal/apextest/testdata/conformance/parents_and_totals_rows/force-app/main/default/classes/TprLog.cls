public class TprLog {
    public static Boolean live = false;
    public static List<String> out = new List<String>();
    public static String v(Object o) {
        String s = String.valueOf(o);
        if (s == UserInfo.getFirstName()) return '<myFirstName>';
        s = s.replace(UserInfo.getName(), '<me>');
        return s.replaceAll('\\b(001|003|006|00k|00q|00Q|500|00T|00G|005|01t|01u|01s|a[0-9A-Za-z]{2})[0-9A-Za-z]{12}([0-9A-Za-z]{3})?\\b', '<id>');
    }
    public static void add(String line) { out.add(v(line)); }
    public static void fail(String at, Exception e) { add(at + ': ' + e.getTypeName() + ' ' + e.getMessage()); }
    public static String errors(Database.SaveResult r) {
        if (r.isSuccess()) return 'ok';
        List<String> l = new List<String>();
        for (Database.Error e : r.getErrors()) l.add(e.getStatusCode() + ' ' + e.getMessage() + ' ' + e.getFields());
        return v(String.join(l, ' + '));
    }
    public static void done() { System.assert(false, '\n' + String.join(out, '\n')); }
}