@IsTest
private with sharing class LkuProbe {
    static List<String> out = new List<String>();
    static void note(String id, Database.SaveResult r) {
        String s = 'ok';
        if (!r.isSuccess()) { Database.Error e = r.getErrors()[0]; s = String.valueOf(e.getStatusCode()) + ':' + e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}$', '[ID]') + ':' + e.getFields(); }
        out.add(id + '=' + s);
    }
    static void note(String id, Database.UpsertResult r) {
        String s = 'ok';
        if (!r.isSuccess()) { Database.Error e = r.getErrors()[0]; s = String.valueOf(e.getStatusCode()) + ':' + e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}$', '[ID]') + ':' + e.getFields(); }
        out.add(id + '=' + s);
    }
    @IsTest static void run() {
        User u;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            u = new User(Alias = 'lkprobe', Email = 'lk@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Probe', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'GMT', ProfileId = [SELECT Id FROM Profile WHERE Name = 'Standard User'].Id, Username = 'lk' + System.currentTimeMillis() + '@probe.example.com');
            insert u;
            insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'LkAll'].Id);
        }
        LkP__c hid = new LkP__c(Name = 'hid');
        LkP__c ro = new LkP__c(Name = 'ro');
        LkP__c mine = new LkP__c(Name = 'mine', OwnerId = u.Id);
        insert as system new List<LkP__c>{ hid, ro, mine };
        insert as system new LkP__Share(ParentId = ro.Id, UserOrGroupId = u.Id, AccessLevel = 'Read');
        LkM__c mHid = new LkM__c(Name = 'hid');
        LkM__c mRo = new LkM__c(Name = 'ro');
        LkM__c mMine = new LkM__c(Name = 'mine', OwnerId = u.Id);
        LkM__c mMine2 = new LkM__c(Name = 'mine2', OwnerId = u.Id);
        insert as system new List<LkM__c>{ mHid, mRo, mMine, mMine2 };
        insert as system new LkM__Share(ParentId = mRo.Id, UserOrGroupId = u.Id, AccessLevel = 'Read');
        List<LkC__c> c = new List<LkC__c>();
        for (Integer i = 0; i < 12; i++) c.add(new LkC__c(Name = 'c' + i, OwnerId = u.Id));
        c[2].L__c = mine.Id;
        c[3].L__c = hid.Id;
        insert as system c;
        LkR__c req = new LkR__c(Name = 'r', Q__c = mine.Id, OwnerId = u.Id);
        insert as system req;
        List<LkD__c> d = new List<LkD__c>();
        for (Integer i = 0; i < 6; i++) d.add(new LkD__c(Name = 'd' + i, M__c = mMine.Id));
        insert as system d;
        System.runAs(u) {
            out.add('sees=' + [SELECT Name FROM LkP__c ORDER BY Name].size());
            note('ins_hid', Database.insert(new LkC__c(Name = 'n', L__c = hid.Id), false, AccessLevel.USER_MODE));
            note('upd_null_hid', Database.update(new LkC__c(Id = c[1].Id, L__c = hid.Id), false, AccessLevel.USER_MODE));
            note('upd_mine_hid', Database.update(new LkC__c(Id = c[2].Id, L__c = hid.Id), false, AccessLevel.USER_MODE));
            note('upd_keep_hid_name', Database.update(new LkC__c(Id = c[3].Id, Name = 'renamed'), false, AccessLevel.USER_MODE));
            note('upd_keep_hid_same', Database.update(new LkC__c(Id = c[3].Id, L__c = hid.Id), false, AccessLevel.USER_MODE));
            note('upd_ro', Database.update(new LkC__c(Id = c[4].Id, L__c = ro.Id), false, AccessLevel.USER_MODE));
            note('upd_mine', Database.update(new LkC__c(Id = c[5].Id, L__c = mine.Id), false, AccessLevel.USER_MODE));
            note('ups_hid', Database.upsert(new LkC__c(Id = c[6].Id, L__c = hid.Id), LkC__c.Id, false, AccessLevel.USER_MODE));
            note('sys_upd_hid', Database.update(new LkC__c(Id = c[7].Id, L__c = hid.Id), false, AccessLevel.SYSTEM_MODE));
            try { note('def_upd_hid', Database.update(new LkC__c(Id = c[9].Id, L__c = hid.Id), false)); }
            catch (Exception e) { out.add('def_upd_hid=' + e.getTypeName()); }
            try { update as user new LkC__c(Id = c[8].Id, L__c = hid.Id); out.add('asuser_hid=ok'); }
            catch (Exception e) { out.add('asuser_hid=' + e.getTypeName() + ':' + e.getMessage().replaceAll('id [a-zA-Z0-9]{15,18};', 'id [ID];').replaceAll(': [a-zA-Z0-9]{15,18}', ': [ID]')); }
            note('req_hid', Database.update(new LkR__c(Id = req.Id, Q__c = hid.Id), false, AccessLevel.USER_MODE));
            note('det_hid', Database.update(new LkD__c(Id = d[0].Id, M__c = mHid.Id), false, AccessLevel.USER_MODE));
            note('det_ro', Database.update(new LkD__c(Id = d[1].Id, M__c = mRo.Id), false, AccessLevel.USER_MODE));
            note('det_mine', Database.update(new LkD__c(Id = d[2].Id, M__c = mMine2.Id), false, AccessLevel.USER_MODE));
            note('det_ups_ro', Database.upsert(new LkD__c(Id = d[3].Id, M__c = mRo.Id), LkD__c.Id, false, AccessLevel.USER_MODE));
            note('det_ups_hid', Database.upsert(new LkD__c(Id = d[4].Id, M__c = mHid.Id), LkD__c.Id, false, AccessLevel.USER_MODE));
        }
        System.assert(false, 'RESULT => ' + String.join(out, ' | '));
    }
}
