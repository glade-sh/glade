@IsTest private class CwTest2 {
    with sharing class Shared { void up(SObject r) { update r; } void upUser(SObject r) { update as user r; } }
    static User u; static PermissionSet p;
    static void start() { u = new User(LastName = 'u', Alias = 'cwu', Email = 'u@example.invalid', Username = 'cw' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); p = new PermissionSet(Name = 'CwP', Label = 'CwP'); insert u; insert p; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = p.Id); }
    static ObjectPermissions ob(Boolean e, Boolean all) { return new ObjectPermissions(ParentId = p.Id, SObjectType = 'CwDoc__c', PermissionsRead = true, PermissionsEdit = e, PermissionsViewAllRecords = all, PermissionsModifyAllRecords = all, PermissionsDelete = all); }
    static FieldPermissions fi(Boolean e) { return new FieldPermissions(ParentId = p.Id, SObjectType = 'CwDoc__c', Field = 'CwDoc__c.Note__c', PermissionsRead = true, PermissionsEdit = e); }
    static String err(Exception e) { return '{' + e.getTypeName() + ': ' + e.getMessage().replace('\n', ' ').left(220) + '}'; }
    static void updates(Id d, List<String> o) { try { new Shared().up(new CwDoc__c(Id = d, Note__c = 'x')); o.add('update plain: ok'); } catch (Exception e) { o.add('update plain: ' + err(e)); } try { new Shared().upUser(new CwDoc__c(Id = d, Note__c = 'y')); o.add('update as user: ok'); } catch (Exception e) { o.add('update as user: ' + err(e)); } }
    static void field(Boolean objEdit, Boolean first, Boolean remove, Boolean second) { List<String> o = new List<String>(); CwDoc__c d;
        System.runAs(new User(Id = UserInfo.getUserId())) { start(); insert ob(objEdit, false); FieldPermissions f = fi(first); insert f; if (remove) delete f; if (second != null) insert fi(second); o.add('rows left ' + [SELECT COUNT() FROM FieldPermissions WHERE ParentId = :p.Id]); } d = new CwDoc__c(Name = 'mine', Note__c = 'n', OwnerId = u.Id); insert as system d;
        System.runAs(u) { Schema.DescribeFieldResult x = CwDoc__c.Note__c.getDescribe(); o.add('isAccessible ' + x.isAccessible() + ', isUpdateable ' + x.isUpdateable()); try { o.add('query user mode: ' + [SELECT Note__c FROM CwDoc__c WITH USER_MODE].Note__c); } catch (Exception e) { o.add('query user mode: ' + err(e)); }
            List<CwDoc__c> l = [SELECT Id, Note__c FROM CwDoc__c WITH SYSTEM_MODE]; for (AccessType t : new List<AccessType>{ AccessType.READABLE, AccessType.UPDATABLE }) try { o.add('strip ' + t + ' removes: ' + Security.stripInaccessible(t, l).getRemovedFields()); } catch (Exception e) { o.add('strip ' + t + ': ' + err(e)); } updates(d.Id, o); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static void obj(Boolean all, Boolean remove, Boolean second, Boolean share) { List<String> o = new List<String>(); CwDoc__c d = new CwDoc__c(Name = 'admin'); insert as system d;
        System.runAs(new User(Id = UserInfo.getUserId())) { start(); ObjectPermissions r = ob(all, all); insert r; FieldPermissions f = fi(all); insert f; if (remove) { delete r; o.add('field rows after the delete ' + [SELECT COUNT() FROM FieldPermissions WHERE ParentId = :p.Id]); } if (second) { insert ob(false, false); } } if (share) insert as system new CwDoc__Share(ParentId = d.Id, UserOrGroupId = u.Id, AccessLevel = 'Edit');
        System.runAs(u) { Schema.DescribeSObjectResult x = CwDoc__c.SObjectType.getDescribe(); o.add('object isAccessible ' + x.isAccessible() + ', isUpdateable ' + x.isUpdateable() + ', field isUpdateable ' + CwDoc__c.Note__c.getDescribe().isUpdateable()); UserRecordAccess a = [SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u.Id AND RecordId = :d.Id]; o.add('record read ' + a.HasReadAccess + ', edit ' + a.HasEditAccess + ', ' + a.MaxAccessLevel); updates(d.Id, o); } System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    @IsTest static void fR_deleted() { field(false, true, true, null); }
    @IsTest static void fR_deleted_then_read() { field(false, true, true, false); }
    @IsTest static void fR_kept() { field(false, true, false, null); }
    @IsTest static void fR_read() { field(false, false, false, null); }
    @IsTest static void fE_deleted() { field(true, true, true, null); }
    @IsTest static void fE_deleted_then_read() { field(true, true, true, false); }
    @IsTest static void fE_kept() { field(true, true, false, null); }
    @IsTest static void fE_read() { field(true, false, false, null); }
    @IsTest static void o_all_kept() { obj(true, false, false, false); }
    @IsTest static void o_all_deleted_then_read() { obj(true, true, true, false); }
    @IsTest static void o_all_deleted_then_read_shared() { obj(true, true, true, true); }
    @IsTest static void o_read() { obj(false, false, false, false); }
    @IsTest static void o_read_shared() { obj(false, false, false, true); }
}
