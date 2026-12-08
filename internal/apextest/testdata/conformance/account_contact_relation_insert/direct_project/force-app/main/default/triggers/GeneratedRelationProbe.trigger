trigger GeneratedRelationProbe on AccountContactRelation (before insert) {
    Set<Id> contactIds = new Set<Id>();
    for (AccountContactRelation row : Trigger.new) {
        contactIds.add(row.ContactId);
    }
    Map<Id, Contact> contacts = new Map<Id, Contact>([
        SELECT LastName, AccountId, Account.Name FROM Contact WHERE Id IN :contactIds
    ]);
    for (AccountContactRelation row : Trigger.new) {
        Contact parent = contacts.get(row.ContactId);
        if (!row.IsDirect || parent == null || parent.Account.Name != 'Initial') {
            continue;
        }
        if (parent.LastName == 'Rewrite' || parent.LastName == 'Reparent') {
            Account destination = [SELECT Id FROM Account WHERE Name = 'Destination' LIMIT 1];
            if (parent.LastName == 'Rewrite') {
                row.AccountId = destination.Id;
            } else {
                update new Contact(Id = parent.Id, AccountId = destination.Id);
            }
        }
    }
}
