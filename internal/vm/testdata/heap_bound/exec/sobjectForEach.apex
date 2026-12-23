List<Account> accts = new List<Account>();
for (Integer i = 0; i < 200; i++) { accts.add(new Account(Name = 'A' + i)); }
Integer n = 0;
for (Account a : accts) { a.Description = HeapHolder.big(n); n++; }
