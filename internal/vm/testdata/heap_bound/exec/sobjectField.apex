List<Account> accts = new List<Account>();
for (Integer i = 0; i < 200; i++) { accts.add(new Account(Name = 'A' + i)); }
for (Integer i = 0; i < 200; i++) { accts[i].Description = HeapHolder.big(i); }
