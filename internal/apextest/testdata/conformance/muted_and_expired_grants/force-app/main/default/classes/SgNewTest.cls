@IsTest private class SgNewTest {
    static void go(String profile, List<String> g) {
        User u; System.runAs(new User(Id = UserInfo.getUserId())) { u = SgGive.make(profile, g); } SePriv__c a = new SePriv__c(Name = 'admins'); insert a; SePriv__c b = new SePriv__c(Name = 'users', OwnerId = u.Id); insert b; List<Id> i = new List<Id>{ a.Id, b.Id }; String s; Id uid = u.Id; Id aid = a.Id;
        System.runAs(u) { Schema.DescribeSObjectResult d = SePriv__c.SObjectType.getDescribe(); s = 'object read ' + d.isAccessible() + ' edit ' + d.isUpdateable() + ', sees of 2: with sharing ' + SgLook.plain(i) + ', no sharing keyword ' + SgPlain.plain(i) + ', SECURITY_ENFORCED ' + SgLook.enforced(i) + ', updates the other\'s: ' + SgLook.change(aid) + ', Task create ' + Task.SObjectType.getDescribe().isCreateable(); }
        System.assert(false, 'OBS ' + s + ', UserRecordAccess ' + [SELECT RecordId, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :uid AND RecordId = :aid].MaxAccessLevel);
    }
    @IsTest static void none() { go('Standard User', new List<String>{  }); }
    @IsTest static void allDirect() { go('Standard User', new List<String>{ 'ps:SeAll' }); }
    @IsTest static void allFull() { go('Standard User', new List<String>{ 'psg:SeGroupFull' }); }
    @IsTest static void allMuted() { go('Standard User', new List<String>{ 'psg:SeGroupMuted' }); }
    @IsTest static void allExpired() { go('Standard User', new List<String>{ 'xps:SeAll' }); }
    @IsTest static void allGroupExpired() { go('Standard User', new List<String>{ 'xpsg:SeGroupFull' }); }
    @IsTest static void dataFull() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataFull' }); }
    @IsTest static void dataExpired() { go('Standard User', new List<String>{ 'ps:SgObj', 'xps:SgData' }); }
    @IsTest static void taskFull() { go('Minimum Access - Salesforce', new List<String>{ 'psg:SgGTaskFull' }); }
    @IsTest static void dataMuted() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataMuted' }); }
    @IsTest static void dataMutedAndDirect() { go('Standard User', new List<String>{ 'ps:SgObj', 'psg:SgGDataMuted', 'ps:SgData' }); }
    @IsTest static void taskMuted() { go('Minimum Access - Salesforce', new List<String>{ 'psg:SgGTaskMuted' }); }
}
