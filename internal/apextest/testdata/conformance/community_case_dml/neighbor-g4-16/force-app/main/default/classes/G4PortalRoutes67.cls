@IsTest
private class G4PortalRoutes67 {

    static User makeUser(String alias, String profile, Id roleId, Id contactId) {
        return new User(Alias=alias, Email=alias+'@example.invalid', LastName=alias,
            EmailEncodingKey='UTF-8', LanguageLocaleKey='en_US', LocaleSidKey='en_US', TimeZoneSidKey='America/Los_Angeles',
            ProfileId=[SELECT Id FROM Profile WHERE Name = :profile LIMIT 1].Id, UserRoleId=roleId, ContactId=contactId,
            UserName=alias+'.'+DateTime.now().getTime()+'.'+Math.abs(Crypto.getRandomInteger())+'@example.invalid');
    }
    static User makePortal(String profile) {
        UserRole role = new UserRole(Name='G4 Synthetic Finch');
        insert role;
        User owner = makeUser('g4finch', 'System Administrator', role.Id, null);
        insert owner;
        User portal;
        System.runAs(owner) {
            Account account = new Account(Name='Finch synthetic account');
            insert account;
            Contact contact = new Contact(LastName='Finch', AccountId=account.Id);
            insert contact;
            foreignCase = new Case(Subject='Finch synthetic case');
            insert foreignCase;
            portal = makeUser('g4siskin', profile, null, contact.Id);
            insert portal;
        }
        return portal;
    }
    static Case foreignCase;
    @IsTest static void communitySOQL() { observe('Customer Community User', 'soql'); }
    @IsTest static void communityRelationship() { observe('Customer Community User', 'relationship'); }
    @IsTest static void communityDML() { observe('Customer Community User', 'dml'); }
    @IsTest static void communityLoginSOQL() { observe('Customer Community Login User', 'soql'); }
    @IsTest static void communityLoginRelationship() { observe('Customer Community Login User', 'relationship'); }
    @IsTest static void communityLoginDML() { observe('Customer Community Login User', 'dml'); }

    static void observe(String profile, String route) {
        User portal = makePortal(profile);
        Id recordKey = foreignCase.Id;
        System.runAs(portal) {
            String observation;
            try {
                if (route == 'soql') {
                    List<Case> rows = [SELECT Id FROM Case WHERE Id = :recordKey WITH USER_MODE];
                    observation = String.valueOf(rows.size());
                } else if (route == 'relationship') {
                    List<Case> rows = [SELECT Id, UserRecordAccess.HasReadAccess, UserRecordAccess.HasEditAccess
                        FROM Case WHERE Id = :recordKey];
                    observation = String.valueOf(rows.size()) + (rows.isEmpty() ? '' : ':' +
                        rows[0].UserRecordAccess.HasReadAccess + '/' + rows[0].UserRecordAccess.HasEditAccess);
                } else {
                    update as user new Case(Id=recordKey, Subject='Finch edited');
                    observation = 'ok';
                }
            } catch (DmlException error) {
                observation = String.valueOf(error.getDmlStatusCode(0));
            } catch (Exception error) {
                observation = error.getTypeName();
            }
            System.assert(false, 'G4:' + observation);
        }
    }
}
