@IsTest
private class ProbeMemberTest {
    @TestSetup
    static void groups() {
        insert new List<Group>{
            new Group(Name = 'Probe direct', DeveloperName = 'ProbeDirect', Type = 'Regular'),
            new Group(Name = 'Probe triggered', DeveloperName = 'ProbeTriggered', Type = 'Regular')
        };
    }
    private static User makeUser(String profileName, String lastName) {
        Profile p = [SELECT Id FROM Profile WHERE Name = :profileName LIMIT 1];
        String address = 'probe.' + UserInfo.getOrganizationId() + '.' + String.valueOf(Datetime.now().getTime()) + '@example.invalid';
        return new User(ProfileId = p.Id, LastName = lastName, Alias = 'gmprobe',
            Username = address, Email = 'probe@example.invalid', TimeZoneSidKey = 'America/Los_Angeles',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
    }
    private static Id groupId(String key) {
        return [SELECT Id FROM Group WHERE DeveloperName = :key LIMIT 1].Id;
    }
    private static String row(Id memberId) {
        Id direct = groupId('ProbeDirect');
        Id triggered = groupId('ProbeTriggered');
        Integer directCount = [SELECT COUNT() FROM GroupMember WHERE GroupId = :direct];
        Integer triggerCount = [SELECT COUNT() FROM GroupMember WHERE GroupId = :triggered];
        Integer directPair = [SELECT COUNT() FROM GroupMember WHERE GroupId = :direct AND UserOrGroupId = :memberId];
        Integer triggerPair = [SELECT COUNT() FROM GroupMember WHERE GroupId = :triggered AND UserOrGroupId = :memberId];
        return directCount + ',' + triggerCount + ',' + directPair + ',' + triggerPair;
    }
    @IsTest static void directInsert() {
        User u = makeUser('Standard User', 'ProbeDirect');
        insert u;
        String before = row(u.Id);
        Id direct = groupId('ProbeDirect');
        insert new GroupMember(GroupId = direct, UserOrGroupId = u.Id);
        System.assertEquals(1, [SELECT COUNT() FROM GroupMember WHERE GroupId = :direct]);
        System.assert(false, 'MEMBER_ROW|' + before + '/' + row(u.Id));
    }
    private static void userRoute(String profileName) {
        User u = makeUser(profileName, 'ProbeAtInsert');
        insert u;
        System.assert(false, 'MEMBER_ROW|' + row(u.Id));
    }
    @IsTest static void userEligible() { userRoute('Standard User'); }
    @IsTest static void userIneligible() { userRoute('System Administrator'); }
    private static void accountRoute(String profileName, Boolean changeName, Boolean asOwner) {
        User u = makeUser(profileName, 'ProbeAtUpdate');
        insert u;
        System.runAs(asOwner ? u : new User(Id = UserInfo.getUserId())) {
            Account a = new Account(Name = 'ProbeInitial', OwnerId = u.Id);
            insert a;
            Test.startTest();
            if (changeName) a.Name = 'ProbeUpdated';
            update a;
            String pending = row(u.Id);
            try {
                Test.stopTest();
            } catch (DmlException e) {
                System.assert(false, 'MEMBER_ROW|' + pending + '/' + String.valueOf(e.getDmlType(0)) + '/' + row(u.Id));
            }
            System.assert(false, 'MEMBER_ROW|' + pending + '/' + row(u.Id));
        }
    }
    @IsTest static void accountEligible() { accountRoute('Standard User', true, false); }
    @IsTest static void accountIneligible() { accountRoute('System Administrator', true, false); }
    @IsTest static void accountUnchanged() { accountRoute('Standard User', false, false); }
    @IsTest static void accountAsOwner() { accountRoute('Standard User', true, true); }
    private static void directAsOwner(String profileName, String grants) {
        User u = makeUser(profileName, 'ProbeDirect');
        insert u;
        if (grants != '') {
            PermissionSet ps = new PermissionSet(Name='ProbePermission',Label='Probe permission');
            for (String field : grants.split(',')) ps.put('Permissions' + field, true);
            try {
                insert ps;
                insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=ps.Id);
            } catch (DmlException e) {
                System.assert(false, 'GRANT|' + e.getDmlMessage(0));
            }
        }
        System.runAs(u) {
            Id target = groupId('ProbeTriggered');
            Database.SaveResult sr = Database.insert(new GroupMember(GroupId = target, UserOrGroupId = u.Id), false);
            String outcome = sr.isSuccess() ? 'success' : String.valueOf(sr.getErrors()[0].getStatusCode());
            if (!sr.isSuccess()) {
                System.assertEquals('insufficient access rights on cross-reference id', sr.getErrors()[0].getMessage());
            }
            System.assert(false, 'MEMBER_ROW|' + outcome + '/' + [SELECT COUNT() FROM GroupMember WHERE GroupId = :target AND UserOrGroupId = :u.Id]);
        }
    }
    @IsTest static void directAsStandard() { directAsOwner('Standard User', ''); }
    @IsTest static void directAsAdmin() { directAsOwner('System Administrator', ''); }
    @IsTest static void grantManageUsers() { directAsOwner('Standard User', 'ManageUsers,' + manageUsersPrerequisites()); }
    private static String manageUsersPrerequisites() {
        return 'AssignPermissionSets,DelegatedTwoFactor,FreezeUsers,ManageInternalUsers,ManageIpAddresses,'
            + 'ManageLoginAccessPolicies,ManagePasswordPolicies,ManageProfilesPermissionsets,ManageRoles,'
            + 'ManageSharing,MonitorLoginHistory,ResetPasswords,ViewAllUsers,ViewRoles,ViewSetup,'
            + 'ApiEnabled';
    }
    @IsTest static void depsManageUsers() { directAsOwner('Standard User', manageUsersPrerequisites()); }
    private static String modifyAllDataGrant() {
        return 'ModifyAllData,AssignTopics,ConnectOrgToEnvironmentHub,ConvertLeads,'
            + 'CreateCustomizeDashboards,CreateCustomizeFilters,CreateCustomizeReports,'
            + 'CreateDashboardFolders,CreateReportFolders,CreateTopics,DeleteTopics,EditEvent,'
            + 'EditMyDashboards,EditMyReports,EditPublicDocuments,EditPublicFilters,EditPublicTemplates,'
            + 'EditTask,EditTopics,ImportLeads,ManageCategories,ManageDashbdsInPubFolders,ManageNetworks,'
            + 'ManageReportsInPubFolders,ModifyMetadata,RunReports,SolutionImport,TransferAnyEntity,'
            + 'TransferAnyLead,UseTeamReassignWizards,ViewAllData,ViewDataLeakageEvents,ViewEventLogFiles,'
            + 'ViewPlatformEvents,ViewPublicDashboards,ViewPublicReports,ViewRoles,ViewSetup';
    }
    @IsTest static void grantModifyAllData() { directAsOwner('Standard User', modifyAllDataGrant()); }
    private static void explicitAccess(AccessLevel mode, Boolean useSystemClass) {
        User u = makeUser('Standard User', 'ProbeDirect');
        insert u;
        Id other = UserInfo.getUserId();
        System.runAs(u) {
            Id target = groupId('ProbeTriggered');
            Database.SaveResult sr;
            if (mode != null) {
                sr = ProbeGroupSystem.explicitMode(target, u.Id, mode);
            } else if (useSystemClass) {
                sr = ProbeGroupSystem.addMember(target, u.Id);
            } else {
                sr = Database.insert(new GroupMember(GroupId = target, UserOrGroupId = other), false);
            }
            String outcome = sr.isSuccess() ? 'success' : String.valueOf(sr.getErrors()[0].getStatusCode());
            System.assert(false, 'MEMBER_ROW|' + outcome + '/' + [SELECT COUNT() FROM GroupMember WHERE GroupId = :target]);
        }
    }
    @IsTest static void explicitWithoutSharing() { explicitAccess(null, true); }
    @IsTest static void explicitSystemMode() { explicitAccess(AccessLevel.SYSTEM_MODE, true); }
    @IsTest static void explicitUserMode() { explicitAccess(AccessLevel.USER_MODE, true); }
    @IsTest static void otherMember() { explicitAccess(null, false); }
    @IsTest static void systemModeWithSharing() {
        User u = makeUser('Standard User', 'ProbeDirect');
        insert u;
        System.runAs(u) {
            Id target = groupId('ProbeTriggered');
            Database.SaveResult sr = Database.insert(new GroupMember(GroupId = target, UserOrGroupId = u.Id), false, AccessLevel.SYSTEM_MODE);
            String outcome = sr.isSuccess() ? 'success' : String.valueOf(sr.getErrors()[0].getStatusCode());
            System.assert(false, 'MEMBER_ROW|' + outcome + '/' + [SELECT COUNT() FROM GroupMember WHERE GroupId = :target]);
        }
    }
}
