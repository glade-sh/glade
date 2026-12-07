@IsTest
private class G4RoleAccess62 {

    @IsTest static void observe() {
        User picked;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            UserRole role = new UserRole(Name='G4 Synthetic Lark');
            insert role;
            Id profileId = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
            picked = new User(Alias='g4lark', Email='g4lark@example.invalid', LastName='Lark',
                EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
                UserRoleId=role.Id, ProfileId=profileId,
                UserName='g4lark.' + DateTime.now().getTime() + '.' + Math.abs(Crypto.getRandomInteger()) + '@example.invalid');
            insert picked;
        }
        Case sampleCase = new Case(Subject='Lark synthetic case');
        insert sampleCase;
        Lead sampleLead = new Lead(LastName='Lark', Company='G4 synthetic lead');
        insert sampleLead;

        List<String> seen = new List<String>();
        for (Id recordKey : new List<Id>{sampleCase.Id, sampleLead.Id}) {
            List<UserRecordAccess> rows = [SELECT RecordId, HasEditAccess, MaxAccessLevel
                FROM UserRecordAccess WHERE UserId = :picked.Id AND RecordId = :recordKey];
            seen.add((recordKey == sampleCase.Id ? 'Case:' : 'Lead:') + rows.size() +
                (rows.isEmpty() ? '' : ':' + rows[0].HasEditAccess + '/' + rows[0].MaxAccessLevel));
        }
        System.assert(false, 'G4:' + String.join(seen, ','));
    }
}
