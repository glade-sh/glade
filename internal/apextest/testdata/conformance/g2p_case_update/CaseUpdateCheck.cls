@IsTest
private class CaseUpdateCheck {
    private static User actor(String profileName, Id roleId, Id contactId) {
        String tag = 'gate' + profileName.substring(0, 3) + String.valueOf(Datetime.now().getTime());
        User actor = new User(LastName=tag, Alias='gate', Username=tag+'@example.invalid',
            Email=tag+'@example.invalid', CommunityNickname=tag,
            ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,
            TimeZoneSidKey='America/New_York', LocaleSidKey='en_US',
            LanguageLocaleKey='en_US', EmailEncodingKey='UTF-8');
        if (roleId != null) actor.UserRoleId = roleId;
        if (contactId != null) actor.ContactId = contactId;
        insert actor;
        return actor;
    }

    private static String edit(Id target, Boolean deniedField) {
        Case patch = new Case(Id=target);
        if (deniedField) patch.GateDetail__c='edited';
        else patch.Subject='edited';
        try {
            update as user patch;
            return 'ok';
        } catch (DmlException ex) {
            return 'dml/' + String.valueOf(ex.getDmlStatusCode(0));
        } catch (System.SecurityException ex) {
            return 'security/' + ex.getMessage();
        }
    }

    private static void observe(User probe, Id owned, Id hidden) {
        System.runAs(probe) {
            String describe = String.valueOf(Case.SObjectType.getDescribe().isUpdateable())
                + '/' + String.valueOf(Case.Subject.getDescribe().isUpdateable())
                + '/' + String.valueOf(Case.GateDetail__c.getDescribe().isUpdateable());
            String hiddenSubject = edit(hidden,false);
            String hiddenDetail = edit(hidden,true);
            String ownedSubject = owned == null ? 'n/a' : edit(owned,false);
            String ownedDetail = owned == null ? 'n/a' : edit(owned,true);
            System.assert(false, 'GATE407 ' + describe + ' hidden=' + hiddenSubject + ',' + hiddenDetail
                + ' owned=' + ownedSubject + ',' + ownedDetail);
        }
    }

    private static void internalActor(String profileName) {
        User probe = actor(profileName,null,null);
        System.runAs(new User(Id=UserInfo.getUserId())) {
            Case owned = new Case(Subject='Gate owned',OwnerId=probe.Id);
            Case hidden = new Case(Subject='Gate hidden');
            insert hidden;
            if (profileName == 'Standard User') insert owned;
            observe(probe,owned.Id,hidden.Id);
        }
    }

    @IsTest static void standardUser() { internalActor('Standard User'); }
    @IsTest static void minimumUser() { internalActor('Minimum Access - Salesforce'); }

    @IsTest static void communityPlus() {
        UserRole r = new UserRole(Name='Gate case owner');
        insert r;
        User owner = actor('System Administrator',r.Id,null);
        System.runAs(owner) {
            Account a = new Account(Name='Gate organization');
            insert a;
            Contact c = new Contact(LastName='Gate contact',AccountId=a.Id);
            insert c;
            Case hidden = new Case(Subject='Gate hidden');
            insert hidden;
            User externalUser = actor('Customer Community Plus User',null,c.Id);
            observe(externalUser,null,hidden.Id);
        }
    }
}
