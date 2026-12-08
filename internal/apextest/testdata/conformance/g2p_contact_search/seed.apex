List<Account> a=new List<Account>{new Account(Name='Gate Indexed Read'),new Account(Name='Gate Indexed Hidden')};insert a;
 List<Contact> c=new List<Contact>{new Contact(FirstName='Gladecontactprobe',LastName='Indexed Read',AccountId=a[0].Id),new Contact(FirstName='Gladecontactprobe',LastName='Indexed Hidden',AccountId=a[1].Id)};insert c;
 Id observer=[SELECT Id FROM User WHERE LastName='GateObserver' LIMIT 1].Id;
 insert new AccountShare(AccountId=a[0].Id,UserOrGroupId=observer,AccountAccessLevel='Read',CaseAccessLevel='None',OpportunityAccessLevel='None',RowCause='Manual');
