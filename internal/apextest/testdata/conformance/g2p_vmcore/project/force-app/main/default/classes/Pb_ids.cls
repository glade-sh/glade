public class Pb_ids {

    public static String run() {
        List<String> out = new List<String>();

        Id uid = UserInfo.getUserId();
        Account acc = new Account(Name = 'g2p013 ids'); insert acc;
        Id accQ = [SELECT Id FROM Account WHERE Id = :acc.Id][0].Id;
        List<User> us = [SELECT Id FROM User ORDER BY CreatedDate, Id LIMIT 2];
        Id prof = UserInfo.getProfileId();
        Map<String, String> tags = new Map<String, String>{String.valueOf(acc.Id) => 'A', String.valueOf(uid) => 'U', String.valueOf(prof) => 'P', String.valueOf(us[0].Id) => 'V', String.valueOf(us[1].Id) => 'W'};
        List<Id> mixed = new List<Id>{acc.Id, uid, prof, us[0].Id, accQ, us[1].Id};
        try { mixed.sort(); String s = ''; for (Id i : mixed) { s += tags.get(String.valueOf(i)); } out.add('mixedSort=' + s); } catch (Exception e) { out.add('mixedSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Id> only = new List<Id>{uid, prof, us[1].Id, us[0].Id}; only.sort(); String s = ''; for (Id i : only) { s += tags.get(String.valueOf(i)); } out.add('userInfoSort=' + s); } catch (Exception e) { out.add('userInfoSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Id> only = new List<Id>{acc.Id, accQ}; only.sort(); out.add('recordSort=' + only.size()); } catch (Exception e) { out.add('recordSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Id> nl = new List<Id>{uid, null, acc.Id, null, prof}; nl.sort(); String s = ''; for (Id i : nl) { s += (i == null ? 'N' : tags.get(String.valueOf(i))); } out.add('nlSort=' + s); } catch (Exception e) { out.add('nlSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Id> dup = new List<Id>{uid, acc.Id, uid, acc.Id, prof}; dup.sort(); String s = ''; for (Id i : dup) { s += tags.get(String.valueOf(i)); } out.add('dupSort=' + s); } catch (Exception e) { out.add('dupSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try {
            Id acc15 = Id.valueOf(String.valueOf(acc.Id).substring(0, 15)); Id uid15 = Id.valueOf(String.valueOf(uid).substring(0, 15));
            List<Id> forms = new List<Id>{acc.Id, uid15, uid, acc15, prof}; forms.sort();
            String s = ''; for (Id i : forms) { s += tags.get(String.valueOf(i)) + String.valueOf(i).length(); } out.add('formsSort=' + s);
        } catch (Exception e) { out.add('formsSort=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { List<Id> a1 = new List<Id>{acc.Id, uid}; a1.sort(); List<Id> a2 = new List<Id>{uid, acc.Id}; a2.sort(); out.add('stable=' + (a1[0] == a2[0])); } catch (Exception e) { out.add('stable=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
