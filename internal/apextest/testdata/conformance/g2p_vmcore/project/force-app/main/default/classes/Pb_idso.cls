public class Pb_idso {

    public static String run() {
        List<String> out = new List<String>();

        Id uid = UserInfo.getUserId();
        Account acc = new Account(Name = 'g2p013 idobj'); insert acc;
        List<User> us = [SELECT Id FROM User ORDER BY CreatedDate, Id LIMIT 2];
        Id prof = UserInfo.getProfileId();
        Map<String, String> tags = new Map<String, String>{String.valueOf(acc.Id) => 'A', String.valueOf(uid) => 'U', String.valueOf(prof) => 'P', String.valueOf(us[0].Id) => 'V', String.valueOf(us[1].Id) => 'W'};
        try { List<Object> o = new List<Object>{acc.Id, uid, prof, us[0].Id, us[1].Id}; o.sort(); String s = ''; for (Object i : o) { s += tags.get(String.valueOf(i)); } out.add('objectSort=' + s); } catch (Exception e) { out.add('objectSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Object> o = new List<Object>{uid, null, acc.Id, uid, prof}; o.sort(); String s = ''; for (Object i : o) { s += (i == null ? 'N' : tags.get(String.valueOf(i))); } out.add('objectNullsDupSort=' + s); } catch (Exception e) { out.add('objectNullsDupSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Object> o = new List<Object>{uid, 'abc', acc.Id}; o.sort(); out.add('objectMixedString=' + o.size()); } catch (Exception e) { out.add('objectMixedString=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
