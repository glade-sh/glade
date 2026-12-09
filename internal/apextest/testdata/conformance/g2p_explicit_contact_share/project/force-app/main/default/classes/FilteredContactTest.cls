@IsTest private with sharing class FilteredContactTest {
    @TestSetup static void seedUser() {
        Profile profile = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1];
        String address = 'filtered.' + UserInfo.getOrganizationId() + '@example.invalid';
        User actor = new User(ProfileId = profile.Id, LastName = 'Probe Reader',
            Alias = 'preader', Email = address, Username = address, TimeZoneSidKey = 'GMT',
            LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert actor;
        PermissionSet access = [SELECT Id FROM PermissionSet WHERE Name = 'ProbeContactRead'];
        insert new PermissionSetAssignment(AssigneeId = actor.Id, PermissionSetId = access.Id);
    }
    @IsTest static void compareRows() {
        compare('Read', 'compareRows');
    }
    @IsTest static void compareEditRows() {
        compare('Edit', 'compareEditRows');
    }
    private static void compare(String level, String method) {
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
        AccountShare share = new AccountShare(AccountId = parent.Id, UserOrGroupId = actor.Id,
            AccountAccessLevel = level, OpportunityAccessLevel = 'None', CaseAccessLevel = 'None',
            RowCause = 'Manual');
        share.ContactAccessLevel = level;
        try { insert share; }
        catch (DmlException ex) {
            observations.put('shareInsert',new List<Object>{ex.getDmlStatusCode(0),ex.getDmlMessage(0)});
            System.assert(false,'OBSERVED|' + method + '|' + JSON.serialize(observations));
        }
        System.runAs(actor) {
            observations.put('shared', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        }
        delete share;
        System.runAs(actor) {
            observations.put('revoked', ProbeSelector.observe(parent.Id, child.Id, otherParent.Id));
        }
        System.assert(false, 'OBSERVED|' + method + '|' + JSON.serialize(observations));
    }
}
