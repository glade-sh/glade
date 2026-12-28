public with sharing class IdSetEdits {
    private static String drop(Set<Id> ids, String s) {
        String answer;
        try { answer = '' + ids.contains(s); } catch (Exception e) { answer = e.getTypeName(); }
        try { answer += '/' + ids.remove(s); } catch (Exception e) { answer += '/' + e.getTypeName(); }
        return answer + '/' + ids.size();
    }
    public static String direct() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        Set<Id> ids = new Set<Id>{k};
        String r = '' + ids.contains(s) + '/' + ids.remove(s) + '/' + ids.size();
        return r + ' ' + drop(new Set<Id>{k},String.valueOf(k)) + ' ' + drop(new Set<Id>(),s)
            + ' ' + drop(new Set<Id>{k},'bad') + ' ' + drop(new Set<Id>{k,null},null);
    }
    public static String live() {
        String s = String.valueOf(UserInfo.getUserId()).substring(0,15);
        Id k = s;
        Map<Id,Integer> m = new Map<Id,Integer>{k=>1};
        String r = drop(m.keySet(),s) + '/' + m.size();
        Set<String> text = new Set<String>{s};
        Set<String> longer = new Set<String>{String.valueOf(k)};
        return r + ' ' + text.contains(k) + '/' + text.remove(k) + '/' + text.size()
            + ' ' + longer.contains(k) + '/' + longer.remove(k) + '/' + longer.size();
    }
}
