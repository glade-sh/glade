@IsTest private class CwTest {
    with sharing class Shared { Integer n() { return [SELECT COUNT() FROM CwDoc__c]; } }
    static ObjectPermissions row(Id p, Boolean all) { return new ObjectPermissions(ParentId = p, SObjectType = 'CwDoc__c', PermissionsRead = true, PermissionsViewAllRecords = all); }
    static String rows(Id p) { String o = 'plain ' + [SELECT COUNT() FROM ObjectPermissions WHERE ParentId = :p]; try { o += ', ALL ROWS ' + [SELECT Id FROM ObjectPermissions WHERE ParentId = :p ALL ROWS].size(); } catch (Exception e) { o += ', ALL ROWS ' + e.getTypeName() + ' {' + e.getMessage() + '}'; } try { o += ', IsDeleted ' + Database.query('SELECT Id, IsDeleted FROM ObjectPermissions WHERE ParentId = :p ALL ROWS').size(); } catch (Exception e) { o += ', IsDeleted {' + e.getMessage().replace('\n', ' ').left(200) + '}'; } return o; }
    static void go(Boolean one, Boolean remove, Boolean two) {
        insert new CwDoc__c(Name = 'admin'); User u = new User(LastName = 'u', Alias = 'cwu', Email = 'u@example.invalid', Username = 'cw' + UserInfo.getOrganizationId().toLowerCase() + '@example.invalid', TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id); PermissionSet p = new PermissionSet(Name = 'CwP', Label = 'CwP'); List<String> o = new List<String>();
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; insert p; ObjectPermissions r = row(p.Id, one); insert r; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = p.Id); o.add('before: ' + rows(p.Id)); if (remove) { delete r; o.add('after the delete: ' + rows(p.Id)); try { undelete r; o.add('undelete worked'); } catch (Exception e) { o.add('undelete {' + e.getMessage().left(200) + '}'); } } if (two != null) { insert row(p.Id, two); o.add('after the new row: ' + rows(p.Id)); } }
        Id d = [SELECT Id FROM CwDoc__c LIMIT 1].Id; System.runAs(u) { String s; try { s = 'with sharing ' + new Shared().n(); } catch (Exception e) { s = 'with sharing {' + e.getMessage() + '}'; } try { s += ', user mode ' + Database.countQuery('SELECT COUNT() FROM CwDoc__c WITH USER_MODE'); } catch (Exception e) { s += ', user mode {' + e.getMessage() + '}'; } UserRecordAccess a = [SELECT RecordId, HasReadAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :u.Id AND RecordId = :d]; o.add('U: ' + s + ', HasReadAccess ' + a.HasReadAccess + ', ' + a.MaxAccessLevel + ', isAccessible ' + CwDoc__c.SObjectType.getDescribe().isAccessible()); } System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    @IsTest static void readall_then_read() { go(true, true, false); }
    @IsTest static void read_then_readall() { go(false, true, true); }
    @IsTest static void deleteOnly() { go(true, true, null); }
    @IsTest static void noDelete_readall() { go(true, false, null); }
    @IsTest static void noDelete_read() { go(false, false, null); }
}
