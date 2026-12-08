@IsTest
private class PrivateActivationTest {
    static User makeUser(String alias, String profileName, Id roleId, Id contactId) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1].Id;
        return new User(Alias=alias, Email=alias+'@example.com', EmailEncodingKey='UTF-8',
            LastName=alias, LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles', ProfileId=profileId,
            UserRoleId=roleId, ContactId=contactId,
            Username=alias+Math.abs(Crypto.getRandomInteger())+'@example.com');
    }

    @IsTest static void observe() {
        UserRole role = new UserRole(Name='Activation Owner Role');
        insert role;
        User admin = makeUser('ownr', 'System Administrator', role.Id, null);
        User reader = makeUser('reader', 'Standard User', null, null);
        insert new List<User>{admin, reader};
        Id blockedId;
        System.runAs(admin) {
            Account portal = new Account(Name='Portal Account');
            insert portal;
            portal.IsPartner = true;
            update portal;
            Contact member = new Contact(LastName='Portal Member', AccountId=portal.Id);
            insert member;
            User partner = makeUser('prtnr', 'Partner Community User', null, member.Id);
            System.runAs(admin) {
                insert partner;
            }
            Account blocked = new Account(Name='Partner-owned Contact');
            insert blocked;
            blockedId = blocked.Id;
            Contact related = new Contact(LastName='Partner Owned', AccountId=blockedId, OwnerId=partner.Id);
            insert as system related;
            Id relatedId = related.Id;
            System.assertEquals(partner.Id, [SELECT OwnerId FROM Contact WHERE Id=:relatedId WITH SYSTEM_MODE].OwnerId);
        }
        System.runAs(reader) {
            PrivateActivation.checkDenied(blockedId);
        }
        System.runAs(admin) {
            System.assertEquals(false, [SELECT IsPartner FROM Account WHERE Id=:blockedId WITH SYSTEM_MODE].IsPartner);
        }
    }
}
