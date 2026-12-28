public with sharing class TextAccess {
    private static String read(List<Id> ids) {
        String r = '' + ids.size();
        try { r += '/' + String.valueOf(ids[0]).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { r += '/' + String.valueOf(ids.get(0)).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { for (Object o : ids) r += '/' + String.valueOf(o).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { for (Id k : ids) r += '/' + String.valueOf(k).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        try { r += '/' + String.valueOf(ids.iterator().next()).length(); } catch (Exception e) { r += '/' + e.getTypeName(); }
        return r;
    }
    private static String copied(String s) {
        List<Id> ids = new List<Id>();
        List<Object> wide = ids;
        wide.addAll(new List<Object>{s});
        return read(ids) + '/' + String.valueOf(wide[0]).length();
    }
    private static String castText(String s) {
        Object texts = new List<String>{s};
        try { return read((List<Id>)texts); } catch (Exception e) { return e.getTypeName(); }
    }
    public static String copying() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        return copied(s) + ' ' + copied('bad') + ' ' + copied(String.valueOf(UserInfo.getUserId()));
    }
    public static String casting() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        return castText(s) + ' ' + castText('bad') + ' ' + castText(String.valueOf(UserInfo.getUserId()));
    }
}
