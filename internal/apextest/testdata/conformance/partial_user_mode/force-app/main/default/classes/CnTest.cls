@IsTest private class CnTest {
    static List<String> o = new List<String>(); static User u; static CnN__c n1, n2; static CnR__c r1; static CnF__c f1;
    static void start() { u = new User(LastName = 'u', Alias = 'cnu', Email = 'u@example.invalid', Username = 'cn' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); System.runAs(new User(Id = UserInfo.getUserId())) { insert u; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'CnP'].Id); }
        n1 = new CnN__c(Name = 'n1'); n2 = new CnN__c(Name = 'n2'); r1 = new CnR__c(Name = 'r1'); f1 = new CnF__c(Name = 'f1', OwnerId = u.Id); insert new List<SObject>{ n1, n2, r1, f1 }; }
    static String err(Exception e) { return 'THROWN ' + e.getTypeName() + ' {' + e.getMessage().replace('\n', ' ') + '}'; }
    static String errs(List<Database.Error> l) { List<String> s = new List<String>(); for (Database.Error e : l) s.add(e.getStatusCode() + ' | ' + e.getMessage() + ' | ' + e.getFields()); return String.join(s, ' + '); }
    static void add(Integer i, Boolean ok, Id d, List<Database.Error> e) { o.add('[' + i + '] ' + (ok ? 'ok' : errs(e)) + ', id ' + (d == null ? 'null' : 'set')); }
    static void sv(List<Database.SaveResult> l) { for (Integer i = 0; i < l.size(); i++) add(i, l[i].isSuccess(), l[i].getId(), l[i].getErrors()); }
    static void dl(List<Database.DeleteResult> l) { for (Integer i = 0; i < l.size(); i++) add(i, l[i].isSuccess(), l[i].getId(), l[i].getErrors()); }
    static void us(List<Database.UpsertResult> l) { for (Integer i = 0; i < l.size(); i++) { add(i, l[i].isSuccess(), l[i].getId(), l[i].getErrors()); o.add('created ' + l[i].isCreated()); } }
    static SObject x(SObject s) { SObject y = s.getSObjectType().newSObject(s.Id); y.put('Name', 'x'); return y; }
    static List<SObject> shape(String s) { List<SObject> l = new List<SObject>(); for (String k : s.split('_')) l.add(k == 'N' ? (SObject) n1 : k == 'N2' ? (SObject) n2 : k == 'R' ? (SObject) r1 : (SObject) f1); return l; }
    static void done() { List<String> s = new List<String>(); for (String t : new List<String>{ 'CnN__c', 'CnR__c', 'CnF__c', 'Campaign' }) for (SObject r : Database.query('SELECT Name FROM ' + t + ' ORDER BY Name')) s.add(t.removeEnd('__c').removeStart('Cn') + ' ' + r.get('Name')); o.add('stored: ' + String.join(s, ', ')); System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static void upd(String s, Boolean all, Boolean plain) { start(); System.runAs(u) { try { if (s == 'one') { SObject y = x(n1); sv(new List<Database.SaveResult>{ plain ? Database.update(y, all) : Database.update(y, all, AccessLevel.USER_MODE) }); } else { List<SObject> l; if (s == 'two') l = new List<CnN__c>{ (CnN__c) x(n1), (CnN__c) x(n2) }; else { l = new List<SObject>(); for (SObject y : shape(s)) l.add(x(y)); } sv(plain ? Database.update(l, all) : Database.update(l, all, AccessLevel.USER_MODE)); } } catch (Exception e) { o.add(err(e)); } } done(); }
    static void del(String s, Boolean all, Boolean plain) { start(); System.runAs(u) { try { if (s == 'one') { SObject y = n1; dl(new List<Database.DeleteResult>{ plain ? Database.delete(y, all) : Database.delete(y, all, AccessLevel.USER_MODE) }); } else if (s == 'ids') dl(Database.delete(new List<Id>{ n1.Id, n2.Id }, all, AccessLevel.USER_MODE)); else { List<SObject> l = s == 'two' ? (List<SObject>) new List<CnN__c>{ n1, n2 } : shape(s); dl(plain ? Database.delete(l, all) : Database.delete(l, all, AccessLevel.USER_MODE)); } } catch (Exception e) { o.add(err(e)); } } done(); }
    static void ups(String s) { start(); System.runAs(u) { try { CnN__c nw = new CnN__c(Name = 'x'); if (s == 'new') us(new List<Database.UpsertResult>{ Database.upsert(nw, false, AccessLevel.USER_MODE) }); else if (s == 'existing') us(new List<Database.UpsertResult>{ Database.upsert((CnN__c) x(n1), false, AccessLevel.USER_MODE) }); else us(Database.upsert(new List<CnN__c>{ nw, (CnN__c) x(n1) }, false, AccessLevel.USER_MODE)); } catch (Exception e) { o.add(err(e)); } } done(); }
    static void ins(String s) { start(); System.runAs(u) { try { List<SObject> l = new List<SObject>(); for (String k : s.split('_')) l.add(k == 'N' ? (SObject) new CnN__c(Name = 'x') : k == 'R' ? (SObject) new CnR__c(Name = 'x') : (SObject) new CnF__c(Name = 'x')); if (l.size() == 1) sv(new List<Database.SaveResult>{ Database.insert(l[0], false, AccessLevel.USER_MODE) }); else sv(Database.insert(l, false, AccessLevel.USER_MODE)); } catch (Exception e) { o.add(err(e)); } } done(); }
    static void camp(String m) { start(); Campaign c = new Campaign(Name = 'c1'); insert c; System.runAs(u) { Schema.DescribeSObjectResult d = Campaign.SObjectType.getDescribe(); o.add('Campaign read ' + d.isAccessible() + ', create ' + d.isCreateable() + ', edit ' + d.isUpdateable() + ', delete ' + d.isDeletable()); try { if (m == 'update') sv(new List<Database.SaveResult>{ Database.update(x(c), false, AccessLevel.USER_MODE) }); else dl(new List<Database.DeleteResult>{ Database.delete((SObject) c, false, AccessLevel.USER_MODE) }); } catch (Exception e) { o.add(err(e)); } } done(); }
    @IsTest static void update_one() { upd('one', false, false); }
    @IsTest static void update_two() { upd('two', false, false); }
    @IsTest static void update_F_N() { upd('F_N', false, false); }
    @IsTest static void update_N_F() { upd('N_F', false, false); }
    @IsTest static void update_R_N() { upd('R_N', false, false); }
    @IsTest static void update_F_R() { upd('F_R', false, false); }
    @IsTest static void update_F_N_R() { upd('F_N_R', false, false); }
    @IsTest static void delete_one() { del('one', false, false); }
    @IsTest static void delete_two() { del('two', false, false); }
    @IsTest static void delete_F_N() { del('F_N', false, false); }
    @IsTest static void delete_N_F() { del('N_F', false, false); }
    @IsTest static void delete_R_N() { del('R_N', false, false); }
    @IsTest static void delete_F_R() { del('F_R', false, false); }
    @IsTest static void delete_F_N_R() { del('F_N_R', false, false); }
    @IsTest static void delete_ids() { del('ids', false, false); }
    @IsTest static void update_one_plain() { upd('one', false, true); }
    @IsTest static void update_one_all() { upd('one', true, false); }
    @IsTest static void update_F_N_plain() { upd('F_N', false, true); }
    @IsTest static void update_F_N_all() { upd('F_N', true, false); }
    @IsTest static void delete_one_plain() { del('one', false, true); }
    @IsTest static void delete_one_all() { del('one', true, false); }
    @IsTest static void delete_F_N_plain() { del('F_N', false, true); }
    @IsTest static void delete_F_N_all() { del('F_N', true, false); }
    @IsTest static void upsert_new() { ups('new'); }
    @IsTest static void upsert_existing() { ups('existing'); }
    @IsTest static void upsert_both() { ups('both'); }
    @IsTest static void insert_N() { ins('N'); }
    @IsTest static void insert_F_N() { ins('F_N'); }
    @IsTest static void insert_N_F() { ins('N_F'); }
    @IsTest static void insert_R_N() { ins('R_N'); }
    @IsTest static void campaign_update() { camp('update'); }
    @IsTest static void campaign_delete() { camp('delete'); }
}
