@isTest
private class FilteredContactTest {
    static User owner;
    static List<Account> accounts;
    static Contact contact;
    static void setup() {
        UserRole r = new UserRole(Name = 'C4 Owner Role');
        insert r;
        owner = ProbeSelector.newUser('c4own', ProbeSelector.profileId('System Administrator'), r.Id, null);
        insert owner;
        System.runAs(owner) {
            Account parent = new Account(Name = 'C4Parent');
            insert parent;
            accounts = new List<Account>{parent, new Account(Name = 'C4Child1', ParentId = parent.Id), new Account(Name = 'C4Child2', ParentId = parent.Id)};
            insert new List<Account>{accounts[1], accounts[2]};
            contact = new Contact(LastName = 'C4Contact', AccountId = parent.Id);
            insert contact;
        }
    }
    static User portal(String profileName) {
        User u = ProbeSelector.newUser('c4prt', ProbeSelector.profileId(profileName), null, contact.Id);
        insert u;
        return u;
    }
    @IsTest static void compareRows() { compare('Gate Customer Community','compareRows',false); }
    @IsTest static void compareEditRows() { compare('Gate Customer Community Plus','compareEditRows',false); }
    @IsTest static void compareShares() { compare('Gate Customer Community','compareShares',true); }
    @IsTest static void comparePlusShares() { compare('Gate Customer Community Plus','comparePlusShares',true); }
    static void compare(String profileName, String method, Boolean includeShares) {
        setup();
        User actor = portal(profileName);
        User stored = [SELECT UserType FROM User WHERE Id = :actor.Id];
        System.assertEquals(profileName == 'Gate Customer Community Plus' ? 'PowerCustomerSuccess' : 'CspLitePortal', stored.UserType);
        Map<String,Object> observations = new Map<String,Object>();
        System.runAs(actor) { observations.put('before',ProbeSelector.visibleAccounts()); }
        if (includeShares) observations.put('sharesBefore', implicitAccounts(actor.Id));
        System.runAs(owner) {
            contact.AccountId = accounts[1].Id;
            Database.SaveResult move=Database.update(contact,false);
            observations.put('moved',move.isSuccess());
            if(!move.isSuccess()) observations.put('rejection',String.valueOf(move.getErrors()[0].getStatusCode()));
        }
        System.runAs(actor) { observations.put('after',ProbeSelector.visibleAccounts()); }
        if (includeShares) observations.put('sharesAfter', implicitAccounts(actor.Id));
        System.assert(false,'OBSERVED|' + method + '|' + JSON.serialize(observations));
    }
    static List<String> implicitAccounts(Id userId) {
        List<String> names = new List<String>();
        for (AccountShare row : [SELECT Account.Name FROM AccountShare WHERE RowCause='PortalImplicit' AND UserOrGroupId=:userId ORDER BY Account.Name]) {
            names.add(row.Account.Name);
        }
        return names;
    }
}
