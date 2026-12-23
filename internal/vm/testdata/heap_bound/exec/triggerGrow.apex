List<Account> accts = new List<Account>();
for (Integer i = 0; i < 100; i++) { accts.add(new Account(Name = 'T' + i, Description = HeapHolder.mid(i))); }
insert accts;
List<String> l = new List<String>();
for (Integer r = 0; r < 20; r++) { update accts; for (Integer i = 0; i < 5; i++) { l.add(HeapHolder.big(r * 10 + i)); } }
