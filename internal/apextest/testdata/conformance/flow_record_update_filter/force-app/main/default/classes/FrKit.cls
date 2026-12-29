@IsTest public class FrKit {
    public static String no(Exception e) { String m = e.getMessage(); return 'REFUSED ' + (m.contains('first error: ') ? m.substringAfter('first error: ') : e.getTypeName() + ' ' + m); }
    static String mask(String s) { if (s == null) return 'null'; if (s == UserInfo.getUserEmail()) return 'EMAIL of the user'; for (Id i : new List<Id>{ UserInfo.getUserId(), UserInfo.getOrganizationId() }) { String n = i == UserInfo.getUserId() ? 'USER' : 'ORG'; if (s.equals(String.valueOf(i))) return n + ' id 18'; if (s.equals(String.valueOf(i).left(15))) return n + ' id 15'; } return s; }
    public static List<String> l = new List<String>(); public static void done() { System.assert(false, 'OBS ' + String.join(l, ' ; ')); }
    static String show(Id i) { FrSrc__c r = [SELECT Txt__c, Own__c FROM FrSrc__c WHERE Id = :i]; return (r.Own__c == null ? 'NOT written' : 'WRITTEN') + ' Txt=' + r.Txt__c; }
    // 1. every old and new value on its own
    public static void upd(String n) {
        List<String> v = new List<String>{ 'hit', 'miss', null };
        for (String a : v) {
            if (n.contains('_bc_') || n.contains('_ac_')) { try { FrSrc__c r = new FrSrc__c(Name = n, Txt__c = a); insert r; l.add('create ' + a + ': ' + show(r.Id)); } catch (Exception e) { l.add('create ' + a + ': ' + no(e)); } }
            else for (String b : v) { try { FrSrc__c r = new FrSrc__c(Name = n, Txt__c = a); insert r; update new FrSrc__c(Id = r.Id, Txt__c = b); l.add(a + ' to ' + b + ': ' + show(r.Id)); } catch (Exception e) { l.add(a + ' to ' + b + ': ' + no(e)); } }
        }
        done();
    }
    // the same with all rows in one save
    public static void many(String n) {
        List<FrSrc__c> r = new List<FrSrc__c>(); List<String> v = new List<String>{ 'hit', 'miss', null }; Boolean c = n.contains('_bc_') || n.contains('_ac_');
        for (String a : v) for (String b : c ? new List<String>{ null } : v) r.add(new FrSrc__c(Name = n, Txt__c = a)); insert r;
        if (!c) { for (Integer i = 0; i < 9; i++) r[i].Txt__c = v[Math.mod(i, 3)]; update r; } for (Integer i = 0; i < r.size(); i++) l.add((c ? 'create ' + v[i] : v[i / 3] + ' to ' + v[Math.mod(i, 3)]) + ': ' + show(r[i].Id)); done();
    }
    static String logs() { List<String> o = new List<String>(); for (FrTgt__c t : [SELECT Txt__c FROM FrTgt__c WHERE Name = 'log']) o.add(mask(t.Txt__c)); return o.isEmpty() ? 'flow did not run' : 'logs ' + String.join(o, ','); }
    static String real(String n) { return n.contains('mail') ? UserInfo.getUserEmail() : n.contains('uid') ? UserInfo.getUserId() : n.contains('org') ? UserInfo.getOrganizationId() : 'labval'; }
    // 2. a source with the real value, with its first 15 characters, with another value and without one
    public static void start(String n) { String r = real(n); for (String a : new List<String>{ r, r.length() == 18 ? r.left(15) : 'xx' + r + 'xx', 'other', null }) { delete [SELECT Id FROM FrTgt__c]; String s; try { insert new FrSrc__c(Name = n, Txt__c = a); s = logs(); } catch (Exception e) { s = no(e); } l.add((a == null ? 'null' : a.length() == 18 || a.length() == 15 ? mask(a) : a.contains('@') ? a.replace(r, 'EMAIL') : a) + ': ' + s); } done(); }
    public static void auto(String n) { String s; try { if (n.contains('auto') || n.contains('_in_')) Flow.Interview.createInterview(n, new Map<String, Object>()).start(); else insert new FrSrc__c(Name = n, Txt__c = 'x'); s = logs(); } catch (Exception e) { s = no(e); } l.add(s); done(); }
    // 3. which targets are left
    public static void coll(String n) {
        insert new List<FrTgt__c>{ new FrTgt__c(Name = 'abc', Txt__c = 'abc', Num__c = 5), new FrTgt__c(Name = 'ABC', Txt__c = 'ABC', Num__c = 6), new FrTgt__c(Name = 'abd', Txt__c = 'abd', Num__c = 9), new FrTgt__c(Name = 'xbz', Txt__c = 'xbz', Num__c = 4), new FrTgt__c(Name = 'q', Txt__c = 'q', Num__c = 10), new FrTgt__c(Name = 'blank') };
        String s; try { insert new FrSrc__c(Name = n); s = 'saved'; } catch (Exception e) { s = no(e); } List<String> o = new List<String>(); for (FrTgt__c t : [SELECT Name FROM FrTgt__c]) o.add(t.Name); o.sort(); l.add(s + ', left: ' + String.join(o, ' ')); done();
    }
    // 4. targets with the id in 18 and 15 characters, of another owner and of another creator
    public static void ids(String n) {
        User u = new User(LastName = 'fr', Alias = 'fr', Email = 'fr@example.invalid', Username = 'fr' + Crypto.getRandomLong() + '@example.invalid', ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); System.runAs(new User(Id = UserInfo.getUserId())) { insert u; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'FrUse'].Id); }
        String me = UserInfo.getUserId(); insert new List<FrTgt__c>{ new FrTgt__c(Name = 'mine18', Txt__c = me), new FrTgt__c(Name = 'mine15', Txt__c = me.left(15)), new FrTgt__c(Name = 'mineLower', Txt__c = me.toLowerCase()), new FrTgt__c(Name = 'mineBlank'), new FrTgt__c(Name = 'ownedByOther', Txt__c = 'x', OwnerId = u.Id) }; System.runAs(u) { insert new FrTgt__c(Name = 'madeByOther', Txt__c = 'x', OwnerId = me); }
        String s; try { insert new FrSrc__c(Name = n); s = 'saved'; } catch (Exception e) { s = no(e); } List<String> o = new List<String>(); for (FrTgt__c t : [SELECT Name FROM FrTgt__c]) o.add(t.Name); o.sort(); l.add(s + ', left: ' + String.join(o, ' ')); done();
    }
    public static void decide(String n) { String me = UserInfo.getUserId(); List<String> title = new List<String>{ 'id 18', 'id 15', 'id 18 in small letters', 'x', 'null' }; Integer i = 0; for (String a : new List<String>{ me, me.left(15), me.toLowerCase(), 'x', null }) { delete [SELECT Id FROM FrTgt__c]; String s; try { insert new FrSrc__c(Name = n, Txt__c = a); s = logs() == 'flow did not run' ? 'no' : 'YES'; } catch (Exception e) { s = no(e); } l.add(title[i++] + ': ' + s); } done(); }
}
