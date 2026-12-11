@IsTest private class G2DmlProbe {
    private static User actor(String profileName, Id roleId, Id contactId) {
        String key = String.valueOf(Math.abs(Crypto.getRandomInteger())) + DateTime.now().getTime();
        String address = 'g2dml.' + key + '@example.invalid';
        User u = new User(Alias='g2dml', LastName='G2Dml', Email=address, Username=address,
            ProfileId=[SELECT Id FROM Profile WHERE Name=:profileName LIMIT 1].Id,
            UserRoleId=roleId, ContactId=contactId, CommunityNickname='G2Dml'+key,
            LanguageLocaleKey='en_US', LocaleSidKey='en_US', EmailEncodingKey='UTF-8',
            TimeZoneSidKey='America/Los_Angeles');
        insert u;
        return u;
    }

    private static String patch(Id recordId, Boolean customField) {
        Case patch = new Case(Id=recordId);
        if (customField) patch.G2DmlNote__c='G2Dml changed';
        else patch.Subject='G2Dml changed';
        try {
            update as user patch;
            return 'ok';
        } catch (DmlException e) {
            return 'DmlException/' + e.getDmlStatusCode(0);
        } catch (Exception e) {
            return e.getTypeName() + '/' + e.getMessage();
        }
    }

    private static void observe(String profileName, Boolean portal) {
        UserRole role = new UserRole(Name='G2Dml owner role');
        insert role;
        User admin = actor('System Administrator',role.Id,null);
        Contact contact;
        Case hidden;
        System.runAs(admin) {
            Account account = new Account(Name='G2Dml account');
            insert account;
            contact = new Contact(LastName='G2Dml contact',AccountId=account.Id);
            insert contact;
            hidden = new Case(Subject='G2Dml unrelated',Status='New',Origin='Web');
            insert hidden;
        }
        User principal = actor(profileName,null,portal ? contact.Id : null);
        String adminControl;
        System.runAs(admin) {
            adminControl=patch(hidden.Id,false);
        }
        System.runAs(principal) {
            Boolean crud=Case.SObjectType.getDescribe().isUpdateable();
            Boolean subject=Case.Subject.getDescribe().isUpdateable();
            Boolean note=Case.G2DmlNote__c.getDescribe().isUpdateable();
            String onSubject=patch(hidden.Id,false);
            String onNote=patch(hidden.Id,true);
            System.assert(false,'G2DML|admin='+adminControl+'|crud='+crud+'|subject='+subject
                +'|note='+note+'|patchSubject='+onSubject+'|patchNote='+onNote);
        }
    }

    @IsTest static void restricted() { observe('Minimum Access - Salesforce',false); }
    @IsTest static void standard() { observe('Standard User',false); }
    @IsTest static void communityPlus() { observe('Customer Community Plus User',true); }
}
