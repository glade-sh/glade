@IsTest
private class PartnerAccountActivationTest {
    static User makeUser(String alias, String profileName, Id roleId, Id contactId) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1].Id;
        return new User(Alias=alias, Email=alias+'@example.com', EmailEncodingKey='UTF-8',
            LastName=alias, LanguageLocaleKey='en_US', LocaleSidKey='en_US',
            TimeZoneSidKey='America/Los_Angeles', ProfileId=profileId,
            UserRoleId=roleId, ContactId=contactId,
            Username=alias+Math.abs(Crypto.getRandomInteger())+'@example.com');
    }

    @IsTest static void updateNameWithPartnerFlagSelected() {
        User admin = makeUser('editr', 'System Administrator', null, null);
        insert admin;
        System.runAs(admin) {
            Account account = new Account(Name='Before');
            insert account;
            Id accountId = account.Id;
            Account change = [SELECT Id, IsPartner FROM Account WHERE Id=:accountId WITH SYSTEM_MODE];
            System.assertEquals(false, change.IsPartner);
            change.Name = 'After';
            update change;

            Account stored = [SELECT Name, IsPartner FROM Account WHERE Id=:accountId WITH SYSTEM_MODE];
            System.assertEquals('After', stored.Name);
            System.assertEquals(false, stored.IsPartner);
        }
    }

    @IsTest static void observe() {
        UserRole role = new UserRole(Name='Activation Owner Role');
        insert role;
        User admin = makeUser('ownr', 'System Administrator', role.Id, null);
        insert admin;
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
            Account allowed = new Account(Name='Internally owned Contact');
            Account empty = new Account(Name='No Contacts');
            insert new List<Account>{blocked, allowed, empty};
            Contact related = new Contact(LastName='Partner Owned', AccountId=blocked.Id, OwnerId=partner.Id);
            insert as system related;
            insert new Contact(LastName='Internally Owned', AccountId=allowed.Id);
            Id contactId = related.Id;
            System.assertEquals(partner.Id, [SELECT OwnerId FROM Contact WHERE Id=:contactId WITH SYSTEM_MODE].OwnerId, 'fixture owner');

            List<String> outcomes = new List<String>();
            for (Account account : new List<Account>{blocked, allowed, empty}) {
                Id accountId = account.Id;
                Account change = [SELECT Id, IsPartner FROM Account WHERE Id=:accountId WITH SYSTEM_MODE];
                change.IsPartner = true;
                String outcome = 'saved';
                try {
                    update change;
                } catch (DmlException e) {
                    outcome = e.getTypeName() + '/' + e.getDmlStatusCode(0);
                }
                outcomes.add(outcome + '/' + [SELECT IsPartner FROM Account WHERE Id=:accountId WITH SYSTEM_MODE].IsPartner);
            }
            System.assert(false, 'F6|' + String.join(outcomes, '|'));
        }
    }
}
