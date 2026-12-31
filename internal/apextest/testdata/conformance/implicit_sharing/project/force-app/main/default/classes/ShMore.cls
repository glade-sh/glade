public without sharing class ShMore {
    public class ShException extends Exception {}
    public static final List<String> WHO = new List<String>{ 'noRole', 'none', 'read', 'edit', 'boss', 'other', 'src', 'srcE' };
    public static final List<String> OBJ = new List<String>{ 'Account', 'Contact', 'Case', 'Opportunity', 'ShChild__c', 'ShDet__c' };
    public static Map<String, User> us = new Map<String, User>(); static Map<String, Id> gr = new Map<String, Id>(); static List<String> bad = new List<String>();
    static String err(Exception e) { return '!' + e.getTypeName() + ':' + e.getMessage().left(200); }
    // The users: noRole, other, src, srcE without a role; none, read, edit below boss.
    public static void makeUsers(List<String> WHO) {
        Map<String, Id> roles = new Map<String, Id>(); for (UserRole r : [SELECT Id, DeveloperName FROM UserRole WITH SYSTEM_MODE]) roles.put(r.DeveloperName, r.Id);
        Id p = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id; Id ps = [SELECT Id FROM PermissionSet WHERE Name = 'ShUse'].Id; List<User> l = new List<User>();
        for (String k : WHO) l.add(new User(LastName = 'sh' + k, Alias = 'sh' + k, Email = 'x@example.invalid', Username = k + Crypto.getRandomLong() + '@example.invalid', ProfileId = p, UserRoleId = roles.get('Sh' + k.capitalize()), TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'));
        Database.insert(l, AccessLevel.SYSTEM_MODE); Map<String, Id> u = new Map<String, Id>(); List<PermissionSetAssignment> pa = new List<PermissionSetAssignment>();
        for (User x : l) { u.put(x.Alias, x.Id); pa.add(new PermissionSetAssignment(AssigneeId = x.Id, PermissionSetId = ps)); }
        Database.insert(pa, AccessLevel.SYSTEM_MODE);
        List<GroupMember> gm = new List<GroupMember>(); Map<String, Id> g = new Map<String, Id>(); for (Group x : [SELECT Id, DeveloperName FROM Group WHERE Type = 'Regular' WITH SYSTEM_MODE]) g.put(x.DeveloperName, x.Id);
        for (String n : new List<String>{ 'ShGrp', 'ShGrpB', 'ShRuleT', 'ShCritT' }) for (String k : new List<String>{ 'noRole', 'read' }) gm.add(new GroupMember(GroupId = g.get(n), UserOrGroupId = u.get('sh' + k)));
        gm.add(new GroupMember(GroupId = g.get('ShSrc'), UserOrGroupId = u.get(u.containsKey('shsrc') ? 'shsrc' : 'shboss'))); gm.add(new GroupMember(GroupId = g.get('ShSrcE'), UserOrGroupId = u.get(u.containsKey('shsrcE') ? 'shsrcE' : 'shnone')));
        Database.insert(gm, AccessLevel.SYSTEM_MODE);
        if ([SELECT COUNT() FROM CaseTeamRole WHERE Name IN ('ShRead', 'ShEdit') WITH SYSTEM_MODE] == 0) Database.insert(new List<CaseTeamRole>{ new CaseTeamRole(Name = 'ShRead', AccessLevel = 'Read', PreferencesVisibleInCSP = false), new CaseTeamRole(Name = 'ShEdit', AccessLevel = 'Edit', PreferencesVisibleInCSP = false) }, AccessLevel.SYSTEM_MODE);
    }
    public static void load() {
        for (User x : [SELECT Id, Alias, UserRoleId FROM User WHERE Alias LIKE 'sh%' AND Email = 'x@example.invalid' AND IsActive = true WITH SYSTEM_MODE]) us.put(x.Alias.substring(2), x);
        // An org with few licences: the administrator is other, boss is src, none is srcE, and there is no edit.
        if (!us.containsKey('other')) { us.put('other', [SELECT Id, UserRoleId FROM User WHERE Id = :UserInfo.getUserId()]); us.put('src', us.get('boss')); us.put('srcE', us.get('none')); }
        for (Group g : [SELECT Id, DeveloperName FROM Group WHERE Type = 'Regular' WITH SYSTEM_MODE]) gr.put(g.DeveloperName, g.Id);
        for (UserRole r : [SELECT Id, DeveloperName FROM UserRole WITH SYSTEM_MODE]) for (Group g : [SELECT Id, Type FROM Group WHERE RelatedId = :r.Id WITH SYSTEM_MODE]) gr.put(r.DeveloperName + g.Type, g.Id);
    }
    static Id u(String k) { return us.get(k).Id; }
    static String nameOf(String o) { return o == 'Contact' ? 'LastName' : o == 'Case' ? 'Subject' : 'Name'; }
    static String linkOf(String o) { return o.endsWith('__c') ? 'Account__c' : 'AccountId'; }
    static SObject child(String o, String name, Id acc, Id owner) {
        SObject s = Schema.getGlobalDescribe().get(o).newSObject(); s.put(nameOf(o), name); s.put(linkOf(o), acc); if (o != 'ShDet__c') s.put('OwnerId', owner);
        if (o == 'Opportunity') { s.put('StageName', 'Prospecting'); s.put('CloseDate', Date.newInstance(2030, 1, 1)); }
        return s;
    }
    static SObject share(String o, Id rec, Id who, String level, String reason) {
        SObject s = Schema.getGlobalDescribe().get(o.endsWith('__c') ? o.replace('__c', '__Share') : o + 'Share').newSObject();
        s.put(o.endsWith('__c') ? 'ParentId' : o + 'Id', rec); s.put('UserOrGroupId', who); s.put(o.endsWith('__c') ? 'AccessLevel' : o + 'AccessLevel', level); if (reason != null) s.put('RowCause', reason); return s;
    }
    static void save(List<SObject> l, String what) { if (l.isEmpty()) return; Database.SaveResult[] r = Database.insert(l, false, AccessLevel.SYSTEM_MODE); for (Integer i = 0; i < r.size(); i++) if (!r[i].isSuccess()) bad.add(what + i + ' ' + r[i].getErrors()[0].getStatusCode() + ' ' + r[i].getErrors()[0].getMessage().left(150)); }
    static Id roleGroup(String k) { return gr.get(k); }
    static String lv(String c) { return c == 'R' ? 'Read' : c == 'E' ? 'Edit' : 'None'; }
    // One Account for each way in; its name is <block>.<way>. Children carry the name of the Account by their link.
    public static void seedKind(String o, String b) {
        Map<String, Id> to = new Map<String, Id>{ 'uR' => u('noRole'), 'uE' => u('noRole'), 'nR' => u('none'), 'nE' => u('none'), 'gR' => gr.get('ShGrp'), 'gE' => gr.get('ShGrp'), 'bR' => gr.get('ShGrpB'), 'bE' => gr.get('ShGrpB'), 'rR' => roleGroup('ShReadRole'), 'rE' => roleGroup('ShReadRole'), 'sR' => roleGroup('ShBossRoleAndSubordinates'), 'rm' => u('noRole'), 'mo' => u('noRole'), 'up' => u('noRole'), 'wc' => u('noRole') };
        List<String> ways = new List<String>(to.keySet()); ways.addAll(new List<String>{ 'x', 'rl', 'rlE', 'cr', 'own', 'ownN', 'mo2', 'upP', 'upS' });
        if (o == 'Opportunity') ways.addAll(new List<String>{ 'tm', 'tmE', 'tmN' }); if (o == 'Case') ways.addAll(new List<String>{ 'ct', 'ctE', 'ctN' }); if (o == 'ShChild__c') ways.addAll(new List<String>{ 'rs', 'rsE' });
        Map<String, Account> a = new Map<String, Account>(); for (String w : ways) a.put(w, new Account(Name = b + '.' + w, OwnerId = u('other'))); save(a.values(), 'account');
        Database.update(new List<Account>{ new Account(Id = a.get('up').Id, ParentId = a.get('upP').Id), new Account(Id = a.get('upS').Id, ParentId = a.get('up').Id) }, AccessLevel.SYSTEM_MODE);
        Map<String, SObject> c = new Map<String, SObject>(); List<SObject> more = new List<SObject>();
        for (String w : ways) { if (w == 'mo2' || w == 'upP' || w == 'upS') continue; c.put(w, child(o, w == 'cr' ? 'crit' : 'c', a.get(w).Id, w == 'rl' ? u('src') : w == 'rlE' ? u('srcE') : w == 'own' ? u('noRole') : w == 'ownN' ? u('none') : u('other'))); }
        if (o == 'Case') { Contact k = new Contact(LastName = 'k', AccountId = a.get('wc').Id, OwnerId = u('other')); save(new List<SObject>{ k }, 'contact'); c.get('wc').put('ContactId', k.Id); }
        save(c.values(), 'child');
        for (String w : new List<String>{ 'uR', 'uE', 'rl', 'own' }) more.add(child(o, 'c~s', a.get(w).Id, u('other'))); save(more, 'sibling');
        for (String k : OBJ) if (k != 'Account' && k != o) save(new List<SObject>{ child(k, 'c~o', a.get('uE').Id, u('other')) }, 'other ' + k);
        List<SObject> s = new List<SObject>(); SObject rm; SObject mo;
        for (String w : to.keySet()) { SObject x = share(o, c.get(w).Id, to.get(w), w.endsWith('E') ? 'Edit' : 'Read', null); s.add(x); if (w == 'rm') rm = x; }
        if (o == 'ShChild__c') { s.add(share(o, c.get('rs').Id, u('noRole'), 'Read', 'Lent__c')); s.add(share(o, c.get('rsE').Id, u('noRole'), 'Edit', 'Lent__c')); }
        if (o == 'Opportunity') { for (String w : new List<String>{ 'tm', 'tmE', 'tmN' }) s.add(team('OpportunityTeamMember', 'OpportunityId', c.get(w).Id, w == 'tmN' ? 'none' : 'noRole', w == 'tm' ? 'Read' : 'Edit', 'OpportunityAccessLevel')); }
        if (o == 'Case') { Map<String, Id> r = new Map<String, Id>(); for (CaseTeamRole x : [SELECT Id, Name FROM CaseTeamRole WITH SYSTEM_MODE]) r.put(x.Name, x.Id); for (String w : new List<String>{ 'ct', 'ctE', 'ctN' }) s.add(new CaseTeamMember(ParentId = c.get(w).Id, MemberId = u(w == 'ctN' ? 'none' : 'noRole'), TeamRoleId = r.get(w == 'ct' ? 'ShRead' : 'ShEdit'))); }
        s.sort(); save(s, 'share');
        Database.delete(rm, AccessLevel.SYSTEM_MODE); mo = c.get('mo').getSObjectType().newSObject(c.get('mo').Id); mo.put(linkOf(o), a.get('mo2').Id); Database.update(mo, AccessLevel.SYSTEM_MODE);
    }
    static SObject team(String o, String f, Id rec, String who, String level, String lf) { SObject t = Schema.getGlobalDescribe().get(o).newSObject(); t.put(f, rec); t.put('UserId', u(who)); t.put('TeamMemberRole', 'Account Manager'); if (level != null) t.put(lf, level); return t; }
    static void family(Map<String, Account> a) { save(a.values(), 'account'); for (String o : OBJ) { if (o == 'Account') continue; List<SObject> l = new List<SObject>(); for (Account x : a.values()) l.add(child(o, 'c', x.Id, u('other'))); save(l, o); } }
    // Accounts opened from above, each with a child of every kind that belongs to other.
    public static void seedDown(String b) {
        Map<String, Account> a = new Map<String, Account>(); List<SObject> s = new List<SObject>();
        if (b == 'Own') {
            for (String k : new List<String>{ 'noRole', 'none', 'read', 'edit', 'boss' }) { if (!us.containsKey(k)) continue; a.put('i-' + k, new Account(Name = b + '.i-' + k, OwnerId = u(k))); a.put('t-' + k, new Account(Name = b + '.t-' + k, OwnerId = u('other'))); }
            family(a); List<Account> l = new List<Account>(); for (String k : new List<String>{ 'noRole', 'none', 'read', 'edit', 'boss' }) if (us.containsKey(k)) l.add(new Account(Id = a.get('t-' + k).Id, OwnerId = u(k))); Database.update(l, AccessLevel.SYSTEM_MODE);
        }
        if (b == 'Shr') {
            Map<String, Id> to = new Map<String, Id>{ 'u' => u('noRole'), 'n' => u('none'), 'g' => gr.get('ShGrp'), 'b' => gr.get('ShGrpB'), 'r' => roleGroup('ShReadRole') };
            for (String w : new List<String>{ 'u-R-NNN', 'u-R-RRR', 'u-R-EEE', 'u-E-NNN', 'u-E-RRR', 'u-E-EEE', 'u-R-RNN', 'u-R-NRN', 'u-R-NNR', 'n-R-NNN', 'n-R-RRR', 'n-E-EEE', 'g-R-RRR', 'g-E-EEE', 'b-R-RRR', 'r-R-NNN', 'r-E-EEE' }) a.put(w, new Account(Name = b + '.' + w, OwnerId = u('other')));
            family(a); for (String w : a.keySet()) { SObject x = share('Account', a.get(w).Id, to.get(w.left(1)), lv(w.substring(2, 3)), null); x.put('ContactAccessLevel', lv(w.substring(4, 5))); x.put('CaseAccessLevel', lv(w.substring(5, 6))); x.put('OpportunityAccessLevel', lv(w.substring(6, 7))); s.add(x); } save(s, 'share ');
        }
        if (b == 'Tea') {
            for (String w : new List<String>{ 'u-dflt', 'u-R-NNN', 'u-R-RRR', 'u-E-EEE', 'u-E-RNE', 'n-R-RRR', 'n-E-EEE' }) a.put(w, new Account(Name = b + '.' + w, OwnerId = u('other')));
            family(a); for (String w : a.keySet()) { SObject x = team('AccountTeamMember', 'AccountId', a.get(w).Id, w.startsWith('u') ? 'noRole' : 'none', null, null); if (w != 'u-dflt') { x.put('AccountAccessLevel', lv(w.substring(2, 3))); x.put('ContactAccessLevel', lv(w.substring(4, 5))); x.put('CaseAccessLevel', lv(w.substring(5, 6))); x.put('OpportunityAccessLevel', lv(w.substring(6, 7))); } s.add(x); } save(s, 'team ');
        }
        if (b == 'Rul') { for (String w : new List<String>{ 'src', 'srcE', 'cr' }) a.put(w, new Account(Name = b + '.' + w, OwnerId = u(w == 'cr' ? 'other' : w))); family(a); }
    }
    public static final Map<String, String> KIND = new Map<String, String>{ 'Con' => 'Contact', 'Cas' => 'Case', 'Opp' => 'Opportunity', 'Cus' => 'ShChild__c' };
    public static void seed(String b) { try { if (KIND.containsKey(b)) seedKind(KIND.get(b), b); else seedDown(b); } catch (Exception e) { bad.add(err(e) + e.getStackTraceString().left(200)); } }
    static Map<Id, String> names = new Map<Id, String>(); static Map<String, List<Id>> recs = new Map<String, List<Id>>();
    public static void find(String b) {
        String like1 = b + '.%'; recs.clear(); names.clear();
        for (String o : OBJ) {
            List<Id> l = new List<Id>(); recs.put(o, l); String p = o.endsWith('__c') ? 'Account__r' : 'Account';
            for (SObject r : Database.query(o == 'Account' ? 'SELECT Id, Name FROM Account WHERE Name LIKE :like1 ORDER BY Name' : 'SELECT Id, ' + nameOf(o) + ', ' + p + '.Name FROM ' + o + ' WHERE ' + p + '.Name LIKE :like1 ORDER BY ' + p + '.Name', AccessLevel.SYSTEM_MODE)) {
                l.add(r.Id); String n = o == 'Account' ? (String) r.get('Name') : (String) r.getSObject(p).get('Name'); String own = (String) r.get(nameOf(o)); names.put(r.Id, n.substring(b.length() + 1) + (o != 'Account' && own.contains('~') ? own.substring(own.indexOf('~')) : ''));
            }
        }
    }
    static Map<Id, String> levels(Id uid, List<Id> all, Boolean sys) {
        Map<Id, String> m = new Map<Id, String>();
        for (Integer i = 0; i < all.size(); i += 200) { List<Id> ids = new List<Id>(); for (Integer j = i; j < Math.min(i + 200, all.size()); j++) ids.add(all[j]); for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId IN :ids WITH SYSTEM_MODE]) m.put(a.RecordId, a.MaxAccessLevel.left(1) + ((a.MaxAccessLevel != 'None') == a.HasReadAccess && (a.MaxAccessLevel != 'None' && a.MaxAccessLevel != 'Read') == a.HasEditAccess ? '' : '?')); }
        return m;
    }
    // name+L: found by a class with sharing in system mode, in user mode, WITH SECURITY_ENFORCED and in the default mode of the class; else name[modes that find it]L. L = MaxAccessLevel. *: an update in user mode does not go with L. /L: UserRecordAccess read by the reader himself, where different.
    public static String see(String who) {
        Id uid = u(who); List<Id> all = new List<Id>(); for (String o : OBJ) all.addAll(recs.get(o));
        Map<Id, String> lv = levels(uid, all, true); Map<Id, String> self; Map<String, Set<Id>> h; Set<Id> ed;
        System.runAs(us.get(who)) { h = ShMoreSee.hits(recs); self = levels(uid, all, false); ed = ShMoreSee.edits(recs); }
        String s = '';
        for (String o : OBJ) {
            List<String> l = new List<String>();
            for (Id i : recs.get(o)) { String f = ''; for (String k : new List<String>{ 's', 'u', 'e', 'd' }) if (h.get(k).contains(i)) f += k; String x = lv.get(i); Boolean canEdit = x != 'N' && x != 'R'; if (f == '' && x == 'N' && self.get(i) == 'N' && !ed.contains(i)) continue; l.add(names.get(i) + (f == 'sued' ? '+' : '[' + f + ']') + x + (canEdit == ed.contains(i) ? '' : '*') + (self.get(i) == x ? '' : '/' + self.get(i))); }
            s += '\n' + who + ' ' + o + ': ' + String.join(l, ' ');
        }
        return s;
    }
    static String label(Id i) { for (String k : us.keySet()) if (us.get(k).Id == i) return k; for (String k : gr.keySet()) if (gr.get(k) == i) return k; return i.getSobjectType() == User.SObjectType ? 'user' : 'group'; }
    // The rows of the share objects, without the rows of the owners.
    public static String rows(String o) {
        String p = o.endsWith('__c') ? 'Parent' : o; List<Id> ids = recs.get(o); List<String> l = new List<String>(); String lf = o.endsWith('__c') ? 'AccessLevel' : o + 'AccessLevel';
        for (SObject r : Database.query('SELECT ' + p + 'Id, UserOrGroupId, RowCause, ' + lf + (o == 'Account' ? ', ContactAccessLevel, CaseAccessLevel, OpportunityAccessLevel' : '') + ' FROM ' + (o.endsWith('__c') ? o.replace('__c', '__Share') : o + 'Share') + ' WHERE ' + p + 'Id IN :ids AND RowCause != \'Owner\'', AccessLevel.SYSTEM_MODE)) l.add(names.get((Id) r.get(p + 'Id')) + '>' + label((Id) r.get('UserOrGroupId')) + ':' + r.get('RowCause') + ':' + ((String) r.get(lf)).left(1) + (o == 'Account' ? '-' + String.valueOf(r.get('ContactAccessLevel')).left(1) + String.valueOf(r.get('CaseAccessLevel')).left(1) + String.valueOf(r.get('OpportunityAccessLevel')).left(1) : ''));
        l.sort(); return '\nrows ' + o + ': ' + String.join(l, ' ');
    }
    public static void done(String s) { for (String k : ShMoreSee.no.keySet()) s += '\nno ' + k + ': ' + ShMoreSee.no.get(k); if (!bad.isEmpty()) s += '\nbad: ' + String.join(bad, ' ; '); throw new ShException('SHROWS' + (s.length() > 3900 ? ' CUT ' + s.length() : '') + s); }
    public static void check(String b, List<String> who, Boolean made) { if (!made) { prepare(); seed(b); } else load(); Test.startTest(); find(b); String s = ''; if (who.isEmpty()) for (String o : OBJ) { if (o != 'ShDet__c') s += rows(o); } else for (String w : who) if (us.containsKey(w)) s += see(w); done(s); }
    static void prepare() { User me = [SELECT Id FROM User WHERE Id = :UserInfo.getUserId()]; System.runAs(me) { makeUsers(WHO); } load(); }
    public static String faults() { return String.join(bad, ' ; '); }
}
