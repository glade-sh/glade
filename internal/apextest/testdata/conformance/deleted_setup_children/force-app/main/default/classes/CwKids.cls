@IsTest private class CwKids {
    static List<String> o = new List<String>(); static User u;
    static User me() { return new User(Id = UserInfo.getUserId()); }
    static String err(Exception e) { String s = e.getTypeName() + ': ' + e.getMessage().replace('\n', ' '); if (e instanceof DmlException) s += ' [' + ((DmlException) e).getDmlType(0) + ' | ' + ((DmlException) e).getDmlMessage(0) + ' | ' + ((DmlException) e).getDmlFieldNames(0) + ']'; return 'REFUSED {' + s + '}'; }
    static void mk() { u = new User(LastName = 'u', Alias = 'cwu', Email = 'u@example.invalid', Username = 'cw' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); insert u; }
    static String c(String t, String f, Id i) { return t + '.' + f + ' ' + Database.countQuery('SELECT COUNT() FROM ' + t + ' WHERE ' + f + ' = :i') + '/' + Database.query('SELECT Id FROM ' + t + ' WHERE ' + f + ' = :i ALL ROWS').size(); }
    static void del(SObject r) { try { delete r; o.add('DELETED'); } catch (Exception e) { o.add(err(e)); } }
    static void done() { System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    @IsTest static void grp() { CwDoc__c d = new CwDoc__c(Name = 'd'); insert d; Group g = new Group(Name = 'CwKg', DeveloperName = 'CwKg'), h = new Group(Name = 'CwKh', DeveloperName = 'CwKh');
        System.runAs(me()) { mk(); insert new List<Group>{ g, h }; insert new List<GroupMember>{ new GroupMember(GroupId = g.Id, UserOrGroupId = u.Id), new GroupMember(GroupId = h.Id, UserOrGroupId = g.Id) }; } insert new CwDoc__Share(ParentId = d.Id, UserOrGroupId = g.Id, AccessLevel = 'Read');
        List<String> q = new List<String>{ c('GroupMember', 'GroupId', g.Id), c('GroupMember', 'UserOrGroupId', g.Id), c('CwDoc__Share', 'UserOrGroupId', g.Id) }; o.add('before: ' + String.join(q, ', ')); System.runAs(me()) { del(g); } o.add('after: ' + c('Group', 'Id', g.Id) + ', ' + c('GroupMember', 'GroupId', g.Id) + ', ' + c('GroupMember', 'UserOrGroupId', g.Id) + ', ' + c('CwDoc__Share', 'UserOrGroupId', g.Id) + ', ' + c('Group', 'Id', h.Id)); done(); }
    static void queue(String mode) { Group q = new Group(Name = 'CwKq', DeveloperName = 'CwKq', Type = 'Queue'); System.runAs(me()) { mk(); insert q; insert new GroupMember(GroupId = q.Id, UserOrGroupId = u.Id); insert new QueueSobject(QueueId = q.Id, SobjectType = 'Case'); } Case k;
        if (mode != 'empty') { k = new Case(Subject = 's', OwnerId = q.Id); insert k; } if (mode == 'moved') { k.OwnerId = UserInfo.getUserId(); update k; } o.add('before: ' + c('GroupMember', 'GroupId', q.Id) + ', ' + c('QueueSobject', 'QueueId', q.Id) + ', ' + c('Case', 'OwnerId', q.Id)); System.runAs(me()) { del(q); }
        o.add('after: ' + c('Group', 'Id', q.Id) + ', ' + c('GroupMember', 'GroupId', q.Id) + ', ' + c('QueueSobject', 'QueueId', q.Id) + ', ' + c('Case', 'OwnerId', q.Id)); done(); }
    @IsTest static void queue_case() { queue('case'); }
    @IsTest static void queue_empty() { queue('empty'); }
    @IsTest static void queue_caseMoved() { queue('moved'); }
    static void role(String mode) { System.runAs(me()) { mk(); UserRole a = new UserRole(Name = 'CwRa', DeveloperName = 'CwRa'); insert a; UserRole b = new UserRole(Name = 'CwRb', DeveloperName = 'CwRb', ParentRoleId = a.Id); insert b; if (mode == 'user') { u.UserRoleId = b.Id; update u; } if (mode == 'childGone') { delete b; o.add('b deleted first'); } UserRole x = mode == 'child' || mode == 'childGone' ? a : b; del(x);
            o.add('after: a ' + c('UserRole', 'Id', a.Id) + ', b ' + c('UserRole', 'Id', b.Id) + ', role groups of the deleted one ' + c('Group', 'RelatedId', x.Id)); List<UserRole> l = [SELECT ParentRoleId FROM UserRole WHERE Id = :b.Id]; o.add('parent of b ' + (l.isEmpty() ? 'no b' : l[0].ParentRoleId == a.Id ? 'a' : String.valueOf(l[0].ParentRoleId))); o.add('role of u ' + ([SELECT UserRoleId FROM User WHERE Id = :u.Id].UserRoleId == null ? 'null' : 'set')); } done(); }
    @IsTest static void role_child() { role('child'); }
    @IsTest static void role_user() { role('user'); }
    @IsTest static void role_empty() { role('empty'); }
    @IsTest static void role_childGone() { role('childGone'); }
    static void psg(Boolean assigned, Boolean member) { System.runAs(me()) { mk(); PermissionSet p = new PermissionSet(Name = 'CwKp', Label = 'CwKp'); insert p; PermissionSetGroup g = new PermissionSetGroup(DeveloperName = 'CwKpg', MasterLabel = 'CwKpg'); insert g; insert new PermissionSetGroupComponent(PermissionSetGroupId = g.Id, PermissionSetId = p.Id); try { Test.calculatePermissionSetGroup(g.Id); } catch (Exception e) { o.add('calculate ' + err(e)); } if (assigned) insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetGroupId = g.Id);
            String s = c('PermissionSetGroupComponent', 'PermissionSetGroupId', g.Id) + ', own set ' + c('PermissionSet', 'PermissionSetGroupId', g.Id) + ', ' + c('PermissionSetAssignment', 'PermissionSetGroupId', g.Id); o.add('before: ' + s); del(member ? (SObject) p : (SObject) g);
            o.add('after: ' + c('PermissionSetGroup', 'Id', g.Id) + ', ' + c('PermissionSetGroupComponent', 'PermissionSetGroupId', g.Id) + ', own set ' + c('PermissionSet', 'PermissionSetGroupId', g.Id) + ', ' + c('PermissionSetAssignment', 'PermissionSetGroupId', g.Id) + ', member set ' + c('PermissionSet', 'Id', p.Id)); } done(); }
    @IsTest static void psg_assigned() { psg(true, false); }
    @IsTest static void psg_free() { psg(false, false); }
    @IsTest static void ps_member() { psg(false, true); }
    @IsTest static void ps_member_assigned() { psg(true, true); }
}
