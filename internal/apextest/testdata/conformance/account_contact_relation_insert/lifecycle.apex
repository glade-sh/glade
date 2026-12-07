Savepoint mark = Database.setSavepoint();
Account a = new Account(Name='Old');
Account b = new Account(Name='New');
Account c = new Account(Name='Related');
insert new List<Account>{a, b, c};
Contact con = new Contact(LastName='Probe', AccountId=a.Id);
insert con;
Id oldRelation = [SELECT Id FROM AccountContactRelation WHERE ContactId=:con.Id AND AccountId=:a.Id].Id;
con.AccountId = b.Id;
update con;
List<String> first = new List<String>();
for (AccountContactRelation rel : [SELECT Id, Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
    first.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null) + ':' + (rel.Id == oldRelation));
}
System.debug('ACRLIFE move ' + String.join(first, ','));
AccountContactRelation other = new AccountContactRelation(ContactId=con.Id, AccountId=c.Id, IsActive=true);
insert other;
con.AccountId = c.Id;
update con;
List<String> second = new List<String>();
for (AccountContactRelation rel : [SELECT Id, Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
    second.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null) + ':' + (rel.Id == other.Id));
}
System.debug('ACRLIFE promote ' + String.join(second, ','));
con.AccountId = null;
try {
    update con;
    List<String> third = new List<String>();
    for (AccountContactRelation rel : [SELECT Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:con.Id ORDER BY Account.Name]) {
        third.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null));
    }
    System.debug('ACRLIFE clear ' + String.join(third, ','));
} catch (DmlException e) {
    System.debug('ACRLIFE clear-exception ' + e.getDmlStatusCode(0));
}
Contact isolated = new Contact(LastName='Isolated', AccountId=a.Id);
insert isolated;
isolated.AccountId = null;
try {
    update isolated;
    List<String> fourth = new List<String>();
    for (AccountContactRelation rel : [SELECT Account.Name, IsActive, IsDirect, EndDate FROM AccountContactRelation WHERE ContactId=:isolated.Id ORDER BY Account.Name]) {
        fourth.add(rel.Account.Name + ':' + rel.IsDirect + ':' + rel.IsActive + ':' + (rel.EndDate != null));
    }
    System.debug('ACRLIFE clear-only ' + String.join(fourth, ','));
} catch (DmlException e) {
    System.debug('ACRLIFE clear-only-exception ' + e.getDmlStatusCode(0));
}
Database.rollback(mark);
