@IsTest(SeeAllData=true)
private class SiteGuestReadProbe67 {
    private static User siteGuest() {
        Site testSite = [SELECT GuestUserId FROM Site WHERE Name = 'ProbeGuestSite'];
        Id siteGuestId = testSite.GuestUserId;
        User principal = [SELECT Id, UserType, Profile.UserType FROM User WHERE Id = :siteGuestId];
        System.assertEquals('Guest', principal.UserType);
        System.assertEquals('Guest', principal.Profile.UserType);
        return principal;
    }

    @IsTest
    static void userRead() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + User.SObjectType.getDescribe().isAccessible();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_001T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void contactRead() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + Contact.SObjectType.getDescribe().isAccessible();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_002T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void accountRead() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + Account.SObjectType.getDescribe().isAccessible();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_003T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void userCreate() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + User.SObjectType.getDescribe().isCreateable();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_004T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void userUpdate() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + User.SObjectType.getDescribe().isUpdateable();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_005T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void userDelete() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                result = 'ok|' + User.SObjectType.getDescribe().isDeletable();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_006T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void selfRows() {
        User principal = siteGuest();
        System.runAs(principal) {
            System.assertEquals(principal.Id, UserInfo.getUserId());
            String observedType = UserInfo.getUserType();
            String result;
            try {
                Id me = UserInfo.getUserId();
                result = 'ok|' + [SELECT Id FROM User WHERE Id = :me].size();
            } catch (Exception e) {
                result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
            }
            System.assert(false, 'OBS|C125R3_007T|' + observedType + '|' + result);
        }
    }

    @IsTest
    static void adminRead() {
        siteGuest();
        Id me = UserInfo.getUserId();
        User principal = [SELECT Profile.Name, Profile.PermissionsModifyAllData FROM User WHERE Id = :me];
        System.assertEquals('System Administrator', principal.Profile.Name);
        System.assertEquals(true, principal.Profile.PermissionsModifyAllData);
        String observedType = UserInfo.getUserType();
        String result;
        try {
            result = 'ok|' + User.SObjectType.getDescribe().isAccessible() + '|' + Contact.SObjectType.getDescribe().isAccessible();
        } catch (Exception e) {
            result = 'rejected|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'OBS|C125R3_008T|' + observedType + '|' + result);
    }
}
