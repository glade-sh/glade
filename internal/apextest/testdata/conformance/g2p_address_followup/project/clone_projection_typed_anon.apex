Savepoint scope = Database.setSavepoint();
Account parent = new Account(Name = 'Parent');
insert parent;
Account seed = new Account(Name = 'Child', ParentId = parent.Id);
insert seed;
insert new Contact(LastName = 'Smith', AccountId = seed.Id);
Account row = [SELECT Id, Name, Parent.Name, (SELECT LastName FROM Contacts) FROM Account WHERE Id = :seed.Id];
Account parentRow = (Account)row.getSObject('Parent');
List<Contact> contacts = (List<Contact>)row.getSObjects('Contacts');
Account cloneNoId = row.clone();
Account cloneWithId = row.clone(true, true, false, false);
List<String> out = new List<String>{
    String.valueOf(parentRow.Name),String.valueOf(contacts.size()),
    String.valueOf(cloneNoId.isClone()),String.valueOf(cloneNoId.getCloneSourceId() == row.Id),
    String.valueOf(cloneWithId.isClone()),String.valueOf(cloneWithId.getCloneSourceId() == null),
    String.valueOf(cloneWithId.Id == row.Id)
};
Database.rollback(scope);
System.debug('OBS|' + String.join(out, ';'));
