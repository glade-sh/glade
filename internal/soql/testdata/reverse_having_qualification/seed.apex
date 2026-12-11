Account positive=new Account(Name='Reverse qualification', Industry='Technology');
Account negative=new Account(Name='Null industry');
insert new List<Account>{positive,negative};
insert new List<Contact>{new Contact(LastName='Positive',AccountId=positive.Id),new Contact(LastName='Negative',AccountId=negative.Id)};
