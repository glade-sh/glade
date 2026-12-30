@IsTest private class SeFourTest {
    static void go(String grant, Boolean calc) {
        User u = new User(LastName = 'se', Alias = 'se', Email = 'se@example.invalid', Username = 'se' + Crypto.getRandomLong() + '@example.invalid', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); String st = '';
        System.runAs(new User(Id = UserInfo.getUserId())) { insert u; PermissionSetAssignment p = new PermissionSetAssignment(AssigneeId = u.Id); if (grant.startsWith('SeGroup')) { p.PermissionSetGroupId = [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = :grant].Id; if (calc) Test.calculatePermissionSetGroup(p.PermissionSetGroupId); st = [SELECT Status FROM PermissionSetGroup WHERE DeveloperName = :grant].Status; } else p.PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = :grant].Id; insert p; }
        SePriv__c a = new SePriv__c(Name = 'admins'); Database.insert(a, AccessLevel.SYSTEM_MODE); SePriv__c b = new SePriv__c(Name = 'users', OwnerId = u.Id); Database.insert(b, AccessLevel.SYSTEM_MODE); String s = ''; Id uid = u.Id;
        System.runAs(u) { Schema.DescribeSObjectResult d = SePriv__c.SObjectType.getDescribe(); s = 'describe read ' + d.isAccessible() + ' edit ' + d.isUpdateable() + ' | sees of 2: with sharing ' + SeSee.look(new List<Id>{ a.Id, b.Id }, AccessLevel.SYSTEM_MODE) + ', no clause ' + SeSee.plain(new List<Id>{ a.Id, b.Id }) + ', user mode ' + SeSee.look(new List<Id>{ a.Id, b.Id }, AccessLevel.USER_MODE) + ' | update the other\'s: user mode ' + SeSee.change(a.Id, AccessLevel.USER_MODE) + ', with sharing ' + SeSee.change(a.Id, AccessLevel.SYSTEM_MODE) + ' | own ' + SeSee.change(b.Id, AccessLevel.USER_MODE); }
        UserRecordAccess x = [SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :a.Id]; System.assert(false, 'OBS group ' + st + ' | ' + s + ' | UserRecordAccess ' + x.MaxAccessLevel);
    }
    @IsTest static void direct() { go('SeAll', false); }
    @IsTest static void withoutViewAll() { go('SeSome', false); }
    @IsTest static void groupFull() { go('SeGroupFull', false); }
    @IsTest static void groupMuted() { go('SeGroupMuted', false); }
    @IsTest static void groupFullCalculated() { go('SeGroupFull', true); }
    @IsTest static void groupMutedCalculated() { go('SeGroupMuted', true); }
}
