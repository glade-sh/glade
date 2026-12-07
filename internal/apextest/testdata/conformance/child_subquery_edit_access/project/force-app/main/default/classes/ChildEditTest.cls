@IsTest
private class ChildEditTest {

    private static User actor(String grantName) {
        Id profileId = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1].Id;
        User u = new User(ProfileId = profileId, LastName = 'Observer', Alias = 'observe',
            Username = String.valueOf(Crypto.getRandomLong()) + UserInfo.getUserEmail(),
            Email = UserInfo.getUserEmail(), TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        Id perm = [SELECT Id FROM PermissionSet WHERE Name = :grantName LIMIT 1].Id;
        insert new PermissionSetAssignment(AssigneeId = u.Id, PermissionSetId = perm);
        return u;
    }

    @TestSetup static void seed() {
        Parent__c p = new Parent__c(Name = 'Parent');
        insert as system p;
        insert as system new Child__c(Name = 'Child', Val__c = 'before', Parent__c = p.Id);
    }

    private static void observe(String grantName, String target, AccessLevel mode) {
        User u = actor(grantName);
        System.runAs(u) {
            List<Parent__c> parents = [SELECT Id, Name, (SELECT Id, Val__c FROM Children__r) FROM Parent__c];
            Parent__c p = parents[0];
            List<Child__c> children = p.Children__r;
            children[0].Val__c = 'after';
            String answer = 'ok';
            try {
                if (target == 'children') {
                    Database.update(children, mode);
                } else if (target == 'parents') {
                    Database.update(parents, mode);
                } else {
                    Database.update(p, mode);
                }
            } catch (DmlException ex) {
                answer = ex.getTypeName() + '|' + ex.getDmlStatusCode(0) + '|' + ex.getDmlMessage(0);
            } catch (TypeException ex) {
                answer = ex.getTypeName() + '|' + ex.getMessage();
            }
            Child__c saved = [SELECT Val__c FROM Child__c LIMIT 1];
            System.assert(false, 'OUT:' + answer + '|stored=' + saved.Val__c);
        }
    }


    @IsTest static void ChildReaderChildrenUser() {
        observe('ChildReader', 'children', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildReaderChildrenSystem() {
        observe('ChildReader', 'children', AccessLevel.SYSTEM_MODE);
    }

    @IsTest static void ChildReaderParentsUser() {
        observe('ChildReader', 'parents', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildReaderParentsSystem() {
        observe('ChildReader', 'parents', AccessLevel.SYSTEM_MODE);
    }

    @IsTest static void ChildReaderParentUser() {
        observe('ChildReader', 'parent', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildReaderParentSystem() {
        observe('ChildReader', 'parent', AccessLevel.SYSTEM_MODE);
    }

    @IsTest static void ChildEditorChildrenUser() {
        observe('ChildEditor', 'children', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildEditorChildrenSystem() {
        observe('ChildEditor', 'children', AccessLevel.SYSTEM_MODE);
    }

    @IsTest static void ChildEditorParentsUser() {
        observe('ChildEditor', 'parents', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildEditorParentsSystem() {
        observe('ChildEditor', 'parents', AccessLevel.SYSTEM_MODE);
    }

    @IsTest static void ChildEditorParentUser() {
        observe('ChildEditor', 'parent', AccessLevel.USER_MODE);
    }

    @IsTest static void ChildEditorParentSystem() {
        observe('ChildEditor', 'parent', AccessLevel.SYSTEM_MODE);
    }
}
