@IsTest private with sharing class FilteredContactTest {
    @TestSetup static void seedUser() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        String address = 'filtered.' + UserInfo.getOrganizationId() + '@example.invalid';
        User actor = new User(ProfileId = profile.Id, LastName = 'Probe Reader',
            Alias = 'preader', Email = address, Username = address, TimeZoneSidKey = 'GMT',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        UserRole role = new UserRole(Name='Visibility Probe Role');
        insert role;
        actor.UserRoleId = role.Id;
        insert actor;
        Group team = new Group(Name='Visibility Probe Team', DeveloperName='VisibilityProbeTeam', Type='Regular');
        insert team;
        insert new GroupMember(GroupId=team.Id,UserOrGroupId=actor.Id);
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name = 'ProbeContactRead'];
        insert new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = access.Id);
    }
    private static AccountShare grant(Id accountId, Id grantee, String level) {
        AccountShare result = new AccountShare(AccountId = accountId, UserOrGroupId = grantee,
            AccountAccessLevel = level, OpportunityAccessLevel = 'None', CaseAccessLevel = 'None', RowCause = 'Manual');
        insert result;
        return result;
    }
    private static void observe(Map<String,Object> observations, String step, User reader, Id accountId, Id otherId) {
        System.runAs(reader) {
            observations.put(step, new List<Integer>{
                [SELECT Id FROM Account WHERE Id = :accountId].size(),
                [SELECT Id FROM Account WHERE Id = :otherId].size(),
                [SELECT Id FROM Contact WHERE AccountId = :accountId].size()
            });
        }
    }
    @IsTest static void compareRows() { compare('Read', 'compareRows'); }
    @IsTest static void compareEditRows() { compare('Edit', 'compareEditRows'); }
    private static void compare(String level, String method) {
        User actor = [SELECT Id,UserRoleId FROM User WHERE LastName = 'Probe Reader'];
        Group team = [SELECT Id FROM Group WHERE DeveloperName = 'VisibilityProbeTeam'];
        Group roleGroup = [SELECT Id FROM Group WHERE Type='Role' AND RelatedId = :actor.UserRoleId];
        Account parent = new Account(Name='Probe Parent');
        Account other = new Account(Name='Probe Other Parent');
        insert new List<Account>{parent,other};
        insert new Contact(AccountId=parent.Id, LastName='Probe Child');
        Map<String,Object> observations = new Map<String,Object>();
        observe(observations,'before',actor,parent.Id,other.Id);
        AccountShare direct = grant(parent.Id,actor.Id,level);
        AccountShare teamShare = grant(parent.Id,team.Id,level);
        observe(observations,'both',actor,parent.Id,other.Id);
        delete direct;
        observe(observations,'groupOnly',actor,parent.Id,other.Id);
        Savepoint sp = Database.setSavepoint();
        delete teamShare;
        observe(observations,'neither',actor,parent.Id,other.Id);
        Database.rollback(sp);
        observe(observations,'rollback',actor,parent.Id,other.Id);
        delete teamShare;
        AccountShare again = grant(parent.Id,actor.Id,level);
        observe(observations,'regrant',actor,parent.Id,other.Id);
        delete again;
        AccountShare viaRole = grant(parent.Id,roleGroup.Id,level);
        observe(observations,'role',actor,parent.Id,other.Id);
        delete viaRole;
        observe(observations,'roleRevoked',actor,parent.Id,other.Id);
        System.assert(false, 'OBSERVED|' + method + '|' + JSON.serialize(observations));
    }
}
