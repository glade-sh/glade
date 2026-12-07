List<String> results = new List<String>();
Account parent = new Account(Name='Synthetic Parent');
insert parent;
Id accountId = parent.Id;
Contact linked = new Contact(AccountId=accountId, LastName='Linked');
Contact unlinked = new Contact(AccountId=accountId, LastName='Unlinked');
insert new List<Contact>{linked, unlinked};
insert new Case(AccountId=accountId, ContactId=linked.Id, Subject='Synthetic', Status='New', Origin='Phone');
try {
    List<Account> found = Database.query('SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM Case WHERE AccountId IN (SELECT Id FROM Account))) FROM Account WHERE Id = :accountId');
    results.add('parents=' + found.size());
    for (Account a : found) {
        Set<Id> ids = new Map<Id,Contact>(a.Contacts).keySet();
        results.add('linked=' + ids.contains(linked.Id));
        results.add('unlinked=' + ids.contains(unlinked.Id));
    }
} catch (QueryException e) {
    results.add(e.getTypeName());
    results.add(e.getMessage());
}
System.assert(false, 'OBS|' + String.join(results, '|'));
