List<Account> accounts = new List<Account>{
    new Account(Name='R5 probe original'),
    new Account(Name='R5 probe newer'),
    new Account(Name='R5 probe third')
};
insert accounts;
Id original = accounts[0].Id, newer = accounts[1].Id, third = accounts[2].Id;
List<Contact> contacts = new List<Contact>();
List<Opportunity> opportunities = new List<Opportunity>();
for (Integer i = 0; i < 4; i++) {
    contacts.add(new Contact(LastName='R5 probe ' + i, AccountId=original));
    opportunities.add(new Opportunity(Name='R5 probe ' + i, AccountId=original,
        StageName='Prospecting', CloseDate=Date.today()));
}
insert contacts;
insert opportunities;
Account queried = [SELECT Id, (SELECT Id FROM Contacts ORDER BY LastName),
    (SELECT Id FROM Opportunities ORDER BY Name) FROM Account WHERE Id=:original WITH USER_MODE];
List<Contact> movedContacts = new List<Contact>();
List<Opportunity> movedOpportunities = new List<Opportunity>();
for (Contact child : contacts) movedContacts.add(new Contact(Id=child.Id, AccountId=newer));
for (Opportunity child : opportunities) movedOpportunities.add(new Opportunity(Id=child.Id, AccountId=newer));
update movedContacts;
update movedOpportunities;
List<String> outcomes = new List<String>();
for (Integer i = 0; i < 4; i++) {
    Contact c = queried.Contacts[i];
    Opportunity o = queried.Opportunities[i];
    c.LastName = 'Saved';
    o.Name = 'Saved';
    if (i > 0) {
        Id assigned = i == 1 ? original : i == 2 ? third : null;
        c.put('aCcOuNtId', assigned);
        o.put('aCcOuNtId', assigned);
    }
    Database.SaveResult cs = Database.update(c, false);
    Database.SaveResult os = Database.update(o, false);
    Contact savedContact = [SELECT AccountId, LastName FROM Contact WHERE Id=:c.Id];
    Opportunity savedOpp = [SELECT AccountId, Name FROM Opportunity WHERE Id=:o.Id];
    Id cp = savedContact.AccountId;
    Id op = savedOpp.AccountId;
    outcomes.add((i == 0 ? 'untouched' : i == 1 ? 'original' : i == 2 ? 'third' : 'null') +
        ':contact=' + (cp == original ? 'original' : cp == newer ? 'newer' : cp == third ? 'third' : 'null') +
        '/' + (cs.isSuccess() && savedContact.LastName == 'Saved' ? 'saved' : 'error') +
        ',opportunity=' + (op == original ? 'original' : op == newer ? 'newer' : op == third ? 'third' : 'null') +
        '/' + (os.isSuccess() && savedOpp.Name == 'Saved' ? 'saved' : 'error'));
}
System.assert(false, 'R5G3-30|' + String.join(outcomes, ' | '));
