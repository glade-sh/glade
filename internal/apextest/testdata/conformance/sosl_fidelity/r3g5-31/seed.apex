Account parent = new Account(Name='Ivory Alder');
insert parent;
insert new Contact(LastName='LornwickPine', AccountId=parent.Id);
