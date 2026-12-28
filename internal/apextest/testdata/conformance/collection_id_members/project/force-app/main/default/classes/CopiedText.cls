public class CopiedText {
    private static String check(String s) {
        List<Id> ids = new List<Id>();
        List<Object> wide = ids;
        wide.addAll(new List<Object>{s,s});
        String r = '' + String.valueOf(wide[0]).length();
        try { r += '/' + String.valueOf(ids[0]).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { r += '/' + String.valueOf(ids.get(1)).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { Id first = ids[0]; r += '/' + String.valueOf(first).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { r += '/' + String.valueOf(ids.remove(0)).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        return r + '/' + wide.size();
    }
    public static String byId() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        return check(s) + ' ' + check('bad');
    }
    public static String byText() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        List<String> texts = new List<String>();
        List<Object> wide = texts;
        wide.addAll(new List<Object>{k,k});
        return '' + (wide == new List<Object>{k,k}) + '/' + String.valueOf(wide[0]).length()
            + '/' + String.valueOf(wide[1]).length() + '/' + texts[0].length() + '/' + texts.get(1).length();
    }
}
