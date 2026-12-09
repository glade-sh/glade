@IsTest
private class G2PSharing {
    private static User makeUser(String slug, String profileName, Id roleId, Id contactId) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1].Id;
        String suffix = String.valueOf(DateTime.now().getTime()) + '.' + Math.abs(Crypto.getRandomInteger());
        return new User(Alias=slug, LastName=slug, Email=slug+'@example.invalid',
            Username=slug+'.'+suffix+'@example.invalid', EmailEncodingKey='UTF-8',
            TimeZoneSidKey='America/Los_Angeles', LocaleSidKey='en_US', LanguageLocaleKey='en_US',
            ProfileId=profileId, UserRoleId=roleId, ContactId=contactId);
    }

    @IsTest static void namedAccess() {
        User granted;
        User control;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            granted = makeUser('g2grant', 'Standard User', null, null);
            control = makeUser('g2ctrl', 'Standard User', null, null);
            insert new List<User>{granted, control};
            PermissionSet perm = new PermissionSet(Name='G2PLeadEdit', Label='G2P Lead Edit');
            insert perm;
            insert new ObjectPermissions(ParentId=perm.Id, SobjectType='Lead',
                PermissionsRead=true, PermissionsEdit=true);
            insert new PermissionSetAssignment(AssigneeId=granted.Id, PermissionSetId=perm.Id);
        }
        Case sampleCase = new Case(Subject='G2P access');
        Lead sampleLead = new Lead(LastName='G2P access', Company='G2P');
        insert sampleCase;
        insert sampleLead;
        List<String> seen = new List<String>();
        for (User reader : new List<User>{granted, control}) {
            for (Id recordKey : new List<Id>{sampleCase.Id, sampleLead.Id}) {
                List<UserRecordAccess> accessRows = [SELECT RecordId, HasEditAccess, MaxAccessLevel
                    FROM UserRecordAccess WHERE UserId = :reader.Id AND RecordId = :recordKey];
                seen.add((reader.Id == granted.Id ? 'granted' : 'unassigned') +
                    (recordKey == sampleCase.Id ? 'Case=' : 'Lead=') + accessRows.size() +
                    (accessRows.isEmpty() ? '' : '/' + accessRows[0].HasEditAccess + '/' + accessRows[0].MaxAccessLevel));
            }
        }
        System.assert(false, 'G2P|' + String.join(seen, ','));
    }

    private static String leadCount(Id recordKey) {
        try {
            return String.valueOf(Database.countQuery('SELECT count() FROM Lead WHERE Id = \'' + recordKey + '\''));
        } catch (Exception e) {
            return e.getTypeName() + ':' + e.getMessage();
        }
    }

    @IsTest static void communityCounts() { observeCounts('Customer Community User'); }
    @IsTest static void loginCounts() { observeCounts('Customer Community Login User'); }

    private static void observeCounts(String profileName) {
        UserRole role = new UserRole(Name='G2P count fixture');
        insert role;
        User owner = makeUser('g2owner', 'System Administrator', role.Id, null);
        User other = makeUser('g2other', 'Standard User', null, null);
        insert new List<User>{owner, other};
        User reader;
        Lead localLead = new Lead(LastName='G2P first', Company='G2P');
        Lead foreignLead = new Lead(LastName='G2P second', Company='G2P', OwnerId=other.Id);
        Lead absentLead = new Lead(LastName='G2P missing', Company='G2P');
        System.runAs(owner) {
            Account acct = new Account(Name='G2P owner');
            insert acct;
            Contact person = new Contact(LastName='G2P reader', AccountId=acct.Id);
            insert person;
            insert new List<Lead>{localLead, foreignLead, absentLead};
            delete absentLead;
            reader = makeUser('g2reader', profileName, null, person.Id);
            insert reader;
        }
        String internalControl;
        System.runAs(owner) {
            internalControl = leadCount(localLead.Id) + '/' + leadCount(foreignLead.Id) + '/' + leadCount(absentLead.Id);
        }
        String outcome;
        System.runAs(reader) {
            outcome = 'original=' + leadCount(localLead.Id) + ',other=' + leadCount(foreignLead.Id) +
                ',missing=' + leadCount(absentLead.Id);
        }
        System.assert(false, 'G2P|admin=' + internalControl + ',' + outcome);
    }
}
