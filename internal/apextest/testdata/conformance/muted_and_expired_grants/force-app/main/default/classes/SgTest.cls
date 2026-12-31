@IsTest private class SgTest {
    // grants: ps:<set>, psg:<group>, with x in front for an assignment that ended yesterday, cut:<group> for a group whose member set is taken out in the test
    static void go(String profile, List<String> grants, Boolean calc) {
        User u = new User(LastName = 'sg', Alias = 'sg', Email = 'sg@example.invalid', Username = 'sg' + Crypto.getRandomLong() + '@example.invalid', ProfileId = [SELECT Id FROM Profile WHERE Name = :profile].Id, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US', EmailEncodingKey = 'UTF-8'); String st = '';
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert u; insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'SgRuleUse'].Id);
            for (String g : grants) {
                Boolean ended = g.startsWith('x'); String n = g.substringAfter(':'); SObject p = new PermissionSetAssignment(AssigneeId = u.Id); if (ended) p.put('ExpirationDate', Datetime.now().addDays(-1));
                if (g.contains('ps:')) p.put('PermissionSetId', [SELECT Id FROM PermissionSet WHERE Name = :n].Id); else p.put('PermissionSetGroupId', [SELECT Id FROM PermissionSetGroup WHERE DeveloperName = :n].Id);
                Database.SaveResult r = Database.insert(p, false); if (!r.isSuccess()) st += ' ' + g + ' REFUSED ' + r.getErrors()[0].getStatusCode() + ' ' + r.getErrors()[0].getMessage();
                if (g.startsWith('cut:')) delete [SELECT Id FROM PermissionSetGroupComponent WHERE PermissionSetGroup.DeveloperName = :n];
                if (!g.contains('ps:')) { if (calc) Test.calculatePermissionSetGroup((Id) p.get('PermissionSetGroupId')); st += ' ' + n + ' ' + [SELECT Status FROM PermissionSetGroup WHERE DeveloperName = :n].Status; }
            }
        }
        SePriv__c a = new SePriv__c(Name = 'admins', Note__c = 'n'); insert a; String s; Id uid = u.Id; Id aid = a.Id;
        System.runAs(u) {
            Schema.DescribeSObjectResult d = SePriv__c.SObjectType.getDescribe(); Schema.DescribeFieldResult f = SePriv__c.Note__c.getDescribe(); s = 'object read ' + d.isAccessible() + ' edit ' + d.isUpdateable() + ', field read ' + f.isAccessible() + ' edit ' + f.isUpdateable() + ', sees the other\'s: with sharing ' + SgSee.look(aid) + ', user mode ' + SgSee.user(aid) + ', updates it: user mode ' + SgSee.change(aid, true) + ', with sharing ' + SgSee.change(aid, false) + ', Task create ' + Task.SObjectType.getDescribe().isCreateable() + ', custom permission ' + FeatureManagement.checkPermission('SgCustom');
            Database.SaveResult r = Database.insert(new SgRule__c(Name = 'r'), false); s += ', in a formula ' + (r.isSuccess() ? 'yes' : r.getErrors()[0].getMessage());
        }
        UserRecordAccess x = [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :aid]; System.assert(false, 'OBS' + st + ' | ' + s + ', UserRecordAccess ' + x.MaxAccessLevel);
    }
    @IsTest static void none() { go('Standard User', new List<String>{  }, false); }
    @IsTest static void obj() { go('Standard User', new List<String>{ 'ps:SgObj' }, false); }
    @IsTest static void dataDirect() { go('Standard User', new List<String>{ 'ps:SgObj', 'ps:SgData' }, false); }
    @IsTest static void dataFull() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataFull' }, false); }
    @IsTest static void dataMuted() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataMuted' }, false); }
    @IsTest static void dataMutedAndDirect() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataMuted', 'ps:SgData' }, false); }
    @IsTest static void dataExpired() { go('Standard User', new List<String>{ 'ps:SgObj', 'xps:SgData' }, false); }
    @IsTest static void dataGroupExpired() { go('Standard User', new List<String>{ 'ps:SgObj', 'xpsg:SgGDataFull' }, false); }
    @IsTest static void taskDirect() { go('Minimum Access - Salesforce', new List<String>{ 'ps:SgTask' }, false); }
    @IsTest static void taskFull() { go('Minimum Access - Salesforce', new List<String>{ 'psg:SgGTaskFull' }, false); }
    @IsTest static void taskMuted() { go('Minimum Access - Salesforce', new List<String>{ 'psg:SgGTaskMuted' }, false); }
    @IsTest static void taskMutedAndDirect() { go('Minimum Access - Salesforce', new List<String>{ 'psg:SgGTaskMuted', 'ps:SgTask' }, false); }
    @IsTest static void taskExpired() { go('Minimum Access - Salesforce', new List<String>{ 'xps:SgTask' }, false); }
    @IsTest static void taskGroupExpired() { go('Minimum Access - Salesforce', new List<String>{ 'xpsg:SgGTaskFull' }, false); }
    @IsTest static void custDirect() { go('Standard User', new List<String>{ 'ps:SgCust' }, false); }
    @IsTest static void custFull() { go('Standard User', new List<String>{ 'psg:SgGCustFull' }, false); }
    @IsTest static void custMuted() { go('Standard User', new List<String>{ 'psg:SgGCustMuted' }, false); }
    @IsTest static void custMutedAndDirect() { go('Standard User', new List<String>{ 'psg:SgGCustMuted', 'ps:SgCust' }, false); }
    @IsTest static void custExpired() { go('Standard User', new List<String>{ 'xps:SgCust' }, false); }
    @IsTest static void custGroupExpired() { go('Standard User', new List<String>{ 'xpsg:SgGCustFull' }, false); }
    @IsTest static void fieldDirect() { go('Standard User', new List<String>{ 'ps:SgField' }, false); }
    @IsTest static void fieldFull() { go('Standard User', new List<String>{ 'psg:SgGFieldFull' }, false); }
    @IsTest static void fieldMuted() { go('Standard User', new List<String>{ 'psg:SgGFieldMuted' }, false); }
    @IsTest static void fieldMutedAndDirect() { go('Standard User', new List<String>{ 'psg:SgGFieldMuted', 'ps:SgField' }, false); }
    @IsTest static void fieldExpired() { go('Standard User', new List<String>{ 'xps:SgField' }, false); }
    @IsTest static void fieldGroupExpired() { go('Standard User', new List<String>{ 'xpsg:SgGFieldFull' }, false); }
    @IsTest static void allMutedAndDirect() { go('Standard User', new List<String>{ 'psg:SeGroupMuted', 'ps:SeAll' }, false); }
    @IsTest static void allMutedAndFull() { go('Standard User', new List<String>{ 'psg:SeGroupMuted', 'psg:SeGroupFull' }, false); }
    @IsTest static void allExpired() { go('Standard User', new List<String>{ 'xps:SeAll' }, false); }
    @IsTest static void allGroupExpired() { go('Standard User', new List<String>{ 'xpsg:SeGroupFull' }, false); }
    @IsTest static void allExpiredAndObj() { go('Standard User', new List<String>{ 'xps:SeAll', 'ps:SgObj' }, false); }
    @IsTest static void allCut() { go('Standard User', new List<String>{ 'cut:SeGroupFull' }, false); }
    @IsTest static void allCutCalc() { go('Standard User', new List<String>{ 'cut:SeGroupFull' }, true); }
}
