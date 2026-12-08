Savepoint mark = Database.setSavepoint();
Account a = new Account(Name='Old');
Account b = new Account(Name='EndDated');
insert new List<Account>{a,b};
Contact con = new Contact(LastName='InactivePromotion', AccountId=a.Id);
insert con;
Date previousEnd = Date.today().addDays(-1);
AccountContactRelation rel = new AccountContactRelation(ContactId=con.Id, AccountId=b.Id, IsActive=false, EndDate=previousEnd);
insert rel;
con.AccountId = b.Id;
try {
    update con;
    AccountContactRelation promoted = [SELECT IsDirect, IsActive, EndDate FROM AccountContactRelation WHERE Id=:rel.Id];
    System.debug('ACRINACTIVE ' + promoted.IsDirect + ':' + promoted.IsActive + ':' + (promoted.EndDate == null) + ':' + (promoted.EndDate == previousEnd));
} catch (DmlException e) {
    System.debug('ACRINACTIVE status:' + e.getDmlStatusCode(0));
}
Database.rollback(mark);
