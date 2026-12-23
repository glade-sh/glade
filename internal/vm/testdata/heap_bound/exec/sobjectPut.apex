List<Account> accts = new List<Account>();
for (Integer i = 0; i < 200; i++) { Account a = new Account(Name = 'A' + i); accts.add(a); a.put('Description', HeapHolder.big(i)); }
