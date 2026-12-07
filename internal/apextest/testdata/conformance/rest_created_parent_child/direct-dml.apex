Account a = new Account(Name = 'DML control');
insert a;
insert new Contact(LastName = 'Child row', AccountId = a.Id);
