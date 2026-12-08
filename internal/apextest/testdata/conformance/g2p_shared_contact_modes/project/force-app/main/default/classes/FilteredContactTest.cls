@IsTest private with sharing class FilteredContactTest {
    @TestSetup static void seedUser() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        String address = 'filtered.' + UserInfo.getOrganizationId() + '@example.invalid';
        User actor = new User(ProfileId = profile.Id, LastName = 'Probe Reader',
            Alias = 'preader', Email = address, Username = address, TimeZoneSidKey = 'GMT',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert actor;
        Group team = new Group(Name='Lookup readers',DeveloperName='LookupReaders',Type='Regular');
        insert team;
        insert new GroupMember(GroupId=team.Id,UserOrGroupId=actor.Id);
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name = 'ProbeContactRead'];
        insert new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = access.Id);
    }
    @IsTest static void compareRows() {
        compare('Read', 'compareRows', false);
    }
    @IsTest static void compareEditRows() {
        compare('Edit', 'compareEditRows', false);
    }
    @IsTest static void compareViaGroupRows() { compare('Read','compareViaGroupRows',true); }
    private static void compare(String level, String method, Boolean viaGroup) {
        User actor = [SELECT Id FROM User WHERE LastName = 'Probe Reader'];
        Account parent = new Account(Name = 'Probe Parent');
        Account otherParent = new Account(Name = 'Probe Other Parent');
        insert new List<Account>{parent, otherParent};
        Contact child = new Contact(FirstName = 'Selected', LastName = 'Probe Match', AccountId = parent.Id);
        insert new List<Contact>{child,
            new Contact(FirstName = 'Sibling', LastName = 'Probe Miss', AccountId = parent.Id),
            new Contact(FirstName = 'Elsewhere', LastName = 'Probe Match', AccountId = otherParent.Id)};
        Map<String,Object> observations = new Map<String,Object>();
        observations.put('owner', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        System.runAs(actor) {
            observations.put('unshared', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        }
        Group team = [SELECT Id FROM Group WHERE DeveloperName='LookupReaders'];
        AccountShare share = new AccountShare(AccountId = parent.Id, UserOrGroupId = (viaGroup ? team.Id : actor.Id),
            AccountAccessLevel = level, OpportunityAccessLevel = 'None', CaseAccessLevel = 'None',
            RowCause = 'Manual');
        insert share;
        System.runAs(actor) {
            observations.put('shared', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        }
        if (viaGroup) {
            System.runAs(new User(Id=UserInfo.getUserId())) {
                delete [SELECT Id FROM GroupMember WHERE GroupId=:team.Id AND UserOrGroupId=:actor.Id];
            }
        } else {
            delete share;
        }
        System.runAs(actor) {
            observations.put('revoked', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        }
        System.assert(false, 'OBSERVED|' + method + '|' + JSON.serialize(observations));
    }
}
