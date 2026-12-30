@IsTest private class CwSetup {
    with sharing class Shared { Integer n() { return [SELECT COUNT() FROM CwDoc__c]; } }
    static User u; static PermissionSet p; static List<String> o = new List<String>();
    static void start() { u = new User(LastName = 'u', Alias = 'cwu', Email = 'u@example.invalid', Username = 'cw' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); p = new PermissionSet(Name = 'CwP', Label = 'CwP'); insert u; insert p; }
    static SObject row(String k) {
        if (k == 'PermissionSetAssignment') return new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = p.Id);
        if (k == 'PermissionSet') return new PermissionSet(Name = 'CwQ', Label = 'CwQ');
        if (k == 'PermissionSetGroup') return new PermissionSetGroup(DeveloperName = 'CwG', MasterLabel = 'CwG');
        if (k == 'PermissionSetGroupComponent') { PermissionSetGroup g = new PermissionSetGroup(DeveloperName = 'CwG', MasterLabel = 'CwG'); insert g; return new PermissionSetGroupComponent(PermissionSetGroupId = g.Id, PermissionSetId = p.Id); }
        if (k == 'SetupEntityAccess') return new SetupEntityAccess(ParentId = p.Id, SetupEntityId = [SELECT Id FROM ApexClass WHERE Name = 'CwSetup'].Id);
        if (k == 'GroupMember') { Group g = new Group(Name = 'CwGr', DeveloperName = 'CwGr'); insert g; return new GroupMember(GroupId = g.Id, UserOrGroupId = u.Id); }
        if (k == 'Group') return new Group(Name = 'CwGr', DeveloperName = 'CwGr');
        if (k == 'UserRole') return new UserRole(Name = 'CwRole', DeveloperName = 'CwRole');
        if (k == 'QueueSobject') { Group g = new Group(Name = 'CwQu', DeveloperName = 'CwQu', Type = 'Queue'); insert g; return new QueueSobject(QueueId = g.Id, SobjectType = 'Case'); }
        if (k == 'ObjectPermissions') return new ObjectPermissions(ParentId = p.Id, SobjectType = 'CwDoc__c', PermissionsRead = true, PermissionsViewAllRecords = true);
        insert new ObjectPermissions(ParentId = p.Id, SobjectType = 'CwDoc__c', PermissionsRead = true); return new FieldPermissions(ParentId = p.Id, SobjectType = 'CwDoc__c', Field = 'CwDoc__c.Note__c', PermissionsRead = true); }
    static String err(Exception e) { String s = e.getTypeName() + ': ' + e.getMessage().replace('\n', ' '); if (e instanceof DmlException) s += ' [' + ((DmlException) e).getDmlType(0) + ' | ' + ((DmlException) e).getDmlMessage(0) + ']'; return '{' + s + '}'; }
    static String count(String k, Id i) { String s = 'plain ' + Database.countQuery('SELECT COUNT() FROM ' + k + ' WHERE Id = :i'); try { s += ', ALL ROWS ' + Database.query('SELECT Id FROM ' + k + ' WHERE Id = :i ALL ROWS').size(); } catch (Exception e) { s += ', ALL ROWS ' + err(e); } return s; }
    static void go(String k) {
        System.runAs(new User(Id = UserInfo.getUserId())) { start(); SObject r; try { r = row(k); insert r; } catch (Exception e) { System.assert(false, 'OBS insert ' + err(e)); } Id i = r.Id; o.add('before: ' + count(k, i));
            try { delete r; o.add('deleted'); } catch (Exception e) { o.add('delete ' + err(e)); } o.add('after: ' + count(k, i)); try { Database.query('SELECT IsDeleted FROM ' + k + ' LIMIT 1'); o.add('IsDeleted is a column'); } catch (Exception e) { o.add('IsDeleted ' + err(e).left(120)); }
            try { undelete r; o.add('undelete: ok'); } catch (Exception e) { o.add('undelete ' + err(e)); } o.add('then ' + count(k, i));
            try { Database.UndeleteResult x = Database.undelete(i, false); o.add('Database.undelete: ' + (x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ' | ' + x.getErrors()[0].getMessage() + ' | ' + x.getErrors()[0].getFields())); } catch (Exception e) { o.add('Database.undelete ' + err(e)); }
            try { Database.EmptyRecycleBinResult x = Database.emptyRecycleBin(new List<Id>{ i })[0]; o.add('emptyRecycleBin: ' + (x.isSuccess() ? 'ok' : x.getErrors()[0].getStatusCode() + ' | ' + x.getErrors()[0].getMessage())); } catch (Exception e) { o.add('emptyRecycleBin ' + err(e)); }
            try { delete r; o.add('second delete: ok'); } catch (Exception e) { o.add('second delete ' + err(e)); } }
        System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static String kids(Id q) { return 'assignments ' + [SELECT COUNT() FROM PermissionSetAssignment WHERE PermissionSetId = :q] + ', object rows ' + [SELECT COUNT() FROM ObjectPermissions WHERE ParentId = :q] + ', field rows ' + [SELECT COUNT() FROM FieldPermissions WHERE ParentId = :q] + ', class rows ' + [SELECT COUNT() FROM SetupEntityAccess WHERE ParentId = :q]; }
    static String kidsAll(Id q) { return 'ALL ROWS: ' + [SELECT Id FROM PermissionSetAssignment WHERE PermissionSetId = :q ALL ROWS].size() + ', ' + [SELECT Id FROM ObjectPermissions WHERE ParentId = :q ALL ROWS].size() + ', ' + [SELECT Id FROM FieldPermissions WHERE ParentId = :q ALL ROWS].size() + ', ' + [SELECT Id FROM SetupEntityAccess WHERE ParentId = :q ALL ROWS].size(); }
    static void children(Boolean assigned) { System.runAs(new User(Id = UserInfo.getUserId())) { start(); insert row('ObjectPermissions'); insert new FieldPermissions(ParentId = p.Id, SobjectType = 'CwDoc__c', Field = 'CwDoc__c.Note__c', PermissionsRead = true); insert row('SetupEntityAccess'); if (assigned) insert row('PermissionSetAssignment'); o.add('before: ' + kids(p.Id)); try { delete p; o.add('deleted'); } catch (Exception e) { o.add('delete ' + err(e)); } o.add('after: ' + kids(p.Id)); o.add(kidsAll(p.Id)); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static String sees() { String s; System.runAs(u) { s = 'user: isAccessible ' + CwDoc__c.SObjectType.getDescribe().isAccessible() + ', with sharing ' + new Shared().n(); } return s; }
    static void sp(Boolean back) { insert new CwDoc__c(Name = 'admin'); System.runAs(new User(Id = UserInfo.getUserId())) { start(); insert row('PermissionSetAssignment'); SObject r = row('ObjectPermissions'); insert r; Id i = r.Id; o.add('row in: ' + count('ObjectPermissions', i)); Savepoint s = Database.setSavepoint(); delete r; o.add('deleted: ' + count('ObjectPermissions', i)); if (back) { Database.rollback(s); o.add('rolled back: ' + count('ObjectPermissions', i)); } } try { o.add(sees()); } catch (Exception e) { o.add('user ' + err(e)); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    @IsTest static void sp_objectRow() { sp(true); }
    @IsTest static void sp_objectRow_noRollback() { sp(false); }
    @IsTest static void del_PermissionSet_children() { children(false); }
    @IsTest static void del_PermissionSet_children_assigned() { children(true); }
    @IsTest static void del_PermissionSetAssignment() { go('PermissionSetAssignment'); }
    @IsTest static void del_PermissionSet() { go('PermissionSet'); }
    @IsTest static void del_PermissionSetGroup() { go('PermissionSetGroup'); }
    @IsTest static void del_PermissionSetGroupComponent() { go('PermissionSetGroupComponent'); }
    @IsTest static void del_SetupEntityAccess() { go('SetupEntityAccess'); }
    @IsTest static void del_GroupMember() { go('GroupMember'); }
    @IsTest static void del_Group() { go('Group'); }
    @IsTest static void del_UserRole() { go('UserRole'); }
    @IsTest static void del_QueueSobject() { go('QueueSobject'); }
    @IsTest static void del_ObjectPermissions() { go('ObjectPermissions'); }
    @IsTest static void del_FieldPermissions() { go('FieldPermissions'); }
}
