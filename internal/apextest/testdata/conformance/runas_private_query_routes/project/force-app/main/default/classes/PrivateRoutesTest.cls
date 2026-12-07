@IsTest
private class PrivateRoutesTest {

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
        insert new Priv__c(Name = 'Seed');
        insert new PublicProbe__c(Name = 'Public');
    }


    @IsTest static void listRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c LIMIT 1].size());
        }
    }

    @IsTest static void countRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT COUNT() FROM Priv__c]);
        }
    }

    @IsTest static void dynamicRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + Database.query('SELECT Id FROM Priv__c LIMIT 1').size());
        }
    }

    @IsTest static void sharedRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + SharedReader.rows());
        }
    }

    @IsTest static void unsharedRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + UnsharedReader.rows());
        }
    }

    @IsTest static void userRows() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c WITH USER_MODE LIMIT 1].size());
        }
    }

    @IsTest static void unsharedUser() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + UnsharedReader.userRows());
        }
    }

    @IsTest static void sharedUser() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + SharedReader.userRows());
        }
    }

    @IsTest static void singleton() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            String answer = 'found';
            try {
                Priv__c record = [SELECT Id FROM Priv__c LIMIT 1];
            } catch (QueryException ex) {
                answer = ex.getTypeName() + '|' + ex.getMessage();
            }
            System.assert(false, 'OUT:' + answer);
        }
    }

    @IsTest static void ownedList() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            insert new Priv__c(Name = 'Owned');
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c LIMIT 1].size());
        }
    }

    @IsTest static void ownedUser() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            insert new Priv__c(Name = 'Owned');
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c WITH USER_MODE LIMIT 1].size());
        }
    }

    @IsTest static void publicList() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM PublicProbe__c LIMIT 1].size());
        }
    }

    @IsTest static void publicUser() {
        User u = actor('RouteCrud');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM PublicProbe__c WITH USER_MODE LIMIT 1].size());
        }
    }

    @IsTest static void manualList() {
        User u = actor('RouteCrud');
        Id parent = [SELECT Id FROM Priv__c LIMIT 1].Id;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new Priv__Share(ParentId = parent, UserOrGroupId = u.Id, AccessLevel = 'Read', RowCause = 'Manual');
        }
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c LIMIT 1].size());
        }
    }

    @IsTest static void manualUser() {
        User u = actor('RouteCrud');
        Id parent = [SELECT Id FROM Priv__c LIMIT 1].Id;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            insert new Priv__Share(ParentId = parent, UserOrGroupId = u.Id, AccessLevel = 'Read', RowCause = 'Manual');
        }
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c WITH USER_MODE LIMIT 1].size());
        }
    }

    @IsTest static void viewList() {
        User u = actor('RouteView');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c LIMIT 1].size());
        }
    }

    @IsTest static void viewUser() {
        User u = actor('RouteView');
        System.runAs(u) {
            System.assert(false, 'OUT:' + [SELECT Id FROM Priv__c WITH USER_MODE LIMIT 1].size());
        }
    }
}
